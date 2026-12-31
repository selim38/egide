# 014 · Annotations GitHub dans la *pull request*

- **Statut** : En cours

## Besoin
En CI, le rapport d'Égide est dans le journal du job. L'auteur de la *pull request* voit une croix rouge, ouvre
le journal, puis cherche la ligne citée. Le relecteur, lui, ne voit rien à côté du SQL qu'il relit.

## Critères d'acceptation
- `egide --format github migrations/` affiche chaque problème sur sa ligne, dans l'onglet des fichiers modifiés :
  la règle en titre, puis le message et le conseil.
- Le rapport texte complet reste dans le journal : GitHub n'affiche que 10 annotations d'erreur par étape.
- Un chemin ou un message contenant `%`, `:`, `,` ou un retour à la ligne ne casse pas l'annotation.
- Les codes de sortie ne changent pas ; sans problème, aucune annotation.
- Le README donne un workflow complet à copier.

## À savoir défendre en entretien
- Pourquoi écrire sur la sortie standard plutôt qu'appeler l'API de GitHub ?
- Que se passe-t-il au onzième problème ?
- Pourquoi échapper `%` en premier ?
