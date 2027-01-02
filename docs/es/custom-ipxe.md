# iPXE personalizado con HTTPS

Los bootloaders incluidos no cambian. El compilador opcional usa la revisión `39a440d082a65a5b8e11e734cd6caf0991b70771` de iPXE, con HTTPS, parámetros POST y formularios con contraseña enmascarada habilitados para BIOS y UEFI. Es una vía de modernización opcional para embeber la confianza en certificados y disponer de correcciones más recientes de iPXE, no un requisito para la protección con contraseña si usas un cargador oficial firmado compatible.

UEFI usa `ipxe-legacy` tanto para el arranque por red como por USB. Conserva los drivers del firmware en lugar de tomar el control de los controladores USB. Los drivers nativos de NIC USB están excluidos. Prueba tu NIC, tu teclado y el siguiente cargador antes de desplegarlo; la validación física de la regresión de teclado notificada sigue pendiente.

## Compilar e instalar

Elige antes de compilar el certificado público en el que se va a confiar. Es preferible un certificado de CA estable cuya clave no esté en el servidor de arranque. El certificado autofirmado del servidor de un despliegue también sirve, pero sustituirlo obliga a recompilar los cargadores.

```sh
CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-modern /path/to/ca.pem
```

El script necesita Bash, OpenSSL, `sha256sum` y Docker o Podman. Rechaza un directorio de salida que ya exista. Embebe los certificados públicos y sus huellas de confianza, nunca claves privadas. Comprueba `SHA256SUMS` antes de copiar la salida a `<data>/bootloaders/modern/`. Selecciona primero `modern` para un cliente de prueba. Usa su `bootimus.usb` para probar por USB; la descarga USB incluida en la UI admin sigue siendo el cargador antiguo.

La build conserva la corrección de rangos HTTP que se usa para las imágenes grandes. Las versiones de mtools y la revisión de iPXE están fijadas; no se necesitan parches experimentales de TLS ni de codificación de contraseñas.

## Cambios de certificado

Configura el certificado y la clave HTTPS de administración de Bootimus como se describe en la [guía de despliegue](deployment.md). El certificado debe cubrir la dirección de servidor que usan los clientes de arranque. Sirve los certificados intermedios junto con el certificado final. Embeber la raíz de confianza evita depender de un servicio externo de descarga de certificados. Esto sigue la [configuración de certificados de iPXE](https://ipxe.org/crypto).

Renovar un certificado final bajo la misma CA de confianza no requiere cargadores nuevos. Para rotar la CA, pasa al compilador los certificados públicos de la CA antigua y de la nueva, distribuye esos cargadores y después cambia el certificado del servidor. Recompila sin la CA antigua después de la migración. Usa el mismo procedimiento de solapamiento al rotar certificados autofirmados fijados. Nunca desactives la verificación de certificados ni habilites cifrados de servidor obsoletos para que un cargador antiguo siga funcionando.

## Secure Boot y alcance

Toda la salida del compilador va sin firmar. Los despliegues que gestionan sus propias claves de firma pueden optar por los targets restringidos de Secure Boot de iPXE:

```sh
IPXE_SECURE_BOOT=1 CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-secure /path/to/ca.pem
```

Esto genera un conjunto `modern-secureboot`. Firma sus ejecutables UEFI fuera del contenedor con la clave de firma de tu despliegue y después registra el certificado público de firma mediante el procedimiento documentado de tu firmware. Por ejemplo, con `sbsigntool`:

```sh
sbsign --key /path/to/signing.key --cert /path/to/signing.pem --output /tmp/bootimus-secure/bootimus-signed.efi /tmp/bootimus-secure/bootimus.efi
sbverify --cert /path/to/signing.pem /tmp/bootimus-secure/bootimus-signed.efi
```

Despliega las copias firmadas con los nombres de archivo que figuran en `manifest.json` y vuelve a generar `SHA256SUMS` después de firmar. Firmar un archivo EFI suelto no actualiza la copia que hay dentro de `bootimus.usb`; esa imagen USB sigue sin firmar. No firmes como sustituto la build normal, sin restricciones. Prueba el shim, el cargador y el kernel posteriores con Secure Boot activo, incluido el rechazo de ejecutables sin firmar. Consulta la [guía de Secure Boot de iPXE](https://ipxe.org/secboot).

No modifiques `secureboot-official`. La firma propia no otorga la confianza de Microsoft. El iPXE v2.0.0 oficial firmado envía los caracteres `+` literales sin escapar en los envíos de formularios. La función de contraseñas de Bootimus rechaza `+` y los espacios ASCII para evitar coincidencias ambiguas, y rechaza `;` porque iPXE lo deja sin escapar y el analizador de formularios de Go lo rechaza. Por tanto, el cargador firmado sin modificar se puede usar con HTTPS de confianza. La revisión más reciente fijada corrige la codificación del signo más, pero Bootimus mantiene la restricción mientras admita cargadores antiguos. La compatibilidad de teclado en UEFI físico sigue sin verificar.

La confianza en certificados HTTPS y la confianza de firma de Secure Boot son cosas distintas. El script embebido sigue descubriendo Bootimus por DHCP y descarga su bootstrap por TFTP/HTTP, así que esta configuración presupone una red de aprovisionamiento de confianza. No autentica ese bootstrap ni protege las descargas de imágenes. Un cargador que no pueda completar la autenticación por contraseña debe detenerse en el menú o la imagen protegidos, no recurrir a un arranque sin protección.
