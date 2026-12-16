# cle-etrangere-sans-not-valid

```sql
ALTER TABLE comments ADD CONSTRAINT comments_post_fk FOREIGN KEY (post_id) REFERENCES posts (id);
```

**Ce qui se passe.** Avant de rendre la main, PostgreSQL vérifie que chaque ligne existante de `comments` pointe vers un article qui existe. Pendant tout ce parcours, il tient un verrou `SHARE ROW EXCLUSIVE` sur `comments` **et** sur `posts` : les lectures passent, mais aucun `INSERT`, `UPDATE` ni `DELETE` sur l'une ou l'autre table. La table référencée est souvent la plus centrale du schéma.

**À la place.** En deux temps, chacun dans sa propre transaction :

```sql
ALTER TABLE comments ADD CONSTRAINT comments_post_fk FOREIGN KEY (post_id) REFERENCES posts (id) NOT VALID;
```

```sql
ALTER TABLE comments VALIDATE CONSTRAINT comments_post_fk;
```

`NOT VALID` pose la contrainte sans parcourir la table : c'est immédiat, et les lignes écrites à partir de là sont déjà contrôlées. `VALIDATE CONSTRAINT` ne vérifie plus que les lignes anciennes, avec un verrou `SHARE UPDATE EXCLUSIVE` qui laisse passer les écritures. Si les deux instructions sont dans la même transaction, le premier verrou est gardé jusqu'à la fin et on n'a rien gagné.

**Ce que la règle ne signale pas.** Une clé étrangère avec `NOT VALID`, une table créée plus haut dans le même fichier, une clé déclarée dans `CREATE TABLE`.

**Ce qu'elle ne voit pas.**
- Un `VALIDATE CONSTRAINT` dans la même transaction que l'ajout : Égide ne sait pas comment l'outil de migration découpe les transactions.
- Une clé déclarée avec la colonne (`ADD COLUMN post_id int REFERENCES posts`), qui verrouille aussi la table référencée.
