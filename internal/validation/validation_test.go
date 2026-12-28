package validation

import (
	"strings"
	"testing"
	"time"

	"github.com/great-magician-01/front-line/internal/model"
)

func TestNormalizeURL(t *testing.T) {
	raw, normalized, err := NormalizeURL(" HTTPS://Example.COM:443/news/1/?utm_source=x&b=2&a=1#section ")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if raw != "HTTPS://Example.COM:443/news/1/?utm_source=x&b=2&a=1#section" {
		t.Fatalf("raw changed unexpectedly: %q", raw)
	}
	if normalized != "https://example.com/news/1?a=1&b=2" {
		t.Fatalf("unexpected normalized url: %q", normalized)
	}
	if _, _, err := NormalizeURL("http://example.com:80"); err != nil {
		t.Fatalf("default port: %v", err)
	}
	_, n2, _ := NormalizeURL("http://example.com:80/")
	if n2 != "http://example.com/" {
		t.Fatalf("unexpected root normalized url: %q", n2)
	}
	invalid := []string{"", "javascript:alert(1)", "data:text/html,hi", "ftp://example.com/x", "https://user:pass@example.com/x", "https:///nohost", "https://example.com/a b", "http://[::1"}
	for _, v := range invalid {
		if _, _, err := NormalizeURL(v); err == nil {
			t.Fatalf("expected invalid url: %q", v)
		}
	}
	_, ipv6, err := NormalizeURL("https://[2001:db8::1]:8443/a/")
	if err != nil || ipv6 != "https://[2001:db8::1]:8443/a" {
		t.Fatalf("unexpected ipv6 normalization: %q err=%v", ipv6, err)
	}
}

func TestMarkdownSafetyAndPlainText(t *testing.T) {
	dangerous := []string{
		"<script>alert(1)</script>",
		"hello <iframe src=x></iframe>",
		"<img src=x onerror=alert(1)>",
		"[click](javascript:alert(1))",
		"[x](JaVaScRiPt:alert(1))",
		"<a href=\"data:text/html,hi\">x</a>",
		"ok\x00hidden",
		strings.Repeat(string(rune(96)), 3) + "html\n<script>x</script>\n" + strings.Repeat(string(rune(96)), 3) + "\n<script>outside</script>",
	}
	for _, s := range dangerous {
		if !ContainsDangerousMarkdown(s) {
			t.Fatalf("expected dangerous markdown: %q", s)
		}
	}
	fence := strings.Repeat(string(rune(96)), 3)
	safe := []string{
		"## 正常标题\n\n这是 **正文**，有 [链接](https://example.com/a?b=1) 和 [S1]。",
		"比较 x < y 是普通文本。",
		fence + "go\nfmt.Println(1)\n" + fence,
		"The value only = 5 here.",
		"Note x onload = y in plain prose.",
		fence + "html\n<script>alert(1)</script>\n<div onclick=alert(1)>x</div>\n[x](javascript:alert(1))\n" + fence,
		"~~~html\n<iframe src=x></iframe>\n~~~",
		"行内示例 `onclick=alert(1)` 与 `<script>` 不应误伤。",
	}
	for _, s := range safe {
		if ContainsDangerousMarkdown(s) {
			t.Fatalf("unexpected dangerous markdown: %q", s)
		}
	}
	plain := MarkdownToPlainText("## 标题\n\n这是 **重点** 内容，详见 [报告](https://example.com)。[S1]\n\n- 列表项")
	if strings.Contains(plain, "**") || strings.Contains(plain, "https://") || strings.Contains(plain, "[S1]") {
		t.Fatalf("plain text not cleaned: %q", plain)
	}
	if got := FirstSentence("模型工具链继续收敛。第二句", 60); got != "模型工具链继续收敛" {
		t.Fatalf("unexpected first sentence: %q", got)
	}
}

func fixtureUpload() model.UploadPayload {
	published := time.Date(2026, 12, 25, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))
	return model.UploadPayload{
		SchemaVersion: 1,
		GenerationID:  "01JEXAMPLEGENERATIONID",
		EditionDate:   "2026-12-26",
		Sections: []model.UploadSection{
			{
				Kind: "ai", Status: "ready", BriefMarkdown: "## 今日主线\n\n模型工具链继续收敛。更多内容。",
				Items: []model.UploadItem{{
					ClientItemKey: "ai_1", Title: "示例事件", Summary: "摘要", DetailMarkdown: "详细内容 [S1]",
					PublishedAt: &published, EventKey: "event_1", Importance: 9,
					Sources: []model.UploadSource{{SourceKey: "s1", Title: "来源", URL: "https://example.com/a/", SiteName: "Example", Provider: "tavily", PublishedAt: &published}},
				}},
			},
			{Kind: "acg", Status: "failed", ErrorSummary: "生成失败", Items: []model.UploadItem{}},
		},
	}
}

