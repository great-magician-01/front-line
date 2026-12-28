-- name: InsertEditionIfAbsent :exec
INSERT INTO editions (id, edition_date)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(edition_date)::text::date)
ON CONFLICT (edition_date) DO NOTHING;

-- name: GetEditionByDateForUpdate :one
SELECT id::text AS id,
       to_char(edition_date, 'YYYY-MM-DD') AS edition_date,
       COALESCE(current_version_id, '') AS current_version_id,
       created_at,
       updated_at
FROM editions
WHERE edition_date = sqlc.arg(edition_date)::text::date
FOR UPDATE;

-- name: GetVersionByGenerationID :one
SELECT generation_id, edition_id::text AS edition_id, status, content_status, schema_version,
       content_hash, lead_title, lead_summary, created_at, published_at, updated_at
FROM edition_versions
WHERE generation_id = sqlc.arg(generation_id);

-- name: GetVersionByGenerationIDForUpdate :one
SELECT generation_id, edition_id::text AS edition_id, status, content_status, schema_version,
       content_hash, lead_title, lead_summary, created_at, published_at, updated_at
FROM edition_versions
WHERE generation_id = sqlc.arg(generation_id)
FOR UPDATE;

-- name: GetVersionWithEditionDate :one
SELECT v.generation_id, v.edition_id::text AS edition_id, v.status, v.content_status,
       to_char(e.edition_date, 'YYYY-MM-DD') AS edition_date
FROM edition_versions v
JOIN editions e ON e.id = v.edition_id
WHERE v.generation_id = sqlc.arg(generation_id);

-- name: InsertEditionVersion :exec
INSERT INTO edition_versions (
    generation_id, edition_id, status, content_status, schema_version, content_hash, lead_title, lead_summary
)
VALUES (
    sqlc.arg(generation_id), sqlc.arg(edition_id)::uuid, sqlc.arg(status), sqlc.arg(content_status),
    sqlc.arg(schema_version)::int, sqlc.arg(content_hash), sqlc.arg(lead_title), sqlc.arg(lead_summary)
);

-- name: SetVersionPublished :exec
UPDATE edition_versions
SET status = 'published', published_at = COALESCE(published_at, now()), updated_at = now()
WHERE generation_id = sqlc.arg(generation_id);

-- name: SetEditionCurrentVersion :exec
UPDATE editions
SET current_version_id = sqlc.arg(generation_id), updated_at = now()
WHERE id = sqlc.arg(edition_id)::uuid;

-- name: InsertSection :exec
INSERT INTO edition_sections (id, version_id, kind, status, brief_markdown, error_summary, sort_order)
VALUES (sqlc.arg(id)::uuid, sqlc.arg(version_id), sqlc.arg(kind), sqlc.arg(status),
        sqlc.arg(brief_markdown), sqlc.arg(error_summary), sqlc.arg(sort_order)::int);

-- name: InsertItem :exec
INSERT INTO edition_items (
    id, version_id, section_id, client_item_key, title, summary, detail_markdown,
    published_at, event_key, follow_run_id, importance, sort_order
)
VALUES (
    sqlc.arg(id)::uuid, sqlc.arg(version_id), sqlc.arg(section_id)::uuid, sqlc.arg(client_item_key),
    sqlc.arg(title), sqlc.arg(summary), sqlc.arg(detail_markdown), sqlc.narg(published_at),
    sqlc.arg(event_key), sqlc.narg(follow_run_id), sqlc.arg(importance)::int, sqlc.arg(sort_order)::int
);

-- name: InsertSource :exec
INSERT INTO edition_item_sources (
    id, item_id, source_key, title, url, normalized_url, site_name, published_at, provider, sort_order
)
VALUES (
    sqlc.arg(id)::uuid, sqlc.arg(item_id)::uuid, sqlc.arg(source_key), sqlc.arg(title), sqlc.arg(url),
    sqlc.arg(normalized_url), sqlc.arg(site_name), sqlc.narg(published_at), sqlc.arg(provider), sqlc.arg(sort_order)::int
);

-- name: GetPublishedEditionSummaryByDate :one
SELECT e.edition_date::text AS edition_date,
       v.generation_id,
       v.status,
       v.content_status,
       v.schema_version,
       v.published_at,
       v.created_at,
       v.lead_title,
       v.lead_summary,
       (SELECT count(*) FROM edition_items i WHERE i.version_id = v.generation_id)::int AS item_count,
       (SELECT count(*) FROM edition_items i JOIN edition_sections s ON s.id = i.section_id
         WHERE i.version_id = v.generation_id AND s.kind = 'ai')::int AS ai_count,
       (SELECT count(*) FROM edition_items i JOIN edition_sections s ON s.id = i.section_id
         WHERE i.version_id = v.generation_id AND s.kind = 'acg')::int AS acg_count,
       (SELECT count(*) FROM edition_items i
         WHERE i.version_id = v.generation_id AND i.follow_run_id IS NOT NULL AND i.follow_run_id <> '')::int AS follow_count,
       (SELECT count(*) FROM edition_item_sources src JOIN edition_items i ON i.id = src.item_id
         WHERE i.version_id = v.generation_id)::int AS source_count,
       (SELECT count(*) FROM editions e2
         WHERE e2.current_version_id IS NOT NULL AND e2.edition_date <= e.edition_date)::int AS issue_number
FROM editions e
JOIN edition_versions v ON v.generation_id = e.current_version_id
WHERE e.edition_date = sqlc.arg(edition_date)::text::date
  AND v.status = 'published';

