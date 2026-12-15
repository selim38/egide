# Conventions

Ces règles sont les mêmes sur mes trois projets ([Agora](https://github.com/selim38/agora), [Égide](https://github.com/selim38/egide), [Pythie](https://github.com/selim38/pythie)). Elles visent une chose : qu'un inconnu comprenne un changement sans me poser de question.

## Un changement

1. **Un ticket** dans [docs/tickets](docs/tickets) dit le besoin et les critères d'acceptation avant la première ligne de code.
2. **Une branche** par ticket : `feat/012-nom-court`, `fix/…`, `docs/…`.
3. **Des commits [Conventional Commits](https://www.conventionalcommits.org/fr/)**, en français, verbe au présent : `feat(rule): signale les index non concurrents`. Le corps explique *pourquoi*, le diff montre *quoi*.
4. **Fusion sans avance rapide** (`git merge --no-ff`) : l'historique de `main` se lit ticket par ticket.

## Terminé veut dire

- `make check` passe, comme en CI.
- Le comportement ajouté est prouvé par un test qui échouerait sans lui.
- Le README dit encore la vérité, limites comprises.
- Un choix structurant a son ADR dans [docs/adr](docs/adr) : contexte, décision, conséquences, une page au plus.

## Code

- **Identifiants en anglais, commentaires et messages en français.** Le code suit les usages de son langage ; le texte s'adresse au lecteur.
- **Un commentaire dit pourquoi**, jamais ce que la ligne suivante dit déjà. Tout ce qui est exporté est documenté.
- **Tests *table-driven*** : un cas par ligne, nommé par ce qu'il prouve.
- **Pas de dépendance sans raison écrite.** La bibliothèque standard d'abord.
- **Les erreurs remontent avec leur contexte** et ne sont jamais ignorées en silence.

## Propre à Égide

Une règle, c'est trois fichiers et rien d'autre : `internal/rule/<nom>.go`, ses cas dans `internal/rule/rule_test.go`, sa fiche `docs/regles/<identifiant>.md` (ce qui se passe, pourquoi c'est dangereux, comment faire à la place, ce que la règle ne voit pas).
