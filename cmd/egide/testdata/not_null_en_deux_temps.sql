-- Rend le statut des articles obligatoire, sans relire la table sous verrou exclusif.
SET lock_timeout = '5s';
ALTER TABLE posts ADD CONSTRAINT posts_status_not_null CHECK (status IS NOT NULL) NOT VALID;
ALTER TABLE posts VALIDATE CONSTRAINT posts_status_not_null;
ALTER TABLE posts ALTER COLUMN status SET NOT NULL;
