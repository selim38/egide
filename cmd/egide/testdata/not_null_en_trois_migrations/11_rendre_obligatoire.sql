SET lock_timeout = '5s';
ALTER TABLE posts ALTER COLUMN status SET NOT NULL;
ALTER TABLE posts DROP CONSTRAINT posts_status_not_null;
