package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/great-magician-01/front-line/internal/config"
	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
	webassets "github.com/great-magician-01/front-line/web"
)

const (
	sessionCookieName = "fl_session"
	maxUploadBytes    = 8 << 20
	maxBrowserBytes   = 256 << 10
)

type Deps struct {
	Store             *store.Store
	Logger            *slog.Logger
	Location          *time.Location
	Timezone          string
	SessionTTL        time.Duration
	CookieSecure      bool
	InternalToken     string
	AdminPasswordHash string
	PublicBaseURL     string
	TrustedProxyCIDRs string
	Argon2Concurrency int
	Static            http.Handler
	Now               func() time.Time
}

type Server struct {
	Deps
	loginLimiter   *loginLimiter
	trustedProxies []netip.Prefix
	argonSem       chan struct{}
}

func New(deps Deps) *Server {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	if deps.Location == nil {
		deps.Location = time.UTC
	}
	if deps.Timezone == "" {
		deps.Timezone = deps.Location.String()
	}
	if deps.SessionTTL <= 0 {
		deps.SessionTTL = 168 * time.Hour
	}
	if deps.Static == nil {
		deps.Static = webassets.Handler()
	}
	trusted, err := config.ParseTrustedProxyCIDRs(deps.TrustedProxyCIDRs)
	if err != nil {
		// Fail closed: never trust forwarded IP headers on an invalid proxy list.
		trusted = nil
	}
	argonConcurrency := deps.Argon2Concurrency
	if argonConcurrency <= 0 {
		argonConcurrency = 4
	}
	return &Server{
		Deps:           deps,
		loginLimiter:   newLoginLimiter(10, 10*time.Minute),
		trustedProxies: trusted,
		argonSem:       make(chan struct{}, argonConcurrency),
	}
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

type ctxKey string

const (
	requestIDKey ctxKey = "request_id"
	sessionKey   ctxKey = "session"
)

type methodSet struct {
	allow   string
	methods map[string]bool
}

var (
	exactRouteMethods = map[string]methodSet{
		"/api/health":                       {"GET", map[string]bool{http.MethodGet: true}},
		"/api/ready":                        {"GET", map[string]bool{http.MethodGet: true}},
		"/api/auth/me":                      {"GET", map[string]bool{http.MethodGet: true}},
		"/api/auth/login":                   {"POST", map[string]bool{http.MethodPost: true}},
		"/api/auth/logout":                  {"POST", map[string]bool{http.MethodPost: true}},
		"/api/editions":                     {"GET", map[string]bool{http.MethodGet: true}},
		"/api/search":                       {"GET", map[string]bool{http.MethodGet: true}},
		"/api/follow-ups":                   {"GET, POST", map[string]bool{http.MethodGet: true, http.MethodPost: true}},
		"/api/follow-ups/update":            {"POST", map[string]bool{http.MethodPost: true}},
		"/api/follow-ups/retry":             {"POST", map[string]bool{http.MethodPost: true}},
		"/api/internal/v1/editions/upload":  {"POST", map[string]bool{http.MethodPost: true}},
		"/api/internal/v1/editions/publish": {"POST", map[string]bool{http.MethodPost: true}},
		"/api/internal/v1/follow-runs/pull": {"POST", map[string]bool{http.MethodPost: true}},
		"/api/internal/v1/follow-runs/ack":  {"POST", map[string]bool{http.MethodPost: true}},
	}
	editionPathPattern  = regexp.MustCompile("^/api/editions/[^/]+$")
	followUpPathPattern = regexp.MustCompile("^/api/follow-ups/[^/]+$")
)

func lookupRouteMethods(path string) (methodSet, bool) {
	if set, ok := exactRouteMethods[path]; ok {
		return set, true
	}
	if editionPathPattern.MatchString(path) {
		return methodSet{"GET", map[string]bool{http.MethodGet: true}}, true
	}
	if followUpPathPattern.MatchString(path) {
		return methodSet{"GET", map[string]bool{http.MethodGet: true}}, true
	}
	return methodSet{}, false
}

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(s.recoverMiddleware, s.requestIDMiddleware, s.securityHeadersMiddleware, s.accessLogMiddleware)
	r.Route("/api", func(api chi.Router) {
		api.Use(s.apiMethodGuard, s.browserOriginGuard)
		api.NotFound(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, r, http.StatusNotFound, "not_found", "接口不存在")
		})
		api.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
			allow := "GET, POST"
			if set, ok := lookupRouteMethods(r.URL.Path); ok {
				allow = set.allow
			}
			w.Header().Set("Allow", allow)
			writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "该接口不支持此 HTTP 方法")
		})
		api.Get("/health", s.handleHealth)
		api.Get("/ready", s.handleReady)
		api.Post("/auth/login", s.handleLogin)
		api.Post("/auth/logout", s.handleLogout)
		api.Get("/auth/me", s.requireSession(http.HandlerFunc(s.handleMe)).ServeHTTP)

		api.Group(func(b chi.Router) {
			b.Use(s.requireSession)
			b.Get("/editions", s.handleListEditions)
			b.Get("/editions/{date}", s.handleGetEdition)
			b.Get("/search", s.handleSearch)
			b.Get("/follow-ups", s.handleListFollowUps)
			b.Post("/follow-ups", s.handleCreateFollowUp)
			b.Get("/follow-ups/{id}", s.handleGetFollowUp)
			b.Post("/follow-ups/update", s.handleUpdateFollowUp)
			b.Post("/follow-ups/retry", s.handleRetryFollowUp)
		})

		api.Route("/internal/v1", func(in chi.Router) {
			in.Use(s.requireInternalToken)
			in.Post("/editions/upload", s.handleInternalUpload)
			in.Post("/editions/publish", s.handleInternalPublish)
			in.Post("/follow-runs/pull", s.handleInternalPull)
			in.Post("/follow-runs/ack", s.handleInternalAck)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		if isAPIPath(r.URL.Path) {
			writeError(w, r, http.StatusNotFound, "not_found", "接口不存在")
			return
		}
		s.Static.ServeHTTP(w, r)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		if isAPIPath(r.URL.Path) {
			writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "该接口不支持此 HTTP 方法")
			return
		}
		s.Static.ServeHTTP(w, r)
	})
	return r
}

