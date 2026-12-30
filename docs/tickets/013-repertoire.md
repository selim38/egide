# 013 · Lire un répertoire de migrations dans l'ordre

- **Statut** : En cours

## Besoin
Égide conseille de rendre une colonne obligatoire en plusieurs migrations : poser un `CHECK`, le valider,
puis `SET NOT NULL`. Mais il lit chaque fichier seul : il signale donc la dernière étape chez quelqu'un qui a
suivi son conseil. Et `migrations/*.sql` laisse au shell le choix de l'ordre : `10_…` y passe avant `2_…`.

## Critères d'acceptation
- `egide migrations/` lit les `.sql` du répertoire et de ses sous-répertoires, les nombres comparés comme des
  nombres. Les migrations d'annulation (`.down.sql`) sont laissées de côté.
- Les fichiers d'une même exécution se suivent : un `CHECK (colonne IS NOT NULL)` validé dans l'un rend sûr le
  `SET NOT NULL` d'un suivant, sauf si la contrainte ou la colonne a été supprimée ou renommée entre-temps.
- Une table créée dans un fichier précédent est considérée comme remplie : elle a pu être déployée il y a un an.
  Un `lock_timeout` ne vaut que pour son fichier.
- Un répertoire sans migration est une erreur (code 2), pas un succès.

## À savoir défendre en entretien
- Pourquoi une contrainte validée passe-t-elle d'un fichier à l'autre, mais pas « cette table est vide » ?
- Pourquoi un répertoire vide fait-il échouer la CI ?
- Que se passerait-il si Égide oubliait un `DROP CONSTRAINT` ?