func TestNormalizeUpload(t *testing.T) {
	raw := fixtureUpload()
	norm, p := NormalizeUpload(raw)
	if p != nil {
		t.Fatalf("normalize upload: %v", p)
	}
	if norm.ContentStatus != model.ContentPartial {
		t.Fatalf("content status = %q", norm.ContentStatus)
	}
	if !strings.Contains(norm.LeadTitle, "今日主线") {
		t.Fatalf("unexpected lead title: %q", norm.LeadTitle)
	}
	if len(norm.ContentHash) != 64 {
		t.Fatalf("unexpected hash: %q", norm.ContentHash)
	}
	if norm.Sections[0].Items[0].Sources[0].NormalizedURL != "https://example.com/a" {
		t.Fatalf("source url not normalized: %q", norm.Sections[0].Items[0].Sources[0].NormalizedURL)
	}
	if norm.Sections[0].Items[0].PublishedAt.Location() != time.UTC {
		t.Fatalf("published_at not normalized to UTC: %v", norm.Sections[0].Items[0].PublishedAt)
	}
	// Deterministic hash regardless of equivalent time zone representation.
	raw2 := fixtureUpload()
	utc := raw2.Sections[0].Items[0].PublishedAt.UTC()
	raw2.Sections[0].Items[0].PublishedAt = &utc
	raw2.Sections[0].Items[0].Sources[0].PublishedAt = &utc
	norm2, p := NormalizeUpload(raw2)
	if p != nil {
		t.Fatalf("normalize second upload: %v", p)
	}
	if norm2.ContentHash != norm.ContentHash {
		t.Fatal("hash should be stable across equivalent timestamps")
	}

	codeSample := fixtureUpload()
	codeSample.Sections[0].Items[0].DetailMarkdown = "示例：\n\n" + strings.Repeat(string(rune(96)), 3) + "html\n<script>x</script>\n" + strings.Repeat(string(rune(96)), 3) + "\n其中 only = 5 为普通文本。"
	if _, p := NormalizeUpload(codeSample); p != nil {
		t.Fatalf("upload with code examples must pass validation: %v", p)
	}

	badCases := []struct {
		name string
		edit func(*model.UploadPayload)
		code int
	}{
		{"unsupported schema", func(p *model.UploadPayload) { p.SchemaVersion = 2 }, 422},
		{"missing sources", func(p *model.UploadPayload) { p.Sections[0].Items[0].Sources = nil }, 422},
		{"bad source url", func(p *model.UploadPayload) { p.Sections[0].Items[0].Sources[0].URL = "javascript:alert(1)" }, 422},
		{"dangerous markdown", func(p *model.UploadPayload) { p.Sections[0].Items[0].DetailMarkdown = "<script>x</script>" }, 422},
		{"follow run on normal item", func(p *model.UploadPayload) { v := "fr-1"; p.Sections[0].Items[0].FollowRunID = &v }, 422},
		{"duplicate item key", func(p *model.UploadPayload) {
			p.Sections = append(p.Sections, model.UploadSection{Kind: "acg", Status: "ready", Items: []model.UploadItem{fixtureUpload().Sections[0].Items[0]}})
		}, 422},
		{"bad date", func(p *model.UploadPayload) { p.EditionDate = "2026-02-30" }, 400},
		{"empty sections", func(p *model.UploadPayload) { p.Sections = nil }, 400},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			cp := fixtureUpload()
			tc.edit(&cp)
			_, p := NormalizeUpload(cp)
			if p == nil {
				t.Fatal("expected validation problem")
			}
			if p.Status != tc.code {
				t.Fatalf("status = %d code=%s msg=%s, want %d", p.Status, p.Code, p.Message, tc.code)
			}
		})
	}
}

func TestFollowItemRequiresFollowRunID(t *testing.T) {
	raw := model.UploadPayload{
		SchemaVersion: 1, GenerationID: "gen-follow", EditionDate: "2026-12-26",
		Sections: []model.UploadSection{{
			Kind: "follow_up", Status: "ready",
			Items: []model.UploadItem{{
				ClientItemKey: "follow_1", Title: "关注结果", Summary: "摘要", DetailMarkdown: "详细",
				Sources: []model.UploadSource{{SourceKey: "s1", Title: "来源", URL: "https://example.com/x", Provider: "deepseek"}},
			}},
		}},
	}
	if _, p := NormalizeUpload(raw); p == nil || p.Status != 422 {
		t.Fatalf("expected 422 for follow item without follow_run_id, got %v", p)
	}
}
