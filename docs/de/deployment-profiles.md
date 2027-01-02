# Bereitstellungsprofile und Registrierungsregeln

Ein Bereitstellungsprofil ist ein benanntes Bündel der Einstellungen, die festlegen, was ein Client startet: ein Image, wie es installiert wird (Konten, Festplatte, Sprache, Pakete), ein SAN-Ziel, ein Bootloader-Set und eine optionale Erststart-Aktion. Weise ein Profil einem Client oder einer Client-Gruppe zu, und jedes Mitglied bekommt diese Einstellungen bei jedem Start. Änderst du das Profil, gilt die Änderung sofort für alle, weil nichts in die Clients kopiert wird. Bereits installierte Rechner werden nicht verändert; Installationseinstellungen gelten für die nächste Installation.

## Inhaltsverzeichnis

- [Was ein Profil enthält](#was-ein-profil-enthält)
- [Vorrang](#vorrang)
- [Erststart-Aktionen](#erststart-aktionen)
- [Profile anlegen und zuweisen](#profile-anlegen-und-zuweisen)
- [Wirksame Einstellungen](#wirksame-einstellungen)
- [Beispiele](#beispiele)
- [Per API](#per-api)
- [Automatische Registrierungsregeln](#automatische-registrierungsregeln)

## Was ein Profil enthält

| Feld | Wirkung beim Start |
|-------|----------------|
| Image | Wird immer im Menü des Clients angeboten, auch wenn es privat ist und nicht auf der Liste erlaubter Images des Clients oder der Gruppe steht |
| Installationseinstellungen | Konten, Festplatte, Sprache, Pakete und abschließende Befehle; Bootimus schreibt daraus die Answer-Datei. Siehe [Installieren ohne eigene Datei](auto-install.md#installieren-ohne-eigene-datei) |
| Auto-Install-Datei | Deine eigene Answer-Datei anstelle der Installationseinstellungen. Wird für Images mit unbeaufsichtigter Installation verwendet, sofern der Client keine eigene Datei hat |
| SAN-Ziel und "boot from SAN by default" | Fügt dem Menü den SAN-Eintrag hinzu und macht ihn, wenn angehakt, zu dem Eintrag, auf den das Menü beim Timeout fällt |
| Bootloader-Set | Die iPXE-Binaries, die dem Client per proxyDHCP und TFTP ausgeliefert werden |
| Öffentliche Images | Öffentliche Images für Mitglieder ein- oder ausblenden oder die eigene Einstellung des Clients unverändert lassen |
| Erststart-Aktion | Beim nächsten Start des Clients einmalig das Image des Profils unbeaufsichtigt installieren oder ein Clonezilla-Disk-Image deployen |

## Vorrang

Jedes Feld wird einzeln aufgelöst, von der spezifischsten zur allgemeinsten Quelle:

1. Der eigene Wert des Clients, direkt am Client gesetzt.
2. Das Profil des Clients.
3. Das Profil der Gruppe des Clients.
4. Der eigene Wert der Client-Gruppe, bei den Feldern, die eine Gruppe hat (Auto-Install-Datei, Bootloader-Set, SAN-Ziel).
5. Der globale Standard.

Ein Client mit eigenem Bootloader-Set behält es also, auch wenn sein Profil ein anderes nennt, und ein Gruppenprofil zählt nur für Clients, die weder den Wert noch ein eigenes Profil haben. Bei einem Client, dessen öffentliche Images ausgeschaltet sind, bleiben sie aus, egal was sein Profil sagt; ein Client, der öffentliche Images anzeigt, folgt dem Profil.

Eine Ausnahme ist die Option "boot from SAN by default": Sie ist aktiv, wenn der Client, sein Profil, das Profil seiner Gruppe oder seine Gruppe sie aktiviert hat.

## Erststart-Aktionen

Erststart-Aktionen sind für neue Rechner. Ein Rechner, der ein [Node-Image](kubernetes.md) für Sidero Omni oder einen Cluster gestartet hat, bekommt nie von selbst eine, auch nicht, nachdem du ihn dort entfernt hast.

**Das Image installieren.** Beim ersten Netzwerkstart eines Clients mit diesem Profil wird das Image des Profils installiert, ohne dass jemand etwas auswählt. Das geschieht einmal. Sobald der Installer seine Einstellungen geholt hat, gilt die Installation als verbraucht; ein Rechner, der auf halbem Weg scheitert oder sich nie zurückmeldet, startet also von seiner Festplatte, statt erneut gelöscht zu werden. Um ihn neu zu installieren, hake ihn unter **Clients** an und klicke auf **Installieren**.

Mit Installationseinstellungen zeigt der Rechner vor dem Start zehn Sekunden lang einen Hinweis, mit der Möglichkeit, die Installation zu überspringen. Mit deiner eigenen Auto-Install-Datei ist das Image der Standard-Menüeintrag, bis der Installer die Datei geholt hat. Eine anstehende Next-Boot-Aktion hat Vorrang vor diesem Standard.

> **Jeder im Boot-Netzwerk kann eine Installation anfordern.** Ein Rechner ist nur durch das bekannt, was er über sich selbst meldet, und ein Programm im selben Netzwerk kann dasselbe melden. Bei einer Erststart-Installation bekommt alles, was auf Client, Gruppe oder Registrierungsregel passt, die Installationseinstellungen, einschließlich Konten, Passwort-Hashes, SSH-Schlüsseln und aller Geheimnisse in deinen Befehlen oder der Answer-Datei. Niemand ist da, um das Passwort des Images einzutippen, deshalb wird es nicht abgefragt. Halte das Boot-Netzwerk von anderen Rechnern getrennt, gib diesen Installationen eigene Konten und ändere oder entferne temporäre Geheimnisse danach. Um Einstellungen nur an Rechner auszugeben, die du ausgewählt hast, lass die Erststart-Aktion aus und klicke für jeden Rechner auf **Installieren**.

**Das Disk-Image deployen.** Beim ersten Mal, wenn ein Client mit diesem Profil sein Menü anfordert, reiht Bootimus einen Clonezilla-Deploy des gewählten [Disk-Images](disk-imaging.md) auf die erste Festplatte des Clients ein und startet ihn direkt in diesen Job. Der Job wird pro Client und Image einmal eingereiht; brich ihn unter **Disk Images** ab, wenn du es dir anders überlegst. Disk-Imaging muss einsatzbereit sein (NFS aktiviert und das Clonezilla-Tool heruntergeladen), sonst wird der Versuch protokolliert und das normale Menü ausgeliefert.

## Profile anlegen und zuweisen

1. Öffne **Clients** → **Deployment Profiles** und klicke auf **Add Deployment Profile**.
2. Wähle Image, Art der Installation, SAN-Ziel, Bootloader-Set und Erststart-Aktion nach Bedarf; lass alles leer, was der Client oder die Gruppe weiterhin selbst entscheiden soll.
3. Weise es zu: Bearbeite einen Client und wähle das Profil unter **Deployment Profile**, oder bearbeite eine Client-Gruppe, damit jedes Mitglied es erbt.

Clients mit eigenem Profil zeigen es in der Client-Liste als Badge. **Duplizieren** beginnt ein neues Profil auf Basis eines vorhandenen und behält dessen gespeicherte Passwörter. Das Löschen eines Profils entfernt es von allen Clients und Gruppen, die es verwendet haben, und bricht darauf wartende Installationen ab.

## Wirksame Einstellungen

Weil ein Wert aus mehreren Quellen kommen kann, zeigt der Client-Editor einen Block **Effective settings**, der auflistet, was für diesen Rechner tatsächlich gilt und woher jeder Wert stammt: vom Client selbst, seinem Profil, dem Profil seiner Gruppe, seiner Gruppe oder vom Standard. Dieselben Informationen liefert `GET /api/clients/effective?mac=<MAC>`, und die Menüvorschau nennt das angewandte Profil.

## Beispiele

**Ubuntu-Installation ohne Handgriff.** Lege ein Profil mit dem Ubuntu-Image, Installationseinstellungen und der Erststart-Aktion Installieren an. Weise es einer Client-Gruppe zu. Neue Rechner in dieser Gruppe installieren sich beim nächsten PXE-Boot selbst und starten danach von der eigenen Festplatte.

**Unterschiedliche Konten für unterschiedliche Rechner.** Lege ein Profil pro Rechnerart an, zum Beispiel `web-servers` mit den SSH-Schlüsseln deines Teams und `classroom` mit einem gemeinsamen Schülerkonto. Lass das Image leer, um das Betriebssystem bei jedem Klick auf **Installieren** zu wählen.

**iSCSI-Boot im Labor.** Lege ein Profil mit dem SAN-Ziel des Labors und angehaktem "boot from SAN by default" an und weise es der Client-Gruppe des Labors zu. Jeder Laborrechner fällt dann nach dem Menü-Timeout auf seine iSCSI-Platte, während der Rest des Menüs für Rettungsarbeiten verfügbar bleibt.

**Golden-Image-Deploy.** Erfasse einen Referenzrechner mit **Capture Disk** und lege dann ein Profil an, dessen Erststart-Aktion dieses Disk-Image deployt. Weise das Profil einem Client zu, wenn er neu bespielt werden muss; der Deploy wird bei seiner nächsten Menüanfrage eingereiht, und der Job erscheint unter **Disk Images**.

## Per API

```bash
# Profil anlegen
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-ubuntu","image_filename":"ubuntu-24.04-live-server-amd64.iso","auto_install_file":"ubuntu/lab.yaml","first_boot_action":"install"}' \
  http://localhost:8081/api/deployment-profiles

# Profil mit Installationseinstellungen anlegen
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"web-servers","setup":{"system":"linux","language":"en_GB","keyboard":"gb","timezone":"Europe/London","packages":["htop"],"accounts":[{"username":"ops","admin":true,"ssh_keys":["ssh-ed25519 AAAA..."]}]}}' \
  http://localhost:8081/api/deployment-profiles

# Zwei Rechner löschen und jetzt installieren
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"clients":["aa:bb:cc:dd:ee:ff","aa:bb:cc:dd:ee:00"],"profile_id":2,"image_filename":"debian-13.iso","start":"now"}' \
  http://localhost:8081/api/installs/order

# Einem Client zuweisen
curl -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"profile_id":1}' "http://localhost:8081/api/clients?mac=aa:bb:cc:dd:ee:ff"

# Anzeigen, was für diesen Client gilt und woher jeder Wert stammt
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/effective?mac=aa:bb:cc:dd:ee:ff"
```

Client-Gruppen nehmen `profile_id` auf dieselbe Weise über `PUT /api/client-groups/update?id=<id>` entgegen.

## Automatische Registrierungsregeln

Profile legen fest, was ein Client bekommt; Registrierungsregeln legen fest, welche Clients welches Profil bekommen, ohne dass jemand die Admin-Oberfläche anfasst. Eine Regel prüft, was Bootimus vom ersten PXE-Boot eines Rechners bereits weiß: die MAC-Adresse, das von iPXE gemeldete Hardware-Inventar (Hersteller, Produkt, Seriennummer, UUID) und die Firmware, mit der er gestartet ist. Die erste passende Regel in der Reihenfolge der Priorität ordnet den Client einer Client-Gruppe und einem Bereitstellungsprofil zu, kann ihn statisch machen und ihm einen Namen geben.

Regeln laufen, wenn ein Client entdeckt wird, und erneut bei jeder Inventarmeldung, solange der Client noch nicht registriert ist. Weil das Inventar vor der Menüanfrage desselben Boots ankommt, bekommt ein fabrikneuer Rechner sein Profil und damit auch eine Erststart-Aktion schon beim allerersten Start.

### Was Regeln anfassen

Regeln wirken nur auf entdeckte Clients, die noch kein Mensch verwaltet hat: nicht statische Clients ohne Gruppe, ohne Profil und ohne früheren Regeltreffer. Dabei wird jede Einstellung nur dort angewandt, wo der Client noch nichts hat: Ein vorhandener Name bleibt, auch wenn die Regel ein Namensmuster hat. Ein einmal registrierter Client wird nie erneut bewertet, spätere manuelle Änderungen bleiben also bestehen. Das Deaktivieren oder Löschen einer Regel macht ihre Registrierungen nicht rückgängig.

### Bedingungen

| Bedingung | Trifft zu, wenn |
|-----------|--------------|
| MAC-Präfix | Die MAC des Clients mit dem Präfix beginnt; Doppelpunkte, Bindestriche und Groß-/Kleinschreibung werden ignoriert, `aa:bb:cc`, `AA-BB-CC` und `aabbcc` sind also dasselbe |
| Hersteller enthält | Der Hersteller im Inventar den Text enthält, ohne Beachtung der Groß-/Kleinschreibung |
| Produkt enthält | Das Produkt im Inventar den Text enthält, ohne Beachtung der Groß-/Kleinschreibung |
| Seriennummer passt | Die Seriennummer auf den regulären Ausdruck (Go-Syntax) passt |
| UUID-Präfix | Die SMBIOS-UUID mit dem Präfix beginnt |
| Firmware | `bios`, `uefi` oder `arm64`, abgeleitet aus Plattform und Architektur, die iPXE meldet |

Jede ausgefüllte Bedingung muss zutreffen. Eine Regel ohne Bedingungen wird abgelehnt.

### Namensmuster

Das Namensmuster wird auf unbenannte Clients angewandt und darf `{{MAC}}`, `{{MAC_SUFFIX}}` (die letzten sechs Hex-Ziffern), `{{SERIAL}}`, `{{PRODUCT}}`, `{{MANUFACTURER}}` und `{{HOSTNAME_SAFE}}` verwenden. Letzteres ist die Seriennummer, oder das MAC-Suffix, wenn es keine gibt, reduziert auf Kleinbuchstaben, Ziffern und Bindestriche, sodass es auch als Hostname taugt. Werte, die vom Rechner kommen, werden vor der Verwendung bereinigt: Alles außer Buchstaben, Ziffern, Leerzeichen und `. _ + -` wird ersetzt, und jeder Wert wird nach 64 Zeichen abgeschnitten.

### Regeln ausprobieren

Der Regel-Editor zeigt schon beim Tippen, wie viele vorhandene Clients auf die Bedingungen passen würden und welche Namen sie bekämen, und markiert die bereits verwalteten. **Apply to existing clients** wendet alle aktivierten Regeln auf die entdeckten Clients an, die noch nirgends zugeordnet sind, zum Beispiel nachdem du Regeln in eine Installation importiert hast, in der sich schon unbekannte Rechner angesammelt haben. Jeder Treffer wird protokolliert, bei der Regel gezählt und als Webhook-Ereignis `client.auto_enrolled` gesendet, wenn dieses Ereignis aktiviert ist.

### Per API

```bash
# Regel anlegen: UEFI-Rechner von Dell kommen in die Labor-Gruppe und das Labor-Profil, werden statisch und nach ihrer Seriennummer benannt
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-dell","priority":10,"enabled":true,"manufacturer_contains":"Dell","firmware":"uefi","client_group_id":1,"profile_id":1,"make_static":true,"name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules

# Probelauf gegen die Clients, die Bootimus schon kennt
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"manufacturer_contains":"Dell","firmware":"uefi","name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules/test

# Die angesammelten unverwalteten entdeckten Clients registrieren
curl -X POST -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/enrolment-rules/apply
```
