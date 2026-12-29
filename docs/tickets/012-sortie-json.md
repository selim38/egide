# 012 · Sortie JSON

- **Statut** : En cours

## Besoin
Le rapport est écrit pour un humain. Un script qui veut compter les problèmes par règle, ou les publier
ailleurs que dans un terminal, doit découper des phrases qui changeront à la prochaine reformulation.

## Critères d'acceptation
- `egide --format json fichiers…` écrit un seul document JSON : le nombre de fichiers vérifiés et la liste
  des problèmes (fichier, ligne, règle, message, conseil), dans l'ordre du rapport texte.
- Sans problème, la liste est `[]`, jamais `null`.
- Les codes de sortie ne changent pas ; en cas d'erreur (code 2), rien n'est écrit sur la sortie standard.
- Un format inconnu est refusé avant de lire un fichier. Sans l'option, le rapport texte est inchangé.
- Le README dit quels champs sont stables.

## À savoir défendre en entretien
- Pourquoi un type dédié au JSON plutôt que des étiquettes sur `lint.Finding` ?
- `null` ou `[]` : pourquoi la différence compte-t-elle pour celui qui lit ?
- Pourquoi un objet plutôt qu'un tableau à la racine ?
