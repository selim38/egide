SET lock_timeout = '5s';
ALTER TABLE posts ADD CONSTRAINT posts_status_not_null CHECK (status IS NOT NULL) NOT VALID;
