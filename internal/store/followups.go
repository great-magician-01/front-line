package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store/sqlc"
)

type CreateFollowUpInput struct {
	UserID            string
	DocumentVersionID string
	ItemID            string
	SelectedText      string
	Prefix            string
	Suffix            string
	StartOffset       int
	EndOffset         int
	Note              string
	Mode              string
	ClientRequestID   string
}

func sameFollowUpPayload(existing sqlcgen.GetFollowUpByClientRequestIDRow, in CreateFollowUpInput) bool {
	return existing.DocumentVersionID == in.DocumentVersionID &&
		existing.ItemID == in.ItemID &&
		existing.SelectedText == in.SelectedText &&
		existing.Prefix == in.Prefix &&
		existing.Suffix == in.Suffix &&
		int(existing.StartOffset) == in.StartOffset &&
		int(existing.EndOffset) == in.EndOffset &&
		existing.Note == in.Note &&
		existing.Mode == in.Mode
}

// CreateFollowUp creates a user intent, deduplicating on user_id + client_request_id.
func (s *Store) CreateFollowUp(ctx context.Context, in CreateFollowUpInput) (string, bool, error) {
	var id string
	var created bool
	err := s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		existing, err := q.GetFollowUpByClientRequestID(ctx, sqlcgen.GetFollowUpByClientRequestIDParams{
			UserID:          in.UserID,
			ClientRequestID: in.ClientRequestID,
		})
		switch {
		case err == nil:
			if !sameFollowUpPayload(existing, in) {
				return ErrIdempotencyConflict
			}
			id, created = existing.ID, false
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("lookup follow-up request: %w", err)
		}

		item, err := s.getItemForFollowUpCreation(ctx, q, in.ItemID, in.DocumentVersionID)
		if err != nil {
			return err
		}
		if item.VersionStatus != model.VersionPublished {
			return &ValidationError{Code: "invalid_anchor", Message: "只能对已发布的新闻内容添加关注"}
		}
		status := model.FollowPending
		if in.Mode == model.FollowContinuous {
			status = model.FollowActive
		}
		newID := newUUID()
		inserted, err := q.CreateFollowUpIfAbsent(ctx, sqlcgen.CreateFollowUpIfAbsentParams{
			ID:                newID,
			UserID:            in.UserID,
			DocumentVersionID: in.DocumentVersionID,
			ItemID:            in.ItemID,
			SelectedText:      in.SelectedText,
			Prefix:            in.Prefix,
			Suffix:            in.Suffix,
			StartOffset:       int32(in.StartOffset),
			EndOffset:         int32(in.EndOffset),
			Note:              in.Note,
			Mode:              in.Mode,
			Status:            status,
			ClientRequestID:   in.ClientRequestID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			existing, lookupErr := q.GetFollowUpByClientRequestID(ctx, sqlcgen.GetFollowUpByClientRequestIDParams{
				UserID:          in.UserID,
				ClientRequestID: in.ClientRequestID,
			})
			if lookupErr != nil {
				return fmt.Errorf("lookup concurrent follow-up request: %w", lookupErr)
			}
			if !sameFollowUpPayload(existing, in) {
				return ErrIdempotencyConflict
			}
			id, created = existing.ID, false
			return nil
		}
		if err != nil {
			return fmt.Errorf("create follow-up: %w", err)
		}
		id, created = inserted, true
		return nil
	})
	if err != nil {
		return "", false, err
	}
	return id, created, nil
}

func buildLatestRun(id, targetDate, status, resultKey, resultGen, resultItemID, resultTitle string, attempt int, lastError string, completedAt *time.Time) *model.LatestRun {
	if id == "" {
		return nil
	}
	return &model.LatestRun{
		ID:                 id,
		TargetEditionDate:  targetDate,
		Status:             status,
		ResultItemKey:      resultKey,
		ResultGenerationID: resultGen,
		ResultItemID:       resultItemID,
		ResultTitle:        resultTitle,
		AttemptNumber:      attempt,
		LastError:          lastError,
		CompletedAt:        completedAt,
	}
}

func followUpSummaryFromListRow(row sqlcgen.ListFollowUpsForUserRow) model.FollowUpSummary {
	return model.FollowUpSummary{
		ID:                row.ID,
		DocumentVersionID: row.DocumentVersionID,
		ItemID:            row.ItemID,
		ItemTitle:         row.ItemTitle,
		EditionDate:       row.EditionDate,
		SelectedText:      row.SelectedText,
		Prefix:            row.Prefix,
		Suffix:            row.Suffix,
		StartOffset:       int(row.StartOffset),
		EndOffset:         int(row.EndOffset),
		Note:              row.Note,
		Mode:              row.Mode,
		Status:            row.Status,
		ClientRequestID:   row.ClientRequestID,
		RetryRequested:    row.RetryRequested,
		LastCheckedAt:     row.LastCheckedAt,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		RunCount:          int(row.RunCount),
		ResultCount:       int(row.ResultCount),
		LatestRun: buildLatestRun(
			row.LatestRunID, row.LatestTargetEditionDate, row.LatestRunStatus,
			row.LatestResultItemKey, row.LatestResultGenerationID, row.LatestResultItemID,
			row.LatestResultTitle, int(row.LatestAttemptNumber), row.LatestError, row.LatestCompletedAt,
		),
	}
}

