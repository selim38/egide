-- Index sur une table de référence qui ne grandit pas.
-- egide:ignore index-non-concurrent table de 200 lignes, verrou imperceptible
CREATE INDEX countries_code_idx ON countries (code);
