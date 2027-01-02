# Passwörter für das Boot-Menü

Der Menüschutz schützt nicht die Image-Dateien selbst. Direkte Downloads, alternative Boot-Skripte und andere Boot-Dienste liegen außerhalb seines Geltungsbereichs. Nutze ein vertrauenswürdiges Bereitstellungsnetz: DHCP, TFTP und der erste HTTP-Bootstrap werden durch diese Passwortprüfungen nicht authentifiziert.

## Voraussetzungen

Aktiviere HTTPS für die Admin-Oberfläche und verwende einen iPXE-Build mit HTTPS, POST-Parametern und Passwortformularen mit verdeckter Eingabe. Der Loader muss dem HTTPS-Zertifikat vertrauen und die Serveradresse prüfen. Dem alten Set `default` fehlen diese Funktionen. Das unveränderte Set `secureboot-official` v2.0.0 unterstützt die Passwortprüfung mit der unten genannten Zeichenbeschränkung; ein eigener Build ist für diesen Weg nicht nötig. Teste vor dem Ausrollen die Tastaturunterstützung auf der vorgesehenen Hardware.

Verwende für die regelmäßige Zertifikatserneuerung eine stabile CA. Bevor du die CA oder ein gepinntes selbstsigniertes Zertifikat wechselst, richte auf den Clients sowohl das alte als auch das neue Vertrauen ein und entferne das alte erst nach der Umstellung. Neu bauen musst du dafür nur, wenn das Vertrauen in einen eigenen Loader eingebettet ist; in der Firmware hinterlegtes TLS-Vertrauen wird separat aktualisiert. Schalte die TLS-Prüfung nicht ab und schwäche die Cipher-Einstellungen des Servers nicht. Passwortanfragen gehen direkt an den HTTPS-Listener der Admin-Oberfläche; eine TLS-Terminierung an einem Reverse-Proxy wird für diesen Endpunkt nicht unterstützt.

