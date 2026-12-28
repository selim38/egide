-- Index sur une table de référence qui ne grandit pas.
-- egide:ignore index-non-concurrent table de 200 lignes, verrou imperceptible
CREATE INDEX countries_code_idx ON countries (code);

SET lock_timeout = '5s';
-- Agrandir un varchar ne réécrit pas la table : Égide ne connaît pas l'ancien type, on le lui dit.
-- egide:ignore changement-de-type varchar(200) agrandi en varchar(300), sans réécriture
ALTER TABLE posts ALTER COLUMN title TYPE varchar(300);
