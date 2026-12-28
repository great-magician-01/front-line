package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/great-magician-01/front-line/internal/auth"
	"github.com/great-magician-01/front-line/internal/config"
	"github.com/great-magician-01/front-line/internal/httpapi"
	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/testsupport"
)

const testAdminPassword = "integration-test-password"

type testEnv struct {
	t      *testing.T
	cfg    config.Config
	st     *store.Store
	server *httptest.Server
	logBuf *bytes.Buffer
	user   model.User
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	cfg := testsupport.RequireDB(t)
	st := testsupport.OpenStore(t, cfg)
	ctx := context.Background()
	testHash, hashErr := auth.HashPassword(testAdminPassword)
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
	logBuf := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	handler := httpapi.New(httpapi.Deps{
		Store:             st,
		Logger:            logger,
		Location:          cfg.Location,
		Timezone:          cfg.Timezone,
		SessionTTL:        cfg.SessionTTL,
		CookieSecure:      true,
		InternalToken:     cfg.InternalToken,
		AdminPasswordHash: u.PasswordHash,
	}).Handler()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &testEnv{t: t, cfg: cfg, st: st, server: srv, logBuf: logBuf, user: model.User{ID: u.ID, Username: u.Username}}
}

func (e *testEnv) request(method, path string, body []byte, headers map[string]string) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.server.URL+path, bytes.NewReader(body))
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.server.Client().Do(req)
	if err != nil {
		e.t.Fatalf("do request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

func (e *testEnv) internal(path string, payload any) (*http.Response, []byte) {
	e.t.Helper()
	var body []byte
	var err error
	switch v := payload.(type) {
	case nil:
	case []byte:
		body = v
	case string:
		body = []byte(v)
	default:
		body, err = json.Marshal(v)
		if err != nil {
			e.t.Fatalf("marshal internal payload: %v", err)
		}
	}
	return e.request(http.MethodPost, path, body, map[string]string{
		"Authorization": "Bearer " + e.cfg.InternalToken,
		"X-Request-Id":  "it-request-0001",
	})
}

type browserSession struct {
	cookie *http.Cookie
	csrf   string
	user   model.User
}

func (e *testEnv) login(username, password string) *browserSession {
	e.t.Helper()
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	resp, raw := e.request(http.MethodPost, "/api/auth/login", body, map[string]string{"Origin": e.server.URL})
	if resp.StatusCode != http.StatusOK {
		e.t.Fatalf("login failed: status=%d body=%s", resp.StatusCode, raw)
	}
	var parsed struct {
		User      model.User "json:\"user\""
		CSRFToken string     "json:\"csrf_token\""
		Timezone  string     "json:\"timezone\""
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		e.t.Fatalf("decode login response: %v", err)
	}
	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "fl_session" {
			cookie = c
		}
	}
	if cookie == nil {
		e.t.Fatal("login did not set fl_session cookie")
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		e.t.Fatalf("unexpected cookie flags: %+v", cookie)
	}
	if parsed.CSRFToken == "" || parsed.User.ID != e.user.ID || parsed.Timezone != e.cfg.Timezone {
		e.t.Fatalf("unexpected login payload: %+v", parsed)
	}
	return &browserSession{cookie: cookie, csrf: parsed.CSRFToken, user: parsed.User}
}

func (b *browserSession) headers(origin string, withCSRF bool) map[string]string {
	h := map[string]string{"Cookie": b.cookie.Name + "=" + b.cookie.Value}
	if origin != "" {
		h["Origin"] = origin
	}
	if withCSRF {
		h["X-CSRF-Token"] = b.csrf
	}
	return h
}

func (e *testEnv) browser(s *browserSession, method, path string, payload any, withCSRF bool) (*http.Response, []byte) {
	e.t.Helper()
	var body []byte
	if payload != nil {
		var err error
		switch v := payload.(type) {
		case []byte:
			body = v
		case string:
			body = []byte(v)
		default:
			body, err = json.Marshal(v)
			if err != nil {
				e.t.Fatalf("marshal browser payload: %v", err)
			}
		}
	}
	return e.request(method, path, body, s.headers(e.server.URL, withCSRF))
}

func errorCode(t *testing.T, body []byte) string {
	t.Helper()
	var env struct {
		Error struct {
			Code      string "json:\"code\""
			Message   string "json:\"message\""
			RequestID string "json:\"request_id\""
		} "json:\"error\""
	}
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatalf("decode error envelope: %v body=%s", err, body)
	}
	if env.Error.Message == "" {
		t.Fatalf("error message missing: %s", body)
	}
	return env.Error.Code
}

