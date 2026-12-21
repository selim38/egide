# 008 · Changement de type de colonne qui réécrit la table

- **Statut** : En cours

## Besoin
`ALTER TABLE … ALTER COLUMN … TYPE` prend un verrou `ACCESS EXCLUSIVE` et, sauf conversion
binaire compatible, réécrit toute la table et reconstruit ses index : ni lecture ni écriture ne
passe pendant ce temps. Égide lit un fichier, pas la base : il ne connaît pas l'ancien type, donc
ne peut pas distinguer `varchar(50)` → `varchar(100)` (instantané) de `int` → `bigint`
(réécriture). Il signale tout changement de type ; le cas sûr se déclare par une exemption, avec
sa raison, là où le relecteur la voit.

## Critères d'acceptation
- La règle `changement-de-type` signale chaque `ALTER COLUMN … TYPE` sur une table existante,
  une fois par commande, avec ou sans `USING`.
- Elle ne signale pas une table créée plus haut dans le fichier, ni les autres `ALTER COLUMN`.
- Le conseil donne la façon sûre : nouvelle colonne, remplissage par lots, bascule, suppression.
- Les quatre règles qui parcourent les commandes d'un `ALTER TABLE` partagent ce parcours au lieu
  de le recopier (refactorisation sans changement de comportement, prouvée par les tests existants).
- Fiche de la règle et tableau du README à jour.

## À savoir défendre en entretien
- Quand PostgreSQL peut-il changer un type sans réécrire la table, et pourquoi Égide ne peut-il
  pas le savoir ?
- Pourquoi accepter des faux positifs plutôt que de ne rien signaler quand on ne sait pas ?
- Pourquoi la nouvelle colonne remplie par lots évite-t-elle le verrou long, et que coûte-t-elle ?
