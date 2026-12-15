# Migration zum lokalen OCPP-Treiber

1. evcc-Konfiguration und Datenbank sichern. Stations-IDs, Anschlussnummern, Firmware, zulässige Ströme und externe Autorisierungsregeln dokumentieren. Einen laufenden Vorgang vor dem Wechsel kontrolliert beenden.
2. Den Fork aus diesem Branch bauen. Offizielle evcc-Images und Distributionspakete enthalten diese Änderungen nicht automatisch.
3. Bestehende Geräte mit `type: ocpp` oder einem [OCPP-Template](ocpp-license-audit.md#vorlagen) beibehalten. Keine Änderung der Datenbank oder der URL ist für den bisherigen WS-Betrieb vorgesehen. Andere gesponserte Geräte benötigen weiterhin ihre Berechtigung.
4. Eine Station mit eindeutiger ID pro WebSocket konfigurieren. Für mehrere Anschlüsse dieselbe Stations-ID und unterschiedliche positive Connector-Nummern verwenden. Die Stationsparameter beim ersten Anschluss festlegen. Bei Bedarf [WSS einrichten](ocpp-open-source.md#tls-und-stationszugriff).
5. Zuerst im Modus „Aus“ starten. Erkennung, Steckzustand, Zählerstand und Ladegrenzen prüfen. Erst dann kontrolliert freigeben, begrenzen, pausieren und die Wiederverbindung prüfen. Bei abgewiesenen Profilen oder unerwarteten Werten den Betrieb abbrechen. Für ein Rollback die vorherige Version und die zugehörige Sicherung gemeinsam wiederherstellen.

## Optionen für type ocpp

| Schlüssel | Bedeutung |
| --- | --- |
| stationid, connector | Identität im URL-Pfad und Anschluss, standardmäßig 1. Eine leere ID nur bei einer einzelnen Station verwenden. |
| chargingprofile | TxDefaultProfile oder TxProfile |
| remotestart, idtag | Optionaler Startbefehl bei Preparing. Ohne konfiguriertes ID-Tag verwendet der Treiber die von Alfen gemeldete Plug-and-Charge-ID, sofern vorhanden und gültig. Sonst verwendet er `evcc`. |
| metervalues | Kommagetrennte Messgrößen. Ein führendes Minus schließt Messgrößen aus der automatischen Auswahl aus. |
| meterinterval, timeout | Abtastintervall und Auslöser für die Messwertabfrage, standardmäßig 10s und 30s |
| connecttimeout | Wartezeit für die erstmalige Stationsverbindung, standardmäßig 5m. Weitere Protokollanfragen haben eigene Fristen. |
| forcepowerctrl | Sollleistung in Watt verwenden |
| profilekindrelative, stacklevelzero | Relative Zeitbasis bzw. Stack-Ebene 0 erzwingen |
| nochangeavailability | Automatisches ChangeAvailability beim Einrichten auslassen |

Hersteller-Templates können andere Standardwerte einsetzen. Bei Plugchoice erfolgt die Steuerung über eine eigene Cloud-Schnittstelle. Ein Wechsel zu lokalem OCPP setzt eine entsprechend konfigurierbare Station voraus.

## Bauen und prüfen

Go gemäß go.mod und Node gemäß .node-version installieren. Im Checkout ausführen.

```sh
npm ci
go mod download
go mod verify
make ui
make build
./evcc --config /pfad/evcc.yaml
```

Für die Simulation ohne Hardware dient `./evcc --demo`. Der Demomodus sperrt die Konfigurationsoberfläche. Für die automatisierten Tests den Demoprozess vorher beenden.

```sh
make test-ui
go test ./charger/ocpp ./charger -run 'OCPP|Ocpp|WattsProfile|StationTLS|Connector|Forwarder'
go test -race ./charger/...
npx playwright install chromium
npx playwright test tests/config-ocpp.spec.ts --workers=1
```

Docker benötigt Zugriff auf die Basisimages, Alpine-Paketquellen sowie Go- und npm-Registries.

```sh
docker build -t bavxhack/evcc:ocpp .
docker run --rm -p 7070:7070 -p 8887:8887 \
  -v "$PWD/evcc.yaml:/etc/evcc.yaml:ro" \
  -v evcc-data:/root/.evcc bavxhack/evcc:ocpp evcc --config /etc/evcc.yaml
```

Bei TLS zusätzlich das Verzeichnis mit Zertifikat, Schlüssel und Stationsdatei einbinden. Ports nur im vorgesehenen Netz freigeben.


## Docker-Images für Pull Requests

Bei einem neuen oder wieder geöffneten Pull Request und bei jedem Push auf
seinen Branch baut GitHub Actions ein Docker-Image für `linux/amd64`, sofern
der Branch im selben Repository liegt. Der Workflow `PR Docker Artifact`
verwendet den jeweiligen PR-Commit. In der Zusammenfassung des Laufs stehen
der Download und der genaue `docker pull`-Befehl.

Das Actions-Artefakt bleibt 14 Tage verfügbar. Nach dem Entpacken des ZIP-Archivs
lässt sich das Image lokal importieren.

```sh
docker load -i evcc-image.tar.gz
```

Der Registry-Tag enthält die PR-Nummer und den vollständigen Commit-Hash.
Für PR 1 lässt sich nach Abschluss des Workflows der aktuelle Stand mit GitHub CLI abrufen.

```sh
pr_commit=$(gh pr view 1 --repo bavxhack/evcc --json headRefOid --jq .headRefOid)
docker pull "ghcr.io/bavxhack/evcc:pr-1-${pr_commit}"
```

Für ein privates GHCR-Paket benötigen Nutzer Leserechte auf das Paket. Ein
öffentliches Paket erlaubt den Download ohne Registry-Anmeldung. Der Workflow
benötigt Schreibzugriff auf das GHCR-Paket über das integrierte `GITHUB_TOKEN`.
