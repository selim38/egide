# ADR 002 : une ligne par règle désactivée, dans la syntaxe de l'exemption

**Statut** : accepté (janvier 2027)

## Contexte

Certaines règles ont tort pour tout un projet, pas pour une instruction : `verrou-sans-lock-timeout` quand l'outil de migration pose déjà le délai. Il faut un endroit où le déclarer, relu comme le reste du code.

## Décision

Un fichier `.egide`, cherché dans le répertoire courant, avec une ligne par règle : `ignore <règle> <raison>`. C'est l'exemption `-- egide:ignore <règle> <raison>`, sans le préfixe. La raison est obligatoire.

Écartés :
- **YAML ou TOML** : une dépendance pour lire une liste de deux champs. Le premier mot de la ligne laisse la place à d'autres directives.
- **JSON** : lu par la bibliothèque standard, mais sans commentaires.
- **Une option `--ignore`** : la raison n'aurait pas sa place, et le poste du développeur ne donnerait pas le même résultat que la CI.
- **Des sévérités** : un avertissement qui ne fait pas échouer la CI n'est plus lu au bout d'un mois. Une règle arrête, ou elle est désactivée pour une raison écrite.

## Conséquences

- Égide applique toutes les règles, puis retire les problèmes de celles qui sont désactivées. Les exemptions sont donc vérifiées comme avant, et il peut dire combien de problèmes il tait.
- Un fichier mal écrit arrête Égide (code 2) : une faute de frappe ne doit ni passer inaperçue, ni masquer un problème.
- Lancé depuis un autre répertoire, Égide ne voit pas le fichier et signale tout : l'erreur va dans le sens prudent.
