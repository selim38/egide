ALTER TABLE posts ADD COLUMN status text NOT NULL DEFAULT 'draft';

CREATE INDEX CONCURRENTLY posts_status_idx ON posts (status);
