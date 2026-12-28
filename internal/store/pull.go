package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store/sqlc"
	"github.com/great-magician-01/front-line/internal/validation"
)

// PullFollowRuns materializes due runs and returns pending work using at-least-once delivery.
func (s *Store) PullFollowRuns(ctx context.Context, editionDate string, limit int) ([]model.FollowTask, error) {
	tasks := []model.FollowTask{}
	err := s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		var userID string
		err := tx.QueryRow(ctx, "SELECT id::text FROM users ORDER BY created_at, id LIMIT 1").Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("load primary user: %w", err)
		}
		if err := advisoryLock(ctx, tx, "follow-pull:"+userID); err != nil {
			return err
		}
		candidates, err := q.ListFollowUpPullCandidates(ctx, sqlcgen.ListFollowUpPullCandidatesParams{
			EditionDate: editionDate,
			UserID:      userID,
		})
		if err != nil {
			return fmt.Errorf("list pull candidates: %w", err)
		}
		for _, c := range candidates {
			if c.PendingRunID != "" {
				continue
			}
			switch c.Mode {
			case model.FollowOnce:
				if c.LatestRunID == "" {
					if _, err := q.CreatePendingFollowUpRun(ctx, sqlcgen.CreatePendingFollowUpRunParams{
						ID:                newUUID(),
						FollowUpID:        c.FollowUpID,
						UserID:            userID,
						Mode:              c.Mode,
						TargetEditionDate: editionDate,
						AttemptNumber:     1,
					}); err != nil {
						return fmt.Errorf("materialize once run: %w", err)
					}
					continue
				}
				if c.LatestRunStatus == model.RunFailed && c.RetryRequested {
					if _, err := q.CreatePendingFollowUpRun(ctx, sqlcgen.CreatePendingFollowUpRunParams{
						ID:                newUUID(),
						FollowUpID:        c.FollowUpID,
						UserID:            userID,
						Mode:              c.Mode,
						TargetEditionDate: editionDate,
						AttemptNumber:     c.MaxAttemptNumber + 1,
					}); err != nil {
						return fmt.Errorf("materialize retried once run: %w", err)
					}
					if err := q.ClearFollowUpRetryRequested(ctx, c.FollowUpID); err != nil {
						return fmt.Errorf("clear retry flag: %w", err)
					}
				}
			case model.FollowContinuous:
				if c.DailyRunID != "" {
					continue
				}
				if _, err := q.CreatePendingFollowUpRun(ctx, sqlcgen.CreatePendingFollowUpRunParams{
					ID:                newUUID(),
					FollowUpID:        c.FollowUpID,
					UserID:            userID,
					Mode:              c.Mode,
					TargetEditionDate: editionDate,
					AttemptNumber:     1,
				}); err != nil {
					return fmt.Errorf("materialize continuous run: %w", err)
				}
			}
		}

		runs, err := q.ListPendingRunsForPull(ctx, sqlcgen.ListPendingRunsForPullParams{
			UserID:     userID,
			LimitCount: int32(limit),
		})
		if err != nil {
			return fmt.Errorf("list pending runs: %w", err)
		}
		pulledAt := time.Now().UTC()
		for _, run := range runs {
			if err := q.MarkRunPulled(ctx, run.FollowRunID); err != nil {
				return fmt.Errorf("mark run pulled: %w", err)
			}
			historyRows, err := q.ListRunHistoryForFollowUp(ctx, sqlcgen.ListRunHistoryForFollowUpParams{
				FollowUpID:   run.FollowUpID,
				ExcludeRunID: run.FollowRunID,
			})
			if err != nil {
				return fmt.Errorf("load follow-up history: %w", err)
			}
			history := make([]string, 0, len(historyRows))
			for i := len(historyRows) - 1; i >= 0; i-- {
				h := historyRows[i]
				entry := h.TargetEditionDate + "："
				if h.Status == model.RunCompleted {
					title := strings.TrimSpace(h.ResultTitle)
					if title == "" {
						title = "发现新进展"
					}
					entry += "有新进展，结果「" + validation.TruncateRunes(title, 120) + "」"
				} else {
					entry += "已检查，无实质新进展"
				}
				history = append(history, entry)
			}
			tasks = append(tasks, model.FollowTask{
				FollowRunID:       run.FollowRunID,
				FollowUpID:        run.FollowUpID,
				Mode:              run.Mode,
				TargetEditionDate: run.TargetEditionDate,
				SelectedText:      run.SelectedText,
				Prefix:            run.Prefix,
				Suffix:            run.Suffix,
				Note:              run.Note,
				SourceEditionDate: run.SourceEditionDate,
				SourceItemTitle:   run.SourceItemTitle,
				History:           history,
				Status:            model.RunPending,
				AckStatus:         "queued",
				AttemptNumber:     int(run.AttemptNumber),
				PulledAt:          pulledAt,
				UpdatedAt:         pulledAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

type AckInput struct {
	FollowRunID   string
	GenerationID  string
	EditionDate   string
	Status        string
	ResultItemKey string
	ErrorSummary  string
}

type AckResult struct {
	Status    string
	Duplicate bool
}

// AckFollowRun confirms a follow-up run. Completed acknowledgements require a
// published version containing the referenced follow-up item.
func (s *Store) AckFollowRun(ctx context.Context, in AckInput) (AckResult, error) {
	var result AckResult
	err := s.withTx(ctx, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		run, err := q.GetRunByIDForUpdate(ctx, in.FollowRunID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock run: %w", err)
		}
		fu, err := q.GetFollowUpForUpdate(ctx, sqlcgen.GetFollowUpForUpdateParams{ID: run.FollowUpID, UserID: run.UserID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock follow-up: %w", err)
		}

		if run.Status != model.RunPending {
			if run.Status != in.Status {
				return &ConflictError{Message: "执行记录已经以其他状态结束"}
			}
			if run.Status == model.RunCompleted {
				if run.ResultGenerationID != in.GenerationID || run.ResultItemKey != in.ResultItemKey {
					return &ConflictError{Message: "执行记录已确认的结果与当前请求不一致"}
				}
			}
			result = AckResult{Status: run.Status, Duplicate: true}
			return nil
		}

		switch in.Status {
		case model.RunCompleted:
			if in.ResultItemKey == "" || in.GenerationID == "" {
				return &ValidationError{Code: "invalid_result_reference", Message: "completed 必须提供有效的结果版本与事件键"}
			}
			version, err := q.GetVersionWithEditionDate(ctx, in.GenerationID)
			if errors.Is(err, pgx.ErrNoRows) {
				return &ValidationError{Code: "invalid_result_reference", Message: "结果版本不存在"}
			}
			if err != nil {
				return fmt.Errorf("load result version: %w", err)
			}
			if version.EditionDate != in.EditionDate {
				return &ValidationError{Code: "invalid_result_reference", Message: "结果日期与新闻版本不一致"}
			}
			if version.Status != model.VersionPublished {
				return &ValidationError{Code: "result_not_published", Message: "结果版本尚未发布，不能确认完成"}
			}
			item, err := q.GetItemInVersionByKey(ctx, sqlcgen.GetItemInVersionByKeyParams{
				VersionID:     in.GenerationID,
				ClientItemKey: in.ResultItemKey,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return &ValidationError{Code: "invalid_result_reference", Message: "结果事件不存在于指定版本"}
			}
			if err != nil {
				return fmt.Errorf("load result item: %w", err)
			}
			if item.SectionKind != model.SectionFollow || item.FollowRunID != run.ID {
				return &ValidationError{Code: "invalid_result_reference", Message: "结果事件不是该关注任务的追踪结果"}
			}
			resultKey, resultGen := in.ResultItemKey, in.GenerationID
			if err := q.CompleteFollowUpRun(ctx, sqlcgen.CompleteFollowUpRunParams{
				ResultItemKey:      &resultKey,
				ResultGenerationID: &resultGen,
				ID:                 run.ID,
			}); err != nil {
				return fmt.Errorf("complete run: %w", err)
			}
			if fu.Mode == model.FollowOnce {
				if err := q.CompleteOnceFollowUp(ctx, fu.ID); err != nil {
					return fmt.Errorf("complete once follow-up: %w", err)
				}
			} else {
				if err := q.MarkFollowUpChecked(ctx, fu.ID); err != nil {
					return fmt.Errorf("mark follow-up checked: %w", err)
				}
			}
		case model.RunNoUpdate:
			if err := q.FinishFollowUpRunWithoutResult(ctx, sqlcgen.FinishFollowUpRunWithoutResultParams{
				Status:    model.RunNoUpdate,
				LastError: "",
				ID:        run.ID,
			}); err != nil {
				return fmt.Errorf("finish run without update: %w", err)
			}
			if fu.Mode == model.FollowOnce {
				if err := q.CompleteOnceFollowUp(ctx, fu.ID); err != nil {
					return fmt.Errorf("complete once follow-up: %w", err)
				}
			} else {
				if err := q.MarkFollowUpChecked(ctx, fu.ID); err != nil {
					return fmt.Errorf("mark follow-up checked: %w", err)
				}
			}
		case model.RunFailed:
			errSummary := normalizeErrorSummary(in.ErrorSummary, "关注任务执行失败")
			if err := q.FinishFollowUpRunWithoutResult(ctx, sqlcgen.FinishFollowUpRunWithoutResultParams{
				Status:    model.RunFailed,
				LastError: errSummary,
				ID:        run.ID,
			}); err != nil {
				return fmt.Errorf("fail run: %w", err)
			}
			if err := q.MarkFollowUpChecked(ctx, fu.ID); err != nil {
				return fmt.Errorf("mark follow-up checked: %w", err)
			}
		default:
			return &ValidationError{Code: "invalid_request", Message: "不支持的确认状态"}
		}
		result = AckResult{Status: in.Status, Duplicate: false}
		return nil
	})
	if err != nil {
		return result, err
	}
	return result, nil
}
