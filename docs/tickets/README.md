# Tickets

Un ticket = une branche = une fusion dans `main` ([conventions](../../CONTRIBUTING.md)). Le détail d'un ticket (besoin, critères d'acceptation) est écrit dans `NNN-nom.md` au moment où il passe « En cours ».

| # | Ticket | Statut |
|---|---|---|
| 001 | Socle : analyse d'un fichier, moteur de règles, rapport texte, CI | Terminé |
| 002 | Règle `index-non-concurrent` | Terminé |
| 003 | Règle `colonne-not-null-sans-defaut` | Terminé |
| 004 | [Exemption par commentaire](004-exemption.md) : `-- egide:ignore <règle> <raison>` | Terminé |
| 005 | [Règle : `ADD FOREIGN KEY` sans `NOT VALID`](005-cle-etrangere.md) | Terminé |
| 006 | [Règle : `ADD CONSTRAINT … CHECK` sans `NOT VALID`](006-check-not-valid.md) | Terminé |
| 007 | [Règle : `ALTER COLUMN … SET NOT NULL` sans contrainte `CHECK` validée](007-set-not-null.md) | Terminé |
| 008 | [Règle : changement de type de colonne qui réécrit la table](008-changement-de-type.md) | Terminé |
| 009 | [Règle : `DROP COLUMN` et `RENAME` qui cassent l'application encore déployée](009-nom-encore-utilise.md) | Terminé |
| 010 | [Règle : `DROP INDEX` sans `CONCURRENTLY`](010-suppression-index.md) | Terminé |
| 011 | [Règle : verrou fort sans `lock_timeout`](011-lock-timeout.md) | Terminé |
| 012 | [Sortie JSON (`--format json`)](012-sortie-json.md) | Terminé |
| 013 | [Lire un répertoire de migrations dans l'ordre](013-repertoire.md) | Terminé |
| 014 | [Annotations GitHub dans la *pull request* (`--format github`)](014-annotations-github.md) | Terminé |
| 015 | [Désactiver une règle pour tout un projet (fichier `.egide`)](015-configuration.md) | En cours |
| 016 | Binaires précompilés à chaque version (sans compilateur C côté utilisateur) | À faire |
| 017 | [Exemples du README, des fiches et des tests dans un domaine neutre (publication d'articles)](017-exemples-neutres.md) | Terminé |
| 018 | Règle : `ADD CONSTRAINT … UNIQUE` ou `PRIMARY KEY` sans index construit au préalable (`USING INDEX`) | À faire |
| 019 | `nom-encore-utilise` : signaler aussi `DROP TABLE` | À faire |
| 020 | Ne signaler que les nouvelles migrations, en lisant quand même les anciennes pour le contexte | À faire |
| 021 | Ignorer les sections d'annulation écrites dans le même fichier (goose, dbmate) | À faire |
