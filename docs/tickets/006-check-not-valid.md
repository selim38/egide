# 006 · Contrainte `CHECK` sans `NOT VALID`

- **Statut** : En cours

## Besoin
`ALTER TABLE … ADD CONSTRAINT … CHECK (…)` vérifie toutes les lignes existantes avant de rendre la
main, sous un verrou `ACCESS EXCLUSIVE` : pendant tout le parcours, ni lecture ni écriture ne passe
sur la table. C'est pire qu'une clé étrangère (005), qui laisse au moins passer les lectures. La
façon sûre est la même : poser la contrainte `NOT VALID` (immédiat), puis la valider à part avec
`VALIDATE CONSTRAINT`, sous un verrou `SHARE UPDATE EXCLUSIVE` qui laisse tout passer sauf les
changements de schéma.

## Critères d'acceptation
- La règle `check-sans-not-valid` signale un `ADD CONSTRAINT … CHECK` sans `NOT VALID` sur une
  table existante, une fois par contrainte fautive.
- Elle ne signale ni un ajout avec `NOT VALID`, ni une table créée plus haut dans le fichier, ni
  une contrainte d'un autre type.
- Sa fiche `docs/regles/` dit ce qui se passe, la façon sûre et ce que la règle ne voit pas ; le
  tableau des règles du README la liste.

## À savoir défendre en entretien
- Pourquoi `ADD CHECK` bloque-t-il les lectures, alors qu'`ADD FOREIGN KEY` les laisse passer ?
- Pourquoi `VALIDATE CONSTRAINT` peut-il se contenter d'un verrou faible ?
- Que se passe-t-il si des lignes existantes violent déjà la contrainte ?