func followUpSummaryFromGetRow(row sqlcgen.GetFollowUpSummaryForUserRow) model.FollowUpSummary {
	return model.FollowUpSummary{
		ID:                row.ID,
		DocumentVersionID: row.DocumentVersionID,
		ItemID:            row.ItemID,
		ItemTitle:         row.ItemTitle,
		EditionDate:       row.EditionDate,
		SelectedText:      row.SelectedText,
		Prefix:            row.Prefix,
		Suffix:            row.Suffix,
		StartOffset:       int(row.StartOffset),
		EndOffset:         int(row.EndOffset),
		Note:              row.Note,
		Mode:              row.Mode,
		Status:            row.Status,
		ClientRequestID:   row.ClientRequestID,
		RetryRequested:    row.RetryRequested,
		LastCheckedAt:     row.LastCheckedAt,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
		RunCount:          int(row.RunCount),
		ResultCount:       int(row.ResultCount),
		LatestRun: buildLatestRun(
			row.LatestRunID, row.LatestTargetEditionDate, row.LatestRunStatus,
			row.LatestResultItemKey, row.LatestResultGenerationID, row.LatestResultItemID,
			row.LatestResultTitle, int(row.LatestAttemptNumber), row.LatestError, row.LatestCompletedAt,
		),
	}
}

// ListFollowUps returns follow-up summaries and inbox statistics for today's local day.
func (s *Store) ListFollowUps(ctx context.Context, userID string, limit, offset int, now time.Time, loc *time.Location) (model.FollowUpList, error) {
	var out model.FollowUpList
	out.Items = []model.FollowUpSummary{}
	rows, err := s.q.ListFollowUpsForUser(ctx, sqlcgen.ListFollowUpsForUserParams{UserID: userID, LimitCount: int32(limit), OffsetCount: int32(offset)})
	if err != nil {
		return out, fmt.Errorf("list follow-ups: %w", err)
	}
	for _, row := range rows {
		out.Items = append(out.Items, followUpSummaryFromListRow(row))
	}
	localNow := now.In(loc)
	dayStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.AddDate(0, 0, 1)
	stats, err := s.q.GetFollowUpStats(ctx, sqlcgen.GetFollowUpStatsParams{
		UserID:   userID,
		DayStart: dayStart,
		DayEnd:   dayEnd,
	})
	if err != nil {
		return out, fmt.Errorf("load follow-up stats: %w", err)
	}
	out.Stats = model.FollowUpStats{
		Total:            int(stats.Total),
		ContinuousActive: int(stats.ContinuousActive),
		OncePending:      int(stats.OncePending),
		TodayUpdates:     int(stats.TodayUpdates),
		FailedOnce:       int(stats.FailedOnce),
	}
	return out, nil
}

func (s *Store) GetFollowUpSummary(ctx context.Context, userID, id string) (model.FollowUpSummary, error) {
	row, err := s.q.GetFollowUpSummaryForUser(ctx, sqlcgen.GetFollowUpSummaryForUserParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.FollowUpSummary{}, ErrNotFound
	}
	if err != nil {
		return model.FollowUpSummary{}, fmt.Errorf("get follow-up: %w", err)
	}
	return followUpSummaryFromGetRow(row), nil
}

func (s *Store) GetFollowUpDetail(ctx context.Context, userID, id string) (model.FollowUpDetail, error) {
	summary, err := s.GetFollowUpSummary(ctx, userID, id)
	if err != nil {
		return model.FollowUpDetail{}, err
	}
	runRows, err := s.q.ListRunsByFollowUp(ctx, id)
	if err != nil {
		return model.FollowUpDetail{}, fmt.Errorf("list follow-up runs: %w", err)
	}
	runs := make([]model.FollowRun, 0, len(runRows))
	for _, rr := range runRows {
		run := model.FollowRun{
			ID:                 rr.ID,
			FollowUpID:         rr.FollowUpID,
			Mode:               rr.Mode,
			TargetEditionDate:  rr.TargetEditionDate,
			Status:             rr.Status,
			ResultItemKey:      rr.ResultItemKey,
			ResultGenerationID: rr.ResultGenerationID,
			AttemptNumber:      int(rr.AttemptNumber),
			LastError:          rr.LastError,
			PullCount:          int(rr.PullCount),
			LastPulledAt:       rr.LastPulledAt,
			CreatedAt:          rr.CreatedAt,
			StartedAt:          rr.StartedAt,
			CompletedAt:        rr.CompletedAt,
		}
		if rr.Status == model.RunCompleted && rr.ResultGenerationID != "" && rr.ResultItemKey != "" {
			itemRow, itemErr := s.q.GetItemInVersionByKey(ctx, sqlcgen.GetItemInVersionByKeyParams{
				VersionID:     rr.ResultGenerationID,
				ClientItemKey: rr.ResultItemKey,
			})
			if itemErr == nil {
				item := mapItemFromKeyRow(itemRow)
				sourceRows, srcErr := s.q.ListSourcesByItemID(ctx, item.ID)
				if srcErr != nil {
					return model.FollowUpDetail{}, fmt.Errorf("load result sources: %w", srcErr)
				}
				item.Sources = mapItemSources(sourceRows)
				run.ResultItem = &item
			} else if !errors.Is(itemErr, pgx.ErrNoRows) {
				return model.FollowUpDetail{}, fmt.Errorf("load result item: %w", itemErr)
			}
		}
		runs = append(runs, run)
	}
	return model.FollowUpDetail{FollowUp: summary, Runs: runs}, nil
}

