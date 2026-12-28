package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/great-magician-01/front-line/internal/auth"
	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/testsupport"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("test output failure")
}

func TestInitializeAdminRetriesAfterOutputFailure(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()

	if _, _, err := initializeAdmin(ctx, st, failingWriter{}); err == nil {
		t.Fatal("expected credential output failure")
	}
	if _, err := st.GetUserByUsername(ctx, store.AdminUsername); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("failed output must roll back the new admin, got %v", err)
	}

	var retryOutput bytes.Buffer
	_, created, err := initializeAdmin(ctx, st, &retryOutput)
	if err != nil || !created {
		t.Fatalf("retry after output failure: created=%v err=%v", created, err)
	}
	if retryOutput.Len() == 0 {
		t.Fatal("retry did not output new initial credentials")
	}
}

type blockingFailWriter struct {
	called  chan struct{}
	release chan struct{}
	once    sync.Once
}

func (w *blockingFailWriter) Write([]byte) (int, error) {
	w.once.Do(func() {
		close(w.called)
		<-w.release
	})
	return 0, errors.New("test output failure")
}

func TestInitializeAdminConcurrentOutputFailure(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	failedOutput := &blockingFailWriter{called: make(chan struct{}), release: make(chan struct{})}
	failedResult := make(chan error, 1)
	go func() {
		_, _, err := initializeAdmin(ctx, st, failedOutput)
		failedResult <- err
	}()
	select {
	case <-failedOutput.called:
	case <-ctx.Done():
		t.Fatalf("wait for failing credential output: %v", ctx.Err())
	}

	type initializationResult struct {
		hash    string
		created bool
		err     error
	}
	var successfulOutput bytes.Buffer
	successfulResult := make(chan initializationResult, 1)
	go func() {
		hash, created, err := initializeAdmin(ctx, st, &successfulOutput)
		successfulResult <- initializationResult{hash: hash, created: created, err: err}
	}()
	close(failedOutput.release)

	if err := <-failedResult; err == nil {
		t.Fatal("expected the blocked credential write to fail")
	}
	result := <-successfulResult
	if result.err != nil || !result.created {
		t.Fatalf("concurrent initialization after output rollback: created=%v err=%v", result.created, result.err)
	}
	if successfulOutput.Len() == 0 {
		t.Fatal("successful concurrent initializer did not output credentials")
	}
	admin, err := st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil {
		t.Fatalf("load admin after concurrent initialization: %v", err)
	}
	if admin.PasswordHash != result.hash {
		t.Fatal("successful initializer returned a hash different from the committed admin")
	}
}

type cancelOnWriteWriter struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (w *cancelOnWriteWriter) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	if n > 0 {
		w.cancel()
	}
	return n, err
}

func TestInitializeAdminWarnsWhenCommitFailsAfterOutput(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	output := &cancelOnWriteWriter{cancel: cancel}

	_, created, err := initializeAdmin(ctx, st, output)
	if err == nil || created {
		t.Fatalf("expected commit cancellation after credential output: created=%v err=%v", created, err)
	}
	if !strings.Contains(output.String(), "initialization failed; discard the credentials above") {
		t.Fatal("commit failure did not tell the user to discard the printed credentials")
	}
	if _, err := st.GetUserByUsername(context.Background(), store.AdminUsername); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("failed commit must roll back the new admin, got %v", err)
	}
}

func TestInitializeAdminOnlyOutputsPasswordOnce(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()

	var firstOutput bytes.Buffer
	firstHash, created, err := initializeAdmin(ctx, st, &firstOutput)
	if err != nil || !created {
		t.Fatalf("first initialization: created=%v err=%v", created, err)
	}
	lines := strings.Split(strings.TrimSpace(firstOutput.String()), "\n")
	if len(lines) != 3 || lines[0] != "front-line initial admin credentials (shown only once):" || lines[1] != "username: admin" {
		t.Fatalf("unexpected first-initialization output shape")
	}
	password := strings.TrimPrefix(lines[2], "password: ")
	if password == lines[2] || len(password) != 43 {
		t.Fatalf("initial output does not contain a 43-character password")
	}
	ok, err := auth.VerifyPassword(firstHash, password)
	if err != nil || !ok {
		t.Fatalf("printed password does not match stored hash: ok=%v err=%v", ok, err)
	}

	var secondOutput bytes.Buffer
	secondHash, created, err := initializeAdmin(ctx, st, &secondOutput)
	if err != nil || created {
		t.Fatalf("second initialization must be a no-op: created=%v err=%v", created, err)
	}
	if secondOutput.Len() != 0 {
		t.Fatal("second initialization disclosed another password")
	}
	if secondHash != firstHash {
		t.Fatal("second initialization changed the stored admin password hash")
	}
}