func (s *Server) apiMethodGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			allow := "GET, POST"
			if set, ok := lookupRouteMethods(r.URL.Path); ok {
				allow = set.allow
			}
			w.Header().Set("Allow", allow)
			writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "本系统 API 只允许 GET 与 POST")
			return
		}
		if set, ok := lookupRouteMethods(r.URL.Path); ok {
			if !set.methods[r.Method] {
				w.Header().Set("Allow", set.allow)
				writeError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "该接口不支持此 HTTP 方法")
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) browserOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && !strings.HasPrefix(r.URL.Path, "/api/internal/") {
			if !s.isAllowedBrowserWrite(r) {
				writeError(w, r, http.StatusForbidden, "origin_forbidden", "请求来源校验失败")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) isAllowedBrowserWrite(r *http.Request) bool {
	if site := strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := neturlParse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if s.PublicBaseURL != "" {
		public, err := neturlParse(s.PublicBaseURL)
		if err == nil && strings.EqualFold(u.Host, public.Host) && strings.EqualFold(u.Scheme, public.Scheme) {
			return true
		}
	}
	return false
}

func requestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

func sessionFromContext(ctx context.Context) model.Session {
	s, _ := ctx.Value(sessionKey).(model.Session)
	return s
}

var requestIDPattern = regexp.MustCompile("^[A-Za-z0-9._-]{8,80}$")

func (s *Server) requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if !requestIDPattern.MatchString(id) {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		if s.CookieSecure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.status != 0 {
		return
	}
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(p)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (s *Server) accessLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		if s.Logger != nil && isAPIPath(r.URL.Path) {
			s.Logger.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", requestIDFromContext(r.Context()),
			)
		}
	})
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if s.Logger != nil {
					s.Logger.Error("panic recovered", "panic", fmt.Sprint(rec), "stack", string(debug.Stack()), "request_id", requestIDFromContext(r.Context()))
				}
				writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type apiErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
	Details   any    `json:"details,omitempty"`
}

type apiErrorEnvelope struct {
	Error apiErrorBody `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string, details ...any) {
	body := apiErrorEnvelope{Error: apiErrorBody{
		Code:      code,
		Message:   message,
		RequestID: requestIDFromContext(r.Context()),
	}}
	if len(details) > 0 {
		body.Error.Details = details[0]
	}
	writeJSON(w, status, body)
}

type apiProblem struct {
	Status  int
	Code    string
	Message string
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) *apiProblem {
	if r.Body == nil {
		return &apiProblem{Status: 400, Code: "invalid_request", Message: "请求体不能为空"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return &apiProblem{Status: http.StatusRequestEntityTooLarge, Code: "payload_too_large", Message: "请求体过大"}
		}
		if errors.Is(err, io.EOF) {
			return &apiProblem{Status: 400, Code: "invalid_request", Message: "请求体不能为空"}
		}
		return &apiProblem{Status: 400, Code: "invalid_request", Message: "请求 JSON 格式或字段类型不正确"}
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return &apiProblem{Status: 400, Code: "invalid_request", Message: "请求体只能包含一个 JSON 对象"}
	}
	return nil
}

func writeProblem(w http.ResponseWriter, r *http.Request, p *apiProblem) {
	if p == nil {
		return
	}
	writeError(w, r, p.Status, p.Code, p.Message)
}

func (s *Server) writeStoreError(w http.ResponseWriter, r *http.Request, err error) {
	var conflict *store.ConflictError
	var validationErr *store.ValidationError
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "not_found", "资源不存在或已被移除")
	case errors.Is(err, store.ErrIdempotencyConflict):
		writeError(w, r, http.StatusConflict, "idempotency_conflict", "相同标识已存在，但内容不一致")
	case errors.As(err, &conflict):
		writeError(w, r, http.StatusConflict, "state_conflict", conflict.Message)
	case errors.As(err, &validationErr):
		code := validationErr.Code
		if code == "" {
			code = "validation_failed"
		}
		writeError(w, r, http.StatusUnprocessableEntity, code, validationErr.Message)
	default:
		s.logInternalError(r, err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
	}
}

func (s *Server) logInternalError(r *http.Request, err error) {
	if s.Logger != nil {
		s.Logger.Error("request failed", "error", err.Error(), "method", r.Method, "path", r.URL.Path, "request_id", requestIDFromContext(r.Context()))
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "front-line"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if s.Store == nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "服务尚未就绪")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Store.Ping(ctx); err != nil {
		s.logInternalError(r, err)
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "服务尚未就绪")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}
