# 005 · Clé étrangère sans `NOT VALID`

- **Statut** : En cours

## Besoin
`ALTER TABLE … ADD CONSTRAINT … FOREIGN KEY` vérifie toutes les lignes existantes avant de rendre la
main, en tenant un verrou `SHARE ROW EXCLUSIVE` sur **les deux tables** : la table modifiée et la
table référencée. Pendant tout le parcours, aucune écriture ne passe sur l'une ni sur l'autre. La
documentation de PostgreSQL donne la façon sûre : ajouter la contrainte `NOT VALID` (immédiat, les
nouvelles lignes sont déjà contrôlées), puis la valider à part avec `VALIDATE CONSTRAINT`, qui ne
bloque pas les écritures.

## Critères d'acceptation
- La règle `cle-etrangere-sans-not-valid` signale un `ADD CONSTRAINT … FOREIGN KEY` sans `NOT VALID`
  et nomme les deux tables verrouillées.
- Elle ne signale ni un ajout avec `NOT VALID`, ni une table créée plus haut dans le fichier, ni les
  autres contraintes (`CHECK`, `UNIQUE` : tickets à part).
- Sa fiche `docs/regles/` dit ce qui se passe, la façon sûre et ce que la règle ne voit pas ; le
  tableau des règles du README la liste.

## À savoir défendre en entretien
- Pourquoi la table référencée est-elle verrouillée elle aussi ?
- Pourquoi `VALIDATE CONSTRAINT` doit-il être dans une transaction séparée de l'ajout ?
- Pourquoi les lignes insérées entre l'ajout et la validation sont-elles déjà sûres ?
