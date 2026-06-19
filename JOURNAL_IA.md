# Journal d'utilisation de l'IA

L'IA a été utilisée comme outil d'appui ponctuel pendant le projet, principalement pour relire les consignes, vérifier certains choix techniques et aider à formuler quelques tests et éléments de documentation.

Les propositions retenues concernent surtout le découpage en packages, l'utilisation de `net/http`, du `context`, des channels, de `sync.WaitGroup` et des tests avec `httptest`.

Certaines idées ont été écartées ou simplifiées, comme l'ajout d'un framework HTTP, d'une base SQLite, d'un mode asynchrone ou d'un Dockerfile, car elles n'étaient pas nécessaires pour le socle obligatoire.

Le code final reste volontairement simple afin de pouvoir être compris, expliqué et défendu facilement.
