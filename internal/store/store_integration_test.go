package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/great-magician-01/front-line/internal/auth"
	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/testsupport"
	"github.com/great-magician-01/front-line/internal/validation"
)

func newTestStore(t *testing.T) (*store.Store, model.User) {
	t.Helper()
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()
	testHash, hashErr := auth.HashPassword("integration-test-password")
	if hashErr != nil {
		t.Fatalf("hash test password: %v", hashErr)
	}
	if _, err := st.EnsureAdmin(ctx, testHash); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	u, err := st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil {
		t.Fatalf("load admin: %v", err)
	}
	return st, model.User{ID: u.ID, Username: u.Username}
}

func TestAdminInitialization(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()

	password, err := auth.GeneratePassword()
	if err != nil {
		t.Fatalf("generate admin password: %v", err)
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash admin password: %v", err)
	}
	created, err := st.EnsureAdmin(ctx, passwordHash)
	if err != nil || !created {
		t.Fatalf("first admin initialization: created=%v err=%v", created, err)
	}
	admin, err := st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil {
		t.Fatalf("load initialized admin: %v", err)
	}
	if admin.Username != "admin" || admin.PasswordHash != passwordHash {
		t.Fatalf("unexpected initialized admin: username=%q", admin.Username)
	}
	ok, err := auth.VerifyPassword(admin.PasswordHash, password)
	if err != nil || !ok {
		t.Fatalf("initialized password does not verify: ok=%v err=%v", ok, err)
	}

	replacementHash, err := auth.HashPassword("must-not-replace-the-initial-password")
	if err != nil {
		t.Fatalf("hash replacement password: %v", err)
	}
	created, err = st.EnsureAdmin(ctx, replacementHash)
	if err != nil || created {
		t.Fatalf("existing admin must be a no-op: created=%v err=%v", created, err)
	}
	admin, err = st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil {
		t.Fatalf("reload existing admin: %v", err)
	}
	if admin.PasswordHash != passwordHash {
		t.Fatal("existing admin password hash was replaced")
	}
}

func TestAdminInitializationConcurrent(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()
	passwordHash, err := auth.HashPassword("concurrent-initialization-password")
	if err != nil {
		t.Fatalf("hash admin password: %v", err)
	}

	const workers = 8
	start := make(chan struct{})
	type result struct {
		created bool
		err     error
	}
	results := make(chan result, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			created, err := st.EnsureAdmin(ctx, passwordHash)
			results <- result{created: created, err: err}
		}()
	}
	close(start)
	createdCount := 0
	for i := 0; i < workers; i++ {
		result := <-results
		if result.err != nil {
			t.Fatalf("concurrent admin initialization: %v", result.err)
		}
		if result.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("expected exactly one inserted admin, got %d", createdCount)
	}
}

func basePayload(date, generationID string) model.UploadPayload {
	return model.UploadPayload{
		SchemaVersion: 1, GenerationID: generationID, EditionDate: date,
		Sections: []model.UploadSection{
			{
				Kind: model.SectionAI, Status: model.SectionReady, BriefMarkdown: "## 今日主线\n\n模型工具链继续收敛。更多说明。",
				Items: []model.UploadItem{{
					ClientItemKey: "ai_1", Title: "AI 示例事件 " + generationID, Summary: "AI 摘要", DetailMarkdown: "AI 详细内容 [S1]",
					EventKey: "event_ai", Importance: 9,
					Sources: []model.UploadSource{{SourceKey: "s1", Title: "官方来源", URL: "https://example.com/ai?utm_source=test", SiteName: "Example", Provider: "tavily"}},
				}},
			},
			{
				Kind: model.SectionACG, Status: model.SectionReady, BriefMarkdown: "ACG 今日简报。",
				Items: []model.UploadItem{{
					ClientItemKey: "acg_1", Title: "ACG 示例事件", Summary: "ACG 摘要", DetailMarkdown: "ACG 详细内容 [S1]",
					EventKey: "event_acg", Importance: 5,
					Sources: []model.UploadSource{{SourceKey: "s1", Title: "作品官网", URL: "https://example.org/acg", SiteName: "ACGOfficial", Provider: "deepseek"}},
				}},
			},
		},
	}
}

