package validation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/great-magician-01/front-line/internal/model"
)

const (
	maxSections        = 10
	maxItemsPerSection = 100
	maxItemsTotal      = 300
	maxSourcesPerItem  = 30
)

// NormalizeUpload validates an edition upload, computes its canonical hash and derives listing metadata.
func NormalizeUpload(raw model.UploadPayload) (model.NormalizedEdition, *Problem) {
	var out model.NormalizedEdition
	if raw.SchemaVersion != 1 {
		return out, Unprocessable("unsupported_schema", "仅支持 schema_version = 1")
	}
	if p := ValidateID("generation_id", raw.GenerationID, 100); p != nil {
		return out, p
	}
	if p := ValidateEditionDate("edition_date", raw.EditionDate); p != nil {
		return out, p
	}
	if len(raw.Sections) == 0 {
		return out, BadRequest("invalid_request", "sections 不能为空")
	}
	if len(raw.Sections) > maxSections {
		return out, BadRequest("invalid_request", "sections 数量超出上限")
	}

	out = model.NormalizedEdition{
		SchemaVersion: raw.SchemaVersion,
		GenerationID:  raw.GenerationID,
		EditionDate:   raw.EditionDate,
		Sections:      make([]model.NormalizedSection, 0, len(raw.Sections)),
	}
	seenKinds := map[string]bool{}
	seenItemKeys := map[string]bool{}
	totalItems := 0
	allFailed := true

	for sIdx, sec := range raw.Sections {
		if !isSectionKind(sec.Kind) {
			return out, BadRequest("invalid_request", fmt.Sprintf("sections[%d].kind 必须是 ai、acg 或 follow_up", sIdx))
		}
		if seenKinds[sec.Kind] {
			return out, Unprocessable("duplicate_section", "同一版本中分类 "+sec.Kind+" 重复")
		}
		seenKinds[sec.Kind] = true
		if !isSectionStatus(sec.Status) {
			return out, BadRequest("invalid_request", fmt.Sprintf("sections[%d].status 无效", sIdx))
		}
		brief := strings.TrimSpace(sec.BriefMarkdown)
		errSummary := strings.TrimSpace(sec.ErrorSummary)
		if RuneLen(brief) > 100000 {
			return out, Unprocessable("content_too_large", "分类简报长度超出上限")
		}
		if RuneLen(errSummary) > 2000 {
			return out, Unprocessable("content_too_large", "错误摘要长度超出上限")
		}
		if ContainsDangerousMarkdown(brief) {
			return out, Unprocessable("unsafe_markdown", "分类简报包含不安全的 HTML 或链接")
		}
		if len(sec.Items) > maxItemsPerSection {
			return out, Unprocessable("content_too_large", "单个分类事件数量超出上限")
		}
		totalItems += len(sec.Items)
		if sec.Status != model.SectionFailed {
			allFailed = false
		}

		ns := model.NormalizedSection{
			Kind:          sec.Kind,
			Status:        sec.Status,
			BriefMarkdown: brief,
			ErrorSummary:  errSummary,
			SortOrder:     sIdx,
			Items:         make([]model.NormalizedItem, 0, len(sec.Items)),
		}
		for iIdx, item := range sec.Items {
			prefix := fmt.Sprintf("sections[%d].items[%d]", sIdx, iIdx)
			key := strings.TrimSpace(item.ClientItemKey)
			if p := ValidateID(prefix+".client_item_key", key, 120); p != nil {
				return out, p
			}
			if seenItemKeys[key] {
				return out, Unprocessable("duplicate_item_key", "client_item_key 在同一版本内重复："+key)
			}
			seenItemKeys[key] = true
			title := strings.TrimSpace(item.Title)
			if title == "" {
				return out, BadRequest("invalid_request", prefix+".title 不能为空")
			}
			if RuneLen(title) > 500 {
				return out, Unprocessable("content_too_large", prefix+".title 过长")
			}
			summary := strings.TrimSpace(item.Summary)
			if RuneLen(summary) > 5000 {
				return out, Unprocessable("content_too_large", prefix+".summary 过长")
			}
			detail := strings.TrimSpace(item.DetailMarkdown)
			if RuneLen(detail) > 120000 {
				return out, Unprocessable("content_too_large", prefix+".detail_markdown 过长")
			}
			if ContainsDangerousMarkdown(detail) {
				return out, Unprocessable("unsafe_markdown", prefix+".detail_markdown 包含不安全的 HTML 或链接")
			}
			eventKey := strings.TrimSpace(item.EventKey)
			if RuneLen(eventKey) > 160 {
				return out, Unprocessable("content_too_large", prefix+".event_key 过长")
			}
			if strings.ContainsAny(eventKey, "\x00\r\n") {
				return out, BadRequest("invalid_request", prefix+".event_key 包含非法字符")
			}
			if item.Importance < 0 || item.Importance > 100 {
				return out, BadRequest("invalid_request", prefix+".importance 必须在 0 到 100 之间")
			}
			if item.SortOrder < 0 {
				return out, BadRequest("invalid_request", prefix+".sort_order 不能为负数")
			}
			effectiveSort := item.SortOrder
			if effectiveSort == 0 {
				effectiveSort = iIdx + 1
			}

			var followRunID *string
			if item.FollowRunID != nil {
				v := strings.TrimSpace(*item.FollowRunID)
				if v != "" {
					if p := ValidateID(prefix+".follow_run_id", v, 100); p != nil {
						return out, p
					}
					followRunID = &v
				}
			}
			if sec.Kind == model.SectionFollow && followRunID == nil {
				return out, Unprocessable("invalid_follow_reference", prefix+" 属于关注追踪但缺少 follow_run_id")
			}
			if sec.Kind != model.SectionFollow && followRunID != nil {
				return out, Unprocessable("invalid_follow_reference", prefix+" 不是关注追踪事件，不应携带 follow_run_id")
			}

			if len(item.Sources) == 0 {
				return out, Unprocessable("missing_sources", prefix+" 至少需要一个真实来源")
			}
			if len(item.Sources) > maxSourcesPerItem {
				return out, Unprocessable("content_too_large", prefix+" 来源数量超出上限")
			}
			seenSourceKeys := map[string]bool{}
			sources := make([]model.NormalizedSource, 0, len(item.Sources))
			for srcIdx, src := range item.Sources {
				srcPrefix := fmt.Sprintf("%s.sources[%d]", prefix, srcIdx)
				sourceKey := strings.TrimSpace(src.SourceKey)
				if p := ValidateID(srcPrefix+".source_key", sourceKey, 120); p != nil {
					return out, p
				}
				if seenSourceKeys[sourceKey] {
					return out, Unprocessable("duplicate_source_key", srcPrefix+".source_key 在同一事件内重复")
				}
				seenSourceKeys[sourceKey] = true
				srcTitle := strings.TrimSpace(src.Title)
				if srcTitle == "" {
					return out, BadRequest("invalid_request", srcPrefix+".title 不能为空")
				}
				if RuneLen(srcTitle) > 500 {
					return out, Unprocessable("content_too_large", srcPrefix+".title 过长")
				}
				cleanedURL, normalizedURL, err := NormalizeURL(src.URL)
				if err != nil {
					return out, Unprocessable("invalid_source_url", srcPrefix+".url 无效："+err.Error())
				}
				siteName := strings.TrimSpace(src.SiteName)
				if RuneLen(siteName) > 200 {
					return out, Unprocessable("content_too_large", srcPrefix+".site_name 过长")
				}
				provider := strings.TrimSpace(src.Provider)
				if provider == "" || RuneLen(provider) > 50 || strings.ContainsAny(provider, "\x00\r\n") {
					return out, BadRequest("invalid_request", srcPrefix+".provider 无效")
				}
				sources = append(sources, model.NormalizedSource{
					SourceKey:     sourceKey,
					Title:         srcTitle,
					URL:           cleanedURL,
					NormalizedURL: normalizedURL,
					SiteName:      siteName,
					PublishedAt:   NormalizeTime(src.PublishedAt),
					Provider:      provider,
					SortOrder:     srcIdx + 1,
				})
			}

			ns.Items = append(ns.Items, model.NormalizedItem{
				ClientItemKey:  key,
				Title:          title,
				Summary:        summary,
				DetailMarkdown: detail,
				PublishedAt:    NormalizeTime(item.PublishedAt),
				EventKey:       eventKey,
				FollowRunID:    followRunID,
				Importance:     item.Importance,
				SortOrder:      effectiveSort,
				Sources:        sources,
			})
		}
		out.Sections = append(out.Sections, ns)
	}
	if totalItems > maxItemsTotal {
		return out, Unprocessable("content_too_large", "单期事件总数超出上限")
	}

	switch {
	case allFailed:
		out.ContentStatus = model.ContentFailed
	case hasNonReadySection(out.Sections):
		out.ContentStatus = model.ContentPartial
	default:
		out.ContentStatus = model.ContentComplete
	}
	out.LeadTitle, out.LeadSummary = deriveLead(out.Sections)
	payload, err := json.Marshal(out)
	if err != nil {
		return out, Unprocessable("invalid_payload", "无法序列化上传内容")
	}
	sum := sha256.Sum256(payload)
	out.ContentHash = hex.EncodeToString(sum[:])
	return out, nil
}