-- name: ListPublishedEditionSummaries :many
SELECT e.edition_date::text AS edition_date,
       v.generation_id,
       v.status,
       v.content_status,
       v.schema_version,
       v.published_at,
       v.created_at,
       v.lead_title,
       v.lead_summary,
       (SELECT count(*) FROM edition_items i WHERE i.version_id = v.generation_id)::int AS item_count,
       (SELECT count(*) FROM edition_items i JOIN edition_sections s ON s.id = i.section_id
         WHERE i.version_id = v.generation_id AND s.kind = 'ai')::int AS ai_count,
       (SELECT count(*) FROM edition_items i JOIN edition_sections s ON s.id = i.section_id
         WHERE i.version_id = v.generation_id AND s.kind = 'acg')::int AS acg_count,
       (SELECT count(*) FROM edition_items i
         WHERE i.version_id = v.generation_id AND i.follow_run_id IS NOT NULL AND i.follow_run_id <> '')::int AS follow_count,
       (SELECT count(*) FROM edition_item_sources src JOIN edition_items i ON i.id = src.item_id
         WHERE i.version_id = v.generation_id)::int AS source_count,
       (SELECT count(*) FROM editions e2
         WHERE e2.current_version_id IS NOT NULL AND e2.edition_date <= e.edition_date)::int AS issue_number
FROM editions e
JOIN edition_versions v ON v.generation_id = e.current_version_id
WHERE v.status = 'published'
ORDER BY e.edition_date DESC
LIMIT sqlc.arg(limit_count)::int OFFSET sqlc.arg(offset_count)::int;

-- name: CountPublishedEditions :one
SELECT count(*)::int AS total
FROM editions e
JOIN edition_versions v ON v.generation_id = e.current_version_id
WHERE v.status = 'published';

-- name: ListSectionsByVersion :many
SELECT id::text AS id, version_id, kind, status, brief_markdown, error_summary, sort_order
FROM edition_sections
WHERE version_id = sqlc.arg(version_id)
ORDER BY sort_order, id;

-- name: ListItemsByVersion :many
SELECT i.id::text AS id,
       i.version_id,
       i.section_id::text AS section_id,
       i.client_item_key,
       i.title,
       i.summary,
       i.detail_markdown,
       i.published_at,
       i.event_key,
       COALESCE(i.follow_run_id, '') AS follow_run_id,
       i.importance,
       i.sort_order
FROM edition_items i
JOIN edition_sections s ON s.id = i.section_id
WHERE i.version_id = sqlc.arg(version_id)
ORDER BY s.sort_order, i.sort_order, i.importance DESC, i.created_at, i.id;

-- name: ListSourcesByVersion :many
SELECT src.id::text AS id,
       src.item_id::text AS item_id,
       src.source_key,
       src.title,
       src.url,
       src.normalized_url,
       src.site_name,
       src.published_at,
       src.provider,
       src.sort_order
FROM edition_item_sources src
JOIN edition_items i ON i.id = src.item_id
WHERE i.version_id = sqlc.arg(version_id)
ORDER BY i.id, src.sort_order, src.id;

-- name: ListSourcesByItemID :many
SELECT id::text AS id, item_id::text AS item_id, source_key, title, url, normalized_url,
       site_name, published_at, provider, sort_order
FROM edition_item_sources
WHERE item_id = sqlc.arg(item_id)::uuid
ORDER BY sort_order, id;

-- name: GetItemInVersionByKey :one
SELECT i.id::text AS id,
       i.version_id,
       i.section_id::text AS section_id,
       s.kind AS section_kind,
       i.client_item_key,
       i.title,
       i.summary,
       i.detail_markdown,
       i.published_at,
       i.event_key,
       COALESCE(i.follow_run_id, '') AS follow_run_id,
       i.importance,
       i.sort_order
FROM edition_items i
JOIN edition_sections s ON s.id = i.section_id
WHERE i.version_id = sqlc.arg(version_id)
  AND i.client_item_key = sqlc.arg(client_item_key);

-- name: GetItemForFollowUpCreation :one
SELECT i.id::text AS id,
       i.version_id,
       i.section_id::text AS section_id,
       s.kind AS section_kind,
       i.client_item_key,
       i.title,
       i.summary,
       i.detail_markdown,
       i.published_at,
       i.event_key,
       COALESCE(i.follow_run_id, '') AS follow_run_id,
       i.importance,
       i.sort_order,
       v.status AS version_status,
       to_char(e.edition_date, 'YYYY-MM-DD') AS edition_date
FROM edition_items i
JOIN edition_sections s ON s.id = i.section_id
JOIN edition_versions v ON v.generation_id = i.version_id
JOIN editions e ON e.id = v.edition_id
WHERE i.id = sqlc.arg(item_id)::uuid
  AND i.version_id = sqlc.arg(version_id);

-- name: SearchPublishedItems :many
SELECT i.id::text AS id,
       i.version_id,
       e.edition_date::text AS edition_date,
       s.kind AS section_kind,
       i.title,
       i.summary,
       i.importance,
       (SELECT count(*) FROM edition_item_sources src WHERE src.item_id = i.id)::int AS source_count
FROM edition_items i
JOIN edition_sections s ON s.id = i.section_id
JOIN edition_versions v ON v.generation_id = i.version_id
JOIN editions e ON e.id = v.edition_id AND e.current_version_id = v.generation_id
WHERE v.status = 'published'
  AND (i.title ILIKE sqlc.arg(search_pattern) OR i.summary ILIKE sqlc.arg(search_pattern))
ORDER BY e.edition_date DESC, i.importance DESC, i.sort_order, i.id
LIMIT sqlc.arg(search_limit)::int;
