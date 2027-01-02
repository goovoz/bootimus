#  Leitfaden zur Client-Verwaltung

Kompletter Leitfaden zur Verwaltung von Netzwerk-Boot-Clients mit MAC-basierter Zugriffskontrolle.

##  Inhaltsverzeichnis

- [Überblick](#überblick)
- [Client-Detailseite](#client-detailseite)
- [Clients hinzufügen](#clients-hinzufügen)
- [Client-Berechtigungen](#client-berechtigungen)
- [Öffentliche vs. private Images](#öffentliche-vs-private-images)
- [Client-Statistiken](#client-statistiken)
- [Bulk-Operationen](#bulk-operationen)
- [Next-Boot-Aktion](#next-boot-aktion)
- [Boot-Menü eines Clients in der Vorschau ansehen](#boot-menü-eines-clients-in-der-vorschau-ansehen)
- [Von iSCSI oder AoE booten](#von-iscsi-oder-aoe-booten)
- [Bereitstellungsprofile](#bereitstellungsprofile)
- [Wake-on-LAN](#wake-on-lan)
- [BMC-Stromsteuerung](#bmc-stromsteuerung)
- [Remote-Konsole](#remote-konsole)
- [Hardware-Inventar](#hardware-inventar)
- [Fehlersuche](#fehlersuche)

## Überblick

Bootimus nutzt MAC-Adress-basierte Zugriffskontrolle, um zu steuern, welche Clients booten dürfen und auf welche ISOs sie zugreifen können. Das gibt dir granulare Kontrolle über deine Netzwerk-Boot-Umgebung.

### Kernkonzepte

- **Client**: Ein Netzwerk-Boot-Gerät, identifiziert per MAC-Adresse
- **Statischer Client**: Manuell angelegt oder aus einem entdeckten Client hochgestuft — ein permanenter Eintrag
- **Entdeckter Client**: Automatisch angelegt, wenn ein unbekanntes Gerät per PXE bootet (wie ein DHCP-Lease)
- **Enabled**: Client darf booten (taucht im Boot-Menü auf)
- **Disabled**: Client darf nicht booten (Zugriff aufs Boot-Menü geblockt)
- **Zugewiesene Images**: Wenn ein Client zugewiesene Images hat, sieht er **nur diese** (nicht die volle Public-Liste)
- **Öffentliche Images zeigen**: Wenn zusätzlich zu zugewiesenen Images aktiviert, sieht der Client sowohl zugewiesene als auch öffentliche Images
- **Next-Boot-Aktion**: Einmaliger Boot-Image-Override, der sich nach Nutzung automatisch löscht
- **Bootloader-Set**: Optionaler Override des initialen Bootloaders für diesen Client
- **Auto-Installations-Variablen**: Benannte Werte, die Auto-Install-Dateien als `{{VAR.<name>}}` zur Verfügung stehen; Gruppenvariablen sind Defaults, Client-Variablen überschreiben sie (siehe [Auto-Install](auto-install.md#variablen))

### Client-Auto-Discovery

Wenn ein unbekanntes Gerät per PXE bootet, legt Bootimus automatisch einen **entdeckten** Client-Eintrag an, mit:
- MAC-Adresse aus dem PXE-Request
- Hardware-Inventar (CPU, Speicher, Hersteller, Seriennummer, NIC)
- Enabled, mit standardmäßig sichtbaren öffentlichen Images

Entdeckte Clients tauchen in der Clients-Tabelle mit einem "Discovered"-Badge auf. Du kannst sie mit dem Button **"Make Static"** zu statischen Clients hochstufen, was sie als permanente Einträge registriert. Wenn ein zuvor gelöschter Client erneut per PXE bootet, wird er automatisch wiederhergestellt.

### Datenbank-Modi

**SQLite-Modus**:
- Clients in SQLite-Datenbank gespeichert
- Image-Zuweisungen im JSON-Feld `allowed_images` gespeichert
- Ideal für Single-Server-Deployments

**PostgreSQL-Modus**:
- Clients in PostgreSQL-Datenbank gespeichert
- Image-Zuweisungen über Many-to-Many-Beziehungstabelle
- Bessere Performance für große Deployments

## Client-Detailseite

Ein Klick auf eine Zeile in der Client-Liste öffnet die Detailseite des Clients statt des Bearbeitungsformulars. Die Seite ist verlinkbar (`#clients/<mac>` in der Adressleiste), und die Zurück-Taste des Browsers führt zur Liste zurück.

Die Seite zeigt:

- **Kopfzeile**: Name, MAC-Adresse, statisch oder entdeckt, Aktivierungsstatus, Registrierungsstatus, den Status der letzten unbeaufsichtigten Installation, eine anstehende Next-Boot-Aktion und die Client-Gruppe.
- **Aktionen**: Edit (öffnet das gewohnte Bearbeitungsformular), Make Static, Wake, Next Boot, Installieren (löscht den Rechner und [installiert ihn unbeaufsichtigt](auto-install.md#installieren-ohne-eigene-datei)), BMC-Stromsteuerung mit aktuellem Stromstatus, Open Console, Preview Menu, Capture Disk, Deploy Image und Delete. Schreibgeschützte Nutzer sehen die Seite ohne die Buttons, die etwas ändern.
- **Übersicht**: letzter Boot, Anzahl der Boots, Bootloader-Set, erlaubte Images, SAN-Ziel, Auto-Install-Datei, BMC-Einstellungen und Zeitstempel.
- **Bereitstellung**: Client-Gruppe, anstehender Next Boot, Installationsstatus und Zugehörigkeit zu einem Kubernetes-Cluster, danach das wirksame Bereitstellungsprofil (das eigene des Clients oder das von der Gruppe geerbte, verlinkt mit dem Tab Deployment Profiles), die Registrierungsregel, die den Client registriert hat, mit dem Zeitpunkt (oder "manually added" bei statischen Clients) und eine Tabelle der wirksamen Einstellungen mit Image, Auto-Install-Datei, SAN-Ziel, Bootloader-Set, Sichtbarkeit öffentlicher Images, Erststart-Aktion und Disk-Image, jeweils mit der Herkunft des Werts: vom Client selbst, seinem Profil, dem Profil der Gruppe, der Gruppe oder vom Standard. Bei einem entdeckten Client, den noch keine Regel und keine Person zugeordnet hat, sehen Administratoren den Button **Re-evaluate rules**, der die aktivierten Registrierungsregeln erneut ausführt.
- **Aktivität**: Anzahl der Boots, unbeaufsichtigten Installationen, Disk-Imaging-Jobs und Inventarmeldungen.
- **Hardware**: das neueste Inventar mit einer Verlaufsansicht, die Werte hervorhebt, die sich zwischen zwei Meldungen geändert haben.
- **Installationen**: die Datensätze der unbeaufsichtigten Installationen mit Status und Meldungen.
- **Zeitleiste**: alle für den Client aufgezeichneten Ereignisse, zusammengeführt und neueste zuerst: Boot-Versuche, Installationsfortschritt, Disk-Imaging-Jobs, proxyDHCP-Anfragen, die der PXE-Debug-Recorder noch vorhält, und für Administratoren Einträge des Audit-Logs zu diesem Client. **Load more** blättert weiter zurück.

Die Zeitleiste gibt es auch über die API:

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&limit=50"

# Nächste Seite mit dem Cursor aus der vorherigen Antwort
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&before=2026-10-25T09:00:00Z"
```

Jeder Eintrag hat `time`, `kind` (`boot`, `install`, `disk`, `dhcp` oder `audit`), `title`, `detail` und `status` (`ok`, `failed`, `pending` oder `info`).

## Clients hinzufügen

### Per Web-Oberfläche

1. Zum Admin-Panel navigieren: `http://your-server:8081`
2. Tab **"Clients"** öffnen
3. Auf Button **"Add Client"** klicken
4. Details ausfüllen:
   - **MAC-Adresse**: `00:11:22:33:44:55` (Pflicht)
   - **Name**: Anzeigename (z.B. "Lab Server 1")
   - **Beschreibung**: Zusätzliche Details (optional)
   - **Enabled**: Anhaken, um Boot zuzulassen
5. Auf **"Create Client"** klicken

### Per API

```bash
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address": "00:11:22:33:44:55",
    "name": "Lab Server 1",
    "description": "Dell PowerEdge R720",
    "enabled": true
  }'
```

### MAC-Adress-Format

Bootimus akzeptiert MAC-Adressen in diesen Formaten:
- `00:11:22:33:44:55` (mit Doppelpunkten, bevorzugt)
- `00-11-22-33-44-55` (mit Bindestrichen, wird auto-konvertiert)
- `001122334455` (ohne Trennzeichen, wird auto-konvertiert)

Alle Formate werden auf lowercase mit Doppelpunkten normalisiert.

## Client-Berechtigungen

### Ein Bootloader-Set wählen

Das Bootloader-Set für den initialen PXE-Download wird in dieser Reihenfolge bestimmt:

1. Bootloader-Set des Clients
2. Bootloader-Set der Client-Gruppe
3. Global aktives Bootloader-Set

Wähle ein Set im Bearbeiten-Dialog des Clients oder lass **Default (global setting)** stehen,
um das der Gruppe und dann die globale Einstellung zu erben.

Die Auswahl pro Client und Client-Gruppe braucht das eingebaute proxyDHCP von
Bootimus, weil es die MAC-Adresse aus dem PXE-Request nutzt, um einen Boot-Dateinamen
mit Set-Angabe anzukündigen. Externe DHCP-Server kündigen weiterhin ihren fest
konfigurierten Dateinamen an und verwenden daher das global aktive Set.

### Images einem Client zuweisen

**Per Web-Oberfläche**:
1. **"Edit"** in der Client-Zeile klicken
2. Images aus dem Multi-Select-Dropdown wählen
3. **"Update Client"** klicken

**Per API**:
```bash
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address": "00:11:22:33:44:55",
    "image_filenames": [
      "ubuntu-24.04-live-server-amd64.iso",
      "debian-13.2.0-amd64-netinst.iso",
      "archlinux-2025.12.01-x86_64.iso"
    ]
  }'
```

### Client-Berechtigungen ansehen

**Per Web-Oberfläche**:
- Die zugewiesenen Images eines Clients werden im Edit-Modal angezeigt

**Per API**:
```bash
# Client-Details inkl. zugewiesener Images abrufen
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq
```

**Antwort**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "mac_address": "00:11:22:33:44:55",
    "name": "Lab Server 1",
    "description": "Dell PowerEdge R720",
    "enabled": true,
    "boot_count": 15,
    "last_boot": "2025-01-02T10:30:00Z",
    "allowed_images": [
      "ubuntu-24.04-live-server-amd64.iso",
      "debian-13.2.0-amd64-netinst.iso"
    ]
  }
}
```

## Öffentliche vs. private Images

### Öffentliche Images

Öffentliche Images stehen **allen Clients** zur Verfügung, sogar nicht registrierten.

**Anwendungsfälle**:
-  Rescue-/Recovery-ISOs
-  Netzwerk-Diagnose-Tools
-  Gängige Deployment-Images
-  Offene Lab-Umgebungen

**Image öffentlich machen**:
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": true}'
```

### Private Images

Private Images sind **nur für zugewiesene Clients** verfügbar.

**Anwendungsfälle**:
-  Sensitive oder lizenzierte Images
-  Client-spezifische Deployments
-  Eingeschränkte Umgebungen
-  Beta-/Test-Images

**Image privat machen**:
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=windows.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": false}'
```

### Zugriffskontroll-Matrix

| Client-Status | Was er sieht |
|--------------|---------------|
| **Enabled + zugewiesen** | Nur seine zugewiesenen Images |
| **Enabled + keine Zuweisungen** | Alle öffentlichen Images |
| **Disabled** | Alle öffentlichen Images |
| **Nicht registriert** | Alle öffentlichen Images |

## Client-Statistiken

Bootimus trackt Boot-Statistiken pro Client:

- **Boot Count**: Gesamtzahl der Boot-Versuche
- **Last Boot**: Zeitstempel des letzten Boots
- **Success Rate**: Prozentsatz erfolgreicher Boots

### Statistiken ansehen

**Per Web-Oberfläche**:
- Statistiken werden in der Clients-Tabelle angezeigt

**Per API**:
```bash
# Alle Clients mit Statistiken
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | jq '.data[] | {name, boot_count, last_boot}'

# Top-Clients nach Boot-Count
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data | sort_by(.boot_count) | reverse | .[0:10] | .[] | {name, boot_count}'
```

### Boot-Logs

Detaillierte Boot-Logs pro Client ansehen:

```bash
# Boot-Logs nach MAC-Adresse filtern
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'
```

## Bulk-Operationen

### Clients in Bulk hinzufügen

```bash
#!/bin/bash
# bulk-add-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Format: MAC:NAME:DESCRIPTION
CLIENTS=(
  "00:11:22:33:44:01:Server-01:Production Web Server"
  "00:11:22:33:44:02:Server-02:Production Database Server"
  "00:11:22:33:44:03:Server-03:Production Cache Server"
  "00:11:22:33:44:10:Workstation-01:Developer Laptop"
  "00:11:22:33:44:11:Workstation-02:QA Testing Machine"
)

for entry in "${CLIENTS[@]}"; do
  IFS=':' read -r mac name description <<< "$entry"

  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
    -H "Content-Type: application/json" \
    -d "{
      \"mac_address\":\"$mac\",
      \"name\":\"$name\",
      \"description\":\"$description\",
      \"enabled\":true
    }"

  echo "Added $name ($mac)"
  sleep 0.5
done
```

### Images in Bulk zuweisen

```bash
#!/bin/bash
# bulk-assign-images.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Ubuntu und Debian an alle Server zuweisen
SERVER_MACS=(
  "00:11:22:33:44:01"
  "00:11:22:33:44:02"
  "00:11:22:33:44:03"
)

IMAGES='["ubuntu-24.04-live-server-amd64.iso","debian-13.2.0-amd64-netinst.iso"]'

for mac in "${SERVER_MACS[@]}"; do
  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
    -H "Content-Type: application/json" \
    -d "{\"mac_address\":\"$mac\",\"image_filenames\":$IMAGES}"

  echo "Assigned images to $mac"
done
```

### Bulk Enable/Disable

```bash
#!/bin/bash
# bulk-enable.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Alle Clients holen und aktivieren
macs=$(curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[].mac_address')

for mac in $macs; do
  curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=$mac" \
    -H "Content-Type: application/json" \
    -d '{"enabled":true}'
  echo "Enabled $mac"
done
```

### Client-Liste exportieren

```bash
#!/bin/bash
# export-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

echo "MAC Address,Name,Description,Enabled,Boot Count,Last Boot"

curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[] | [.mac_address, .name, .description, .enabled, .boot_count, .last_boot] | @csv'
```

### Clients aus CSV importieren

```bash
#!/bin/bash
# import-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"
CSV_FILE="clients.csv"

# Header-Zeile überspringen und CSV verarbeiten
tail -n +2 "$CSV_FILE" | while IFS=',' read -r mac name description enabled; do
  # Anführungszeichen aus CSV-Werten entfernen
  mac=$(echo $mac | tr -d '"')
  name=$(echo $name | tr -d '"')
  description=$(echo $description | tr -d '"')
  enabled=$(echo $enabled | tr -d '"')

  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
    -H "Content-Type: application/json" \
    -d "{
      \"mac_address\":\"$mac\",
      \"name\":\"$name\",
      \"description\":\"$description\",
      \"enabled\":$enabled
    }"

  echo "Imported $name ($mac)"
done
```

## Next-Boot-Aktion

Setze für einen Client ein einmaliges Boot-Image. Beim nächsten PXE-Boot startet der Client dieses Image, ohne im Menü zu warten. Die Aktion löscht sich nach Nutzung automatisch — folgende Boots laufen wieder normal.

### Per Web-Oberfläche

1. **"Next Boot"** in einer Client-Zeile klicken
2. Image aus dem Dropdown wählen
3. **"Set Next Boot"** klicken, um nur das Image zu setzen, oder **"Set & Wake"**, um zusätzlich ein Wake-on-LAN-Paket zu schicken

### Per API

```bash
# Next-Boot-Image setzen
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":"ubuntu-24.04.iso"}'

# Next-Boot-Aktion löschen
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":""}'
```

### Verhalten

- Der Client startet das Image sofort, ohne im Menü zu warten
- Das klappt auch, wenn das Netzwerkmenü mit einem Passwort gesperrt ist. Der Rest des Menüs bleibt gesperrt. Images mit eigenem Passwort und SAN-Ziele warten weiterhin, bis jemand das Menü entsperrt
- Wenn der Client nicht bootet, bevor die Aktion verbraucht ist, löscht sich der Next-Boot beim ersten PXE-Request
- Leere Gruppen werden aus dem Menü ausgeblendet, wenn ein Client zugewiesene Images hat

## Boot-Menü eines Clients in der Vorschau ansehen

Rendere das exakte iPXE-Skript, das ein Client erhalten wird, ohne auf seinen PXE-Boot zu warten. Die Vorschau hat keine Nebenwirkungen: nichts wird ins Boot-Log geschrieben, die Next-Boot-Aktion des Clients wird nicht verbraucht, und der Cluster-Enrolment-Zustand bleibt unangetastet.

### Per Web-Oberfläche

- Klicke **"Preview Menu"** in einer Client-Zeile, oder
- Öffne **Boot Menu** → **Preview as Client** und gib eine MAC-Adresse ein (oder lass `unknown` für einen nicht registrierten Client stehen). Der Emulator neben den Einstellungen lädt das Menü dieses Clients; **Open with script** öffnet es zusammen mit dem Skript

Die Vorschau öffnet sich in einem Emulator, der das Skript wie iPXE ausführt, auf einem Bildschirm mit 80 mal 25 Zeichen. Eine zweite Ansicht enthält das Skript selbst mit den Buttons **Copy** und **Download**. Das Modal zeigt außerdem, ob die MAC ein registrierter Client ist, ob er das normale Menü oder einen Cluster-Install-Boot bekäme, und ein eventuell anstehendes Next-Boot-Image.

### Den Emulator benutzen

- Klicke auf den Bildschirm oder wechsle mit Tab dorthin und benutze Pfeiltasten, Bild auf, Bild ab, Pos1, Ende, Eingabe, Esc und eventuelle Tastenkürzel wie am Client. Du kannst auch auf einen Eintrag klicken oder die Buttons **Up**, **Down**, **Enter** und **Esc** benutzen. Mit Tab oder Umschalt+Tab verlässt du den Bildschirm.
- Der ausgewählte Eintrag und seine Position stehen unter dem Bildschirm, und Screenreader können das ganze Menü als Text vorlesen.
- Der Countdown steht, bis du auf **Run the countdown** klickst; während du liest, wird also nichts gewählt. Der Text unter dem Bildschirm nennt den Eintrag, den ein Client starten würde.
- Die Auswahl eines Eintrags endet mit einem Ergebnis: Kernel samt Argumenten und weiteren Dateien, Netzwerklaufwerk, das Programm, an das der Client übergeben würde, oder ein Neustart. Nichts wird heruntergeladen oder gestartet. **Carry on as if it failed** folgt der Fehlerbehandlung des Skripts.
- **Firmware** wechselt zwischen UEFI und BIOS, für Skripte, die beide unterschiedlich behandeln.
- Was der Emulator nicht nachbilden kann, steht unter dem Bildschirm: unbekannte Befehle, Client-Einstellungen ohne bekannten Wert, Bilder und genaue Farben. Ein Skript, das nie anhält, wird nach 2000 Befehlen beendet.

Auf der Seite **Boot Menu** zeigt der Emulator auch Einstellungen, die du noch nicht gespeichert hast, und kennzeichnet sie als nicht gespeichert. Ein neues Passwort musst du vor dem Testen speichern.

Der Emulator folgt aktuellen iPXE-Loadern. Dem alten Loader-Set `default` fehlen Passwortformulare; Clients damit können diese Abfragen nicht anzeigen. Der Bildschirm eines Clients kann wegen Auflösung, Schriftart und Zeichen außerhalb von ASCII auch anders aussehen.

### Passwörter testen

Administratoren können an einer emulierten Abfrage ein echtes Passwort eingeben. Bootimus prüft es mit demselben Code, der Clients antwortet, und das Menü läuft danach wie am Client weiter: Ein falsches Passwort wird abgelehnt, das richtige entsperrt das Menü oder das Image. Das gilt für das Menüpasswort, Image-Passwörter und Images im gesperrten Menü.

- Passwörter werden im Body einer HTTPS-Anfrage gesendet, nie in einer URL, und weder protokolliert noch im Browser behalten. Ohne Admin-HTTPS zeigt der Emulator das "unavailable"-Menü, das auch Clients bekommen.
- Pro Nutzer sind 20 Tests pro Minute möglich. Sie werden getrennt von Clients gezählt, Tests sperren also nie einen Client aus.
- Schreibgeschützte Nutzer sehen die Abfrage; zum Testen eines Passworts ist ein Administrator nötig.

### Per API

```bash
# Vorschau für einen bestimmten Client
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/menu-preview?mac=00:11:22:33:44:55"

# Vorschau des anonymen Menüs, das ein nicht registrierter Client bekommt
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients/menu-preview
```

Die Antwortdaten enthalten `mac`, `known_client`, `client_name`, `next_boot_image`, `kind` (`menu` oder `install`), `script` und `script_url`, die Adresse, von der ein Client es laden würde. Der optionale Parameter `draft` nimmt ein JSON-Objekt mit noch nicht gespeicherten Einstellungen des Boot-Menüs an (`title`, `menu_timeout`, `default_menu_item`, `locked_menu_local_boot`, `locked_menu_timeout`). Schreibgeschützte Nutzer dürfen diesen Endpunkt aufrufen. SAN-Passwörter sind für sie maskiert.

## Von iSCSI oder AoE booten

Clients können ein Betriebssystem booten, das auf einer SAN-Platte statt auf einer lokalen liegt. Bootimus übergibt die Platte mit iPXEs `sanboot`-Befehl an die Firmware, deshalb funktioniert hier alles, was mit iPXE von einem SAN booten kann: iSCSI- und ATA-over-Ethernet-Targets sowie rohe Disk-Images über HTTP. Bootimus hostet die Platten nicht; richte ein Target auf einen Storage-Server, den du ohnehin betreibst.

### Ein Target definieren

**Clients** → **SAN Targets** → **Add SAN Target**:

| Feld | Bedeutung |
|------|-----------|
| Name | Erscheint im Boot-Menü als "Boot from SAN: *name*" |
| SAN URI | Die iPXE-SAN-URI, zum Beispiel `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`, `aoe:e0.0` oder `http://10.0.0.5/disk.img` |
| Initiator IQN | Optional. `{{MAC}}` wird durch die MAC-Adresse des Clients ohne Doppelpunkte ersetzt, sodass ein Target viele Clients mit unterschiedlichen Initiator-Namen bedienen kann |
| CHAP | Optional Benutzername und Passwort, plus Reverse-CHAP-Zugangsdaten (mutual CHAP), falls das Target sie verlangt |

Das iSCSI-URI-Format ist `iscsi:<server>:<protocol>:<port>:<lun>:<iqn>`. Lass Protokoll, Port und LUN für die Defaults leer, wie im Beispiel oben.

### Ein Target zuweisen

Öffne einen Client (oder eine Client-Gruppe) und wähle das Target unter **SAN Target**. Ein Client ohne eigenes Target erbt das der Gruppe. Das Menü des Clients bekommt einen Eintrag "Boot from SAN"; hake **Boot from SAN by default** an, damit das Menü beim Ablauf des Timeouts auf diesen Eintrag fällt und eine neu gestartete Maschine direkt wieder vom SAN hochkommt. Ein anstehendes Next-Boot-Image hat weiterhin Vorrang, und die üblichen Images bleiben wählbar.

Für einen einmaligen SAN-Boot wähle das Target unter **Next Boot**; es wird nach den Images aufgeführt und löscht sich nach einem Boot wie jede andere Next-Boot-Aktion.

### Beispiel-Targets

Ein Linux-Target mit `tgt`:

```bash
sudo tgtadm --lld iscsi --op new --mode target --tid 1 -T iqn.2024-01.lan:disk0
sudo tgtadm --lld iscsi --op new --mode logicalunit --tid 1 --lun 1 -b /srv/iscsi/disk0.img
sudo tgtadm --lld iscsi --op bind --mode target --tid 1 -I ALL
```

Target-URI: `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`

Mit LIO (`targetcli`) legst du einen fileio- oder block-Backstore, eine IQN, eine LUN und ein Portal an und deaktivierst entweder die Authentifizierung für die TPG oder setzt `userid`/`password` (und `mutual_userid`/`mutual_password`) passend zu den CHAP-Feldern hier.

**Windows** installiert und bootet über iPXEs SAN-Hook von iSCSI: boote den Windows-Installer aus dem Menü, während dem Client ein Target zugewiesen ist, und der Installer sieht die iSCSI-Platte als lokales Laufwerk. Setze nach der Installation **Boot from SAN by default**, damit die Maschine bei jedem Boot dorthin zurückkehrt. Windows braucht den Netzwerktreiber für die NIC, von der es gebootet hat; die meisten modernen Intel- und Realtek-NICs deckt der Installer ab.

### Vorbehalte

- CHAP-Zugangsdaten landen im iPXE-Skript, das der bootende Client über unverschlüsseltes HTTP holt. Behandle das Boot-Netzwerk als vertrauenswürdig, so wie du es für Auto-Install-Antwortdateien ohnehin tust.
- iPXEs `sanboot` setzt einen Bootloader auf der SAN-Platte voraus; es installiert nichts.
- Schreibgeschützte Nutzer sehen die Targets, aber nicht die CHAP-Passwörter.

## Bereitstellungsprofile

Wenn mehrere Clients dasselbe Image, dieselben Konten und Installationseinstellungen, dasselbe SAN-Ziel oder Bootloader-Set bekommen sollen, lege diese Einstellungen in ein Bereitstellungsprofil und weise es den Clients oder ihrer Gruppe zu, statt jeden Client einzeln auszufüllen. Die eigenen Einstellungen eines Clients haben immer Vorrang vor seinem Profil, und das Profil eines Clients vor dem seiner Gruppe. Der Client-Editor zeigt unter **Effective settings** das Ergebnis. Vorrang, Erststart-Aktionen und Beispiele beschreibt der [Leitfaden für Bereitstellungsprofile](deployment-profiles.md); sein Abschnitt zu den [automatischen Registrierungsregeln](deployment-profiles.md#automatische-registrierungsregeln) erklärt, wie neu entdeckte Rechner automatisch in eine Gruppe und ein Profil kommen.

## Wake-on-LAN

Sende ein WOL-Magic-Paket, um einen Client aus der Ferne aufzuwecken. Kombiniere das mit **Next Boot**, um eine Maschine zu wecken und sie in ein bestimmtes Image booten zu lassen.

### Eine Gruppe aufwecken

**Wake All (WOL)** weckt die aktivierten Mitglieder über die an der Gruppe gespeicherte Broadcast-Adresse oder, wenn das Feld leer ist, über den Server-Standard. Die einzelnen **Wake**-Buttons verwenden den Server-Standard. Prüfe also die Einstellung der Gruppe, wenn das Wecken einzeln klappt, aber nicht für die Gruppe.

Bootimus sendet das erste Paket, bevor es meldet, dass das Wecken der Gruppe begonnen hat. Schlägt dieser Versand fehl, erscheint der Fehler in der Oberfläche, und die übrigen Mitglieder werden nicht versucht. Andernfalls werden die restlichen Pakete im Hintergrund mit der konfigurierten Staffelverzögerung gesendet. Spätere Fehler findest du in den Log-Einträgen `ClientGroup wake` des Servers. Ein erfolgreicher Versand bestätigt nicht, dass ein Rechner aufgewacht ist.

### Per API

```bash
# Client aufwecken
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55"

# Aufwecken mit eigener Broadcast-Adresse
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"broadcast_addr":"192.168.1.255"}'
```

## BMC-Stromsteuerung

Clients mit einem Baseboard Management Controller lassen sich über den Client-Bearbeiten-Dialog, über die Bulk-Aktionen der Client-Gruppe und über geplante Aufgaben ein-, ausschalten und neu starten. Zwei Protokolle werden unterstützt:

| Protokoll | Typische Hardware | Standardport | Hinweise |
|---|---|---|---|
| **Redfish** (Standard) | Server mit iDRAC, iLO, XClarity, OpenBMC oder einem anderen DMTF-Redfish-BMC | 443 | HTTPS mit Basic Authentication |
| **Intel AMT** | Business-Desktops und Mini-PCs mit Intel vPro, etwa die Dell-OptiPlex-Micro-Reihe | 16992 (16993 mit TLS) | HTTP Digest Authentication; AMT muss zuerst im Firmware-Setup (MEBx) eingerichtet werden |

Der BMC-Host wird immer pro Client gesetzt, weil jeder BMC eine eigene Adresse hat. Protokoll, Port, Benutzername, Passwort und die Option *Skip TLS verify* lassen sich pro Client setzen oder von der Client-Gruppe erben, sodass du für eine Flotte gleicher Rechner die Zugangsdaten nur einmal eingeben musst.

Bei Intel AMT bestimmt der Port den Transport: Lass ihn leer oder setze 16992 für unverschlüsseltes HTTP, oder setze 16993 für TLS. Hake *Skip TLS verify* an, wenn der Rechner sein selbstsigniertes Zertifikat verwendet.

### Stromaktionen

Dieselben Aktionsnamen gelten für beide Protokolle:

| Aktion | Redfish | Intel AMT |
|---|---|---|
| `On` | On | Power On |
| `ForceOff` | ForceOff | Power Off (Soft) |
| `ForceRestart` | ForceRestart | Master Bus Reset |
| `GracefulShutdown` | GracefulShutdown | Power Off (Soft, Graceful) |
| `GracefulRestart` | GracefulRestart | Master Bus Reset (Graceful) |

Bei Intel AMT werden die sanften (graceful) Aktionen nur angeboten, solange der Rechner eingeschaltet ist und im Betriebssystem der [Intel Local Manageability Service](https://github.com/intel/lms) läuft. Bootimus prüft, welche Zustände der Rechner gerade anbietet, und meldet einen klaren Fehler, statt auf ein hartes Ausschalten zurückzufallen.

### Per API

```bash
# Protokoll und Zugangsdaten an einem Client setzen
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients/update?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"bmc_protocol":"amt","ipmi_host":"192.168.1.50","ipmi_username":"admin","ipmi_password":"secret"}'

# Stromstatus abfragen
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/power/status?mac=00:11:22:33:44:55"

# Stromaktion senden
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/power?mac=00:11:22:33:44:55&action=On"
```

`bmc_protocol` akzeptiert `redfish` oder `amt`. Lass es am Client leer, um das Protokoll der Gruppe zu erben; ein überall leeres Protokoll bedeutet Redfish.

## Remote-Konsole

Clients mit konfiguriertem BMC-Host bekommen im Client-Bearbeiten-Dialog einen Button **Open Console** und in der Client-Liste einen Button **Console**. Er öffnet eine interaktive serielle Konsole im Browser, die über einen WebSocket durch Bootimus gestreamt wird, sodass sich eine Maschine ohne angeschlossenen Monitor durch POST, Firmware-Setup und Installer hindurch beobachten lässt. Die Konsole ist nur für Administratoren, eine Sitzung pro Client gleichzeitig, und schließt sich nach 30 Minuten ohne Aktivität.

| Protokoll | Transport | Voraussetzungen |
|---|---|---|
| **Intel AMT** | Serial-over-LAN über den AMT-Redirection-Dienst, von Bootimus nativ implementiert auf Port 16994 (16995, wenn der Client den TLS-Management-Port 16993 verwendet) | SOL und der Redirection-Listener in MEBx unter *Remote Control* oder im AMT-Web-UI unter *Remote Control* → *Redirection* aktiviert; dieselben Zugangsdaten wie für die Power-Steuerung |
| **Redfish** | IPMI-Serial-over-LAN, indem auf dem Bootimus-Host `ipmitool sol activate` ausgeführt wird | `ipmitool` im `PATH` (das Docker-Image enthält es), UDP-Port 623 auf dem BMC erreichbar und SOL für den BMC-Nutzer aktiviert. Der Redfish-Port wird für die Konsole nicht verwendet |

Die serielle Konsole zeigt nur, was Firmware oder Betriebssystem auf den seriellen Port schreiben. Auf den meisten Servern heißt das, *Console Redirection* im BIOS- oder UEFI-Setup zu aktivieren und unter Linux `console=ttyS0,115200` (oder `ttyS1`, je nach Board) auf die Kernel-Kommandozeile zu setzen. Intel-AMT-Maschinen leiten COM1 mit 115200 Baud um, sobald SOL aktiviert ist. Bleibt der Bildschirm leer, drücke Enter; erscheint während des Boots nichts, ist die Console Redirection in der Firmware nicht eingeschaltet.

Tastendrücke werden so gesendet, wie sie getippt werden, die üblichen Terminal-Kürzel funktionieren also. Das Schließen des Dialogs oder ein Klick auf **Disconnect** beendet die Sitzung und deaktiviert bei IPMI die SOL-Payload auf dem BMC, damit die nächste Verbindung sauber startet.

### Per API

Der Endpunkt ist ein WebSocket unter `/api/clients/console?mac=...` auf dem Admin-Port. Browser können bei einem WebSocket keinen `Authorization`-Header senden, deshalb wird der JWT entweder als zweiter `Sec-WebSocket-Protocol`-Eintrag nach `bearer` oder als Query-Parameter `token` übergeben. Binary-Frames transportieren Konsolenausgabe und Tastendrücke; Text-Frames von Bootimus sind JSON-Statusmeldungen wie `{"type":"connected","message":"..."}`.

```bash
# Beispiel mit websocat: interaktive Konsole für einen Client
websocat --binary "ws://localhost:8081/api/clients/console?mac=00:11:22:33:44:55&token=$TOKEN"
```

## Hardware-Inventar

Bootimus sammelt während des Boots Hardware-Infos der PXE-Clients, darunter:
- CPU, Speicher, Plattform und Architektur
- Hersteller, Produktname und Seriennummer
- UUID und NIC-Chip-Info
- IP-Adresse

Das Inventar ist im Modal **Edit & Assign Images** für jeden Client einsehbar, oder über die API:

```bash
# Aktuelles Inventar
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory?mac=00:11:22:33:44:55"

# Inventar-Historie
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory/history?mac=00:11:22:33:44:55&limit=10"
```

## Fehlersuche

### Client sieht kein Boot-Menü

**Symptome**: Client bootet, zeigt aber leeres Menü oder "No boot images available"

**Mögliche Ursachen**:
1. Client ist disabled
2. Keine öffentlichen Images verfügbar
3. Keine Images dem Client zugewiesen
4. Alle Images sind disabled

**Lösung**:
```bash
# Client-Status prüfen
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Client aktivieren
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"enabled":true}'

# Verfügbare Images prüfen
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/images | jq '.data[] | {filename, enabled, public}'

# Images öffentlich machen
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public":true,"enabled":true}'
```

### Lokaler Start führt zurück ins Menü oder bleibt stehen

**Symptome**: Die Wahl von **Boot from Local Disk** (oder der Timeout des Menüs auf diesem Eintrag) zeigt "Network setup failed", führt zurück ins Menü oder lässt den Rechner an einer Firmware-Abfrage stehen, statt das Betriebssystem auf der Festplatte zu starten.

**So funktioniert es**: iPXE kann unter UEFI kein lokales Betriebssystem direkt starten, deshalb gibt Bootimus die Kontrolle an die Firmware zurück. Auf BIOS-Clients versucht das Menü zuerst `sanboot --drive 0x80`, was die erste Festplatte direkt startet. Auf UEFI-Clients beendet sich iPXE mit einem Fehlerstatus, damit die Firmware zum nächsten Eintrag ihrer Boot-Reihenfolge weitergeht. Clients, die die Bootimus-Bootloader aus der Zeit vor diesem Verhalten chainloaden, brauchen die aktualisierte `bootimus.efi`, `ipxe.efi` oder `undionly.kpxe`; Bootimus liefert sie automatisch über TFTP und HTTP aus.

**Checkliste**:
1. Setze in der Boot-Reihenfolge der Firmware den Netzwerk-Boot an die erste und die lokale Festplatte an die zweite Stelle. Die Firmware macht nur dann mit der Festplatte weiter, wenn nach PXE ein weiterer Eintrag folgt.
2. Stelle unter UEFI sicher, dass die Festplatte einen Boot-Eintrag hat (zum Beispiel `EFI/BOOT/BOOTX64.EFI` oder einen registrierten Windows-Boot-Manager-Eintrag). Manche Firmware bleibt auf einem Setup-Bildschirm stehen, wenn iPXE zurückkehrt und nichts anderes bootfähig ist.
3. Wenn du statt der mitgelieferten Bootloader einen eigenen iPXE-Build ausgibst, ergänze dieselbe Behandlung im Skript, das `menu.ipxe` chainloadet: Prüfe nach der Rückkehr des Chains `isset ${localboot}` und führe `exit 1` aus.

### MAC-Adresse nicht erkannt

**Symptome**: Boot-Logs zeigen "unknown" MAC-Adresse

**Mögliche Ursachen**:
1. iPXE kann die MAC nicht vom Netzwerk-Interface ermitteln
2. Client nutzt mehrere Netzwerk-Interfaces

**Lösung**:
```bash
# Boot-Logs auf tatsächliche IP-Adresse prüfen
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | jq '.data[] | {mac_address, ip_address}'

# Client per IP registrieren, falls MAC unbekannt
# (Hinweis: Weniger zuverlässig, IP kann sich ändern)
```

### Zugewiesene Images werden nicht angezeigt

**Symptome**: Client sieht nur öffentliche, nicht die zugewiesenen Images

**Mögliche Ursachen**:
1. Client nicht aktiviert
2. Images nicht aktiviert
3. Falsches MAC-Adress-Format
4. Datenbank-Sync-Problem

**Lösung**:
```bash
# Sicherstellen, dass der Client existiert und aktiviert ist
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Image-Zuweisungen prüfen
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | \
  jq '.data.allowed_images'

# Images neu zuweisen
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address":"00:11:22:33:44:55",
    "image_filenames":["ubuntu.iso","debian.iso"]
  }'

# Datenbank direkt prüfen (SQLite)
sqlite3 data/bootimus.db "SELECT * FROM clients WHERE mac_address='00:11:22:33:44:55';"
```

### Duplicate-Client-Fehler

**Symptome**: "Client already exists" oder UNIQUE-Constraint-Fehler

**Ursache**: MAC-Adresse bereits registriert

**Lösung**:
```bash
# Bestehenden Client finden
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'

# Stattdessen bestehenden Client aktualisieren
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name","enabled":true}'

# Oder löschen und neu anlegen
curl -H "Authorization: Bearer $TOKEN" -X DELETE "http://localhost:8081/api/clients?mac=00:11:22:33:44:55"
```

## Nächste Schritte

-  [Image-Verwaltung](images.md) konfigurieren, um ISOs hinzuzufügen
-  Die [Admin-Konsole](admin.md) zur Verwaltung nutzen
-  [DHCP-Konfiguration](dhcp.md) für Netzwerk-Boot einrichten
-  [Boot-Logs](admin.md#boot-logs) zum Monitoring ansehen

## Boot-Statistiken beim nativen TFTP-Boot des Raspberry Pi

Ein Pi, der direkt aus seiner Firmware bootet, fordert nie ein iPXE-Menü oder ein HTTP-Boot-Image an, diese Anfragen können seine Statistik also nicht aktualisieren. So zählst du solche Boots:

1. Registriere den Client per MAC-Adresse und öffne dann **Clients → Edit**.
2. Trage bei **Native TFTP boot file** den exakten Kernel-Pfad aus dem TFTP-Log ein,
   zum Beispiel `ec84083c/kernel7.img`. Gib das Verzeichnis mit an, das nur zu diesem Client gehört.
3. Speichere und boote den Client erneut. **Boot Count**, **Last Boot** und die
   Zeitleiste der Aktivitäten werden nach Abschluss der Kernel-Übertragung aktualisiert.

Verwende eine Kernel-Datei, nicht `config.txt`, `cmdline.txt` oder eine Firmware-Datei: Diese
werden womöglich bei der Erkennung angefordert, ohne dass gebootet wird. Eigene Kernel-Dateinamen funktionieren ebenfalls.
Jeder Anfragepfad kann nur einem Client gehören. Ein gemeinsamer Dateiname im Wurzelverzeichnis
kann keinen Client identifizieren; richte zuerst ein Verzeichnis pro Seriennummer oder ein anderes
eindeutiges TFTP-Präfix ein. Das API-Feld heißt `native_tftp_boot_file`; eine leere Zeichenfolge schaltet es ab.

Das funktioniert mit externem DHCP und Relays, weil die MAC nicht aus der Quell-IP oder
der Seriennummer des Pi abgeleitet wird. Geändert wird nur die Statistik, nicht DHCP, TFTP-Pfade,
Image-Berechtigungen oder der Passwortschutz. Der Client bleibt **Static**, wenn er
manuell registriert wurde; dieses Label sagt nichts darüber, ob er gebootet hat.

Ein erfolgreicher Aktivitätseintrag bedeutet, dass **die konfigurierte Datei übertragen wurde**, nicht,
dass das Betriebssystem gestartet ist. Fehlgeschlagene Übertragungen zählen nicht. Weitere Übertragungen
innerhalb von 30 Sekunden nach der gezählten werden unterdrückt, auch über Server-Neustarts
hinweg; ein echter Neustart in diesem Zeitfenster wird ebenfalls unterdrückt, weil TFTP
keine Kennung für eine Boot-Sitzung hat. Repliken führen ihre eigene Übertragungsstatistik.