func isSectionKind(v string) bool {
	return v == model.SectionAI || v == model.SectionACG || v == model.SectionFollow
}

func isSectionStatus(v string) bool {
	return v == model.SectionReady || v == model.SectionPartial || v == model.SectionFailed
}

func hasNonReadySection(sections []model.NormalizedSection) bool {
	for _, s := range sections {
		if s.Status != model.SectionReady {
			return true
		}
	}
	return false
}

func deriveLead(sections []model.NormalizedSection) (string, string) {
	order := []string{model.SectionAI, model.SectionACG, model.SectionFollow}
	byKind := map[string]model.NormalizedSection{}
	for _, s := range sections {
		byKind[s.Kind] = s
	}
	for _, kind := range order {
		sec, ok := byKind[kind]
		if !ok {
			continue
		}
		if plain := MarkdownToPlainText(sec.BriefMarkdown); plain != "" {
			title := FirstSentence(plain, 54)
			if title == "" {
				title = "今日简报"
			}
			summary := plain
			core := strings.TrimSuffix(title, "…")
			if core != "" && strings.HasPrefix(plain, core) {
				remainder := strings.TrimSpace(strings.TrimLeft(plain[len(core):], "，,。.；;：: "))
				if RuneLen(remainder) >= 12 {
					summary = remainder
				}
			}
			return title, TruncateRunes(summary, 240)
		}
	}
	for _, kind := range order {
		sec, ok := byKind[kind]
		if !ok {
			continue
		}
		for _, item := range sec.Items {
			if item.Title != "" {
				summary := item.Summary
				if summary == "" {
					summary = MarkdownToPlainText(item.DetailMarkdown)
				}
				return TruncateRunes(item.Title, 100), TruncateRunes(summary, 240)
			}
		}
	}
	return "今日简报", ""
}
