CREATE TABLE users (
    id uuid PRIMARY KEY,
    username text NOT NULL UNIQUE CHECK (char_length(username) BETWEEN 1 AND 64),
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE editions (
    id uuid PRIMARY KEY,
    edition_date date NOT NULL UNIQUE,
    current_version_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE edition_versions (
    generation_id text PRIMARY KEY CHECK (char_length(generation_id) BETWEEN 1 AND 100),
    edition_id uuid NOT NULL REFERENCES editions(id) ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('draft', 'partial', 'published', 'failed')),
    content_status text NOT NULL CHECK (content_status IN ('complete', 'partial', 'failed')),
    schema_version integer NOT NULL DEFAULT 1 CHECK (schema_version >= 1),
    content_hash text NOT NULL,
    payload jsonb NOT NULL,
    lead_title text NOT NULL DEFAULT '',
    lead_summary text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX edition_versions_edition_idx ON edition_versions (edition_id, created_at DESC);

CREATE TABLE edition_sections (
    id uuid PRIMARY KEY,
    version_id text NOT NULL REFERENCES edition_versions(generation_id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('ai', 'acg', 'follow_up')),
    status text NOT NULL CHECK (status IN ('ready', 'partial', 'failed')),
    brief_markdown text NOT NULL DEFAULT '',
    error_summary text NOT NULL DEFAULT '',
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (version_id, kind)
);
CREATE INDEX edition_sections_version_idx ON edition_sections (version_id, sort_order);

CREATE TABLE edition_items (
    id uuid PRIMARY KEY,
    version_id text NOT NULL REFERENCES edition_versions(generation_id) ON DELETE CASCADE,
    section_id uuid NOT NULL REFERENCES edition_sections(id) ON DELETE CASCADE,
    client_item_key text NOT NULL CHECK (char_length(client_item_key) BETWEEN 1 AND 120),
    title text NOT NULL,
    summary text NOT NULL DEFAULT '',
    detail_markdown text NOT NULL DEFAULT '',
    published_at timestamptz,
    event_key text NOT NULL DEFAULT '',
    follow_run_id text,
    importance integer NOT NULL DEFAULT 0,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (version_id, client_item_key)
);
CREATE INDEX edition_items_version_idx ON edition_items (version_id);
CREATE INDEX edition_items_section_idx ON edition_items (section_id);
CREATE INDEX edition_items_follow_run_idx ON edition_items (follow_run_id) WHERE follow_run_id IS NOT NULL;

CREATE TABLE edition_item_sources (
    id uuid PRIMARY KEY,
    item_id uuid NOT NULL REFERENCES edition_items(id) ON DELETE CASCADE,
    source_key text NOT NULL,
    title text NOT NULL DEFAULT '',
    url text NOT NULL,
    normalized_url text NOT NULL DEFAULT '',
    site_name text NOT NULL DEFAULT '',
    published_at timestamptz,
    provider text NOT NULL DEFAULT '',
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (item_id, source_key)
);
CREATE INDEX edition_item_sources_item_idx ON edition_item_sources (item_id, sort_order);
CREATE INDEX edition_item_sources_url_idx ON edition_item_sources (normalized_url);

CREATE TABLE follow_ups (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_version_id text NOT NULL REFERENCES edition_versions(generation_id),
    item_id uuid NOT NULL REFERENCES edition_items(id),
    selected_text text NOT NULL CHECK (char_length(selected_text) BETWEEN 1 AND 2000),
    prefix text NOT NULL DEFAULT '',
    suffix text NOT NULL DEFAULT '',
    start_offset integer NOT NULL CHECK (start_offset >= 0),
    end_offset integer NOT NULL CHECK (end_offset > start_offset),
    note text NOT NULL DEFAULT '',
    mode text NOT NULL CHECK (mode IN ('once', 'continuous')),
    status text NOT NULL CHECK (status IN ('pending', 'active', 'paused', 'completed', 'cancelled')),
    client_request_id text NOT NULL CHECK (char_length(client_request_id) BETWEEN 1 AND 100),
    retry_requested boolean NOT NULL DEFAULT false,
    last_checked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, client_request_id),
    CHECK (
        (mode = 'once' AND status IN ('pending', 'completed', 'cancelled'))
        OR (mode = 'continuous' AND status IN ('active', 'paused', 'cancelled'))
    )
);
CREATE INDEX follow_ups_user_created_idx ON follow_ups (user_id, created_at DESC);
CREATE INDEX follow_ups_user_status_idx ON follow_ups (user_id, status);

CREATE TABLE follow_up_runs (
    id uuid PRIMARY KEY,
    follow_up_id uuid NOT NULL REFERENCES follow_ups(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mode text NOT NULL CHECK (mode IN ('once', 'continuous')),
    target_edition_date date NOT NULL,
    status text NOT NULL CHECK (status IN ('pending', 'completed', 'no_update', 'failed')),
    result_item_key text,
    result_generation_id text,
    attempt_number integer NOT NULL CHECK (attempt_number >= 1),
    last_error text NOT NULL DEFAULT '',
    pull_count integer NOT NULL DEFAULT 0,
    last_pulled_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    completed_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (follow_up_id, target_edition_date, attempt_number),
    CONSTRAINT follow_up_runs_result_ref_fkey
        FOREIGN KEY (result_generation_id, result_item_key)
        REFERENCES edition_items (version_id, client_item_key)
        ON DELETE SET NULL,
    CHECK (
        (status = 'completed' AND result_item_key IS NOT NULL AND result_generation_id IS NOT NULL)
        OR (status <> 'completed' AND result_item_key IS NULL AND result_generation_id IS NULL)
    )
);
CREATE UNIQUE INDEX follow_up_runs_one_pending_idx ON follow_up_runs (follow_up_id) WHERE status = 'pending';
CREATE INDEX follow_up_runs_follow_idx ON follow_up_runs (follow_up_id, created_at DESC);
CREATE INDEX follow_up_runs_user_status_idx ON follow_up_runs (user_id, status, completed_at DESC);
CREATE INDEX follow_up_runs_target_idx ON follow_up_runs (follow_up_id, target_edition_date);
