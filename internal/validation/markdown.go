package validation

import (
	"regexp"
	"strings"
)

var (
	dangerousHTMLPattern = regexp.MustCompile("(?i)<\\s*/?\\s*(script|iframe|object|embed|form|meta|link|style|base|svg)\\b")
	dangerousAttrPattern = regexp.MustCompile("(?i)<[a-zA-Z][^>]*\\son[a-z]+\\s*=")
	dangerousLinkPattern = regexp.MustCompile("(?i)(\\]\\(|href\\s*=\\s*[\\\"']?|<)\\s*(javascript|vbscript|data)\\s*:")
	codeFencePattern     = regexp.MustCompile("(?s)\\x60{3}.*?\\x60{3}")
	tildeFencePattern    = regexp.MustCompile("(?s)~~~.*?~~~")
	inlineCodePattern    = regexp.MustCompile("\\x60[^\\x60]*\\x60")
	imagePattern         = regexp.MustCompile("!\\[([^\\]]*)\\]\\([^)]*\\)")
	linkPattern          = regexp.MustCompile("\\[([^\\]]+)\\]\\([^)]*\\)")
	citationPattern      = regexp.MustCompile("\\[(?:S|s)?\\d+\\]")
	headingPattern       = regexp.MustCompile("(?m)^\\s{0,3}#{1,6}\\s+")
	quotePattern         = regexp.MustCompile("(?m)^\\s*>+\\s?")
	listPattern          = regexp.MustCompile("(?m)^\\s*(?:[-*+]|\\d+[.)])\\s+")
	htmlTagPattern       = regexp.MustCompile("<[^>]+>")
	emphasisPattern      = regexp.MustCompile("[*_~]+")
)

// ContainsDangerousMarkdown reports raw HTML/script vectors or non-HTTP(S) links.
// Fenced and inline code samples are documentation and are ignored; XSS defense
// is enforced at render time by react-markdown + rehype-sanitize and CSP.
func ContainsDangerousMarkdown(content string) bool {
	if strings.ContainsRune(content, 0) {
		return true
	}
	s := codeFencePattern.ReplaceAllString(content, " ")
	s = tildeFencePattern.ReplaceAllString(s, " ")
	s = inlineCodePattern.ReplaceAllString(s, " ")
	return dangerousHTMLPattern.MatchString(s) ||
		dangerousAttrPattern.MatchString(s) ||
		dangerousLinkPattern.MatchString(s)
}

// MarkdownToPlainText produces a conservative plain-text summary for titles and metadata.
func MarkdownToPlainText(content string) string {
	s := codeFencePattern.ReplaceAllString(content, " ")
	s = inlineCodePattern.ReplaceAllString(s, " ")
	s = imagePattern.ReplaceAllString(s, "$1")
	s = linkPattern.ReplaceAllString(s, "$1")
	s = citationPattern.ReplaceAllString(s, "")
	s = headingPattern.ReplaceAllString(s, "")
	s = quotePattern.ReplaceAllString(s, "")
	s = listPattern.ReplaceAllString(s, "")
	s = htmlTagPattern.ReplaceAllString(s, " ")
	s = emphasisPattern.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}

// FirstSentence returns a shortened first sentence for a lead headline.
func FirstSentence(plain string, maxRunes int) string {
	trimmed := strings.TrimSpace(plain)
	if trimmed == "" {
		return ""
	}
	sentence := trimmed
	for _, sep := range []string{"。", "！", "？", "!", "?", "\n"} {
		if idx := strings.Index(sentence, sep); idx > 0 {
			if candidate := strings.TrimSpace(sentence[:idx]); candidate != "" {
				sentence = candidate
				break
			}
		}
	}
	sentence = strings.TrimRight(sentence, "，,；;：:")
	return TruncateRunes(sentence, maxRunes)
}
