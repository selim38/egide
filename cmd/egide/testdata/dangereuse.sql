-- Ajoute le statut de publication des articles.
CREATE TABLE post_revisions (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  post_id bigint NOT NULL
);
CREATE INDEX post_revisions_post_id_idx ON post_revisions (post_id);

ALTER TABLE posts ADD COLUMN status text NOT NULL;

CREATE INDEX posts_status_idx ON posts (status);