func upload(t *testing.T, st *store.Store, payload model.UploadPayload) model.UploadResult {
	t.Helper()
	norm, p := validation.NormalizeUpload(payload)
	if p != nil {
		t.Fatalf("normalize upload: %v", p)
	}
	res, err := st.UploadEdition(context.Background(), norm)
	if err != nil {
		t.Fatalf("upload edition: %v", err)
	}
	return res
}

func publish(t *testing.T, st *store.Store, date, generationID string) model.PublishResult {
	t.Helper()
	res, err := st.PublishEdition(context.Background(), date, generationID)
	if err != nil {
		t.Fatalf("publish edition: %v", err)
	}
	return res
}

func uploadFollowResult(t *testing.T, st *store.Store, date, generationID, runID, itemKey, title string) model.UploadResult {
	t.Helper()
	run := runID
	payload := model.UploadPayload{
		SchemaVersion: 1, GenerationID: generationID, EditionDate: date,
		Sections: []model.UploadSection{{
			Kind: model.SectionFollow, Status: model.SectionReady, BriefMarkdown: "关注追踪简报。",
			Items: []model.UploadItem{{
				ClientItemKey: itemKey, Title: title, Summary: "关注结果摘要", DetailMarkdown: "关注结果详细内容 [S1]",
				EventKey: "event_follow", FollowRunID: &run, Importance: 8,
				Sources: []model.UploadSource{{SourceKey: "s1", Title: "追踪来源", URL: "https://example.net/update", SiteName: "UpdateSite", Provider: "tavily"}},
			}},
		}},
	}
	return upload(t, st, payload)
}

func TestEditionUploadPublishAndRead(t *testing.T) {
	st, _ := newTestStore(t)
	ctx := context.Background()
	date := "2026-12-26"
	gen1 := "01JGENONE"
	payload := basePayload(date, gen1)
	norm, p := validation.NormalizeUpload(payload)
	if p != nil {
		t.Fatalf("normalize: %v", p)
	}
	first, err := st.UploadEdition(ctx, norm)
	if err != nil {
		t.Fatalf("upload first: %v", err)
	}
	if !first.Created || first.Status != model.VersionDraft || first.ContentStatus != model.ContentComplete {
		t.Fatalf("unexpected first upload result: %+v", first)
	}
	second, err := st.UploadEdition(ctx, norm)
	if err != nil {
		t.Fatalf("idempotent upload: %v", err)
	}
	if second.Created || second.Status != model.VersionDraft {
		t.Fatalf("unexpected idempotent upload result: %+v", second)
	}

	conflictPayload := basePayload(date, gen1)
	conflictPayload.Sections[0].Items[0].Title = "被修改的标题"
	conflictNorm, p := validation.NormalizeUpload(conflictPayload)
	if p != nil {
		t.Fatalf("normalize conflict: %v", p)
	}
	if _, err := st.UploadEdition(ctx, conflictNorm); !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}

	pub := publish(t, st, date, gen1)
	if pub.AlreadyCurrent || pub.ContentStatus != model.ContentComplete || pub.Status != model.VersionPublished {
		t.Fatalf("unexpected publish result: %+v", pub)
	}
	pubAgain := publish(t, st, date, gen1)
	if !pubAgain.AlreadyCurrent {
		t.Fatalf("expected idempotent publish, got %+v", pubAgain)
	}

	edition, err := st.GetPublishedEdition(ctx, date)
	if err != nil {
		t.Fatalf("get published edition: %v", err)
	}
	if edition.GenerationID != gen1 || edition.ItemCount != 2 || edition.AICount != 1 || edition.ACGCount != 1 || edition.SourceCount != 2 || edition.IssueNumber != 1 {
		t.Fatalf("unexpected edition summary: %+v", edition.EditionSummary)
	}
	if len(edition.Sections) != 2 || len(edition.Sections[0].Items) != 1 || edition.Sections[0].Items[0].Sources[0].NormalizedURL != "https://example.com/ai" {
		t.Fatalf("unexpected edition sections: %+v", edition.Sections)
	}

	// A new generation under the same date stays a draft until published.
	gen2 := "gen-two"
	payload2 := basePayload(date, gen2)
	payload2.Sections[0].Items[0].Title = "新版 AI 标题"
	payload2.Sections[1].Status = model.SectionFailed
	payload2.Sections[1].ErrorSummary = "ACG 生成失败"
	payload2.Sections[1].Items = nil
	up2 := upload(t, st, payload2)
	if !up2.Created || up2.Status != model.VersionPartial || up2.ContentStatus != model.ContentPartial {
		t.Fatalf("unexpected partial upload: %+v", up2)
	}
	edition, _ = st.GetPublishedEdition(ctx, date)
	if edition.GenerationID != gen1 {
		t.Fatalf("draft upload must not replace current version, got %s", edition.GenerationID)
	}
	publish(t, st, date, gen2)
	edition, err = st.GetPublishedEdition(ctx, date)
	if err != nil {
		t.Fatalf("get published edition 2: %v", err)
	}
	if edition.GenerationID != gen2 || edition.ContentStatus != model.ContentPartial || edition.ItemCount != 1 || edition.ACGCount != 0 {
		t.Fatalf("unexpected partial edition: %+v", edition.EditionSummary)
	}
	if len(edition.Sections) != 2 || edition.Sections[1].Status != model.SectionFailed || edition.Sections[1].ErrorSummary != "ACG 生成失败" || len(edition.Sections[1].Items) != 0 {
		t.Fatalf("partial/failed section not preserved: %+v", edition.Sections)
	}

	items, total, err := st.ListPublishedEditions(ctx, 20, 0)
	if err != nil {
		t.Fatalf("list editions: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].GenerationID != gen2 || items[0].ItemCount != 1 {
		t.Fatalf("unexpected edition list: total=%d items=%+v", total, items)
	}

	searchHits, err := st.SearchPublishedItems(ctx, "新版 AI", 20)
	if err != nil || len(searchHits) != 1 || searchHits[0].VersionID != gen2 {
		t.Fatalf("search current version: hits=%+v err=%v", searchHits, err)
	}
	oldHits, err := st.SearchPublishedItems(ctx, "AI 示例事件", 20)
	if err != nil {
		t.Fatalf("search old: %v", err)
	}
	if len(oldHits) != 0 {
		t.Fatalf("old version must not appear in search: %+v", oldHits)
	}
	if _, err := st.GetPublishedEdition(ctx, "2026-12-25"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected not found for missing edition, got %v", err)
	}
	if _, err := st.PublishEdition(ctx, date, "missing-gen"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected not found for missing version, got %v", err)
	}
}

