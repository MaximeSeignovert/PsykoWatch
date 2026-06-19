# Design

PsykoWatch reste volontairement simple : API synchrone avec `net/http`, stockage en memoire et dependances injectees par interfaces. `cmd/urlwatch` assemble le checker HTTP, le runner concurrent, le store memoire et les middlewares, sans logique metier.

## Decoupage

`internal/domain` porte les types JSON, les erreurs et les interfaces `Checker` et `Store`. Les packages techniques dependent de ces contrats : `checker` implemente l'appel HTTP unitaire, `pool` orchestre les verifications, `store` conserve les lots, et `api` traduit HTTP vers le domaine. Ce decoupage permet de tester les handlers avec un runner factice et le pool avec un checker deterministe.

## Concurrence

`pool.Runner` utilise un fan-out/fan-in avec un channel `jobs` non bufferise et un channel `results` bufferise a la taille du lot. Le nombre de workers est borne par `options.concurrency`, donc le nombre d'appels simultanes ne depasse jamais la limite demandee. Les echecs partiels restent dans les resultats : une URL en erreur devient un `CheckResult` avec `ok=false` et un message `error`.

## Contextes et fuites

Chaque lot recoit un timeout global calcule par vagues de concurrence, et chaque URL recoit son propre `context.WithTimeout`. Les workers sortent sur fermeture de `jobs` ou annulation du contexte. Une `sync.WaitGroup` ferme `results` apres l'arret de tous les workers, ce qui evite les goroutines bloquees et les lectures sans fin.

## Erreurs

Le store renvoie une erreur wrappee autour de `domain.ErrBatchNotFound`, ce qui permet a l'API d'utiliser `errors.Is` pour produire un `404 batch_not_found`. La validation utilise `domain.ValidationError`, recuperee avec `errors.As` et traduite en `400 invalid_request`. Les autres erreurs deviennent des `500 internal`.

## Pourquoi Go

Go convient bien ici grace aux goroutines et channels pour exprimer le worker pool, a `context` pour propager les timeouts proprement, et a la bibliotheque standard (`net/http`, `httptest`, `log/slog`) qui suffit pour livrer un service testable sans framework. La limite ressentie est la verbosite du routage REST avec `net/http`, notamment pour les chemins parametres et les reponses d'erreur.
