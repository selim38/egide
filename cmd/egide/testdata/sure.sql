SET lock_timeout = '5s';
ALTER TABLE posts ADD COLUMN status text NOT NULL DEFAULT 'draft';

-- Sans limite ici : un CREATE INDEX CONCURRENTLY interrompu laisse un index invalide.
RESET lock_timeout;
CREATE INDEX CONCURRENTLY posts_status_idx ON posts (status);