func foundationUploadJSON(date, genID, title string) string {
	return "{" +
		"\"schema_version\":1," +
		"\"generation_id\":\"" + genID + "\"," +
		"\"edition_date\":\"" + date + "\"," +
		"\"sections\":[" +
		"{\"kind\":\"ai\",\"status\":\"ready\",\"brief_markdown\":\"## 今日主线\\n\\n模型工具链继续收敛。更多背景。\"," +
		"\"items\":[{" +
		"\"client_item_key\":\"ai_item_1\",\"title\":\"" + title + "\",\"summary\":\"AI 摘要\"," +
		"\"detail_markdown\":\"## 详细整理\\n\\n这是 **AI 详细内容**，引用来源 [S1]。\"," +
		"\"published_at\":\"2026-12-25T08:00:00+08:00\",\"event_key\":\"event_ai_1\",\"follow_run_id\":null," +
		"\"importance\":9,\"sort_order\":1," +
		"\"sources\":[{\"source_key\":\"s1\",\"title\":\"官方技术报告\",\"url\":\"https://example.com/report?utm_source=x\",\"normalized_url\":\"https://example.com/report\",\"site_name\":\"Example\",\"published_at\":null,\"provider\":\"tavily\"}]" +
		"}]}," +
		"{\"kind\":\"acg\",\"status\":\"ready\",\"brief_markdown\":\"ACG 今日简报。\"," +
		"\"items\":[{" +
		"\"client_item_key\":\"acg_item_1\",\"title\":\"ACG 示例新闻\",\"summary\":\"ACG 摘要\"," +
		"\"detail_markdown\":\"ACG 详细内容 [S1]。\",\"published_at\":null,\"event_key\":\"event_acg_1\",\"follow_run_id\":null," +
		"\"importance\":5,\"sort_order\":1," +
		"\"sources\":[{\"source_key\":\"s1\",\"title\":\"作品官网\",\"url\":\"https://example.org/news\",\"site_name\":\"Official\",\"published_at\":null,\"provider\":\"deepseek\"}]" +
		"}]}" +
		"]}"
}

func followResultUploadJSON(date, genID, runID, itemKey, title string) string {
	return "{" +
		"\"schema_version\":1," +
		"\"generation_id\":\"" + genID + "\"," +
		"\"edition_date\":\"" + date + "\"," +
		"\"sections\":[{\"kind\":\"follow_up\",\"status\":\"ready\",\"brief_markdown\":\"关注追踪简报。\",\"items\":[{" +
		"\"client_item_key\":\"" + itemKey + "\",\"title\":\"" + title + "\",\"summary\":\"追踪结果摘要\"," +
		"\"detail_markdown\":\"关注追踪详细内容 [S1]。\",\"published_at\":null,\"event_key\":\"event_follow_1\"," +
		"\"follow_run_id\":\"" + runID + "\",\"importance\":8,\"sort_order\":1," +
		"\"sources\":[{\"source_key\":\"s1\",\"title\":\"最新进展来源\",\"url\":\"https://example.net/update\",\"site_name\":\"UpdateSite\",\"published_at\":null,\"provider\":\"tavily\"}]" +
		"}]}]}"
}

