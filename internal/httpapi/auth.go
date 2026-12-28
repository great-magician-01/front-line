package httpapi

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/great-magician-01/front-line/internal/auth"
	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
)

type loginAttempt struct {
	count   int
	resetAt time.Time
}

type loginLimiter struct {
	mu         sync.Mutex
	entries    map[string]*loginAttempt
	max        int
	maxEntries int
	window     time.Duration
}

const defaultMaxLimiterEntries = 10000

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{entries: map[string]*loginAttempt{}, max: max, maxEntries: defaultMaxLimiterEntries, window: window}
}

func (l *loginLimiter) allow(key string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	if !ok {
		return 0, true
	}
	if !now.Before(entry.resetAt) {
		delete(l.entries, key)
		return 0, true
	}
	if entry.count < l.max {
		return 0, true
	}
	return entry.resetAt.Sub(now), false
}

func (l *loginLimiter) fail(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.maxEntries <= 0 {
		l.maxEntries = defaultMaxLimiterEntries
	}
	if len(l.entries) >= l.maxEntries {
		for k, v := range l.entries {
			if !now.Before(v.resetAt) {
				delete(l.entries, k)
			}
		}
	}
	if _, exists := l.entries[key]; !exists && len(l.entries) >= l.maxEntries {
		for k := range l.entries {
			delete(l.entries, k)
			break
		}
	}
	entry, ok := l.entries[key]
	if !ok || !now.Before(entry.resetAt) {
		l.entries[key] = &loginAttempt{count: 1, resetAt: now.Add(l.window)}
		return
	}
	entry.count++
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func clientHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func (s *Server) isTrustedProxy(ip netip.Addr) bool {
	for _, p := range s.trustedProxies {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP resolves the client IP for rate limiting. X-Forwarded-For is only
// honored when the direct peer is a trusted proxy, walking right-to-left so
// attacker-prepended entries cannot spoof the resulting IP.
func (s *Server) clientIP(r *http.Request) string {
	host := clientHost(r)
	remoteIP, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	if !s.isTrustedProxy(remoteIP) {
		return remoteIP.String()
	}
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xff == "" {
		return remoteIP.String()
	}
	parts := strings.Split(xff, ",")
	ip := remoteIP
	for i := len(parts) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
		if err != nil {
			break
		}
		ip = addr
		if !s.isTrustedProxy(addr) {
			break
		}
	}
	return ip.String()
}

// verifyPasswordThrottled bounds concurrent Argon2id work so unauthenticated
// floods cannot allocate unbounded 64 MiB hashes. The third return value is
// false when the semaphore is saturated (caller should send 429, not count a failure).
func (s *Server) verifyPasswordThrottled(encoded, password string) (bool, error, bool) {
	if s.argonSem != nil {
		select {
		case s.argonSem <- struct{}{}:
			defer func() { <-s.argonSem }()
		default:
			return false, nil, false
		}
	}
	ok, err := auth.VerifyPassword(encoded, password)
	return ok, err, true
}

func (s *Server) writeLoginBusy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Retry-After", "5")
	writeError(w, r, http.StatusTooManyRequests, "rate_limited", "登录请求过于繁忙，请稍后重试")
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires.UTC(),
		MaxAge:   int(s.SessionTTL.Seconds()),
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(1, 0).UTC(),
		MaxAge:   -1,
	})
}

func (s *Server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || strings.TrimSpace(cookie.Value) == "" {
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "请先登录")
			return
		}
		if s.Store == nil {
			writeError(w, r, http.StatusServiceUnavailable, "not_ready", "服务尚未就绪")
			return
		}
		session, err := s.Store.GetSession(r.Context(), auth.HashToken(cookie.Value))
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "登录状态已失效，请重新登录")
			return
		}
		if err != nil {
			s.logInternalError(r, err)
			writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
			return
		}
		if !session.ExpiresAt.After(s.now()) {
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "登录状态已失效，请重新登录")
			return
		}
		if r.Method == http.MethodPost {
			csrf := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
			if csrf == "" || !auth.ConstantTimeEqual(csrf, session.CSRFToken) {
				writeError(w, r, http.StatusForbidden, "csrf_failed", "请求校验失败，请刷新页面后重试")
				return
			}
		}
		ctx := context.WithValue(r.Context(), sessionKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) requireInternalToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.InternalToken == "" {
			writeError(w, r, http.StatusServiceUnavailable, "internal_api_unavailable", "内部接口尚未配置")
			return
		}
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "缺少有效的内部服务凭证")
			return
		}
		if !auth.ConstantTimeEqual(strings.TrimSpace(parts[1]), s.InternalToken) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "内部服务凭证无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authResponse struct {
	User      model.User `json:"user"`
	CSRFToken string     `json:"csrf_token"`
	Timezone  string     `json:"timezone"`
	ExpiresAt time.Time  `json:"expires_at"`
}

