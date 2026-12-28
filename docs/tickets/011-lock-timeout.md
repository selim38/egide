# 011 · Verrou fort sans `lock_timeout`

- **Statut** : En cours

## Besoin
Toutes les façons sûres que conseille Égide supposent un verrou « bref ». Bref à tenir, pas à obtenir :
un `ALTER TABLE` d'une milliseconde qui attend derrière un rapport de dix minutes fait attendre dix
minutes toutes les requêtes arrivées après lui. `SET lock_timeout` borne cette attente, et PostgreSQL
n'en pose aucune par défaut.

## Critères d'acceptation
- La règle `verrou-sans-lock-timeout` signale `ALTER TABLE`, un renommage de table, de colonne ou de
  contrainte, `DROP TABLE` et `TRUNCATE` quand rien ne borne l'attente à cet endroit du fichier.
- `SET lock_timeout` ou `SET statement_timeout` la fait taire ; pas `0`, ni après un `RESET`, ni un
  `SET LOCAL` une fois sa transaction terminée.
- Elle ne signale ni une table créée dans le fichier, ni les formes d'`ALTER TABLE` au verrou faible
  (`VALIDATE CONSTRAINT`, `SET STATISTICS`…), ni les index, qui ont leur propre règle.
- Fiche de la règle et README à jour.

## À savoir défendre en entretien
- Pourquoi une instruction qui attend bloque-t-elle celles qui arrivent après elle ?
- Que se passe-t-il quand le délai expire, et pourquoi est-ce préférable ?
- Pourquoi signaler chaque instruction, alors qu'une seule ligne en tête de fichier les corrige toutes ?
