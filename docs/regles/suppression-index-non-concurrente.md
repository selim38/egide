# suppression-index-non-concurrente

```sql
DROP INDEX posts_status_idx;
```

**Ce qui se passe.** `DROP INDEX` prend un verrou `ACCESS EXCLUSIVE` sur la table de l'index. La suppression est très rapide, mais elle doit d'abord obtenir ce verrou, donc attendre la fin de toutes les transactions qui utilisent la table. Or PostgreSQL sert les demandes de verrou dans l'ordre : pendant cette attente, chaque requête qui arrive sur la table, même un `SELECT`, se range derrière. Un rapport qui tourne depuis cinq minutes suffit à fermer la table jusqu'à ce qu'il finisse.

**À la place.**

```sql
DROP INDEX CONCURRENTLY posts_status_idx;
```

PostgreSQL attend toujours les transactions en cours, mais sans bloquer personne pendant ce temps. Trois contraintes : un seul index par instruction, pas de `CASCADE`, et l'instruction ne peut pas s'exécuter dans une transaction (il faut le dire à l'outil de migration).

**Ce que la règle ne signale pas.** Un index créé plus haut dans le même fichier sur une table elle aussi créée dans ce fichier : aucune requête ne s'en sert encore.

**Ce qu'elle ne voit pas.** `DROP INDEX` ne nomme pas la table. Si elle est partitionnée, `CONCURRENTLY` est refusé par PostgreSQL : borner l'attente avec `SET lock_timeout` ([`verrou-sans-lock-timeout`](verrou-sans-lock-timeout.md)), puis déclarer l'exemption.