func createFollowUp(t *testing.T, st *store.Store, userID, versionID, itemID, clientReqID, mode, text string) (string, bool) {
	t.Helper()
	id, created, err := st.CreateFollowUp(context.Background(), store.CreateFollowUpInput{
		UserID: userID, DocumentVersionID: versionID, ItemID: itemID,
		SelectedText: text, Prefix: "前文", Suffix: "后文", StartOffset: 5, EndOffset: 5 + len([]rune(text)),
		Note: "重点关注实验结果", Mode: mode, ClientRequestID: clientReqID,
	})
	if err != nil {
		t.Fatalf("create follow-up: %v", err)
	}
	return id, created
}

func TestFollowUpOnceLifecycle(t *testing.T) {
	st, user := newTestStore(t)
	ctx := context.Background()
	date := "2026-12-26"
	gen := "gen-base-once"
	upload(t, st, basePayload(date, gen))
	publish(t, st, date, gen)
	edition, err := st.GetPublishedEdition(ctx, date)
	if err != nil {
		t.Fatalf("get edition: %v", err)
	}
	itemID := edition.Sections[0].Items[0].ID

	id, created := createFollowUp(t, st, user.ID, gen, itemID, "req-once-1", model.FollowOnce, "模型工具链继续收敛")
	if !created {
		t.Fatal("expected created=true")
	}
	id2, created2 := createFollowUp(t, st, user.ID, gen, itemID, "req-once-1", model.FollowOnce, "模型工具链继续收敛")
	if created2 || id2 != id {
		t.Fatalf("expected idempotent create, got id=%s created=%v", id2, created2)
	}
	_, _, err = st.CreateFollowUp(ctx, store.CreateFollowUpInput{
		UserID: user.ID, DocumentVersionID: gen, ItemID: itemID, SelectedText: "不同的划词",
		StartOffset: 0, EndOffset: 4, Mode: model.FollowOnce, ClientRequestID: "req-once-1",
	})
	if !errors.Is(err, store.ErrIdempotencyConflict) {
		t.Fatalf("expected conflict for reused client_request_id, got %v", err)
	}

	tasks, err := st.PullFollowRuns(ctx, "2026-12-27", 50)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("first pull: tasks=%+v err=%v", tasks, err)
	}
	task := tasks[0]
	if task.FollowUpID != id || task.Mode != model.FollowOnce || task.TargetEditionDate != "2026-12-27" || task.AttemptNumber != 1 || task.Status != model.RunPending || task.SelectedText != "模型工具链继续收敛" || task.SourceItemTitle == "" || len(task.History) != 0 {
		t.Fatalf("unexpected task: %+v", task)
	}
	tasksAgain, err := st.PullFollowRuns(ctx, "2026-12-27", 50)
	if err != nil || len(tasksAgain) != 1 || tasksAgain[0].FollowRunID != task.FollowRunID {
		t.Fatalf("at-least-once pull mismatch: %+v err=%v", tasksAgain, err)
	}

	// Completed ack must reference a published follow-up item inside the run.
	if _, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: task.FollowRunID, GenerationID: gen, EditionDate: date, Status: model.RunCompleted, ResultItemKey: "ai_1"}); err == nil {
		t.Fatal("expected validation failure for non-follow item")
	} else {
		var ve *store.ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("expected validation error, got %v", err)
		}
	}
	resultGen := "gen-result-once"
	uploadFollowResult(t, st, "2026-12-27", resultGen, task.FollowRunID, "follow_1", "关注追踪结果")
	if _, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: task.FollowRunID, GenerationID: resultGen, EditionDate: "2026-12-27", Status: model.RunCompleted, ResultItemKey: "follow_1"}); err == nil {
		t.Fatal("expected validation failure before result version is published")
	}
	publish(t, st, "2026-12-27", resultGen)
	ack, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: task.FollowRunID, GenerationID: resultGen, EditionDate: "2026-12-27", Status: model.RunCompleted, ResultItemKey: "follow_1"})
	if err != nil || ack.Duplicate || ack.Status != model.RunCompleted {
		t.Fatalf("ack completed: %+v err=%v", ack, err)
	}
	ackDup, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: task.FollowRunID, GenerationID: resultGen, EditionDate: "2026-12-27", Status: model.RunCompleted, ResultItemKey: "follow_1"})
	if err != nil || !ackDup.Duplicate {
		t.Fatalf("duplicate ack: %+v err=%v", ackDup, err)
	}
	if _, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: task.FollowRunID, GenerationID: resultGen, EditionDate: "2026-12-27", Status: model.RunNoUpdate}); err == nil {
		t.Fatal("expected conflict when changing terminal ack status")
	}
	empty, err := st.PullFollowRuns(ctx, "2026-12-28", 50)
	if err != nil || len(empty) != 0 {
		t.Fatalf("completed once follow-up must not be pulled again: %+v err=%v", empty, err)
	}
	detail, err := st.GetFollowUpDetail(ctx, user.ID, id)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.FollowUp.Status != model.FollowCompleted || detail.FollowUp.ResultCount != 1 || len(detail.Runs) != 1 || detail.Runs[0].ResultItem == nil || detail.Runs[0].ResultItem.Title != "关注追踪结果" || len(detail.Runs[0].ResultItem.Sources) != 1 {
		t.Fatalf("unexpected follow-up detail: %+v", detail)
	}
	if err := st.RetryFollowUp(ctx, user.ID, id); err == nil {
		t.Fatal("completed follow-up must not be retryable")
	}
	list, err := st.ListFollowUps(ctx, user.ID, 100, 0, time.Now(), time.FixedZone("CST", 8*3600))
	if err != nil || list.Stats.Total != 1 || list.Stats.OncePending != 0 || list.Stats.ContinuousActive != 0 || len(list.Items) != 1 || list.Items[0].LatestRun == nil || list.Items[0].LatestRun.Status != model.RunCompleted {
		t.Fatalf("unexpected list/stats: %+v err=%v", list, err)
	}
}

