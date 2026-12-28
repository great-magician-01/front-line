-- payload duplicated the normalized edition tables and is never read by any query.
ALTER TABLE edition_versions DROP COLUMN IF EXISTS payload;

-- ON DELETE SET NULL on (result_generation_id, result_item_key) conflicts with the
-- completed non-null CHECK constraint. Keep referenced results immutable (NO ACTION),
-- matching the documented permanent retention of referenced editions/items.
ALTER TABLE follow_up_runs DROP CONSTRAINT IF EXISTS follow_up_runs_result_ref_fkey;
ALTER TABLE follow_up_runs
    ADD CONSTRAINT follow_up_runs_result_ref_fkey
    FOREIGN KEY (result_generation_id, result_item_key)
    REFERENCES edition_items (version_id, client_item_key)
    ON DELETE NO ACTION;
