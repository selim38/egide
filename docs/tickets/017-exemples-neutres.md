# 017 · Exemples dans un domaine neutre : la publication d'articles

- **Statut** : En cours

## Besoin
Le premier exemple du README (`0042_suivi_commandes.sql`, table `orders`), les fiches des règles et la
plupart des tests parlent de commandes. Égide n'a rien à voir avec la gestion commerciale, et les
exemples mélangent deux domaines : la règle des clés étrangères parle déjà d'articles (`posts`) et de
commentaires (`comments`). Un seul domaine, neutre et connu de tous, se lit plus vite.

## Critères d'acceptation
- Le README, les fiches de `docs/regles`, les fichiers de `testdata` et les tests utilisent les tables
  `posts`, `comments`, `authors`, `post_revisions` ; plus aucune mention de commandes ni de clients.
- Les cas de test gardent exactement ce qu'ils prouvent : mêmes structures SQL, mêmes numéros de ligne.
- `make check` passe ; le rapport du README est recopié depuis une vraie exécution.

## À savoir défendre en entretien
- Pourquoi un test de bout en bout comparé à un fichier `.golden`, et comment s'assurer qu'il échoue
  vraiment quand la sortie change ?
- Pourquoi le README montre-t-il une sortie réelle plutôt qu'une sortie écrite à la main ?
