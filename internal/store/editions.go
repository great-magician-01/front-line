package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store/sqlc"
)

func initialVersionStatus(contentStatus string) string {
	switch contentStatus {
	case model.ContentPartial:
		return model.VersionPartial
	case model.ContentFailed:
		return model.VersionFailed
	default:
		return model.VersionDraft
	}
}

// UploadEdition stores a versioned draft. Uploading identical content for the same
// generation_id is idempotent; different content under the same generation_id conflicts.
func (s *Store) UploadEdition(ctx context.Context, norm model.NormalizedEdition) (model.UploadResult, error) {
	var result model.UploadResult
	err := s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		if err := advisoryLock(ctx, tx, "edition:"+norm.EditionDate); err != nil {
			return err
		}
		if err := q.InsertEditionIfAbsent(ctx, sqlcgen.InsertEditionIfAbsentParams{
			ID:          newUUID(),
			EditionDate: norm.EditionDate,
		}); err != nil {
			return fmt.Errorf("ensure edition: %w", err)
		}
		edition, err := q.GetEditionByDateForUpdate(ctx, norm.EditionDate)
		if err != nil {
			return fmt.Errorf("lock edition: %w", err)
		}
		existing, err := q.GetVersionByGenerationIDForUpdate(ctx, norm.GenerationID)
		switch {
		case err == nil:
			if existing.EditionID != edition.ID || existing.ContentHash != norm.ContentHash {
				return ErrIdempotencyConflict
			}
			result = model.UploadResult{
				EditionDate:   norm.EditionDate,
				GenerationID:  norm.GenerationID,
				Status:        existing.Status,
				ContentStatus: existing.ContentStatus,
				Created:       false,
			}
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("lookup existing version: %w", err)
		}

		initialStatus := initialVersionStatus(norm.ContentStatus)
		if err := q.InsertEditionVersion(ctx, sqlcgen.InsertEditionVersionParams{
			GenerationID:  norm.GenerationID,
			EditionID:     edition.ID,
			Status:        initialStatus,
			ContentStatus: norm.ContentStatus,
			SchemaVersion: int32(norm.SchemaVersion),
			ContentHash:   norm.ContentHash,
			LeadTitle:     norm.LeadTitle,
			LeadSummary:   norm.LeadSummary,
		}); err != nil {
			return fmt.Errorf("insert edition version: %w", err)
		}
		for _, sec := range norm.Sections {
			sectionID := newUUID()
			if err := q.InsertSection(ctx, sqlcgen.InsertSectionParams{
				ID:            sectionID,
				VersionID:     norm.GenerationID,
				Kind:          sec.Kind,
				Status:        sec.Status,
				BriefMarkdown: sec.BriefMarkdown,
				ErrorSummary:  sec.ErrorSummary,
				SortOrder:     int32(sec.SortOrder),
			}); err != nil {
				return fmt.Errorf("insert section: %w", err)
			}
			for _, item := range sec.Items {
				itemID := newUUID()
				if err := q.InsertItem(ctx, sqlcgen.InsertItemParams{
					ID:             itemID,
					VersionID:      norm.GenerationID,
					SectionID:      sectionID,
					ClientItemKey:  item.ClientItemKey,
					Title:          item.Title,
					Summary:        item.Summary,
					DetailMarkdown: item.DetailMarkdown,
					PublishedAt:    item.PublishedAt,
					EventKey:       item.EventKey,
					FollowRunID:    item.FollowRunID,
					Importance:     int32(item.Importance),
					SortOrder:      int32(item.SortOrder),
				}); err != nil {
					return fmt.Errorf("insert item: %w", err)
				}
				for _, src := range item.Sources {
					if err := q.InsertSource(ctx, sqlcgen.InsertSourceParams{
						ID:            newUUID(),
						ItemID:        itemID,
						SourceKey:     src.SourceKey,
						Title:         src.Title,
						Url:           src.URL,
						NormalizedUrl: src.NormalizedURL,
						SiteName:      src.SiteName,
						PublishedAt:   src.PublishedAt,
						Provider:      src.Provider,
						SortOrder:     int32(src.SortOrder),
					}); err != nil {
						return fmt.Errorf("insert source: %w", err)
					}
				}
			}
		}
		result = model.UploadResult{
			EditionDate:   norm.EditionDate,
			GenerationID:  norm.GenerationID,
			Status:        initialStatus,
			ContentStatus: norm.ContentStatus,
			Created:       true,
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	return result, nil
}

// PublishEdition atomically points the edition date at the requested version.
func (s *Store) PublishEdition(ctx context.Context, editionDate, generationID string) (model.PublishResult, error) {
	var result model.PublishResult
	err := s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		if err := advisoryLock(ctx, tx, "edition:"+editionDate); err != nil {
			return err
		}
		edition, err := q.GetEditionByDateForUpdate(ctx, editionDate)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock edition: %w", err)
		}
		version, err := q.GetVersionByGenerationIDForUpdate(ctx, generationID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock version: %w", err)
		}
		if version.EditionID != edition.ID {
			return ErrNotFound
		}
		if edition.CurrentVersionID == generationID && version.Status == model.VersionPublished {
			result = model.PublishResult{
				EditionDate:    editionDate,
				GenerationID:   generationID,
				Status:         model.VersionPublished,
				ContentStatus:  version.ContentStatus,
				AlreadyCurrent: true,
			}
			return nil
		}
		if err := q.SetVersionPublished(ctx, generationID); err != nil {
			return fmt.Errorf("mark version published: %w", err)
		}
		if err := q.SetEditionCurrentVersion(ctx, sqlcgen.SetEditionCurrentVersionParams{
			GenerationID: &generationID,
			EditionID:    edition.ID,
		}); err != nil {
			return fmt.Errorf("set current version: %w", err)
		}
		result = model.PublishResult{
			EditionDate:    editionDate,
			GenerationID:   generationID,
			Status:         model.VersionPublished,
			ContentStatus:  version.ContentStatus,
			AlreadyCurrent: false,
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	return result, nil
}

func (s *Store) ListPublishedEditions(ctx context.Context, limit, offset int) ([]model.EditionSummary, int, error) {
	total, err := s.q.CountPublishedEditions(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count editions: %w", err)
	}
	rows, err := s.q.ListPublishedEditionSummaries(ctx, sqlcgen.ListPublishedEditionSummariesParams{
		LimitCount:  int32(limit),
		OffsetCount: int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list editions: %w", err)
	}
	items := make([]model.EditionSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, editionSummaryFromListRow(row))
	}
	return items, int(total), nil
}

func editionSummaryFromListRow(row sqlcgen.ListPublishedEditionSummariesRow) model.EditionSummary {
	return model.EditionSummary{
		EditionDate:   row.EditionDate,
		GenerationID:  row.GenerationID,
		Status:        row.Status,
		ContentStatus: row.ContentStatus,
		SchemaVersion: int(row.SchemaVersion),
		PublishedAt:   row.PublishedAt,
		CreatedAt:     row.CreatedAt,
		LeadTitle:     row.LeadTitle,
		LeadSummary:   row.LeadSummary,
		ItemCount:     int(row.ItemCount),
		AICount:       int(row.AiCount),
		ACGCount:      int(row.AcgCount),
		FollowCount:   int(row.FollowCount),
		SourceCount:   int(row.SourceCount),
		IssueNumber:   int(row.IssueNumber),
	}
}

func editionSummaryFromDateRow(row sqlcgen.GetPublishedEditionSummaryByDateRow) model.EditionSummary {
	return model.EditionSummary{
		EditionDate:   row.EditionDate,
		GenerationID:  row.GenerationID,
		Status:        row.Status,
		ContentStatus: row.ContentStatus,
		SchemaVersion: int(row.SchemaVersion),
		PublishedAt:   row.PublishedAt,
		CreatedAt:     row.CreatedAt,
		LeadTitle:     row.LeadTitle,
		LeadSummary:   row.LeadSummary,
		ItemCount:     int(row.ItemCount),
		AICount:       int(row.AiCount),
		ACGCount:      int(row.AcgCount),
		FollowCount:   int(row.FollowCount),
		SourceCount:   int(row.SourceCount),
		IssueNumber:   int(row.IssueNumber),
	}
}

// GetPublishedEdition returns the current published version for an edition date.
func (s *Store) GetPublishedEdition(ctx context.Context, editionDate string) (model.EditionDetail, error) {
	var detail model.EditionDetail
	summary, err := s.q.GetPublishedEditionSummaryByDate(ctx, editionDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return detail, ErrNotFound
	}
	if err != nil {
		return detail, fmt.Errorf("load edition: %w", err)
	}
	detail.EditionSummary = editionSummaryFromDateRow(summary)

	sections, err := s.q.ListSectionsByVersion(ctx, summary.GenerationID)
	if err != nil {
		return detail, fmt.Errorf("list sections: %w", err)
	}
	items, err := s.q.ListItemsByVersion(ctx, summary.GenerationID)
	if err != nil {
		return detail, fmt.Errorf("list items: %w", err)
	}
	sources, err := s.q.ListSourcesByVersion(ctx, summary.GenerationID)
	if err != nil {
		return detail, fmt.Errorf("list sources: %w", err)
	}

	itemsBySection := map[string][]model.Item{}
	for _, it := range items {
		sourcesForItem := []model.Source{}
		itemsBySection[it.SectionID] = append(itemsBySection[it.SectionID], model.Item{
			ID:             it.ID,
			ClientItemKey:  it.ClientItemKey,
			Title:          it.Title,
			Summary:        it.Summary,
			DetailMarkdown: it.DetailMarkdown,
			PublishedAt:    it.PublishedAt,
			EventKey:       it.EventKey,
			FollowRunID:    it.FollowRunID,
			Importance:     int(it.Importance),
			SortOrder:      int(it.SortOrder),
			Sources:        sourcesForItem,
		})
	}
	sourcesByItem := map[string][]model.Source{}
	for _, src := range sources {
		sourcesByItem[src.ItemID] = append(sourcesByItem[src.ItemID], model.Source{
			ID:            src.ID,
			SourceKey:     src.SourceKey,
			Title:         src.Title,
			URL:           src.Url,
			NormalizedURL: src.NormalizedUrl,
			SiteName:      src.SiteName,
			PublishedAt:   src.PublishedAt,
			Provider:      src.Provider,
		})
	}
	sectionList := make([]model.Section, 0, len(sections))
	for _, sec := range sections {
		secItems := itemsBySection[sec.ID]
		if secItems == nil {
			secItems = []model.Item{}
		}
		for i := range secItems {
			if srcs, ok := sourcesByItem[secItems[i].ID]; ok {
				secItems[i].Sources = srcs
			}
		}
		sectionList = append(sectionList, model.Section{
			ID:            sec.ID,
			Kind:          sec.Kind,
			Status:        sec.Status,
			BriefMarkdown: sec.BriefMarkdown,
			ErrorSummary:  sec.ErrorSummary,
			SortOrder:     int(sec.SortOrder),
			Items:         secItems,
		})
	}
	detail.Sections = sectionList
	return detail, nil
}

func escapeLike(v string) string {
	v = strings.ReplaceAll(v, "\\", "\\\\")
	v = strings.ReplaceAll(v, "%", "\\%")
	v = strings.ReplaceAll(v, "_", "\\_")
	return v
}

func (s *Store) SearchPublishedItems(ctx context.Context, query string, limit int) ([]model.SearchResult, error) {
	rows, err := s.q.SearchPublishedItems(ctx, sqlcgen.SearchPublishedItemsParams{
		SearchPattern: "%" + escapeLike(query) + "%",
		SearchLimit:   int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search published items: %w", err)
	}
	out := make([]model.SearchResult, 0, len(rows))
	for _, row := range rows {
		out = append(out, model.SearchResult{
			ID:          row.ID,
			VersionID:   row.VersionID,
			EditionDate: row.EditionDate,
			SectionKind: row.SectionKind,
			Title:       row.Title,
			Summary:     row.Summary,
			Importance:  int(row.Importance),
			SourceCount: int(row.SourceCount),
		})
	}
	return out, nil
}

// GetItemForFollowUpCreation validates that an item belongs to a published version.
func (s *Store) getItemForFollowUpCreation(ctx context.Context, q *sqlcgen.Queries, itemID, versionID string) (sqlcgen.GetItemForFollowUpCreationRow, error) {
	row, err := q.GetItemForFollowUpCreation(ctx, sqlcgen.GetItemForFollowUpCreationParams{ItemID: itemID, VersionID: versionID})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, &ValidationError{Code: "invalid_anchor", Message: "划词指向的事件或新闻版本不存在"}
	}
	return row, err
}

func mapItemSources(rows []sqlcgen.ListSourcesByItemIDRow) []model.Source {
	out := make([]model.Source, 0, len(rows))
	for _, src := range rows {
		out = append(out, model.Source{
			ID:            src.ID,
			SourceKey:     src.SourceKey,
			Title:         src.Title,
			URL:           src.Url,
			NormalizedURL: src.NormalizedUrl,
			SiteName:      src.SiteName,
			PublishedAt:   src.PublishedAt,
			Provider:      src.Provider,
		})
	}
	return out
}

func mapItemFromKeyRow(row sqlcgen.GetItemInVersionByKeyRow) model.Item {
	return model.Item{
		ID:             row.ID,
		ClientItemKey:  row.ClientItemKey,
		Title:          row.Title,
		Summary:        row.Summary,
		DetailMarkdown: row.DetailMarkdown,
		PublishedAt:    row.PublishedAt,
		EventKey:       row.EventKey,
		FollowRunID:    row.FollowRunID,
		Importance:     int(row.Importance),
		SortOrder:      int(row.SortOrder),
		Sources:        []model.Source{},
	}
}
