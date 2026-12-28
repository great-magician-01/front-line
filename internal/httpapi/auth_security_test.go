package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/great-magician-01/front-line/internal/auth"
)

func TestLoginLimiterMapBoundAndWindow(t *testing.T) {
	l := newLoginLimiter(2, time.Minute)
	l.maxEntries = 64
	now := time.Now()
	for i := 0; i < 500; i++ {
		l.fail("ip-"+strconv.Itoa(i), now)
	}
	if len(l.entries) > 64 {
		t.Fatalf("limiter map exceeded hard cap: %d", len(l.entries))
	}
	if _, ok := l.allow("fresh-ip", now); !ok {
		t.Fatal("unseen key must be allowed")
	}
	l.fail("shared", now)
	l.fail("shared", now)
	if _, ok := l.allow("shared", now); ok {
		t.Fatal("key at max failures must be blocked")
	}
	if _, ok := l.allow("shared", now.Add(2*time.Minute)); !ok {
		t.Fatal("expired limiter window must reset")
	}
}

func TestClientIPTrustedProxyRules(t *testing.T) {
	mk := func(remote, xff string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		r.RemoteAddr = remote
		if xff != "" {
			r.Header.Set("X-Forwarded-For", xff)
		}
		return r
	}
	s := New(Deps{})
	cases := []struct {
		name   string
		remote string
		xff    string
		want   string
	}{
		{"untrusted peer ignores spoofed xff", "203.0.113.10:5000", "198.51.100.1", "203.0.113.10"},
		{"trusted proxy uses rightmost non-proxy ip", "172.18.0.2:5000", "6.6.6.6, 198.51.100.7", "198.51.100.7"},
		{"trusted chain skips trusted hop", "127.0.0.1:1234", "198.51.100.7, 10.0.0.5", "198.51.100.7"},
		{"malformed rightmost entry not trusted", "172.18.0.2:5000", "198.51.100.7, garbage", "172.18.0.2"},
		{"no xff uses peer ip", "172.18.0.2:5000", "", "172.18.0.2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := s.clientIP(mk(tc.remote, tc.xff)); got != tc.want {
				t.Fatalf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}

	sNone := New(Deps{TrustedProxyCIDRs: "none"})
	if got := sNone.clientIP(mk("127.0.0.1:1234", "198.51.100.7")); got != "127.0.0.1" {
		t.Fatalf("none mode must ignore XFF: got %q", got)
	}
	sInvalid := New(Deps{TrustedProxyCIDRs: "not-a-cidr"})
	if got := sInvalid.clientIP(mk("127.0.0.1:1234", "198.51.100.7")); got != "127.0.0.1" {
		t.Fatalf("invalid proxy config must fail closed: got %q", got)
	}
}

func TestVerifyPasswordThrottledBoundsConcurrency(t *testing.T) {
	hash, err := auth.HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	s := New(Deps{Argon2Concurrency: 2})
	// Saturate both permits manually: verification must fail fast without hashing.
	s.argonSem <- struct{}{}
	s.argonSem <- struct{}{}
	start := time.Now()
	_, _, allowed := s.verifyPasswordThrottled(hash, "correct-horse-battery")
	if allowed {
		t.Fatal("saturated semaphore must reject")
	}
	if time.Since(start) > 50*time.Millisecond {
		t.Fatalf("saturated semaphore took too long: %v", time.Since(start))
	}
	<-s.argonSem
	<-s.argonSem

	type outcome struct {
		idx int
		err string
	}
	var wg sync.WaitGroup
	results := make(chan outcome, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pw := "correct-horse-battery"
			want := true
			if i%2 == 1 {
				pw = "wrong-password"
				want = false
			}
			// Non-blocking semaphore sheds excess load with allowed=false; callers
			// that retry once permits free must get correct results and no leak.
			// The budget must let 12 hashes drain through 2 permits on slow shared CI
			// CPUs (parallel test packages also run Argon2); jittered sleep avoids
			// lockstep wakeups starving unlucky goroutines.
			for attempt := 0; attempt < 500; attempt++ {
				ok, verr, allowed := s.verifyPasswordThrottled(hash, pw)
				if allowed {
					if verr != nil || ok != want {
						results <- outcome{idx: i, err: fmt.Sprintf("unexpected verify result: ok=%v want=%v err=%v", ok, want, verr)}
					} else {
						results <- outcome{idx: i}
					}
					return
				}
				time.Sleep(time.Duration(5+(i*3+attempt*7)%15) * time.Millisecond)
			}
			results <- outcome{idx: i, err: "never acquired permit within retry budget"}
		}(i)
	}
	wg.Wait()
	close(results)
	for res := range results {
		if res.err != "" {
			t.Errorf("goroutine %d: %s", res.idx, res.err)
		}
	}
	if len(s.argonSem) != 0 {
		t.Fatalf("semaphore permits leaked: len=%d", len(s.argonSem))
	}
}

func TestHandleLoginRejectsInvalidFieldLengthsWithoutStore(t *testing.T) {
	s := New(Deps{})
	for _, body := range []map[string]string{
		{"username": strings.Repeat("a", 65), "password": "x"},
		{"username": "admin", "password": strings.Repeat("p", 1025)},
	} {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(raw))
		rec := httptest.NewRecorder()
		s.handleLogin(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
		}
	}
}
