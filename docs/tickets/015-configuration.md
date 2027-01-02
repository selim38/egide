# 015 · Désactiver une règle pour tout un projet

- **Statut** : En cours

## Besoin
Une équipe qui règle `lock_timeout` dans son outil de migration voit `verrou-sans-lock-timeout` sur presque
chaque fichier, à tort. L'exemption par instruction l'obligerait à écrire le même commentaire partout : elle
abandonnera Égide avant.

## Critères d'acceptation
- Un fichier `.egide`, dans le répertoire d'où l'on lance la commande, désactive une règle par ligne :
  `ignore <règle> <raison>`, comme l'exemption. Une ligne qui commence par `#` est un commentaire.
- Une règle inconnue, une raison absente ou une ligne mal écrite arrête Égide (code 2), avec `fichier:ligne`.
- Ce qui est tu se voit : chaque règle désactivée est rappelée sur la sortie d'erreur, avec sa raison et le
  nombre de problèmes non signalés. La sortie standard, que lisent les scripts, ne change pas.
- Une exemption déjà écrite pour une règle désactivée reste acceptée.

Les sévérités, prévues à l'origine, sont écartées ([ADR 002](../adr/002-fichier-de-configuration.md)).

## À savoir défendre en entretien
- Pourquoi un format maison d'une ligne plutôt que YAML ?
- Pourquoi appliquer quand même les règles désactivées, puis jeter leurs problèmes ?
- Pourquoi pas de niveau « avertissement » ?