Der offizielle signierte Loader behält seine bestehende Secure-Boot-Chain. Das HTTPS-Vertrauen ist davon getrennt: Der Loader kann iPXEs [Vertrauen in öffentliche CAs](https://ipxe.org/crypto) nutzen oder, wo unterstützt, eine private CA, die in der UEFI-Variable `TlsCaCertificate` des Clients hinterlegt ist. Das Zertifikat muss die konfigurierte Serveradresse abdecken. Um TLS-Vertrauen einzurichten, musst du die Secure-Boot-Signaturschlüssel der Firmware nicht ändern. Eigene Builds bleiben eine Alternative für Deployments, die eingebettetes Vertrauen brauchen; für Secure Boot müssen diese Binaries mit einem eigenen Schlüssel signiert werden.

Der Weg mit dem signierten Loader wurde in QEMU mit dem serienmäßigen Microsoft-Signaturvertrauen und einer Wegwerf-CA getestet, die nur zu `TlsCaCertificate` hinzugefügt wurde. Die Tastaturkompatibilität mit physischem UEFI und andere Wege, Vertrauen in der Firmware zu hinterlegen, sind noch nicht verifiziert. Kann ein Loader nicht authentifizieren, schlägt ein geschützter Start fehl; er fällt nie auf ein ungeschütztes Image zurück.

## Vorübergehende Zeichenbeschränkung

Globale Passwörter und Image-Passwörter dürfen weder `+` noch `;` noch ASCII-Leerzeichen enthalten. iPXE v2.0.0 maskiert ein wörtliches `+` beim Absenden von Formularen nicht, sodass der Server es als Leerzeichen liest. Weil beide abgelehnt werden, kann ein vertipptes `a+b` nicht auf `a b` passen. Auch Semikolons maskiert iPXE nicht, und der Formular-Parser von Go lehnt sie ab. Andere Satzzeichen bleiben erlaubt; teste sie mit dem Tastaturlayout des Clients. Der [Upstream-Fix für die Plus-Kodierung](https://github.com/ipxe/ipxe/commit/081d235ae2ec99e3ef2b8b7847ee1930896e77cf) behebt das Problem mit Semikolons nicht. Die Beschränkungen werden erst überdacht, wenn kompatible Loader verfügbar und getestet sind.

UI und API lehnen inkompatible Passwortänderungen ab, ohne den bestehenden Schutz zu verändern. Auch bei der Authentifizierung werden diese Zeichen abgelehnt. Setze jedes Passwort neu, das diese Zeichen enthält und mit einem früheren Entwicklungs-Build gesetzt wurde; den gespeicherten Hashes sieht man nicht an, ob das nötig ist. Ein leeres Feld behält den vorhandenen Hash, auch einen inkompatiblen. Passwörter lassen sich weiterhin entfernen.

## Passwort setzen oder entfernen

Setze unter **Boot Menu** das optionale globale Passwort. In den Eigenschaften eines Images setzt du dessen optionales Image-Passwort. Beide sind standardmäßig deaktiviert. Lass ein Passwortfeld leer, um den aktuellen Wert zu behalten; markiere die Option zum Entfernen (**Remove the image password** bei einem Image), um den Schutz abzuschalten. Um ein Passwort zu setzen, musst du die Admin-Oberfläche über HTTPS öffnen.

- Das globale Passwort wird verlangt, bevor man das Netzwerk-Boot-Menü betritt. Der lokale Start bleibt auch ohne Passwort verfügbar.
- Das Image-Passwort wird abgefragt, wenn das Image ausgewählt wird. Ohne globales Passwort lässt sich das Menü weiterhin durchsehen.
- Sind beide gesetzt, entsperrt das Entsperren des Menüs nicht das Image.
- Standardeinträge, Next-Boot-Images und Auswahlen aus Bereitstellungsprofilen durchlaufen dieselbe Image-Prüfung. Abbrechen oder eine fehlgeschlagene Authentifizierung verbraucht eine geschützte Next-Boot-Auswahl nicht.
- Abbrechen führt zurück ins Menü. Schlägt die Authentifizierung oder TLS fehl, startet nie ein geschütztes Image. Pro Quelladresse sind bis zu fünf Passwortversuche pro Minute möglich.

Passwörter werden als bcrypt-Hashes gespeichert und weder von gewöhnlichen Lese-APIs zurückgegeben noch in Boot-Skripte geschrieben. Ein separater, per Admin-Berechtigung geschützter HTTPS-Sync-Endpunkt liefert die Passwort-Verifier an Repliken. Die maximale Länge beträgt 72 Bytes. Teste vor dem Ausrollen Satzzeichen und dein Tastaturlayout auf echten Clients.

Anfragen zur Image-Authentifizierung verwenden ein fünf Minuten gültiges Menü-Token, das an MAC-Adresse und Quelladresse des Clients gebunden ist. Es wird ungültig, wenn du das globale Passwort änderst oder den Server neu startest. MAC-Adressen sind keine Geräteidentitäten. Mit **Lock network-boot menu** verlässt du das Menü oder authentifizierst dich nach Ablauf erneut; der Ablauf blendet ein bereits angezeigtes Menü nicht aus.

Die Prüfungen gelten für ISO-Images und das globale Netzwerk-Boot-Menü. Für Tools, SAN-Ziele, Disk-Imaging-Jobs und Kubernetes-Node-Images gibt es keine eigenen Passwörter; das globale Passwort deckt den Zugang zu diesen Boot-Wegen ab, außer bei einem Disk-Imaging-Job, den du bereits für einen Client eingerichtet hast, und bei ausgewählten [Kubernetes-Rechnern](kubernetes.md#mit-einem-passwort-für-das-boot-menü).

## Ein Passwort ohne Client testen

Der Emulator auf der Seite **Boot Menu** führt das echte Menü eines Clients samt Passwortabfragen aus. Administratoren können dort ein Passwort eingeben und sehen, was ein Client daraufhin bekommt, ohne dass ein Boot protokolliert, eine Next-Boot-Aktion verbraucht oder ein Versuch eines Clients gezählt wird. Ob der Loader eines Clients dem Zertifikat vertraut oder seine Tastatur die erwarteten Zeichen liefert, kann er dir nicht sagen. Siehe [Boot-Menü eines Clients in der Vorschau ansehen](clients.md#boot-menü-eines-clients-in-der-vorschau-ansehen).

## Lokaler Start im gesperrten Menü

Aktiviere unter **Boot Menu** die Option **Im gesperrten Menü die lokale Festplatte vorauswählen**, damit der lokale Start schon vor der Authentifizierung ausgewählt ist. Setze **Timeout des gesperrten Menüs (Sekunden)** auf 1–86400 Sekunden für einen automatischen lokalen Start oder auf 0, um unbegrenzt zu warten. Jede Taste stoppt den Countdown; kehrt man zum gesperrten Menü zurück, beginnt ein neuer. Beide Einstellungen sind unabhängig vom Standardeintrag und Timeout des entsperrten Menüs. Bestehende Installationen verhalten sich wie bisher, bis du die Option aktivierst.

Ein [Next-Boot-Image, Disk-Imaging-Job oder Node-Image](#next-boot-im-gesperrten-menü), das du für einen Client eingerichtet hast, startet noch vor diesem Countdown. Bereitstellungsprofile umgehen das Passwort nicht und werden durch einen lokalen Start nicht verbraucht. Unter BIOS versucht der lokale Start die Platte `0x80`; unter UEFI kehrt er zur Boot-Reihenfolge der Firmware zurück. Prüfe, dass die Firmware nach PXE einen Eintrag für die lokale Festplatte hat, sonst entsteht eine Netzwerk-Boot-Schleife.

`PUT /api/theme` akzeptiert auch `locked_menu_local_boot` und `locked_menu_timeout`. Weggelassene Felder behalten ihre aktuellen Werte. Repliken synchronisieren beide Einstellungen.

## Next Boot im gesperrten Menü

Richtest du für einen Client ein Next-Boot-Image oder einen Disk-Imaging-Job ein, startet dies auch bei gesperrtem Menü. So kannst du aus der Ferne an einem Rechner arbeiten, ohne dass jemand das Passwort eintippt. Nur diese eine Aktion läuft. Der Rest des Menüs bleibt gesperrt, und ein Next-Boot-Image wird wie üblich verbraucht.

Dasselbe gilt für Rechner, die du für [Sidero Omni ausgewählt oder zu einem Cluster hinzugefügt](kubernetes.md) hast: Sie starten ihr Node-Image auch bei gesperrtem Menü. Danach bekommen sie das gesperrte Menü wie jeder andere Client. Für Rechner, an denen niemand sitzt, nutze den [lokalen Start im gesperrten Menü](#lokaler-start-im-gesperrten-menü) oder setze die Festplatte in der Boot-Reihenfolge der Firmware an die erste Stelle.

Folgendes wartet weiterhin, bis jemand das Menü entsperrt:

- Images mit eigenem Passwort, weil ein unbeaufsichtigter Rechner an der Abfrage stehen bliebe
- SAN-Ziele, weil ihr Boot-Skript Storage-Passwörter enthalten kann

Bootimus erkennt den Client an seiner MAC-Adresse, die ein anderer Rechner im Netz kopieren könnte. Wenn das eine Rolle spielt, setze ein Image-Passwort. Node-Images haben kein Passwort; wie lange sie ausgegeben werden, steht im [Kubernetes-Leitfaden](kubernetes.md#den-link-geheim-halten).

## Images im gesperrten Menü

Aktiviere unter **Images → Eigenschaften** die Option **Show on locked boot menu** für ein Kiosk- oder anderes Image, das schon vor dem globalen Passwort wählbar sein soll. Die Option ist standardmäßig aus und umgeht nur das globale Menüpasswort. Das eigene Passwort eines Images gilt weiterhin; setze keines, wenn der Start ohne Passwort möglich sein soll. Das Image muss außerdem aktiviert und nach den bestehenden Regeln (öffentlich, Zuweisung, Gruppe oder Profil) für diesen Client sichtbar sein.

Ausnahmen erscheinen im gesperrten Menü neben dem lokalen Start. Sie entsperren nie die Shell, Tools oder andere Images und führen keine Profilaktionen automatisch aus. Bei jeder Auswahl werden die aktuellen Berechtigungen erneut geprüft. Wird eine Image-Passwortabfrage abgebrochen, geht es zurück ins gesperrte Menü; nur eine erfolgreiche Auswahl verbraucht eine passende Next-Boot-Aktion.

Repliken übernehmen das Ausnahme-Kennzeichen und entziehen es, sobald sie die Entfernung sehen, auch wenn die Synchronisation der Passwort-Verifier fehlschlägt. Aktualisiere die Repliken, bevor du Ausnahmen verwendest. Dies bleibt ein Menüschutz in einem vertrauenswürdigen Bereitstellungsnetz, keine Zugriffskontrolle für direkte Downloads.

## API

`PUT /api/theme` und `PUT /api/images?filename=...` akzeptieren `boot_password`. Lass das Feld weg, um das Passwort zu behalten, übergib eine nicht leere Zeichenfolge, um es zu setzen, oder `""`, um es zu entfernen. Antworten enthalten `boot_password_required` und eine undurchsichtige `boot_password_revision`, nie das Passwort oder den Hash. Die Revision ändert sich bei jedem Setzen oder Entfernen. Eines der beiden Statusfelder direkt zu ändern, hat keine Wirkung.

Boot-Clients senden URL-kodierte POST-Bodys an `/boot-auth` auf dem HTTPS-Port der Admin-Oberfläche. Passwörter und Menü-Sitzungstoken dürfen nicht in URLs stehen. Dieser Endpunkt gewährt weder eine Admin-Sitzung noch API-Zugriff.

`PUT /api/images?filename=...` akzeptiert außerdem den booleschen Wert `boot_menu_exempt`; lass ihn weg, um den aktuellen Wert zu behalten. `GET /boot-menu-image?mac=...&image=...` auf dem HTTP-Boot-Port liefert nur ausdrücklich ausgenommene, für den Client sichtbare Images. Images mit eigenem Passwort authentifizieren weiterhin über HTTPS.

## Repliken

Aktualisiere alle Repliken, bevor du den Schutz auf dem Primary aktivierst. Gib jeder Replik ein API-Token mit Admin-Scope, eine vertrauenswürdige HTTPS-Verbindung zum Primary und ein eigenes HTTPS-Zertifikat für die Admin-Oberfläche, dem ihre Boot-Clients vertrauen. Die Replik kopiert die Verifier über den eingeschränkten Sync-Endpunkt und prüft jeden vor dem Speichern gegen die zugehörige Image- oder Menü-Richtlinie. Eine Zweigstelle kann ihren zuletzt synchronisierten Schutz entsperren, während der Primary nicht erreichbar ist. Sieht sie eine neuere geschützte Richtlinie ohne passenden Verifier, bleibt dieser Start bis zur nächsten erfolgreichen Synchronisation blockiert. Auch das Entfernen eines Passworts wartet auf eine erfolgreiche Synchronisation. Einrichtung und Verhalten bei Fehlern beschreibt [Multi-Site-Deployments](multi-site.md).
