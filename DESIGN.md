# Design

PsykoWatch utilise la bibliotheque standard `net/http`, un stockage en memoire et une API synchrone.

Le decoupage suit les responsabilites principales du service :

- `domain` contient les types metier, les interfaces et les erreurs partagees.
- `checker` verifie une URL unique.
- `pool` orchestre les verifications concurrentes.
- `store` conserve les lots consultables.
- `api` expose les handlers HTTP.
- `cmd/urlwatch` assemble les dependances et demarre le serveur.