func (s *Server) authResponseFor(session model.Session) authResponse {
	return authResponse{
		User:      model.User{ID: session.UserID, Username: session.Username},
		CSRFToken: session.CSRFToken,
		Timezone:  s.Timezone,
		ExpiresAt: session.ExpiresAt,
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if p := decodeJSON(w, r, &req, 64<<10); p != nil {
		writeProblem(w, r, p)
		return
	}
	username := strings.TrimSpace(req.Username)
	if username == "" || utf8.RuneCountInString(username) > 64 || req.Password == "" || len(req.Password) > 1024 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "请输入用户名和密码")
		return
	}
	if s.Store == nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "服务尚未就绪")
		return
	}
	limiterKey := s.clientIP(r)
	now := s.now()
	if retryAfter, ok := s.loginLimiter.allow(limiterKey, now); !ok {
		seconds := int(math.Ceil(retryAfter.Seconds()))
		if seconds < 1 {
			seconds = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		writeError(w, r, http.StatusTooManyRequests, "rate_limited", "登录尝试过于频繁，请稍后再试")
		return
	}

	user, err := s.Store.GetUserByUsername(r.Context(), username)
	if errors.Is(err, store.ErrNotFound) {
		if s.AdminPasswordHash != "" {
			if _, _, allowed := s.verifyPasswordThrottled(s.AdminPasswordHash, req.Password); !allowed {
				s.writeLoginBusy(w, r)
				return
			}
		}
		s.loginLimiter.fail(limiterKey, now)
		if s.Logger != nil {
			s.Logger.Warn("login failed", "username", username, "request_id", requestIDFromContext(r.Context()))
		}
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		return
	}
	if err != nil {
		s.logInternalError(r, err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}
	ok, verifyErr, allowed := s.verifyPasswordThrottled(user.PasswordHash, req.Password)
	if !allowed {
		s.writeLoginBusy(w, r)
		return
	}
	if verifyErr != nil {
		s.logInternalError(r, verifyErr)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}
	if !ok {
		s.loginLimiter.fail(limiterKey, now)
		if s.Logger != nil {
			s.Logger.Warn("login failed", "username", username, "request_id", requestIDFromContext(r.Context()))
		}
		writeError(w, r, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		return
	}
	s.loginLimiter.reset(limiterKey)

	token, err := auth.NewToken(32)
	if err != nil {
		s.logInternalError(r, err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}
	csrfToken, err := auth.NewToken(32)
	if err != nil {
		s.logInternalError(r, err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}
	expiresAt := now.Add(s.SessionTTL)
	if err := s.Store.CreateSession(r.Context(), auth.HashToken(token), user.ID, csrfToken, expiresAt); err != nil {
		s.logInternalError(r, err)
		writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
		return
	}
	s.setSessionCookie(w, token, expiresAt)
	session := model.Session{UserID: user.ID, Username: user.Username, CSRFToken: csrfToken, ExpiresAt: expiresAt}
	if s.Logger != nil {
		s.Logger.Info("login succeeded", "user_id", user.ID, "request_id", requestIDFromContext(r.Context()))
	}
	writeJSON(w, http.StatusOK, s.authResponseFor(session))
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	writeJSON(w, http.StatusOK, s.authResponseFor(session))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if s.Store != nil {
		if cookie, err := r.Cookie(sessionCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
			session, getErr := s.Store.GetSession(r.Context(), auth.HashToken(cookie.Value))
			if getErr == nil {
				csrf := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
				if csrf == "" || !auth.ConstantTimeEqual(csrf, session.CSRFToken) {
					writeError(w, r, http.StatusForbidden, "csrf_failed", "请求校验失败，请刷新页面后重试")
					return
				}
				if err := s.Store.DeleteSession(r.Context(), auth.HashToken(cookie.Value)); err != nil {
					s.logInternalError(r, err)
					writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
					return
				}
			} else if !errors.Is(getErr, store.ErrNotFound) {
				s.logInternalError(r, getErr)
				writeError(w, r, http.StatusInternalServerError, "internal_error", "服务器内部错误")
				return
			}
		}
	}
	s.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
