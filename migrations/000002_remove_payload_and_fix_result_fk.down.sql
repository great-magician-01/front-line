ALTER TABLE follow_up_runs DROP CONSTRAINT IF EXISTS follow_up_runs_result_ref_fkey;
ALTER TABLE follow_up_runs
    ADD CONSTRAINT follow_up_runs_result_ref_fkey
    FOREIGN KEY (result_generation_id, result_item_key)
    REFERENCES edition_items (version_id, client_item_key)
    ON DELETE SET NULL;

ALTER TABLE edition_versions ADD COLUMN IF NOT EXISTS payload jsonb NOT NULL DEFAULT '{}'::jsonb;
