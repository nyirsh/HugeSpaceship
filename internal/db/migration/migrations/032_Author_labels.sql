-- The labels a level's creator picks when publishing (LABEL_Long, LABEL_Musical, …)
ALTER TABLE slots ADD COLUMN author_labels text[] NOT NULL DEFAULT '{}';
CREATE INDEX slots_author_labels ON slots USING gin (author_labels);