func TestFollowUpOnceRetryFlow(t *testing.T) {
	st, user := newTestStore(t)
	ctx := context.Background()
	date := "2026-12-26"
	gen := "gen-base-retry"
	upload(t, st, basePayload(date, gen))
	publish(t, st, date, gen)
	edition, _ := st.GetPublishedEdition(ctx, date)
	id, _ := createFollowUp(t, st, user.ID, gen, edition.Sections[0].Items[0].ID, "req-retry-1", model.FollowOnce, "需要重试的关注")

	tasks, _ := st.PullFollowRuns(ctx, "2026-12-27", 50)
	if len(tasks) != 1 {
		t.Fatalf("expected one task, got %+v", tasks)
	}
	run1 := tasks[0]
	ack, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: run1.FollowRunID, GenerationID: "gen-not-published", EditionDate: "2026-12-27", Status: model.RunFailed, ErrorSummary: "上游搜索超时"})
	if err != nil || ack.Status != model.RunFailed {
		t.Fatalf("ack failed: %+v err=%v", ack, err)
	}
	detail, _ := st.GetFollowUpDetail(ctx, user.ID, id)
	if detail.FollowUp.Status != model.FollowPending || len(detail.Runs) != 1 || detail.Runs[0].Status != model.RunFailed || detail.Runs[0].LastError != "上游搜索超时" {
		t.Fatalf("failed once should remain pending: %+v", detail)
	}
	parkedList, err := st.ListFollowUps(ctx, user.ID, 100, 0, time.Now(), time.UTC)
	if err != nil || parkedList.Stats.FailedOnce != 1 || parkedList.Stats.OncePending != 0 {
		t.Fatalf("failed-once parked stats mismatch: %+v err=%v", parkedList.Stats, err)
	}
	empty, err := st.PullFollowRuns(ctx, "2026-12-28", 50)
	if err != nil || len(empty) != 0 {
		t.Fatalf("failed once must not auto retry without browser request: %+v err=%v", empty, err)
	}
	if err := st.RetryFollowUp(ctx, user.ID, id); err != nil {
		t.Fatalf("retry request: %v", err)
	}
	queuedList, err := st.ListFollowUps(ctx, user.ID, 100, 0, time.Now(), time.UTC)
	if err != nil || queuedList.Stats.FailedOnce != 0 || queuedList.Stats.OncePending != 1 {
		t.Fatalf("retry-requested stats must not report retryable failure: %+v err=%v", queuedList.Stats, err)
	}
	if err := st.RetryFollowUp(ctx, user.ID, id); err != nil {
		t.Fatalf("duplicate retry request: %v", err)
	}
	retried, err := st.PullFollowRuns(ctx, "2026-12-28", 50)
	if err != nil || len(retried) != 1 || retried[0].FollowRunID == run1.FollowRunID || retried[0].AttemptNumber != 2 || retried[0].TargetEditionDate != "2026-12-28" {
		t.Fatalf("unexpected retried task: %+v err=%v", retried, err)
	}
	run2 := retried[0]
	runningList, err := st.ListFollowUps(ctx, user.ID, 100, 0, time.Now(), time.UTC)
	if err != nil || runningList.Stats.FailedOnce != 0 || runningList.Stats.OncePending != 1 {
		t.Fatalf("pending retried run must not count as failed_once: %+v err=%v", runningList.Stats, err)
	}
	page1, err := st.ListFollowUps(ctx, user.ID, 1, 0, time.Now(), time.UTC)
	if err != nil || len(page1.Items) != 1 {
		t.Fatalf("offset page1: %+v err=%v", page1, err)
	}
	pageAfter, err := st.ListFollowUps(ctx, user.ID, 1, 1, time.Now(), time.UTC)
	if err != nil || len(pageAfter.Items) != 0 {
		t.Fatalf("non-zero offset must skip first row: %+v err=%v", pageAfter, err)
	}
	same, _ := st.PullFollowRuns(ctx, "2026-12-29", 50)
	if len(same) != 1 || same[0].FollowRunID != run2.FollowRunID {
		t.Fatalf("pending retry must be delivered at least once: %+v", same)
	}
	ack2, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: run2.FollowRunID, GenerationID: "gen-empty", EditionDate: "2026-12-28", Status: model.RunNoUpdate})
	if err != nil || ack2.Status != model.RunNoUpdate {
		t.Fatalf("ack no_update: %+v err=%v", ack2, err)
	}
	detail, _ = st.GetFollowUpDetail(ctx, user.ID, id)
	if detail.FollowUp.Status != model.FollowCompleted || len(detail.Runs) != 2 || detail.Runs[0].AttemptNumber != 2 || detail.Runs[0].Status != model.RunNoUpdate || detail.Runs[1].Status != model.RunFailed {
		t.Fatalf("unexpected retry history: %+v", detail)
	}
	after, _ := st.PullFollowRuns(ctx, "2026-12-29", 50)
	if len(after) != 0 {
		t.Fatalf("completed retried follow-up pulled again: %+v", after)
	}
}

