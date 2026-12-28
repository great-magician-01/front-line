-- name: CreateFollowUpIfAbsent :one
INSERT INTO follow_ups (
    id, user_id, document_version_id, item_id, selected_text, prefix, suffix,
    start_offset, end_offset, note, mode, status, client_request_id
)
VALUES (
    sqlc.arg(id)::uuid, sqlc.arg(user_id)::uuid, sqlc.arg(document_version_id), sqlc.arg(item_id)::uuid,
    sqlc.arg(selected_text), sqlc.arg(prefix), sqlc.arg(suffix), sqlc.arg(start_offset)::int,
    sqlc.arg(end_offset)::int, sqlc.arg(note), sqlc.arg(mode), sqlc.arg(status), sqlc.arg(client_request_id)
)
ON CONFLICT (user_id, client_request_id) DO NOTHING
RETURNING id::text AS id;

-- name: GetFollowUpByClientRequestID :one
SELECT id::text AS id, user_id::text AS user_id, document_version_id, item_id::text AS item_id,
       selected_text, prefix, suffix, start_offset, end_offset, note, mode, status,
       client_request_id, retry_requested, last_checked_at, created_at, updated_at
FROM follow_ups
WHERE user_id = sqlc.arg(user_id)::uuid AND client_request_id = sqlc.arg(client_request_id);

-- name: GetFollowUpForUpdate :one
SELECT id::text AS id, user_id::text AS user_id, document_version_id, item_id::text AS item_id,
       selected_text, prefix, suffix, start_offset, end_offset, note, mode, status,
       client_request_id, retry_requested, last_checked_at, created_at, updated_at
FROM follow_ups
WHERE id = sqlc.arg(id)::uuid AND user_id = sqlc.arg(user_id)::uuid
FOR UPDATE;

-- name: ListFollowUpsForUser :many
SELECT f.id::text AS id, f.user_id::text AS user_id, f.document_version_id, f.item_id::text AS item_id,
       f.selected_text, f.prefix, f.suffix, f.start_offset, f.end_offset, f.note, f.mode, f.status,
       f.client_request_id, f.retry_requested, f.last_checked_at, f.created_at, f.updated_at,
       i.title AS item_title, to_char(e.edition_date, 'YYYY-MM-DD') AS edition_date,
       v.status AS document_status,
       (SELECT count(*) FROM follow_up_runs r WHERE r.follow_up_id = f.id)::int AS run_count,
       (SELECT count(*) FROM follow_up_runs r WHERE r.follow_up_id = f.id AND r.status = 'completed')::int AS result_count,
       COALESCE(lr.id::text, '')::text AS latest_run_id,
       COALESCE(to_char(lr.target_edition_date, 'YYYY-MM-DD'), '')::text AS latest_target_edition_date,
       COALESCE(lr.status, '') AS latest_run_status,
       COALESCE(lr.result_item_key, '') AS latest_result_item_key,
       COALESCE(lr.result_generation_id, '') AS latest_result_generation_id,
       COALESCE(lr.attempt_number, 0)::int AS latest_attempt_number,
       COALESCE(lr.last_error, '') AS latest_error,
       lr.completed_at AS latest_completed_at,
       COALESCE(ri.title, '') AS latest_result_title,
       COALESCE(ri.id::text, '')::text AS latest_result_item_id
FROM follow_ups f
JOIN edition_items i ON i.id = f.item_id
JOIN edition_versions v ON v.generation_id = f.document_version_id
JOIN editions e ON e.id = v.edition_id
LEFT JOIN LATERAL (
    SELECT id, target_edition_date, status, result_item_key, result_generation_id,
           attempt_number, last_error, completed_at
    FROM follow_up_runs r
    WHERE r.follow_up_id = f.id
    ORDER BY r.created_at DESC, r.id DESC
    LIMIT 1
) lr ON true
LEFT JOIN edition_items ri ON ri.version_id = lr.result_generation_id AND ri.client_item_key = lr.result_item_key
WHERE f.user_id = sqlc.arg(user_id)::uuid
ORDER BY f.created_at DESC, f.id DESC
LIMIT sqlc.arg(limit_count)::int OFFSET sqlc.arg(offset_count)::int;

