# 004 · Exemption par commentaire

- **Statut** : En cours

## Besoin
Une règle a parfois tort pour de bonnes raisons : la table fait deux cents lignes, la migration passe
pendant une fenêtre de maintenance. Sans moyen d'accepter ce risque, une équipe n'a que deux
options, laisser la CI rouge ou retirer Égide. L'exemption s'écrit dans la migration elle-même, là où
le relecteur de la *pull request* la voit :

```sql
-- egide:ignore index-non-concurrent table de référence, 200 lignes
CREATE INDEX countries_code_idx ON countries (code);
```

## Critères d'acceptation
- Le commentaire, seul sur sa ligne dans ceux qui précèdent une instruction, fait taire la règle
  nommée pour cette instruction et aucune autre.
- La raison est obligatoire : une exemption sans raison, ou qui nomme une règle inconnue, est
  signalée (`exemption-invalide`) et ne fait rien taire.
- Une exemption qui ne correspond à aucun problème est signalée elle aussi.
- Un commentaire en fin de ligne d'une instruction n'exempte pas l'instruction suivante.
- La limite « Pas d'exemption » quitte le README, qui explique la syntaxe.

## À savoir défendre en entretien
- Pourquoi rendre la raison obligatoire et signaler les exemptions devenues inutiles ?
- Pourquoi l'exemption porte-t-elle sur une instruction et pas sur un fichier entier ?
- L'analyseur de PostgreSQL jette les commentaires : comment Égide les retrouve-t-il ?