func TestContinuousFollowUpLifecycle(t *testing.T) {
	st, user := newTestStore(t)
	ctx := context.Background()
	date := "2026-12-26"
	gen := "gen-base-cont"
	upload(t, st, basePayload(date, gen))
	publish(t, st, date, gen)
	edition, _ := st.GetPublishedEdition(ctx, date)
	id, _ := createFollowUp(t, st, user.ID, gen, edition.Sections[0].Items[0].ID, "req-cont-1", model.FollowContinuous, "持续关注的主题")

	d1 := "2026-12-27"
	tasks, _ := st.PullFollowRuns(ctx, d1, 50)
	if len(tasks) != 1 {
		t.Fatalf("expected day1 task, got %+v", tasks)
	}
	run1 := tasks[0]
	ack, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: run1.FollowRunID, GenerationID: "gen-none-1", EditionDate: d1, Status: model.RunNoUpdate})
	if err != nil || ack.Status != model.RunNoUpdate {
		t.Fatalf("ack no_update: %+v err=%v", ack, err)
	}
	againSameDay, _ := st.PullFollowRuns(ctx, d1, 50)
	if len(againSameDay) != 0 {
		t.Fatalf("same day should not create another run: %+v", againSameDay)
	}

	d2 := "2026-12-28"
	day2, _ := st.PullFollowRuns(ctx, d2, 50)
	if len(day2) != 1 || day2[0].FollowRunID == run1.FollowRunID {
		t.Fatalf("expected a new daily run: %+v", day2)
	}
	run2 := day2[0]

	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionPause, ""); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionPause, ""); err != nil {
		t.Fatalf("pause idempotent: %v", err)
	}
	// Paused themes must not deliver or materialize new work.
	pausedPull, err := st.PullFollowRuns(ctx, d2, 50)
	if err != nil || len(pausedPull) != 0 {
		t.Fatalf("paused pull should be empty: %+v err=%v", pausedPull, err)
	}
	pausedPull3, err := st.PullFollowRuns(ctx, "2026-12-29", 50)
	if err != nil || len(pausedPull3) != 0 {
		t.Fatalf("paused pull day3 should be empty: %+v err=%v", pausedPull3, err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionResume, ""); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionResume, ""); err != nil {
		t.Fatalf("resume idempotent: %v", err)
	}
	// The already-materialized pending run is redelivered with the same id.
	resumed, err := st.PullFollowRuns(ctx, d2, 50)
	if err != nil || len(resumed) != 1 || resumed[0].FollowRunID != run2.FollowRunID {
		t.Fatalf("resume should redeliver pending run: %+v err=%v", resumed, err)
	}
	resultGen := "gen-result-cont"
	uploadFollowResult(t, st, d2, resultGen, run2.FollowRunID, "follow_cont_1", "持续关注新进展")
	if _, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: run2.FollowRunID, GenerationID: resultGen, EditionDate: d2, Status: model.RunCompleted, ResultItemKey: "follow_cont_1"}); err == nil {
		t.Fatal("expected unpublished result error")
	}
	publish(t, st, d2, resultGen)
	if _, err := st.AckFollowRun(ctx, store.AckInput{FollowRunID: run2.FollowRunID, GenerationID: resultGen, EditionDate: d2, Status: model.RunCompleted, ResultItemKey: "follow_cont_1"}); err != nil {
		t.Fatalf("ack completed: %v", err)
	}
	detail, _ := st.GetFollowUpDetail(ctx, user.ID, id)
	if detail.FollowUp.Status != model.FollowActive || detail.FollowUp.ResultCount != 1 {
		t.Fatalf("continuous should stay active after result: %+v", detail.FollowUp)
	}

	d3 := "2026-12-29"
	day3, _ := st.PullFollowRuns(ctx, d3, 50)
	if len(day3) != 1 || day3[0].FollowRunID == run2.FollowRunID {
		t.Fatalf("expected day3 run: %+v", day3)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionUpdateNote, "新的备注"); err != nil {
		t.Fatalf("update note: %v", err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionCancel, ""); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionCancel, ""); err != nil {
		t.Fatalf("cancel idempotent: %v", err)
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionPause, ""); err == nil {
		t.Fatal("pausing a cancelled follow-up must conflict")
	}
	if err := st.UpdateFollowUp(ctx, user.ID, id, model.ActionUpdateNote, "不能修改"); err == nil {
		t.Fatal("editing note of cancelled follow-up must conflict")
	}
	cancelledPull, err := st.PullFollowRuns(ctx, "2026-12-30", 50)
	if err != nil || len(cancelledPull) != 0 {
		t.Fatalf("cancelled follow-up pulled: %+v err=%v", cancelledPull, err)
	}
	detail, _ = st.GetFollowUpDetail(ctx, user.ID, id)
	if detail.FollowUp.Status != model.FollowCancelled || detail.FollowUp.Note != "新的备注" || len(detail.Runs) != 3 {
		t.Fatalf("unexpected cancelled detail: %+v", detail)
	}
}