func TestRoutingMethodAndStaticRules(t *testing.T) {
	e := newTestEnv(t)
	cases := []struct {
		method string
		path   string
		status int
		allow  string
		code   string
	}{
		{http.MethodGet, "/api/health", 200, "", ""},
		{http.MethodGet, "/api/ready", 200, "", ""},
		{http.MethodGet, "/api/auth/me", 401, "", "unauthenticated"},
		{http.MethodPut, "/api/follow-ups", 405, "GET, POST", "method_not_allowed"},
		{http.MethodDelete, "/api/editions", 405, "GET", "method_not_allowed"},
		{http.MethodGet, "/api/auth/login", 405, "POST", "method_not_allowed"},
		{http.MethodPost, "/api/editions", 405, "GET", "method_not_allowed"},
		{http.MethodGet, "/api/internal/v1/editions/upload", 405, "POST", "method_not_allowed"},
		{http.MethodGet, "/api/follow-ups/update", 405, "POST", "method_not_allowed"},
		{http.MethodDelete, "/api/does-not-exist", 405, "GET, POST", "method_not_allowed"},
		{http.MethodGet, "/api/does-not-exist", 404, "", "not_found"},
		{http.MethodPost, "/api/does-not-exist", 404, "", "not_found"},
	}
	for _, tc := range cases {
		resp, raw := e.request(tc.method, tc.path, nil, nil)
		if resp.StatusCode != tc.status {
			t.Fatalf("%s %s: status=%d want=%d body=%s", tc.method, tc.path, resp.StatusCode, tc.status, raw)
		}
		if tc.allow != "" && resp.Header.Get("Allow") != tc.allow {
			t.Fatalf("%s %s: Allow=%q want=%q", tc.method, tc.path, resp.Header.Get("Allow"), tc.allow)
		}
		if tc.code != "" && errorCode(t, raw) != tc.code {
			t.Fatalf("%s %s: unexpected error body %s", tc.method, tc.path, raw)
		}
		if strings.HasPrefix(tc.path, "/api/") {
			if resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("%s %s: missing no-store cache header", tc.method, tc.path)
			}
			if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "default-src 'self'") {
				t.Fatalf("missing CSP on %s", tc.path)
			}
			if resp.Header.Get("Strict-Transport-Security") == "" {
				t.Fatalf("missing HSTS when CookieSecure=true on %s", tc.path)
			}
		}
	}
	resp, _ := e.request(http.MethodGet, "/api/health", nil, map[string]string{"X-Request-Id": "browser-req-12345"})
	if resp.Header.Get("X-Request-Id") != "browser-req-12345" {
		t.Fatalf("request id not echoed: %q", resp.Header.Get("X-Request-Id"))
	}
	resp, _ = e.request(http.MethodGet, "/api/health", nil, map[string]string{"X-Request-Id": "bad id"})
	if len(resp.Header.Get("X-Request-Id")) < 8 {
		t.Fatalf("request id not generated: %q", resp.Header.Get("X-Request-Id"))
	}
	resp, raw := e.request(http.MethodGet, "/follow-ups/some-id", nil, nil)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "<div id=\"root\">") {
		t.Fatalf("SPA route did not serve index: status=%d body=%s", resp.StatusCode, raw)
	}
	if resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("index cache-control = %q", resp.Header.Get("Cache-Control"))
	}
	resp, _ = e.request(http.MethodGet, "/assets/missing.js", nil, nil)
	if resp.StatusCode != 404 {
		t.Fatalf("missing asset returned %d", resp.StatusCode)
	}
	resp, _ = e.request(http.MethodPost, "/some/spa/route", nil, nil)
	if resp.StatusCode != 405 || resp.Header.Get("Allow") != "GET, HEAD" {
		t.Fatalf("static POST: status=%d allow=%q", resp.StatusCode, resp.Header.Get("Allow"))
	}
}