-- name: GetFollowUpSummaryForUser :one
SELECT f.id::text AS id, f.user_id::text AS user_id, f.document_version_id, f.item_id::text AS item_id,
       f.selected_text, f.prefix, f.suffix, f.start_offset, f.end_offset, f.note, f.mode, f.status,
       f.client_request_id, f.retry_requested, f.last_checked_at, f.created_at, f.updated_at,
       i.title AS item_title, to_char(e.edition_date, 'YYYY-MM-DD') AS edition_date,
       v.status AS document_status,
       (SELECT count(*) FROM follow_up_runs r WHERE r.follow_up_id = f.id)::int AS run_count,
       (SELECT count(*) FROM follow_up_runs r WHERE r.follow_up_id = f.id AND r.status = 'completed')::int AS result_count,
       COALESCE(lr.id::text, '')::text AS latest_run_id,
       COALESCE(to_char(lr.target_edition_date, 'YYYY-MM-DD'), '')::text AS latest_target_edition_date,
       COALESCE(lr.status, '') AS latest_run_status,
       COALESCE(lr.result_item_key, '') AS latest_result_item_key,
       COALESCE(lr.result_generation_id, '') AS latest_result_generation_id,
       COALESCE(lr.attempt_number, 0)::int AS latest_attempt_number,
       COALESCE(lr.last_error, '') AS latest_error,
       lr.completed_at AS latest_completed_at,
       COALESCE(ri.title, '') AS latest_result_title,
       COALESCE(ri.id::text, '')::text AS latest_result_item_id
FROM follow_ups f
JOIN edition_items i ON i.id = f.item_id
JOIN edition_versions v ON v.generation_id = f.document_version_id
JOIN editions e ON e.id = v.edition_id
LEFT JOIN LATERAL (
    SELECT id, target_edition_date, status, result_item_key, result_generation_id,
           attempt_number, last_error, completed_at
    FROM follow_up_runs r
    WHERE r.follow_up_id = f.id
    ORDER BY r.created_at DESC, r.id DESC
    LIMIT 1
) lr ON true
LEFT JOIN edition_items ri ON ri.version_id = lr.result_generation_id AND ri.client_item_key = lr.result_item_key
WHERE f.user_id = sqlc.arg(user_id)::uuid AND f.id = sqlc.arg(id)::uuid;

-- name: GetFollowUpStats :one
SELECT
    (SELECT count(*) FROM follow_ups f0 WHERE f0.user_id = sqlc.arg(user_id)::uuid)::int AS total,
    (SELECT count(*) FROM follow_ups f1 WHERE f1.user_id = sqlc.arg(user_id)::uuid AND f1.mode = 'continuous' AND f1.status = 'active')::int AS continuous_active,
    (SELECT count(*) FROM follow_ups f2 WHERE f2.user_id = sqlc.arg(user_id)::uuid AND f2.mode = 'once' AND f2.status = 'pending'
        AND (f2.retry_requested OR COALESCE((SELECT r1.status FROM follow_up_runs r1 WHERE r1.follow_up_id = f2.id ORDER BY r1.created_at DESC, r1.id DESC LIMIT 1), '') <> 'failed'))::int AS once_pending,
    (SELECT count(*) FROM follow_up_runs r0
      WHERE r0.user_id = sqlc.arg(user_id)::uuid AND r0.status = 'completed'
        AND r0.completed_at >= sqlc.arg(day_start)::timestamptz AND r0.completed_at < sqlc.arg(day_end)::timestamptz)::int AS today_updates,
    (SELECT count(*) FROM follow_ups f3
      WHERE f3.user_id = sqlc.arg(user_id)::uuid AND f3.mode = 'once' AND f3.status = 'pending' AND f3.retry_requested = false
        AND (SELECT r1.status FROM follow_up_runs r1 WHERE r1.follow_up_id = f3.id ORDER BY r1.created_at DESC, r1.id DESC LIMIT 1) = 'failed')::int AS failed_once;

