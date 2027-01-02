# App-Releases

Ein Maintainer wählt die Version und pusht deren Git-Tag. Der Release-Workflow
prüft die Version, führt die vorhandene CI-Suite auf dem getaggten Commit aus
und veröffentlicht dann die Binaries und Docker-Images. Solange eine
erforderliche Prüfung fehlschlägt oder abgebrochen ist, wird nichts veröffentlicht.

## Ein Release vorbereiten

1. Führe `make bump NEW_VERSION=0.1.81` aus (mit der vereinbarten Version). Das
   aktualisiert `VERSION`, die Profilversionen und das generierte API-Dokument.
   Für einen Release-Kandidaten verwende eine Version wie `0.1.81-rc.1`.
2. Lass den Versions-Bump prüfen und merge ihn. Sieh die Änderungen seit dem
   letzten Release durch und verfasse knappe Release Notes.
3. Tagge den gemergten Commit, zum Beispiel mit `git tag -a v0.1.81 -m 'Release v0.1.81'`,
   und pushe dann nur diesen Tag: `git push origin v0.1.81`.
4. Beobachte den Release-Workflow. Beide Veröffentlichungs-Jobs warten, bis
   Go-Build und -Tests, OIDC-Integration, PostgreSQL, QEMU PXE und die
   Browser-Prüfungen erfolgreich waren.
5. Prüfe die GitHub-Assets und Prüfsummen, beide Docker-Architekturen und die
   Release Notes. Schlägt eine Prüfung fehl, finde die Ursache, bevor du den
   fehlgeschlagenen Job erneut ausführst.

Der Tag muss nach Entfernen des führenden `v` genau `VERSION` entsprechen.
Versionen haben die Form `X.Y.Z` mit optionalem SemVer-Prerelease-Suffix.
Build-Metadaten (`+...`) werden abgelehnt, weil sie in einem Docker-Tag nicht
gültig sind. Tags dürfen nach Entfernen des `v` höchstens 128 Zeichen lang sein.

## Stabile Releases und Vorabversionen

| Version | GitHub-Release | Docker-Tags |
| --- | --- | --- |
| `0.1.81` | Stabil, als latest markiert | `0.1.81`, `latest` |
| `0.1.81-rc.1` | Vorabversion, nicht latest | nur `0.1.81-rc.1` |

Dieselbe Regel für Docker-Tags gilt für `make docker-push` und das lokale Target
`make release`. Diese lokalen Targets veröffentlichen direkt; sie durchlaufen
die CI-Prüfung von GitHub nicht. Nutze für normale Releases den Tag-Workflow.

Der Workflow veröffentlicht Linux- und Windows-Binaries für amd64 und arm64,
`SHA256SUMS` sowie Linux-Docker-Images für beide Architekturen. Die
Veröffentlichung läuft in getrennten Jobs, prüfe also beide: Ein erfolgreiches
GitHub-Release heißt noch nicht, dass der Docker-Push geklappt hat.
Appliance-Builds und Website-Deployments sind davon getrennt.