func TestSessionLifecycle(t *testing.T) {
	st, user := newTestStore(t)
	ctx := context.Background()
	token, _ := auth.NewToken(32)
	hash := auth.HashToken(token)
	expires := time.Now().UTC().Add(time.Hour)
	if err := st.CreateSession(ctx, hash, user.ID, "csrf-token-value", expires); err != nil {
		t.Fatalf("create session: %v", err)
	}
	session, err := st.GetSession(ctx, hash)
	if err != nil || session.UserID != user.ID || session.Username != user.Username || session.CSRFToken != "csrf-token-value" {
		t.Fatalf("get session: %+v err=%v", session, err)
	}
	if err := st.DeleteSession(ctx, hash); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	if _, err := st.GetSession(ctx, hash); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted session should be missing, got %v", err)
	}
	// Expired sessions are invisible and cleaned up.
	if err := st.CreateSession(ctx, hash, user.ID, "csrf", time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatalf("create expired session: %v", err)
	}
	if _, err := st.GetSession(ctx, hash); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired session should be missing, got %v", err)
	}
	n, err := st.DeleteExpiredSessions(ctx)
	if err != nil || n < 1 {
		t.Fatalf("cleanup expired sessions: n=%d err=%v", n, err)
	}
	// Reinitialization must preserve both the existing password and sessions.
	if err := st.CreateSession(ctx, hash, user.ID, "csrf", time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatalf("create session before admin reinitialization: %v", err)
	}
	newHash, _ := auth.HashPassword("a-new-password")
	created, err := st.EnsureAdmin(ctx, newHash)
	if err != nil || created {
		t.Fatalf("existing admin initialization should be a no-op: created=%v err=%v", created, err)
	}
	if _, err := st.GetSession(ctx, hash); err != nil {
		t.Fatalf("existing admin initialization must preserve sessions, got %v", err)
	}
	admin, err := st.GetUserByUsername(ctx, store.AdminUsername)
	if err != nil {
		t.Fatalf("load admin after reinitialization: %v", err)
	}
	ok, err := auth.VerifyPassword(admin.PasswordHash, "integration-test-password")
	if err != nil || !ok {
		t.Fatalf("original admin password was not preserved: ok=%v err=%v", ok, err)
	}
	ok, err = auth.VerifyPassword(admin.PasswordHash, "a-new-password")
	if err != nil || ok {
		t.Fatalf("startup unexpectedly replaced the admin password: ok=%v err=%v", ok, err)
	}
}
