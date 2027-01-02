# Eigenes iPXE mit HTTPS

Die mitgelieferten Bootloader bleiben unverändert. Der optionale Builder verwendet die iPXE-Revision `39a440d082a65a5b8e11e734cd6caf0991b70771`, mit aktiviertem HTTPS, POST-Parametern und Passwortformularen mit verdeckter Eingabe für BIOS und UEFI. Das ist ein optionaler Modernisierungsweg für eingebettetes Zertifikatsvertrauen und neuere iPXE-Fixes, keine Voraussetzung für den Passwortschutz mit einem kompatiblen offiziellen signierten Loader.

UEFI nutzt `ipxe-legacy` sowohl für den Netzwerk- als auch für den USB-Boot. Es behält die Firmware-Treiber, statt USB-Controller zu übernehmen. Native Treiber für USB-Netzwerkkarten sind nicht enthalten. Teste Netzwerkkarte, Tastatur und den nachfolgenden Bootloader, bevor du ihn ausrollst; die Prüfung der gemeldeten Tastatur-Regression auf echter Hardware steht noch aus.

## Bauen und installieren

Lege vor dem Bauen fest, welchem öffentlichen Zertifikat vertraut werden soll. Am besten nimmst du ein stabiles CA-Zertifikat, dessen Schlüssel nicht auf dem Boot-Server liegt. Ein selbstsigniertes Serverzertifikat eines Deployments funktioniert auch, aber wenn du es ersetzt, musst du die Loader neu bauen.

```sh
CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-modern /path/to/ca.pem
```

Das Skript braucht Bash, OpenSSL, `sha256sum` und Docker oder Podman. Ein bereits vorhandenes Ausgabeverzeichnis lehnt es ab. Es bettet öffentliche Zertifikate und deren Vertrauens-Fingerabdrücke ein, nie private Schlüssel. Prüfe `SHA256SUMS`, bevor du die Ausgabe nach `<data>/bootloaders/modern/` kopierst. Wähle `modern` zuerst für einen Testclient. Nutze dessen `bootimus.usb` für USB-Tests; der mitgelieferte USB-Download in der Admin-Oberfläche bleibt der alte Loader.

Der Build behält den Fix für HTTP-Range-Anfragen, der für große Images verwendet wird. Die mtools-Version und die iPXE-Revision sind festgeschrieben; experimentelle Patches für TLS oder die Passwort-Kodierung sind nicht nötig.

## Zertifikate wechseln

Richte Zertifikat und Schlüssel für HTTPS der Bootimus-Admin-Oberfläche ein, wie im [Deployment-Leitfaden](deployment.md) beschrieben. Das Zertifikat muss die Serveradresse abdecken, die die Boot-Clients verwenden. Liefere eventuelle Zwischenzertifikate zusammen mit dem Leaf-Zertifikat aus. Das Einbetten der vertrauenswürdigen Root-CA vermeidet die Abhängigkeit von einem externen Zertifikats-Downloaddienst. Dies folgt der [Zertifikatskonfiguration von iPXE](https://ipxe.org/crypto).

Erneuerst du ein Leaf-Zertifikat unter derselben vertrauenswürdigen CA, brauchst du keine neuen Loader. Beim Wechsel der CA übergibst du dem Builder das alte und das neue öffentliche CA-Zertifikat, verteilst diese Loader und änderst dann das Serverzertifikat. Baue nach der Umstellung ohne die alte CA neu. Gehe beim Wechsel gepinnter selbstsignierter Zertifikate genauso mit Überlappung vor. Schalte nie die Zertifikatsprüfung ab und aktiviere keine veralteten Server-Cipher, damit ein alter Loader weiter funktioniert.

## Secure Boot und Geltungsbereich

Alles, was der Builder ausgibt, ist unsigniert. Für Deployments, die ihre Signaturschlüssel selbst verwalten, lassen sich iPXEs eingeschränkte Secure-Boot-Targets aktivieren:

```sh
IPXE_SECURE_BOOT=1 CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-secure /path/to/ca.pem
```

Das erzeugt ein Set `modern-secureboot`. Signiere dessen UEFI-Programme außerhalb des Containers mit dem Signaturschlüssel deines Deployments und hinterlege dann das öffentliche Signaturzertifikat nach dem dokumentierten Verfahren deiner Firmware. Zum Beispiel mit `sbsigntool`:

```sh
sbsign --key /path/to/signing.key --cert /path/to/signing.pem --output /tmp/bootimus-secure/bootimus-signed.efi /tmp/bootimus-secure/bootimus.efi
sbverify --cert /path/to/signing.pem /tmp/bootimus-secure/bootimus-signed.efi
```

Rolle die signierten Kopien unter den Dateinamen aus `manifest.json` aus und erzeuge `SHA256SUMS` nach dem Signieren neu. Das Signieren einer einzelnen EFI-Datei ändert nicht die Kopie innerhalb von `bootimus.usb`; dieses USB-Image bleibt unsigniert. Signiere nicht ersatzweise den normalen, uneingeschränkten Build. Teste den nachfolgenden shim, Bootloader und Kernel mit erzwungenem Secure Boot, auch dass unsignierte Programme abgelehnt werden. Siehe [iPXEs Secure-Boot-Anleitung](https://ipxe.org/secboot).

Lass `secureboot-official` unverändert. Eigenes Signieren verleiht kein Microsoft-Vertrauen. Das offizielle signierte iPXE v2.0.0 sendet ein wörtliches `+` beim Absenden von Formularen unmaskiert. Die Passwortfunktion von Bootimus lehnt `+` und ASCII-Leerzeichen ab, um mehrdeutige Treffer zu vermeiden, und `;`, weil iPXE es unmaskiert lässt und der Formular-Parser von Go es ablehnt. Der unveränderte signierte Loader lässt sich daher mit vertrauenswürdigem HTTPS verwenden. Die festgeschriebene neuere Revision behebt die Plus-Kodierung, aber Bootimus behält die Beschränkung bei, solange ältere Loader unterstützt werden. Die Tastaturkompatibilität mit physischem UEFI ist noch nicht verifiziert.

Das Vertrauen in HTTPS-Zertifikate und das Vertrauen in Secure-Boot-Signaturen sind getrennt. Das eingebettete Skript findet Bootimus weiterhin über DHCP und holt seinen Bootstrap über TFTP/HTTP; dieser Aufbau setzt also ein vertrauenswürdiges Bereitstellungsnetz voraus. Er authentifiziert diesen Bootstrap nicht und schützt auch keine Image-Downloads. Ein Loader, der die Passwort-Authentifizierung nicht abschließen kann, muss beim geschützten Menü oder Image stehen bleiben, statt auf einen ungeschützten Start zurückzufallen.
