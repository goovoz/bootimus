# Versiones de la aplicación

Un mantenedor elige la versión y sube su etiqueta de Git. El workflow de release
valida la versión, ejecuta la batería de CI existente sobre el commit etiquetado y
después publica los binarios y las imágenes Docker. No publica mientras una
comprobación obligatoria esté fallando o cancelada.

## Preparar una versión

1. Ejecuta `make bump NEW_VERSION=0.1.81` (usa la versión acordada). Esto actualiza
   `VERSION`, las versiones de los perfiles y el documento de API generado. Para una
   candidata, usa una versión como `0.1.81-rc.1`.
2. Revisa y fusiona la subida de versión. Revisa los cambios desde la versión
   anterior y prepara unas notas de versión concisas.
3. Etiqueta el commit fusionado, por ejemplo `git tag -a v0.1.81 -m 'Release v0.1.81'`,
   y sube solo esa etiqueta: `git push origin v0.1.81`.
4. Vigila el workflow Release. Los dos trabajos de publicación esperan a que pasen
   la compilación y los tests de Go, la integración OIDC, PostgreSQL, PXE en QEMU y
   las comprobaciones de navegador.
5. Comprueba los archivos adjuntos y las sumas de verificación en GitHub, las dos
   arquitecturas de Docker y las notas de la versión. Si falla una comprobación,
   diagnostícala antes de volver a ejecutar el trabajo fallido.

La etiqueta debe coincidir exactamente con `VERSION` después de quitarle la `v`
inicial. Las versiones usan `X.Y.Z` con un sufijo opcional de prelanzamiento SemVer.
Los metadatos de build (`+...`) se rechazan porque no son válidos en una etiqueta de
Docker. Las etiquetas están limitadas a 128 caracteres una vez quitada la `v`.

## Versiones estables y prelanzamientos

| Versión | Release de GitHub | Etiquetas de Docker |
| --- | --- | --- |
| `0.1.81` | Estable, marcada como la última | `0.1.81`, `latest` |
| `0.1.81-rc.1` | Prelanzamiento, no es la última | solo `0.1.81-rc.1` |

La misma regla de etiquetado de Docker se aplica a `make docker-push` y al target
local `make release`. Estos targets locales publican directamente; no pasan por la
barrera de CI de GitHub. Usa el workflow por etiqueta para las versiones normales.

El workflow publica binarios de Linux y Windows para amd64 y arm64, `SHA256SUMS` e
imágenes Docker de Linux para ambas arquitecturas. Las publicaciones se ejecutan como
trabajos separados, así que comprueba las dos: que la release de GitHub haya ido bien
no demuestra que la subida a Docker también. Las compilaciones del appliance y los
despliegues del sitio web van aparte.
