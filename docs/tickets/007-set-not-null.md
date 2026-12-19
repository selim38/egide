# 007 · `SET NOT NULL` sans contrainte `CHECK` validée

- **Statut** : En cours

## Besoin
`ALTER TABLE … ALTER COLUMN … SET NOT NULL` lit toutes les lignes de la table pour vérifier
qu'aucune n'est nulle, sous un verrou `ACCESS EXCLUSIVE` : ni lecture ni écriture ne passe pendant
le parcours. C'est aussi l'étape finale du conseil de `colonne-not-null-sans-defaut` (« remplir par
lots, puis poser `NOT NULL` »), qui y mène donc tout droit. Depuis PostgreSQL 12, une contrainte
`CHECK (colonne IS NOT NULL)` déjà **validée** dispense de ce parcours : on la pose `NOT VALID`,
on la valide à part (verrou faible), puis `SET NOT NULL` est instantané.

## Critères d'acceptation
- La règle `set-not-null-sans-check` signale un `SET NOT NULL` sur une table existante, une fois
  par commande fautive.
- Elle ne signale pas un `SET NOT NULL` précédé, dans le même fichier, d'un
  `CHECK (colonne IS NOT NULL)` validé (ajouté sans `NOT VALID`, ou ajouté `NOT VALID` puis
  `VALIDATE CONSTRAINT`). Un `CHECK` jamais validé, ou sur une autre colonne, ne dispense de rien.
- Elle ne signale pas une table créée plus haut dans le fichier.
- Le conseil de `colonne-not-null-sans-defaut` renvoie vers cette règle ; la fiche de la règle et le
  tableau du README sont à jour.

## À savoir défendre en entretien
- Pourquoi `SET NOT NULL` parcourt-il la table, et pourquoi une contrainte `CHECK` validée évite-t-elle
  ce parcours ?
- Pourquoi la règle suit-elle les instructions précédentes du fichier (`NOT VALID`, puis
  `VALIDATE CONSTRAINT`) plutôt que de regarder seulement l'instruction ?
- Pourquoi la contrainte `CHECK` peut-elle être supprimée après le `SET NOT NULL` ?
