# nom-encore-utilise

```sql
ALTER TABLE posts DROP COLUMN subtitle;
ALTER TABLE posts RENAME COLUMN body TO content;
ALTER TABLE posts RENAME TO articles; -- ou une vue
```

**Ce qui se passe.** Pour PostgreSQL, presque rien : seul le catalogue change, le verrou exclusif ne dure qu'un instant. Le problème est du côté de l'application. Une migration passe avant que toutes les instances aient été remplacées : pendant ce temps, l'ancienne version envoie encore `SELECT body FROM posts` et reçoit une erreur. Un ORM aggrave le cas, car il cite souvent toutes les colonnes, même celles que le code n'utilise pas. Et revenir à la version précédente ne répare rien : c'est elle qui a besoin de l'ancien nom.

**À la place, pour supprimer.** Deux déploiements :

1. Déployer une version de l'application qui ne cite plus la colonne (ni dans le code, ni dans le modèle de l'ORM). Si la colonne est `NOT NULL` sans `DEFAULT`, la rendre nullable avant : les nouvelles lignes ne la rempliront plus.
2. Une fois l'ancienne version arrêtée partout, supprimer la colonne dans une migration suivante. Égide ne voit pas le code déployé : on le lui déclare par une [exemption](../../README.md#accepter-un-risque), que le relecteur peut vérifier.

```sql
-- egide:ignore nom-encore-utilise plus lue ni écrite depuis la version 2.4, déployée partout
ALTER TABLE posts DROP COLUMN subtitle;
```

**À la place, pour renommer.** Le plus sûr est de garder l'ancien nom en base et de ne renommer que dans le code. Sinon, on ajoute une colonne et on en retire une : créer la nouvelle, écrire dans les deux, recopier l'existant par lots, basculer les lectures, puis supprimer l'ancienne comme ci-dessus.

**Ce que la règle ne signale pas.** Une table créée plus haut dans le même fichier, et ce que les requêtes ne nomment pas : une contrainte, un index, l'attribut d'un type.

**Ce qu'elle ne voit pas.** `DROP TABLE` et le renommage d'un schéma, qui posent le même problème.