// UpdateFollowUp applies an explicit state command with idempotent no-ops for repeated commands.
func (s *Store) UpdateFollowUp(ctx context.Context, userID, id, action, note string) error {
	return s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		fu, err := q.GetFollowUpForUpdate(ctx, sqlcgen.GetFollowUpForUpdateParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock follow-up: %w", err)
		}
		switch action {
		case model.ActionUpdateNote:
			if fu.Status == model.FollowCompleted || fu.Status == model.FollowCancelled {
				return &ConflictError{Message: "已结束的关注不能修改备注"}
			}
			if fu.Note == note {
				return nil
			}
			return q.UpdateFollowUpNote(ctx, sqlcgen.UpdateFollowUpNoteParams{Note: note, ID: fu.ID, UserID: userID})
		case model.ActionPause:
			if fu.Mode != model.FollowContinuous {
				return &ConflictError{Message: "一次性关注不支持暂停"}
			}
			if fu.Status == model.FollowPaused {
				return nil
			}
			if fu.Status != model.FollowActive {
				return &ConflictError{Message: "当前状态不能暂停"}
			}
			return q.UpdateFollowUpStatus(ctx, sqlcgen.UpdateFollowUpStatusParams{Status: model.FollowPaused, ID: fu.ID, UserID: userID})
		case model.ActionResume:
			if fu.Mode != model.FollowContinuous {
				return &ConflictError{Message: "一次性关注不支持恢复"}
			}
			if fu.Status == model.FollowActive {
				return nil
			}
			if fu.Status != model.FollowPaused {
				return &ConflictError{Message: "当前状态不能恢复"}
			}
			return q.UpdateFollowUpStatus(ctx, sqlcgen.UpdateFollowUpStatusParams{Status: model.FollowActive, ID: fu.ID, UserID: userID})
		case model.ActionCancel:
			if fu.Status == model.FollowCancelled {
				return nil
			}
			if fu.Status == model.FollowCompleted {
				return &ConflictError{Message: "已完成的关注不能取消"}
			}
			if fu.Mode == model.FollowOnce && fu.Status != model.FollowPending {
				return &ConflictError{Message: "当前状态不能取消"}
			}
			if fu.Mode == model.FollowContinuous && fu.Status != model.FollowActive && fu.Status != model.FollowPaused {
				return &ConflictError{Message: "当前状态不能取消"}
			}
			return q.UpdateFollowUpStatus(ctx, sqlcgen.UpdateFollowUpStatusParams{Status: model.FollowCancelled, ID: fu.ID, UserID: userID})
		default:
			return &ConflictError{Message: "不支持的关注操作"}
		}
	})
}

// RetryFollowUp makes a failed one-time follow-up eligible for the next pull.
// Repeated retries converge without creating extra runs.
func (s *Store) RetryFollowUp(ctx context.Context, userID, id string) error {
	return s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		fu, err := q.GetFollowUpForUpdate(ctx, sqlcgen.GetFollowUpForUpdateParams{ID: id, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock follow-up: %w", err)
		}
		if fu.Mode != model.FollowOnce {
			return &ConflictError{Message: "只有一次性关注支持失败重试"}
		}
		if fu.Status != model.FollowPending {
			return &ConflictError{Message: "该关注已结束，无法重试"}
		}
		latest, err := q.GetLatestRunForFollowUp(ctx, fu.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &ConflictError{Message: "尚无失败执行记录可重试"}
		}
		if err != nil {
			return fmt.Errorf("load latest run: %w", err)
		}
		switch latest.Status {
		case model.RunFailed:
			if fu.RetryRequested {
				return nil
			}
			return q.SetFollowUpRetryRequested(ctx, sqlcgen.SetFollowUpRetryRequestedParams{ID: fu.ID, UserID: userID})
		case model.RunPending:
			return &ConflictError{Message: "关注任务正在等待执行，无需重复重试"}
		default:
			return &ConflictError{Message: "当前没有可重试的失败任务"}
		}
	})
}
