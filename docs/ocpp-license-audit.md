# OCPP-Lizenzprüfung

Ausgangspunkt ist Commit `a5efb09a2` des Forks bavxhack/evcc. Die Prüfung umfasst die Suchbegriffe OCPP und OCPP-J, Importe, Templates, Presets, Sponsoring-Schalter und Header. Die Zuordnung nach Dateien ist eine technische Einschätzung, keine Rechtebestätigung.

## Herkunft und Abgrenzung

* [LICENSE](../LICENSE) enthält den MIT-Text und das Copyright von evcc.io (andig, naltatis, premultiply). [LICENSES/exclusions.md](../LICENSES/exclusions.md) schließt sponsorpflichtige Komponenten aus. Die ursprüngliche Lizenz und die übrigen Ausnahmen bleiben bestehen.
* Das frühere `charger/ocpp.go` trug einen ausdrücklichen Vorbehalt aller Rechte. Es wurde entfernt und nicht umgelizenziert. Das Original mit seinem Hinweis bleibt in der Git-Historie. Der neue MIT-Adapter in `charger/ocpp_open.go` wurde für diesen Fork anhand der Charger-API, der Konstruktor-Signatur, der Kompatibilitätstests, der Template-Parameter und der frei verfügbaren ocpp-go-Typen geschrieben. Es gab keine organisatorisch getrennte Clean-Room-Entwicklung. Protokollreferenzen sind die [Open Charge Alliance](https://openchargealliance.org/protocols/open-charge-point-protocol/) und [ocpp-go](https://github.com/lorenzodonini/ocpp-go/tree/v0.19.0). Keine OCA-Spezifikation wird mitgeliefert.
* Die vorhandene Infrastruktur unter `charger/ocpp/` enthält keinen eigenen Lizenzvorbehalt und keine Sponsoring-Prüfung. Das betrifft instance, cs, cp, connector, forwarder, forwarder_mirror, Hilfsdateien, Tests und Status-Enums. Server und Forwarder werden auch unabhängig vom Charger-Adapter genutzt. Ihre Weiternutzung sowie die der Konfigurationsdaten und Tests stützt sich auf die MIT-Grundlizenz. **Offen bleibt**, ob die allgemeine Ausnahme auch einzelne unmarkierte Hilfsdateien oder die zuvor als sponsorpflichtig angezeigten Modellvorlagen umfassen sollte. Vor einer Weiterverteilung unter ausschließlicher MIT-Zusage den Geltungsbereich mit den Rechteinhabern klären. Der Fork erteilt keine neuen Rechte am Altbestand.
* `charger/ocpp/access.go` und die neuen Zugriffstests implementieren die TLS- und Stationsprüfung. Die bestehende Infrastruktur übernimmt Transport, Zustandsführung, Timeout, Messwerte, Trigger und Upstream-Kopplung. Der neue Regler hat keine Laufzeitreferenz auf den entfernten Treiber oder den Plugchoice-Dienst. Das gesamte evcc-Binary enthält weiterhin andere ausgeschlossene Treiber.
* `cmd/ocpp` ist der Testclient. `cmd/easee_ocpp.go` konfiguriert Easee über die Hersteller-API. `api/globalconfig/types.go`, `cmd/setup.go`, `cmd/root.go`, `core/keys/global.go`, `server/http*.go`, die OpenAPI-Schemas und `core/wrapper/chargerater.go` bilden Konfiguration, Status, Forwarder und Stromregelung ab. Kein eigener OCPP-Build-Tag oder Lizenzheader in diesen Integrationen. Das normale Build-Tag release bleibt aktiv.
* Im Frontend verwenden ChargerModal, DeviceModalBase, OcppModal, OcppStation und die Forwarder-Komponenten die Geräte- und Stationsdaten. `assets/js/utils/ocpp.ts` bildet die Adresse. Die allgemeine Sponsoring-Anzeige bleibt erhalten. Der OCPP-Preset in `util/templates/defaults.yaml`, ProtocolOCPP und `ocpp.tpl` liefern Parameter und den Gerätetyp. Diese Dateien werden nach der Projektgrundlizenz behandelt. `tests/simulator/ocppClient.ts` und `tests/config-ocpp*.spec.ts` sind Testinfrastruktur.
* `charger/plugchoice.go` ist ein gesondert ausgeschlossener Cloud-Treiber. Er und `charger/plugchoice/types.go` verwenden OCPP-Typen, aber keinen lokalen OCPP-Anschluss. Bender, Delta, Lektrico, Schneider V3 und Webasto Next verwenden Status- oder Registerbezeichnungen aus OCPP in separat ausgeschlossenen Treibern. Easee-, PC-Electric- und Zaptec-Datentypen sowie Octopus-Kraken-Testdaten enthalten ebenfalls Begriffe aus dem Protokoll. Daraus folgt keine Freigabe ihrer anderen Steuerwege. Die Sponsoring-Prüfung in `util/sponsor` ist unverändert.

## Vorlagen

Die folgenden Dateien in `templates/definition/charger/` nutzen den gemeinsamen Renderpfad. Die Zuordnung stützt sich auf die Metadaten der ursprünglichen Vorlagen. Der Dateiname für `wallbox-fw5` lautet `ocpp-wallbox-fw5.yaml`. Die Tests rendern alle 32 Definitionen einschließlich Anschlussnummer. Die Herstellerhinweise bleiben erhalten. Die Lizenzannahme für die Vorlagen ist oben erläutert.

| Template | Hersteller und Modelle | Bisherige Aliasnamen |
| --- | --- | --- |
| `ocpp-abb-tac` | ABB Terra AC (OCPP) | ocpp-abb |
| `ocpp-abl` | ABL eMH2 (OCPP), ABL eMH3 (OCPP), ABL eM4 Single (OCPP), ABL eM4 Twin (OCPP) |  |
| `ocpp-alfen` | Alfen Eve (OCPP) |  |
| `ocpp-autel` | AUTEL AC MaxiCharger, AUTEL AC Compact |  |
| `ocpp-autoaid` | Autoaid Intelligent Wallbox, Autoaid Business Wallbox |  |
| `ocpp-beny` | ZJ Beny BCP EV charger |  |
| `ocpp-chargeamps` | Charge Amps Halo |  |
| `ocpp-easee` | Easee Home (OCPP), Easee Charge (OCPP), Easee Charge Lite (OCPP), Easee Charge Core (OCPP) |  |
| `ocpp-elecq` | Elecq Home, Elecq Biz, Elecq Station |  |
| `ocpp-enercab` | enercab smart, eledio go |  |
| `ocpp-enplus` | EN+ AC EV Charger, Alpha ESS Smile-G3-EVCT11 |  |
| `ocpp-entratek` | EntraTek Power Dot Fix, EntraTek Power Dot Pro 2 |  |
| `ocpp-esolutions` | Free2move eSolutions eProWallbox |  |
| `ocpp-evbox-elvi` | EVBox Elvi | elvi |
| `ocpp-foxess` | FoxESS AC EV Charger (OCPP) |  |
| `ocpp-goe` | go-e Charger Gemini flex 2.0 (OCPP), go-e Charger Gemini 2.0 (OCPP), go-e Charger Gemini flex (OCPP), go-e Charger Gemini (OCPP), go-e Charger CORE (OCPP), go-e Charger V3 (OCPP), go-e Charger PRO (OCPP), Fronius Wattpilot (OCPP) | ocpp-fronius-wattpilot |
| `ocpp-grizzl-e` | Grizzl-E Mini Connect |  |
| `ocpp-hager` | Hager witty one, Hager witty plus, Hager witty pro, Hager witty park 2 |  |
| `ocpp-homecharge` | Homecharge Homecharger | homecharge |
| `ocpp-huawei` | Huawei SCharger-7KS-S0, Huawei SCharger-22KT-S0 |  |
| `ocpp-kathrein` | Kathrein KWB-AC20 (OCPP), Kathrein KWB-AC35 (OCPP), Kathrein KWB-AC40 (OCPP), Kathrein KWB-AC60 (OCPP), Kathrein KWB-AC40 E (OCPP), Kathrein KWB-AC60 E (OCPP) |  |
| `ocpp-mennekes-4you` | Mennekes AMTRON 4You 400 (OCPP), Mennekes AMTRON 4You 500 11 kW (OCPP), Mennekes AMTRON 4You 500 22 kW (OCPP), Mennekes AMTRON 4Business 600 (OCPP), Mennekes AMTRON 4Business 700 11 kW (OCPP), Mennekes AMTRON 4Business 700 22 kW (OCPP) |  |
| `ocpp-mennekes-acu` | Mennekes eMobility Gateway (ACU), Mennekes Smart (ACU), Mennekes Smart T (ACU) |  |
| `ocpp-necharge` | NEcharge Pro |  |
| `ocpp-orbis` | Orbis Viaris | orbis-viaris |
| `ocpp-rheidon` | Rheidon PC200, Rheidon PC200 Pro |  |
| `ocpp-solaredge` | SolarEdge ONE EV Charger, SolarEdge ONE EV Charger Pro |  |
| `ocpp-sungrow` | Sungrow AC011E |  |
| `wallbox-fw5` | wallbox Pulsar Plus (FW 5.x), wallbox Pulsar Max (FW 5.x), wallbox Commander 2 (FW 5.x), wallbox Copper SB (FW 5.x) | pulsarplus-fw5 |
| `ocpp-wallbox` | wallbox Pulsar Plus, wallbox Pulsar Max, wallbox Commander 2, wallbox Copper SB | pulsarplus |
| `ocpp-zaptec` | Zaptec Go (OCPP) |  |
| `ocpp` | OCPP 1.6J compatible |  |

## Abhängigkeiten

`go.mod` führt github.com/lorenzodonini/ocpp-go v0.19.0. Das replace verweist auf [github.com/evcc-io/ocpp-go a8aa5fef8a9e](https://github.com/evcc-io/ocpp-go/tree/a8aa5fef8a9e). Die LICENSE-Dateien beider heruntergeladenen Module enthalten MIT und den Copyright-Vermerk von 2019. Der Fork enthält die benötigte ws.Server-Schnittstelle und ws.WithServerTLSConfig. Upstream v0.19.0 definiert Server als konkreten Typ und NewServer ohne Optionen. Ein bloßes Entfernen von replace wäre inkompatibel. Die anderen Ersetzungen für Modbus, spine-go und eebus-go sind keine OCPP-Adapter. go.sum bleibt unverändert. Gorilla WebSocket ist durch den WSS-Test ein direkter Import derselben Version.

Der Bericht aus `go tool go-licenses report ./charger/ocpp ./cmd/ocpp` ordnet die externen Bibliotheken wie folgt zu. Das Werkzeug erkennt lokale Ausnahmen nicht automatisch. Bei einigen Modulen fehlte die URL der Lizenzdatei, die Lizenz wurde im Modul erkannt. Die Liste betrifft diesen Paketgraphen, nicht sämtliche unabhängigen evcc-Geräte.

* **Apache-2.0** – `github.com/Masterminds/goutils`, `github.com/spf13/cobra`, `go.uber.org/mock/gomock`, `go.yaml.in/yaml/v4`
* **BSD-2-Clause** – `github.com/gorilla/websocket`
* **BSD-3-Clause** – `dario.cat/mergo`, `github.com/google/uuid`, `github.com/gorilla/mux`, `github.com/spf13/pflag`, `golang.org/x/crypto`, `golang.org/x/oauth2`, `golang.org/x/sys`, `golang.org/x/text`
* **ISC** – `github.com/coder/websocket`
* **MIT** – `github.com/Masterminds/semver/v3`, `github.com/Masterminds/sprig/v3`, `github.com/asaskevich/EventBus`, `github.com/benbjohnson/clock`, `github.com/cenkalti/backoff/v4`, `github.com/fatih/structs`, `github.com/gabriel-vasile/mimetype`, `github.com/go-playground/locales`, `github.com/go-playground/universal-translator`, `github.com/go-playground/validator/v10`, `github.com/go-viper/mapstructure/v2`, `github.com/huandu/xstrings`, `github.com/leodido/go-urn`, `github.com/lorenzodonini/ocpp-go`, `github.com/mitchellh/copystructure`, `github.com/mitchellh/reflectwalk`, `github.com/relvacode/iso8601`, `github.com/samber/lo`, `github.com/shopspring/decimal`, `github.com/sirupsen/logrus`, `github.com/spf13/cast`, `github.com/spf13/jwalterweatherman`, `gopkg.in/go-playground/validator.v9`

Die Go-Standardbibliothek steht unter der Go-BSD-Lizenz. Für die verwendeten Webtests weisen die installierten Paketmanifeste ws und axios als MIT und @playwright/test als Apache-2.0 aus. Es wurden keine neuen npm-Pakete hinzugefügt. Bei der Verteilung die Originalhinweise und Lizenztexte der eingebundenen Bibliotheken einschließlich etwaiger NOTICE-Dateien mitliefern. Die MIT-Kennzeichnung des neuen Treibers ersetzt diese Pflichten nicht.
