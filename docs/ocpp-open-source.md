# OCPP im Fork bavxhack/evcc

Dieser Fork bietet einen neuen MIT-lizenzierten Laderegler für lokale OCPP-1.6J-Stationen. Er setzt keinen evcc-Sponsoring-Token voraus. Die [Lizenzprüfung](ocpp-license-audit.md) beschreibt die Herkunft und die Grenzen dieser Aussage. Für bestehende Anlagen siehe [Migration](ocpp-migration.md).

## Einrichtung

In der Konfiguration einen Ladepunkt anlegen, „OCPP 1.6J kompatibel“ oder das passende OCPP-Modell als Hersteller auswählen und die angezeigte Serveradresse in der Station hinterlegen. Die Station baut die WebSocket-Verbindung auf. Bei getrennter Eingabe von Server und Identität die Stations-ID nur einmal anhängen. Nach der Erkennung die ID prüfen, den Anschluss wählen, validieren und sowohl Gerät als auch Ladepunkt speichern.

Bei YAML-Konfiguration können zwei Anschlüsse derselben Station und eine zweite Station so zugeordnet werden.

```yaml
ocpp:
  port: 8887
chargers:
  - name: garage-links
    type: ocpp
    stationid: garage
    connector: 1
  - name: garage-rechts
    type: ocpp
    stationid: garage
    connector: 2
  - name: hof
    type: template
    template: ocpp
    stationid: hof
    connector: 1

loadpoints:
  - title: Garage links
    charger: garage-links
    mode: off
    maxcurrent: 16
  - title: Garage rechts
    charger: garage-rechts
    mode: off
    maxcurrent: 16
  - title: Hof
    charger: hof
    mode: off
    maxcurrent: 16
```

Die Adressen lauten beispielsweise `ws://evcc.lan:8887/garage` und `ws://evcc.lan:8887/hof`. Subprotokoll ist `ocpp1.6`. Stromgrenzen sind Beispiele. Physische Absicherung, Phasen, Stationsgrenze und gemeinsame Stromkreise durch eine Fachkraft prüfen lassen. Eine funktionierende lokale Begrenzung ist auch bei Serverausfall erforderlich.

Wenn der Einrichtungsdialog eine Station als unbekannt meldet, hat evcc ihre
Stations-ID gesehen. Vergleiche die ID am Ende der WebSocket-URL mit
`stationid` des verwendeten Ladegeräts. Bei einer einzigen bereits verbundenen,
noch nicht zugeordneten Station ist auch die automatische Zuordnung möglich.
Bei mehreren Kandidaten muss die Stations-ID eindeutig konfiguriert werden.
Während der Geräteinitialisierung meldet die Oberfläche den Startstatus.

## TLS und Stationszugriff

Im Standardbetrieb ist der Listener unverschlüsselt und ohne Stationskennwort. Nur in einem vertrauenswürdigen, isolierten Netz verwenden. Für WSS den obigen OCPP-Abschnitt ersetzen.

```yaml
ocpp:
  port: 8887
  tlscert: /etc/evcc/ocpp-chain.pem
  tlskey: /etc/evcc/ocpp-key.pem
  passwordfile: /etc/evcc/stations.json
```

Die Station nutzt dann etwa `wss://evcc.lan:8887/garage`. Der DNS-Name muss zum Zertifikat passen. Die Station muss der ausstellenden CA vertrauen. Mindestversion ist TLS 1.2. Die Kennwortdatei ist ein JSON-Objekt mit Stations-ID als Schlüssel und individuellem, nicht leerem Passwort als Wert. Der Basic-Auth-Benutzername muss exakt der ID im Pfad entsprechen. Dateien nur für das Dienstkonto lesbar machen, in Docker schreibgeschützt einbinden und nach Änderungen den Dienst neu starten. Kennwörter niemals in die URL schreiben. Bei unvollständiger TLS-Konfiguration oder fehlerhafter Kennwortdatei startet der Listener nicht. Die stationsseitige Authentifizierung ist unabhängig von der RFID-Autorisierung. Lokal akzeptiert der Server Authorize. Für eine externe Freigabe den [Forwarder](agents/ocpp-forwarder.md) im Modus authorize verwenden.

## Datenfluss und Grenzen

* Der Server in `charger/ocpp` verwaltet WebSockets, Boot-Zustand, Transaktionen und Messungen. Verbindungsaufbau und Wiederverbindung gehen von der Station aus. Pro ID ist eine aktive Verbindung vorgesehen. Jeder Anschluss hat einen eigenen Regler.
* `charger/ocpp_open.go` bindet die Station an die evcc-Charger-API. Der Ladepunkt bestimmt den Sollwert aus Lademodus, PV-Überschuss, Stromgrenzen und Lastmanagement. REST und MQTT verwenden weiterhin den normalen Ladepunkt. Leistung, Energie, Phasenmessungen, SoC und Phasenumschaltung werden anhand der gemeldeten Fähigkeiten bereitgestellt.
* Eingehend unterstützt der Server BootNotification, Heartbeat, Authorize, StatusNotification, MeterValues, StartTransaction, StopTransaction und DataTransfer. Zusätzlich existieren Handler für Firmware- und Diagnosestatus sowie Security-Ereignisse. Das ist keine Zertifizierung sämtlicher optionaler Profile.
* Ausgehend verwendet die Anbindung GetConfiguration, ChangeConfiguration, ChangeAvailability, TriggerMessage, GetCompositeSchedule, SetChargingProfile und RemoteStartTransaction. RemoteStopTransaction und ClearChargingProfile stehen als explizite Connector-Methoden bereit. Die normale PV-Pause setzt das Limit auf null, damit die Transaktion bestehen bleiben kann. Die Methoden sind keine zusätzlichen REST-Endpunkte.
* Stromvorgaben werden auf Zehntelampere abgerundet. Bei wattbasierter Regelung gilt eine Nennspannung von 230 V pro Phase. Die Phasenzahl kommt von der Umschaltung oder vom Ladepunkt, sonst werden drei Phasen angenommen. Bei einphasigen Geräten die Phasen explizit konfigurieren. Eine negative oder nicht endliche Stromvorgabe wird abgelehnt.
* TxDefaultProfile gilt standardmäßig. TxProfile erfordert einen positiven Connector und eine bekannte aktive Transaktion. Ohne aktive Transaktion wird das Standardprofil verwendet. Der Treiber stellt Profile nach Neustart oder Transaktionswechsel beim Statusabruf wieder her. Nicht bestätigte Vorgaben zählen nicht als angewendet. Bei Verbindungsverlust melden Abfragen einen Timeout. Die letzte Vorgabe kann in der Station weiterwirken. Ein netzwerkunabhängiger Ladestopp ist damit nicht garantiert.
* Nur OCPP 1.6J über WebSocket. SOAP, OCPP 2.0.1 und 2.1 sind nicht implementiert. Neue Versionen benötigen eigene Nachrichten- und Profiladapter hinter der gemeinsamen evcc-Charger-API. Kein automatischer Wechsel auf ein anderes Protokoll.

## Geräte

Die [Geräteliste](ocpp-license-audit.md#vorlagen) benennt alle über den lokalen Treiber konfigurierbaren Templates. Die Geräteauswahl belegt keine Prüfung einzelner Firmwarestände. Smart Charging muss die verwendeten Profile und das Pausieren unterstützen. Die Modellspezifika und Warnungen im Assistenten beachten.