-- name: UpdateFollowUpNote :exec
UPDATE follow_ups
SET note = sqlc.arg(note), updated_at = now()
WHERE id = sqlc.arg(id)::uuid AND user_id = sqlc.arg(user_id)::uuid;

-- name: UpdateFollowUpStatus :exec
UPDATE follow_ups
SET status = sqlc.arg(status),
    retry_requested = CASE WHEN sqlc.arg(status) IN ('cancelled', 'completed') THEN false ELSE retry_requested END,
    updated_at = now()
WHERE id = sqlc.arg(id)::uuid AND user_id = sqlc.arg(user_id)::uuid;

-- name: SetFollowUpRetryRequested :exec
UPDATE follow_ups
SET retry_requested = true, updated_at = now()
WHERE id = sqlc.arg(id)::uuid AND user_id = sqlc.arg(user_id)::uuid;

-- name: ClearFollowUpRetryRequested :exec
UPDATE follow_ups
SET retry_requested = false, updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: ListRunsByFollowUp :many
SELECT id::text AS id, follow_up_id::text AS follow_up_id, user_id::text AS user_id, mode,
       to_char(target_edition_date, 'YYYY-MM-DD') AS target_edition_date, status,
       COALESCE(result_item_key, '') AS result_item_key, COALESCE(result_generation_id, '') AS result_generation_id,
       attempt_number, last_error, pull_count, last_pulled_at, created_at, started_at, completed_at, updated_at
FROM follow_up_runs
WHERE follow_up_id = sqlc.arg(follow_up_id)::uuid
ORDER BY created_at DESC, id DESC;

-- name: GetLatestRunForFollowUp :one
SELECT id::text AS id, follow_up_id::text AS follow_up_id, user_id::text AS user_id, mode,
       to_char(target_edition_date, 'YYYY-MM-DD') AS target_edition_date, status,
       COALESCE(result_item_key, '') AS result_item_key, COALESCE(result_generation_id, '') AS result_generation_id,
       attempt_number, last_error, pull_count, last_pulled_at, created_at, started_at, completed_at, updated_at
FROM follow_up_runs
WHERE follow_up_id = sqlc.arg(follow_up_id)::uuid
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: GetRunByIDForUpdate :one
SELECT id::text AS id, follow_up_id::text AS follow_up_id, user_id::text AS user_id, mode,
       to_char(target_edition_date, 'YYYY-MM-DD') AS target_edition_date, status,
       COALESCE(result_item_key, '') AS result_item_key, COALESCE(result_generation_id, '') AS result_generation_id,
       attempt_number, last_error, pull_count, last_pulled_at, created_at, started_at, completed_at, updated_at
FROM follow_up_runs
WHERE id = sqlc.arg(id)::uuid
FOR UPDATE;

-- name: CreatePendingFollowUpRun :one
INSERT INTO follow_up_runs (id, follow_up_id, user_id, mode, target_edition_date, status, attempt_number)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(follow_up_id)::uuid, sqlc.arg(user_id)::uuid, sqlc.arg(mode),
        sqlc.arg(target_edition_date)::text::date, 'pending', sqlc.arg(attempt_number)::int)
RETURNING id::text AS id;

-- name: ListFollowUpPullCandidates :many
SELECT f.id::text AS follow_up_id,
       f.user_id::text AS user_id,
       f.mode,
       f.status,
       f.retry_requested,
       COALESCE(p.id::text, '')::text AS pending_run_id,
       COALESCE(l.id::text, '')::text AS latest_run_id,
       COALESCE(l.status, '') AS latest_run_status,
       COALESCE(l.attempt_number, 0)::int AS latest_attempt_number,
       COALESCE(d.id::text, '')::text AS daily_run_id,
       COALESCE(d.status, '') AS daily_run_status,
       COALESCE((SELECT max(r.attempt_number) FROM follow_up_runs r WHERE r.follow_up_id = f.id), 0)::int AS max_attempt_number
