# Design

PsykoWatch reste volontairement simple : API synchrone avec `net/http`, stockage en mémoire et dépendances injectées par interfaces. `cmd/urlwatch` assemble le checker HTTP, le runner concurrent, le store mémoire et les middlewares, sans logique métier.

## Découpage

`internal/domain` porte les types JSON, les erreurs et les interfaces `Checker` et `Store`. Les packages techniques dépendent de ces contrats : `checker` implémente l'appel HTTP unitaire, `pool` orchestre les vérifications, `store` conserve les lots, et `api` traduit HTTP vers le domaine. Ce découpage permet de tester les handlers avec un runner factice et le pool avec un checker déterministe.

## Concurrence

`pool.Runner` utilise un fan-out/fan-in avec un channel `jobs` non bufferisé et un channel `results` bufferisé à la taille du lot. Le nombre de workers est borné par `options.concurrency`, donc le nombre d'appels simultanés ne dépasse jamais la limite demandée. Les échecs partiels restent dans les résultats : une URL en erreur devient un `CheckResult` avec `ok=false` et un message `error`.

## Contextes et fuites

Chaque lot reçoit un timeout global calculé par vagues de concurrence, et chaque URL reçoit son propre `context.WithTimeout`. Les workers sortent sur fermeture de `jobs` ou annulation du contexte. Une `sync.WaitGroup` ferme `results` après l'arrêt de tous les workers, ce qui évite les goroutines bloquées et les lectures sans fin.

## Erreurs

Le store renvoie une erreur wrappée autour de `domain.ErrBatchNotFound`, ce qui permet à l'API d'utiliser `errors.Is` pour produire un `404 batch_not_found`. La validation utilise `domain.ValidationError`, récupérée avec `errors.As` et traduite en `400 invalid_request`. Les autres erreurs deviennent des `500 internal`.

## Pourquoi Go

Go convient bien ici grâce aux goroutines et channels pour exprimer le worker pool, à `context` pour propager les timeouts proprement, et à la bibliothèque standard (`net/http`, `httptest`, `log/slog`) qui suffit pour livrer un service testable sans framework. La limite ressentie est la verbosité du routage REST avec `net/http`, notamment pour les chemins paramétrés et les réponses d'erreur.