func TestAuthCSRFInternalIsolationAndSecrets(t *testing.T) {
	e := newTestEnv(t)
	badBody, _ := json.Marshal(map[string]string{"username": store.AdminUsername, "password": "wrong-password"})
	resp, raw := e.request(http.MethodPost, "/api/auth/login", badBody, map[string]string{"Origin": e.server.URL})
	if resp.StatusCode != 401 || errorCode(t, raw) != "invalid_credentials" {
		t.Fatalf("wrong login: status=%d body=%s", resp.StatusCode, raw)
	}
	session := e.login(store.AdminUsername, testAdminPassword)

	resp, raw = e.browser(session, http.MethodGet, "/api/auth/me", nil, false)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "\"csrf_token\":\""+session.csrf+"\"") {
		t.Fatalf("me failed: status=%d body=%s", resp.StatusCode, raw)
	}

	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", map[string]any{}, false)
	if resp.StatusCode != 403 || errorCode(t, raw) != "csrf_failed" {
		t.Fatalf("missing csrf: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", map[string]any{}, true)
	if resp.StatusCode != 400 || errorCode(t, raw) != "invalid_request" {
		t.Fatalf("csrf accepted but body validation: status=%d body=%s", resp.StatusCode, raw)
	}
	evilHeaders := session.headers("https://evil.example", true)
	resp, raw = e.request(http.MethodPost, "/api/follow-ups", []byte("{}"), evilHeaders)
	if resp.StatusCode != 403 || errorCode(t, raw) != "origin_forbidden" {
		t.Fatalf("cross origin accepted: status=%d body=%s", resp.StatusCode, raw)
	}

	uploadBody := foundationUploadJSON("2026-12-26", "gen-auth-1", "认证隔离测试")
	resp, raw = e.request(http.MethodPost, "/api/internal/v1/editions/upload", []byte(uploadBody), nil)
	if resp.StatusCode != 401 || errorCode(t, raw) != "unauthenticated" {
		t.Fatalf("anonymous internal: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/internal/v1/editions/upload", uploadBody, false)
	if resp.StatusCode != 401 {
		t.Fatalf("cookie must not authorize internal API: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.request(http.MethodPost, "/api/internal/v1/editions/upload", []byte(uploadBody), map[string]string{"Authorization": "Bearer wrong-token"})
	if resp.StatusCode != 401 || resp.Header.Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("wrong bearer: status=%d www-auth=%q body=%s", resp.StatusCode, resp.Header.Get("WWW-Authenticate"), raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/upload", uploadBody)
	if resp.StatusCode != 200 {
		t.Fatalf("valid internal upload failed: status=%d body=%s", resp.StatusCode, raw)
	}

	resp, raw = e.request(http.MethodGet, "/api/follow-ups", nil, map[string]string{"Authorization": "Bearer " + e.cfg.InternalToken})
	if resp.StatusCode != 401 {
		t.Fatalf("internal token authorized browser API: status=%d body=%s", resp.StatusCode, raw)
	}

	resp, raw = e.browser(session, http.MethodPost, "/api/auth/logout", nil, false)
	if resp.StatusCode != 403 || errorCode(t, raw) != "csrf_failed" {
		t.Fatalf("logout without csrf: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/auth/logout", nil, true)
	if resp.StatusCode != 200 {
		t.Fatalf("logout failed: status=%d body=%s", resp.StatusCode, raw)
	}
	cleared := false
	for _, c := range resp.Cookies() {
		if c.Name == "fl_session" && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout did not clear session cookie")
	}
	resp, _ = e.browser(session, http.MethodGet, "/api/auth/me", nil, false)
	if resp.StatusCode != 401 {
		t.Fatalf("old session still valid after logout: %d", resp.StatusCode)
	}

	for i := 0; i < 10; i++ {
		body, _ := json.Marshal(map[string]string{"username": "locked-user", "password": "wrong"})
		resp, _ = e.request(http.MethodPost, "/api/auth/login", body, map[string]string{"Origin": e.server.URL})
		if resp.StatusCode != 401 {
			t.Fatalf("attempt %d: status=%d", i+1, resp.StatusCode)
		}
	}
	body, _ := json.Marshal(map[string]string{"username": "locked-user", "password": "wrong"})
	resp, raw = e.request(http.MethodPost, "/api/auth/login", body, map[string]string{"Origin": e.server.URL})
	if resp.StatusCode != 429 || errorCode(t, raw) != "rate_limited" {
		t.Fatalf("expected 429 after failures: status=%d body=%s", resp.StatusCode, raw)
	}
	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || secs <= 0 {
		t.Fatalf("Retry-After must be integer seconds, got %q", resp.Header.Get("Retry-After"))
	}

	logs := e.logBuf.String()
	for _, secret := range []string{testAdminPassword, "wrong-password", session.cookie.Value, session.csrf, e.cfg.InternalToken} {
		if strings.Contains(logs, secret) {
			t.Fatal("secret leaked into logs")
		}
	}
}

func TestLoginRateLimitPerRealClientIPAndXFF(t *testing.T) {
	e := newTestEnv(t)
	// Varying usernames from the same real client IP must still hit the per-IP cap.
	for i := 0; i < 10; i++ {
		body, _ := json.Marshal(map[string]string{"username": fmt.Sprintf("random-user-%d", i), "password": "wrong"})
		resp, _ := e.request(http.MethodPost, "/api/auth/login", body, map[string]string{
			"Origin": e.server.URL, "X-Forwarded-For": "6.6.6.6, 203.0.113.50",
		})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status=%d want=401", i+1, resp.StatusCode)
		}
	}
	// Even correct admin credentials from that throttled IP are rejected with 429.
	okBody, _ := json.Marshal(map[string]string{"username": store.AdminUsername, "password": testAdminPassword})
	resp, raw := e.request(http.MethodPost, "/api/auth/login", okBody, map[string]string{
		"Origin": e.server.URL, "X-Forwarded-For": "203.0.113.50",
	})
	if resp.StatusCode != http.StatusTooManyRequests || errorCode(t, raw) != "rate_limited" {
		t.Fatalf("throttled client IP expected 429, got %d body=%s", resp.StatusCode, raw)
	}
	// A different real client IP (e.g. legitimate owner via proxy) is unaffected.
	resp, raw = e.request(http.MethodPost, "/api/auth/login", okBody, map[string]string{
		"Origin": e.server.URL, "X-Forwarded-For": "203.0.113.99",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("different client IP should still log in: %d body=%s", resp.StatusCode, raw)
	}
}

func TestFoundationSyncAndReadingFlow(t *testing.T) {
	e := newTestEnv(t)
	session := e.login(store.AdminUsername, testAdminPassword)
	date := "2026-12-26"
	nextDate := "2026-12-27"
	gen := "11111111-2222-4333-8444-555555555555"
	uploadJSON := foundationUploadJSON(date, gen, "模型工具链进入协同推理阶段")

	for _, path := range []string{"/api/editions", "/api/editions/" + date, "/api/follow-ups", "/api/follow-ups/not-a-uuid", "/api/search?q=AI"} {
		resp, raw := e.request(http.MethodGet, path, nil, nil)
		if resp.StatusCode != 401 || errorCode(t, raw) != "unauthenticated" {
			t.Fatalf("GET %s without auth: status=%d body=%s", path, resp.StatusCode, raw)
		}
	}

	resp, raw := e.internal("/api/internal/v1/editions/upload", uploadJSON)
	if resp.StatusCode != 200 {
		t.Fatalf("upload: status=%d body=%s", resp.StatusCode, raw)
	}
	var up struct {
		Created       bool   "json:\"created\""
		Status        string "json:\"status\""
		ContentStatus string "json:\"content_status\""
	}
	if err := json.Unmarshal(raw, &up); err != nil || !up.Created || up.Status != "draft" || up.ContentStatus != "complete" {
		t.Fatalf("unexpected upload response: %s err=%v", raw, err)
	}
	resp, raw = e.internal("/api/internal/v1/editions/upload", uploadJSON)
	if resp.StatusCode != 200 {
		t.Fatalf("idempotent upload: status=%d body=%s", resp.StatusCode, raw)
	}
	_ = json.Unmarshal(raw, &up)
	if up.Created {
		t.Fatalf("identical upload should be idempotent: %s", raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/upload", foundationUploadJSON(date, gen, "被篡改的标题"))
	if resp.StatusCode != 409 || errorCode(t, raw) != "idempotency_conflict" {
		t.Fatalf("conflicting upload: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/editions/"+date, nil, false)
	if resp.StatusCode != 404 || errorCode(t, raw) != "edition_not_found" {
		t.Fatalf("draft should not be readable: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/publish", map[string]any{"edition_date": date, "generation_id": gen})
	if resp.StatusCode != 200 {
		t.Fatalf("publish: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/publish", map[string]any{"edition_date": date, "generation_id": gen})
	var pub struct {
		AlreadyCurrent bool "json:\"already_current\""
	}
	_ = json.Unmarshal(raw, &pub)
	if resp.StatusCode != 200 || !pub.AlreadyCurrent {
		t.Fatalf("republish: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/publish", map[string]any{"edition_date": date, "generation_id": "missing"})
	if resp.StatusCode != 404 {
		t.Fatalf("publish missing version: status=%d body=%s", resp.StatusCode, raw)
	}

	resp, raw = e.browser(session, http.MethodGet, "/api/editions", nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("list editions: status=%d body=%s", resp.StatusCode, raw)
	}
	var list struct {
		Items []model.EditionSummary "json:\"items\""
		Total int                    "json:\"total\""
	}
	if err := json.Unmarshal(raw, &list); err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].ItemCount != 2 || list.Items[0].SourceCount != 2 || list.Items[0].IssueNumber != 1 {
		t.Fatalf("unexpected edition list: %s err=%v", raw, err)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/editions/"+date, nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("get edition: status=%d body=%s", resp.StatusCode, raw)
	}
	var detailResp struct {
		Edition model.EditionDetail "json:\"edition\""
	}
	if err := json.Unmarshal(raw, &detailResp); err != nil {
		t.Fatalf("decode edition: %v body=%s", err, raw)
	}
	edition := detailResp.Edition
	if edition.GenerationID != gen || len(edition.Sections) != 2 || len(edition.Sections[0].Items) != 1 || len(edition.Sections[0].Items[0].Sources) != 1 {
		t.Fatalf("unexpected edition detail: %+v", edition)
	}
	aiItem := edition.Sections[0].Items[0]
	if aiItem.Sources[0].NormalizedURL != "https://example.com/report" || aiItem.Sources[0].Provider != "tavily" {
		t.Fatalf("unexpected source: %+v", aiItem.Sources[0])
	}

	resp, raw = e.browser(session, http.MethodGet, "/api/search?q="+escapeQuery("协同推理"), nil, false)
	var search struct {
		Items []model.SearchResult "json:\"items\""
	}
	_ = json.Unmarshal(raw, &search)
	if resp.StatusCode != 200 || len(search.Items) != 1 || search.Items[0].ID != aiItem.ID {
		t.Fatalf("search failed: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/search?q=", nil, false)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "\"items\":[]") {
		t.Fatalf("empty search: status=%d body=%s", resp.StatusCode, raw)
	}

	createPayload := map[string]any{
		"document_version_id": gen,
		"item_id":             aiItem.ID,
		"selected_text":       "模型工具链进入协同推理阶段",
		"prefix":              "原标题：",
		"suffix":              "，后续内容",
		"start_offset":        12,
		"end_offset":          27,
		"note":                "关注失败恢复与结果校验",
		"mode":                "once",
		"client_request_id":   "browser-request-1",
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", createPayload, true)
	if resp.StatusCode != 200 {
		t.Fatalf("create follow-up: status=%d body=%s", resp.StatusCode, raw)
	}
	var created struct {
		Created  bool                  "json:\"created\""
		FollowUp model.FollowUpSummary "json:\"follow_up\""
	}
	if err := json.Unmarshal(raw, &created); err != nil || !created.Created || created.FollowUp.Status != "pending" || created.FollowUp.Mode != "once" || created.FollowUp.RunCount != 0 {
		t.Fatalf("unexpected create response: %s err=%v", raw, err)
	}
	followID := created.FollowUp.ID
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", createPayload, true)
	var createdAgain struct {
		Created  bool                  "json:\"created\""
		FollowUp model.FollowUpSummary "json:\"follow_up\""
	}
	_ = json.Unmarshal(raw, &createdAgain)
	if resp.StatusCode != 200 || createdAgain.Created || createdAgain.FollowUp.ID != followID {
		t.Fatalf("duplicate create: status=%d body=%s", resp.StatusCode, raw)
	}
	conflictCreate := map[string]any{}
	for k, v := range createPayload {
		conflictCreate[k] = v
	}
	conflictCreate["note"] = "不同的备注"
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", conflictCreate, true)
	if resp.StatusCode != 409 || errorCode(t, raw) != "idempotency_conflict" {
		t.Fatalf("conflicting create: status=%d body=%s", resp.StatusCode, raw)
	}
	badCreate := map[string]any{}
	for k, v := range createPayload {
		badCreate[k] = v
	}
	badCreate["item_id"] = "99999999-9999-4999-8999-999999999999"
	badCreate["client_request_id"] = "browser-request-bad"
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups", badCreate, true)
	if resp.StatusCode != 422 {
		t.Fatalf("invalid anchor: status=%d body=%s", resp.StatusCode, raw)
	}

	for i := 0; i < 3; i++ {
		resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups", nil, false)
		if resp.StatusCode != 200 {
			t.Fatalf("list follow-ups: status=%d body=%s", resp.StatusCode, raw)
		}
		resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups/"+followID, nil, false)
		if resp.StatusCode != 200 || !strings.Contains(string(raw), "\"runs\":[]") {
			t.Fatalf("GET must not materialize runs: status=%d body=%s", resp.StatusCode, raw)
		}
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups/retry", map[string]any{"follow_up_id": followID}, true)
	if resp.StatusCode != 409 || errorCode(t, raw) != "state_conflict" {
		t.Fatalf("retry before failure: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups/update", map[string]any{"follow_up_id": followID, "action": "pause"}, true)
	if resp.StatusCode != 409 {
		t.Fatalf("pause once: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodPost, "/api/follow-ups/update", map[string]any{"follow_up_id": followID, "action": "update_note", "note": "更新后的备注"}, true)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "更新后的备注") {
		t.Fatalf("update note: status=%d body=%s", resp.StatusCode, raw)
	}

	resp, raw = e.internal("/api/internal/v1/follow-runs/pull", map[string]any{"edition_date": nextDate, "limit": 50})
	if resp.StatusCode != 200 {
		t.Fatalf("pull: status=%d body=%s", resp.StatusCode, raw)
	}
	var pull struct {
		Runs []model.FollowTask "json:\"runs\""
	}
	if err := json.Unmarshal(raw, &pull); err != nil || len(pull.Runs) != 1 {
		t.Fatalf("unexpected pull: %s err=%v", raw, err)
	}
	run := pull.Runs[0]
	if run.FollowUpID != followID || run.TargetEditionDate != nextDate || run.AttemptNumber != 1 || run.SelectedText != "模型工具链进入协同推理阶段" || run.Note != "更新后的备注" || run.SourceItemTitle != "模型工具链进入协同推理阶段" || run.Status != "pending" || run.AckStatus != "queued" || run.History == nil {
		t.Fatalf("unexpected run: %+v", run)
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/pull", map[string]any{"edition_date": nextDate, "limit": 50})
	var pullAgain struct {
		Runs []model.FollowTask "json:\"runs\""
	}
	_ = json.Unmarshal(raw, &pullAgain)
	if resp.StatusCode != 200 || len(pullAgain.Runs) != 1 || pullAgain.Runs[0].FollowRunID != run.FollowRunID {
		t.Fatalf("at-least-once pull mismatch: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups/"+followID, nil, false)
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "\"status\":\"pending\"") {
		t.Fatalf("detail after pull: status=%d body=%s", resp.StatusCode, raw)
	}

	ackBase := map[string]any{
		"follow_run_id": run.FollowRunID, "generation_id": gen, "edition_date": date,
		"status": "completed", "result_item_key": "ai_item_1",
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/ack", ackBase)
	if resp.StatusCode != 422 || errorCode(t, raw) != "invalid_result_reference" {
		t.Fatalf("ack non-follow item: status=%d body=%s", resp.StatusCode, raw)
	}
	resultGen := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
	resp, raw = e.internal("/api/internal/v1/editions/upload", followResultUploadJSON(nextDate, resultGen, run.FollowRunID, "follow_item_1", "关注追踪：协同推理的新进展"))
	if resp.StatusCode != 200 {
		t.Fatalf("upload follow result: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/ack", map[string]any{
		"follow_run_id": run.FollowRunID, "generation_id": resultGen, "edition_date": nextDate,
		"status": "completed", "result_item_key": "follow_item_1",
	})
	if resp.StatusCode != 422 || errorCode(t, raw) != "result_not_published" {
		t.Fatalf("ack before publish: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, _ = e.internal("/api/internal/v1/editions/publish", map[string]any{"edition_date": nextDate, "generation_id": resultGen})
	if resp.StatusCode != 200 {
		t.Fatalf("publish result: %d", resp.StatusCode)
	}
	ackPayload := map[string]any{
		"follow_run_id": run.FollowRunID, "generation_id": resultGen, "edition_date": nextDate,
		"status": "completed", "result_item_key": "follow_item_1",
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/ack", ackPayload)
	if resp.StatusCode != 200 {
		t.Fatalf("ack completed: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/ack", ackPayload)
	var ackDup struct {
		Duplicate bool   "json:\"duplicate\""
		Status    string "json:\"status\""
	}
	_ = json.Unmarshal(raw, &ackDup)
	if resp.StatusCode != 200 || !ackDup.Duplicate || ackDup.Status != "completed" {
		t.Fatalf("duplicate ack: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/ack", map[string]any{
		"follow_run_id": run.FollowRunID, "generation_id": resultGen, "edition_date": nextDate, "status": "no_update",
	})
	if resp.StatusCode != 409 {
		t.Fatalf("conflicting ack: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/follow-runs/pull", map[string]any{"edition_date": "2026-12-28", "limit": 50})
	if resp.StatusCode != 200 || !strings.Contains(string(raw), "\"runs\":[]") {
		t.Fatalf("completed once pulled again: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups", nil, false)
	var followList model.FollowUpList
	if err := json.Unmarshal(raw, &followList); err != nil {
		t.Fatalf("decode follow list: %v body=%s", err, raw)
	}
	if followList.Stats.Total != 1 || followList.Stats.OncePending != 0 || len(followList.Items) != 1 || followList.Items[0].Status != "completed" || followList.Items[0].ResultCount != 1 || followList.Items[0].LatestRun == nil || followList.Items[0].LatestRun.Status != "completed" {
		t.Fatalf("unexpected follow list after completion: %+v", followList)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups/"+followID, nil, false)
	var detail model.FollowUpDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		t.Fatalf("decode follow detail: %v body=%s", err, raw)
	}
	if len(detail.Runs) != 1 || detail.Runs[0].ResultItem == nil || detail.Runs[0].ResultItem.Title != "关注追踪：协同推理的新进展" || len(detail.Runs[0].ResultItem.Sources) != 1 {
		t.Fatalf("unexpected follow detail after completion: %+v", detail)
	}

	partialJSON := "{" +
		"\"schema_version\":1,\"generation_id\":\"partial-gen-1\",\"edition_date\":\"2026-12-28\",\"sections\":[" +
		"{\"kind\":\"ai\",\"status\":\"ready\",\"brief_markdown\":\"AI 简报。\",\"items\":[{\"client_item_key\":\"ai_p1\",\"title\":\"AI 正常事件\",\"summary\":\"摘要\",\"detail_markdown\":\"详细内容\",\"published_at\":null,\"event_key\":\"e1\",\"follow_run_id\":null,\"sources\":[{\"source_key\":\"s1\",\"title\":\"来源\",\"url\":\"https://example.com/ok\",\"site_name\":\"Example\",\"published_at\":null,\"provider\":\"tavily\"}]}]}," +
		"{\"kind\":\"acg\",\"status\":\"failed\",\"brief_markdown\":\"\",\"error_summary\":\"ACG 分类生成失败\",\"items\":[]}" +
		"]}"
	resp, raw = e.internal("/api/internal/v1/editions/upload", partialJSON)
	if resp.StatusCode != 200 {
		t.Fatalf("upload partial: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, _ = e.internal("/api/internal/v1/editions/publish", map[string]any{"edition_date": "2026-12-28", "generation_id": "partial-gen-1"})
	if resp.StatusCode != 200 {
		t.Fatalf("publish partial: %d", resp.StatusCode)
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/editions/2026-12-28", nil, false)
	if !strings.Contains(string(raw), "\"content_status\":\"partial\"") || !strings.Contains(string(raw), "\"error_summary\":\"ACG 分类生成失败\"") || !strings.Contains(string(raw), "\"status\":\"failed\"") {
		t.Fatalf("partial edition response missing statuses: status=%d body=%s", resp.StatusCode, raw)
	}
}

func TestUploadValidationAndPayloadLimits(t *testing.T) {
	e := newTestEnv(t)
	resp, raw := e.internal("/api/internal/v1/editions/upload", "{\"schema_version\":1,\"generation_id\":\"g1\",\"edition_date\":\"2026-12-26\",\"unknown\":1,\"sections\":[]}")
	if resp.StatusCode != 400 || errorCode(t, raw) != "invalid_request" {
		t.Fatalf("unknown field: status=%d body=%s", resp.StatusCode, raw)
	}
	resp, raw = e.internal("/api/internal/v1/editions/upload", "")
	if resp.StatusCode != 400 || errorCode(t, raw) != "invalid_request" {
		t.Fatalf("empty body: status=%d body=%s", resp.StatusCode, raw)
	}
	dangerous := foundationUploadJSON("2026-12-26", "gen-danger", "危险内容")
	dangerous = strings.Replace(dangerous, "这是 **AI 详细内容**", "[点我](javascript:alert(1))", 1)
	resp, raw = e.internal("/api/internal/v1/editions/upload", dangerous)
	if resp.StatusCode != 422 || errorCode(t, raw) != "unsafe_markdown" {
		t.Fatalf("dangerous markdown: status=%d body=%s", resp.StatusCode, raw)
	}
	badURL := strings.Replace(foundationUploadJSON("2026-12-26", "gen-badurl", "坏链接"), "https://example.com/report?utm_source=x", "javascript:alert(1)", 1)
	resp, raw = e.internal("/api/internal/v1/editions/upload", badURL)
	if resp.StatusCode != 422 || errorCode(t, raw) != "invalid_source_url" {
		t.Fatalf("bad url: status=%d body=%s", resp.StatusCode, raw)
	}
	oversized := append([]byte("{\"padding\":\""), bytes.Repeat([]byte("a"), 8<<20+1024)...)
	oversized = append(oversized, []byte("\"}")...)
	resp, raw = e.internal("/api/internal/v1/editions/upload", oversized)
	if resp.StatusCode != 413 || errorCode(t, raw) != "payload_too_large" {
		t.Fatalf("oversized payload: status=%d body=%s", resp.StatusCode, raw)
	}
	if len(raw) > 2048 {
		t.Fatalf("error response too large: %d", len(raw))
	}
	session := e.login(store.AdminUsername, testAdminPassword)
	for _, path := range []string{"/api/editions?limit=0", "/api/editions?limit=201", "/api/editions?offset=-1", "/api/editions/not-a-date", "/api/follow-ups/not-a-uuid", "/api/follow-ups?offset=-1"} {
		resp, raw = e.browser(session, http.MethodGet, path, nil, false)
		if resp.StatusCode != 400 || errorCode(t, raw) != "invalid_request" {
			t.Fatalf("GET %s: status=%d body=%s", path, resp.StatusCode, raw)
		}
	}
	resp, raw = e.browser(session, http.MethodGet, "/api/follow-ups/99999999-9999-4999-8999-999999999999", nil, false)
	if resp.StatusCode != 404 || errorCode(t, raw) != "follow_up_not_found" {
		t.Fatalf("missing follow-up: status=%d body=%s", resp.StatusCode, raw)
	}
}

func escapeQuery(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}