FROM follow_ups f
LEFT JOIN LATERAL (
    SELECT id FROM follow_up_runs WHERE follow_up_id = f.id AND status = 'pending' LIMIT 1
) p ON true
LEFT JOIN LATERAL (
    SELECT id, status, attempt_number FROM follow_up_runs
    WHERE follow_up_id = f.id ORDER BY created_at DESC, id DESC LIMIT 1
) l ON true
LEFT JOIN LATERAL (
    SELECT id, status FROM follow_up_runs
    WHERE follow_up_id = f.id AND target_edition_date = sqlc.arg(edition_date)::text::date
    ORDER BY attempt_number DESC, created_at DESC LIMIT 1
) d ON true
WHERE f.user_id = sqlc.arg(user_id)::uuid
  AND ((f.mode = 'once' AND f.status = 'pending') OR (f.mode = 'continuous' AND f.status = 'active'))
ORDER BY f.created_at, f.id;

-- name: ListPendingRunsForPull :many
SELECT r.id::text AS follow_run_id,
       r.follow_up_id::text AS follow_up_id,
       f.mode,
       to_char(r.target_edition_date, 'YYYY-MM-DD') AS target_edition_date,
       f.selected_text,
       f.prefix,
       f.suffix,
       f.note,
       f.document_version_id,
       to_char(e.edition_date, 'YYYY-MM-DD') AS source_edition_date,
       i.title AS source_item_title,
       r.attempt_number,
       r.created_at,
       r.updated_at
FROM follow_up_runs r
JOIN follow_ups f ON f.id = r.follow_up_id
JOIN edition_items i ON i.id = f.item_id
JOIN edition_versions v ON v.generation_id = f.document_version_id
JOIN editions e ON e.id = v.edition_id
WHERE r.status = 'pending'
  AND f.user_id = sqlc.arg(user_id)::uuid
  AND ((f.mode = 'once' AND f.status = 'pending') OR (f.mode = 'continuous' AND f.status = 'active'))
ORDER BY r.created_at, r.id
LIMIT sqlc.arg(limit_count)::int;

-- name: MarkRunPulled :exec
UPDATE follow_up_runs
SET pull_count = pull_count + 1,
    last_pulled_at = now(),
    started_at = COALESCE(started_at, now()),
    updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: ListRunHistoryForFollowUp :many
SELECT r.id::text AS id,
       to_char(r.target_edition_date, 'YYYY-MM-DD') AS target_edition_date,
       r.status,
       COALESCE(i.title, '') AS result_title,
       COALESCE(i.summary, '') AS result_summary,
       r.completed_at
FROM follow_up_runs r
LEFT JOIN edition_items i ON i.version_id = r.result_generation_id AND i.client_item_key = r.result_item_key
WHERE r.follow_up_id = sqlc.arg(follow_up_id)::uuid
  AND r.id <> sqlc.arg(exclude_run_id)::uuid
  AND r.status IN ('completed', 'no_update')
ORDER BY COALESCE(r.completed_at, r.created_at) DESC
LIMIT 10;

-- name: CompleteFollowUpRun :exec
UPDATE follow_up_runs
SET status = 'completed',
    result_item_key = sqlc.arg(result_item_key),
    result_generation_id = sqlc.arg(result_generation_id),
    last_error = '',
    completed_at = COALESCE(completed_at, now()),
    updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: FinishFollowUpRunWithoutResult :exec
UPDATE follow_up_runs
SET status = sqlc.arg(status),
    result_item_key = NULL,
    result_generation_id = NULL,
    last_error = sqlc.arg(last_error),
    completed_at = COALESCE(completed_at, now()),
    updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: MarkFollowUpChecked :exec
UPDATE follow_ups
SET last_checked_at = now(), updated_at = now()
WHERE id = sqlc.arg(id)::uuid;

-- name: CompleteOnceFollowUp :exec
UPDATE follow_ups
SET status = 'completed', retry_requested = false, last_checked_at = now(), updated_at = now()
WHERE id = sqlc.arg(id)::uuid AND mode = 'once' AND status = 'pending';
