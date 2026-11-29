-- Strings of a file whose saved translation started as a language model's draft (pre-translation with AI, or the
-- editor's "Terjemahkan dengan AI"), by entry key hash (models.KeyHashOf: stable across restores and merges), so
-- commits to a repository can disclose the use of AI.
CREATE TABLE ai_assisted_strings (
    catalog_id BIGINT NOT NULL REFERENCES catalogs(id) ON DELETE CASCADE,
    key_hash   TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (catalog_id, key_hash)
);

-- earlier saves of AI drafts, from the activity log (the editor's AI button was not recorded before)
INSERT INTO ai_assisted_strings (catalog_id, key_hash, created_at)
SELECT e.catalog_id,
       encode(substr(sha256(convert_to(CASE WHEN e.msgctxt IS NULL THEN e.msgid ELSE e.msgctxt || E'\x04' || e.msgid END, 'UTF8')), 1, 8), 'hex'),
       MIN(a.created_at)
FROM activity_events a JOIN entries e ON e.id = a.entry_id AND e.catalog_id = a.catalog_id
WHERE a.kind = 'entry.saved' AND a.origin = 'ai'
GROUP BY 1, 2
ON CONFLICT DO NOTHING;
