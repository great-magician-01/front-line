package validation

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	uuidPattern   = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
	simpleIDChars = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]*$")
)

// ValidateID checks a stable identifier such as generation_id, source_key or client_request_id.
func ValidateID(field, value string, maxLen int) *Problem {
	if value == "" {
		return BadRequest("invalid_request", field+" 不能为空")
	}
	if len(value) > maxLen || !simpleIDChars.MatchString(value) {
		return BadRequest("invalid_request", fmt.Sprintf("%s 格式无效（需为 1-%d 位字母、数字或 . _ : -）", field, maxLen))
	}
	return nil
}

// ValidateUUID checks and normalizes a canonical UUID string.
func ValidateUUID(field, value string) (string, *Problem) {
	v := strings.TrimSpace(value)
	if !uuidPattern.MatchString(v) {
		return "", BadRequest("invalid_request", field+" 必须是有效的 UUID")
	}
	return strings.ToLower(v), nil
}

// ValidateEditionDate checks a YYYY-MM-DD calendar date.
func ValidateEditionDate(field, value string) *Problem {
	if len(value) != 10 {
		return BadRequest("invalid_request", field+" 必须是 YYYY-MM-DD 格式")
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil || t.Format("2006-01-02") != value {
		return BadRequest("invalid_request", field+" 不是有效日期")
	}
	return nil
}

// RuneLen returns the number of Unicode code points in s.
func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}

// TruncateRunes truncates s to at most max runes, appending an ellipsis when cut.
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

// NormalizeURL validates an absolute HTTP(S) URL and returns its cleaned and dedupe-normalized forms.
func NormalizeURL(raw string) (string, string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", fmt.Errorf("URL 不能为空")
	}
	if len(trimmed) > 2048 {
		return "", "", fmt.Errorf("URL 过长")
	}
	for _, r := range trimmed {
		if r <= 0x20 || r == 0x7f {
			return "", "", fmt.Errorf("URL 包含空白或控制字符")
		}
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", "", fmt.Errorf("URL 无法解析")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", "", fmt.Errorf("仅允许 http 或 https 链接")
	}
	if u.Opaque != "" || u.User != nil {
		return "", "", fmt.Errorf("URL 不允许包含凭据或非标准结构")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return "", "", fmt.Errorf("URL 缺少主机名")
	}
	port := u.Port()
	if port != "" && ((scheme == "http" && port == "80") || (scheme == "https" && port == "443")) {
		port = ""
	}
	hostPart := host
	if strings.Contains(host, ":") {
		hostPart = "[" + host + "]"
	}
	if port != "" {
		hostPart += ":" + port
	}
	p := u.EscapedPath()
	if p == "" {
		p = "/"
	} else {
		p = strings.TrimRight(p, "/")
		if p == "" {
			p = "/"
		}
	}
	q := u.Query()
	for key := range q {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "utm_") || lower == "gclid" || lower == "fbclid" || lower == "msclkid" ||
			lower == "mc_cid" || lower == "mc_eid" || lower == "igshid" || lower == "yclid" {
			q.Del(key)
		}
	}
	normalized := scheme + "://" + hostPart + p
	if encoded := q.Encode(); encoded != "" {
		normalized += "?" + encoded
	}
	if len(normalized) > 3000 {
		return "", "", fmt.Errorf("规范化后的 URL 过长")
	}
	return trimmed, normalized, nil
}

// NormalizeTime converts a nullable timestamp to UTC.
func NormalizeTime(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	v := t.UTC()
	return &v
}
