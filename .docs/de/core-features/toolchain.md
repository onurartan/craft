# Toolchain-Isolation

Craft verwaltet projektbezogene Go-Toolchains unter `~/.craft/toolchains` und stellt so sicher, dass jeder Entwickler und jeder CI-Runner exakt mit der in `.craft.yaml` deklarierten Go-Version kompiliert — ohne systemweite Go-Installationen zu verändern.

---

## 1. Eine Go-Version pinnen

Trage eine vollständige Patch-Version in `.craft.yaml` ein (sowohl `go1.25.0` als auch `1.25.0` werden zu `go1.25.0` normalisiert):

```yaml
toolchain: "go1.25.0"
```

Oder pinne die Version über die CLI:

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> Reine Minor-Versionen wie `1.25` oder `go1.25` werden absichtlich abgelehnt, damit Builds niemals unbemerkt zwischen Patch-Releases driften. Gib immer eine explizite Patch-Version (z. B. `go1.25.0`) oder ein gültiges Prerelease (z. B. `go1.25rc1`) an.

---

## 2. Toolchains verwalten (`craft toolchain`)

| Befehl | Beschreibung |
| :--- | :--- |
| `craft toolchain` | Aktive Projektregel, aufgelöste Go-Engine und Schnellbefehle anzeigen |
| `craft toolchain install <ver>` | `<ver>` herunterladen, SHA-256 verifizieren, `go version` prüfen und installieren |
| `craft toolchain install --remote` | Interaktives Menü zum Auswählen und Installieren eines Releases von `go.dev` |
| `craft toolchain install <ver> --no-cache` | `~/.craft/cache/archives` überspringen und frisch herunterladen |
| `craft toolchain use <ver>` | `<ver>` in `.craft.yaml` pinnen (wird bei Bedarf automatisch installiert) |
| `craft toolchain list` | Installierte Toolchains mit Speicherverbrauch und Aktiv-Markierung auflisten |
| `craft toolchain list --remote` | Verfügbare Releases auf `go.dev` durchsuchen |
| `craft toolchain list --select-mode` | Interaktiv zwischen lokal installierten Toolchains wechseln |
| `craft toolchain remove <ver>` | Ein installiertes Toolchain-Verzeichnis aus `~/.craft/toolchains` löschen |
| `craft toolchain clean [ver]` | Gecachte Archive aus `~/.craft/cache/archives` entfernen |

---

## 3. Isolations- & Sicherheitsgarantien

### Strikte Subprozess-Umgebung
Jeder von Craft ausgeführte `go`-Befehl und Task durchläuft einen zentralen Environment-Builder (`ResolveToolchain` / `BuildToolchainEnvForDir`):
- Ruft `<toolchainDir>/bin/go` direkt auf, statt sich auf den Host-`PATH` zu verlassen.
- Erzwingt **`GOTOOLCHAIN=local`** und überschreibt damit `go env -w` oder `$GOROOT/go.env`, sodass Go niemals im Hintergrund stillschweigend Versionen herunterlädt oder wechselt.
- Setzt **`GOROOT`** auf das isolierte Toolchain-Verzeichnis und stellt **`<toolchainDir>/bin`** vor `PATH` (damit auch Kindprozesse wie `go generate` und Shell-Tasks das gepinnte `go` finden).
- Gibt eine Warnung auf `stderr` aus, wenn `GOPATH` auf dasselbe Verzeichnis wie `GOROOT` zeigt.
- Löst bei globalen Tasks (`craft task -g <project>`) die Toolchain strikt anhand der `.craft.yaml` des **Zielprojekts** auf.

### Prüfsummen, Locking & atomare Installation
1. **Versionsspezifische File-Locks**: Gleichzeitige Downloads derselben Version (über Goroutinen oder separate Craft-Prozesse hinweg) werden über `~/.craft/toolchains/.locks/<version>.lock` (`flock` unter Unix, `LockFileEx` unter Windows) mit Double-Check-Locking serialisiert.
2. **Offizielle SHA-256-Verifizierung**: Craft lädt den offiziellen `sha256`-Digest über `go.dev/dl/?mode=json&include=all` und validiert jedes heruntergeladene oder gecachte Archiv vor dem Entpacken. Bei Abweichungen wird sofort abgebrochen und temporäre Dateien werden gelöscht.
3. **Gehärtetes Entpacken von Archiven**: Entfernt den führenden `go/`-Ordner, erhält Unix-Ausführungsrechte (`+x`) und lehnt `..`-Traversal, absolute Pfade, Windows-Laufwerkspräfixe, ausbrechende Hardlinks sowie direkte oder verkettete ausbrechende Symlinks ab.
4. **Isolierte `go version`-Prüfung**: Vor dem Abschluss führt Craft `<staged>/bin/go version` in einem **leeren temporären Verzeichnis** mit `GOTOOLCHAIN=local` aus, damit keine `go.mod` im Workspace das Ergebnis verfälschen kann.
5. **Atomare Übernahme**: Das Entpacken findet auf demselben Dateisystem unter `~/.craft/toolchains/.tmp-*` statt, schreibt eine `.craft-toolchain-ok`-Abschlussmarkierung und übernimmt das Verzeichnis atomar per `os.Rename`. Abgebrochene oder unmarkierte Verzeichnisse gelten niemals als installiert.

---

## 4. Kompatibilitätsprüfungen für `go.work` und `go.mod`

Bevor Go mit einer gepinnten Toolchain gestartet wird, validiert Craft die Versionsanforderungen in folgender Reihenfolge:
1. **`go.work`**: Sofern nicht `GOWORK=off` gesetzt ist, wird die per absolutem `GOWORK` angegebene Datei oder die nächste `go.work` ausgehend von `entry_point` aufwärts geprüft.
2. **`go.mod`**: Durchsucht die Verzeichnishierarchie ab dem aktiven `entry_point` aufwärts nach der nächsten `go.mod` (erfasst auch verschachtelte Submodule unter `cmd/` oder `services/`).

Deklariert eine der Dateien eine `go`-Version, die strikt höher ist als die in `.craft.yaml` gepinnte `toolchain`, beendet sich Craft mit einem Exit-Code ungleich null und einer klaren Fehlermeldung, statt heimlich die Toolchain zu wechseln:

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. Fehlerbehebung

Führe `craft doctor` aus, um die vollständige Versionsmatrix (`System Go`, `Craft Toolchain`, `go.mod`, `go.work`, `GOTOOLCHAIN`, `GOROOT`, `GOPATH` sowie etwaige Abweichungswarnungen) zu prüfen:

```bash
craft doctor
```

Für detailliertes Go-Toolchain-Tracing auf niedriger Ebene führe beliebige Befehle aus mit:

```bash
GODEBUG=toolchaintrace=1 craft build
```
