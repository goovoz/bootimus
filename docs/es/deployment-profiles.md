# Perfiles de despliegue y reglas de registro

Un perfil de despliegue es un conjunto con nombre de los ajustes que deciden en qué arranca un cliente: una imagen, cómo instalarla (cuentas, disco, idioma, paquetes), un target SAN, un conjunto de bootloaders y, opcionalmente, una acción de primer arranque. Asigna un perfil a un cliente o a un grupo de clientes y cada miembro recibirá esos ajustes cada vez que arranque. Si editas el perfil, el cambio se aplica a todos ellos de inmediato, porque no se copia nada en los clientes. Las máquinas ya instaladas no cambian; los ajustes de instalación se aplican a la siguiente instalación.

## Tabla de contenidos

- [Qué contiene un perfil](#qué-contiene-un-perfil)
- [Precedencia](#precedencia)
- [Acciones de primer arranque](#acciones-de-primer-arranque)
- [Crear y asignar perfiles](#crear-y-asignar-perfiles)
- [Ajustes efectivos](#ajustes-efectivos)
- [Ejemplos](#ejemplos)
- [Vía API](#vía-api)
- [Reglas de registro automático](#reglas-de-registro-automático)

## Qué contiene un perfil

| Campo | Efecto en el arranque |
|-------|----------------|
| Imagen | Siempre se ofrece en el menú del cliente, aunque sea privada y no esté en la lista de imágenes permitidas del cliente o del grupo |
| Ajustes de instalación | Cuentas, disco, idioma, paquetes y comandos finales; Bootimus escribe el archivo de respuestas a partir de ellos. Consulta [Instalar sin escribir un archivo](auto-install.md#instalar-sin-escribir-un-archivo) |
| Archivo de auto-instalación | Tu propio archivo de respuestas, en lugar de los ajustes de instalación. Se usa para las imágenes que tienen instalación desatendida, salvo que el cliente tenga su propio archivo |
| Target SAN y "boot from SAN by default" | Añade la entrada SAN al menú y, si está marcado, la convierte en la entrada a la que cae el menú |
| Conjunto de bootloaders | Los binarios de iPXE que proxyDHCP y TFTP sirven al cliente |
| Imágenes públicas | Muestra u oculta las imágenes públicas a los miembros, o deja intacto el ajuste propio del cliente |
| Acción de primer arranque | En el siguiente arranque del cliente, instala una vez la imagen del perfil de forma desatendida, o despliega una imagen de disco de Clonezilla |

## Precedencia

Cada campo se resuelve por separado, de la fuente más específica a la menos específica:

1. El valor propio del cliente, configurado en el propio cliente.
2. El perfil del cliente.
3. El perfil del grupo del cliente.
4. El valor propio del grupo de clientes, para los campos que tiene un grupo (archivo de auto-instalación, conjunto de bootloaders, target SAN).
5. El valor global por defecto.

Así, un cliente con un conjunto de bootloaders propio lo conserva aunque su perfil indique otro, y el perfil de un grupo solo importa para los clientes que no tienen ni el valor ni un perfil propio. Un cliente con las imágenes públicas desactivadas las mantiene desactivadas diga lo que diga su perfil; un cliente que muestra las imágenes públicas sigue el perfil.

El indicador "boot from SAN by default" es una excepción: está activo cuando lo tiene activo cualquiera de estos: el cliente, su perfil, el perfil de su grupo o su grupo.

## Acciones de primer arranque

Las acciones de primer arranque son para máquinas nuevas. Una máquina que ha arrancado una [imagen de nodo](kubernetes.md), para Sidero Omni o un clúster, nunca recibe una por sí sola, ni siquiera después de quitarla de allí.

**Instalar la imagen.** La primera vez que un cliente con este perfil arranca desde la red, instala la imagen del perfil sin que nadie la elija. Lo hace una sola vez. En cuanto el instalador ha descargado sus ajustes, la instalación se da por usada, así que una máquina que falle a medias, o que nunca informe del resultado, arranca desde su disco en lugar de volver a borrarse. Para instalarla otra vez, márcala en **Clients** y haz click en **Instalar**.

Con ajustes de instalación, la máquina muestra un aviso de diez segundos antes de empezar, con la posibilidad de saltárselo. Con tu propio archivo de auto-instalación, la imagen es la entrada por defecto del menú hasta que el instalador haya descargado el archivo. Una acción de siguiente arranque pendiente tiene prioridad sobre esa entrada por defecto.

> **Cualquiera en la red de arranque puede pedir una instalación.** A una máquina solo se la conoce por lo que dice de sí misma, y un programa en la misma red puede decir lo mismo. Con una instalación en el primer arranque, todo lo que coincida con el cliente, el grupo o la regla de registro recibe los ajustes de instalación, incluidas las cuentas, los hashes de contraseñas, las claves SSH y cualquier secreto que haya en tus comandos o en tu archivo de respuestas. No hay nadie para teclear la contraseña de la imagen, así que no se pide. Mantén la red de arranque separada de las demás máquinas, da a estas instalaciones cuentas propias y cambia o elimina después los secretos temporales. Para entregar los ajustes solo a las máquinas que tú elijas, deja desactivada la acción de primer arranque y haz click en **Instalar** en cada máquina.

**Desplegar la imagen de disco.** La primera vez que un cliente con este perfil pide su menú, Bootimus encola un despliegue de Clonezilla de la [imagen de disco](disk-imaging.md) elegida en el primer disco del cliente y lo arranca directamente en ese trabajo. El trabajo se encola una sola vez por cliente e imagen; cancélalo desde **Disk Images** si cambias de idea. Las imágenes de disco tienen que estar listas (NFS habilitado y la herramienta Clonezilla descargada); si no, el intento queda registrado y se sirve el menú normal.

## Crear y asignar perfiles

1. Abre **Clients** → **Deployment Profiles** y haz click en **Add Deployment Profile**.
2. Elige la imagen, cómo instalarla, el target SAN, el conjunto de bootloaders y la acción de primer arranque que quieras; deja en blanco todo lo que el cliente o el grupo deban seguir decidiendo por sí mismos.
3. Asígnalo: edita un cliente y elige el perfil en **Deployment Profile**, o edita un grupo de clientes para que todos sus miembros lo hereden.

Los clientes con un perfil propio lo muestran como badge en la lista de clientes. **Duplicar** crea un perfil nuevo a partir de uno existente y conserva sus contraseñas guardadas. Al borrar un perfil se quita de todos los clientes y grupos que lo usaban, y se cancelan las instalaciones que lo estaban esperando.

## Ajustes efectivos

Como un valor puede venir de varios sitios, el editor de clientes muestra un bloque **Effective settings** que enumera lo que está realmente en vigor para esa máquina y de dónde sale cada valor: del propio cliente, de su perfil, del perfil de su grupo, de su grupo o del valor por defecto. La misma información está disponible en `GET /api/clients/effective?mac=<MAC>`, y la previsualización del menú indica qué perfil se ha aplicado.

## Ejemplos

**Instalación de Ubuntu sin intervención.** Crea un perfil con la imagen de Ubuntu, ajustes de instalación y la acción de primer arranque configurada para instalar. Asígnalo a un grupo de clientes. Las máquinas nuevas que se añadan a ese grupo se instalan solas la siguiente vez que arranquen por PXE, y después arrancan desde su propio disco.

**Cuentas distintas para máquinas distintas.** Crea un perfil por cada tipo de máquina, por ejemplo `web-servers` con las claves SSH de tu equipo y `classroom` con una cuenta compartida para estudiantes. Deja la imagen en blanco para elegir el sistema operativo cada vez que hagas click en **Instalar**.

**Arranque iSCSI de laboratorio.** Crea un perfil con el target SAN del laboratorio y "boot from SAN by default" marcado, y asígnalo al grupo de clientes del laboratorio. Todas las máquinas del laboratorio caerán entonces en su disco iSCSI tras el tiempo de espera del menú, mientras el resto del menú sigue disponible para tareas de rescate.

**Despliegue de una imagen maestra.** Captura una máquina de referencia con **Capture Disk** y después crea un perfil cuya acción de primer arranque despliegue esa imagen de disco. Asigna el perfil a un cliente cuando haya que reinstalarlo desde la imagen; el despliegue se encola en su siguiente petición de menú y el trabajo aparece en **Disk Images**.

## Vía API

```bash
# Crear un perfil
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-ubuntu","image_filename":"ubuntu-24.04-live-server-amd64.iso","auto_install_file":"ubuntu/lab.yaml","first_boot_action":"install"}' \
  http://localhost:8081/api/deployment-profiles

# Crear un perfil con ajustes de instalación
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"web-servers","setup":{"system":"linux","language":"en_GB","keyboard":"gb","timezone":"Europe/London","packages":["htop"],"accounts":[{"username":"ops","admin":true,"ssh_keys":["ssh-ed25519 AAAA..."]}]}}' \
  http://localhost:8081/api/deployment-profiles

# Borrar dos máquinas e instalarlas ahora
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"clients":["aa:bb:cc:dd:ee:ff","aa:bb:cc:dd:ee:00"],"profile_id":2,"image_filename":"debian-13.iso","start":"now"}' \
  http://localhost:8081/api/installs/order

# Asignarlo a un cliente
curl -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"profile_id":1}' "http://localhost:8081/api/clients?mac=aa:bb:cc:dd:ee:ff"

# Ver qué está en vigor para ese cliente y de dónde sale cada valor
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/effective?mac=aa:bb:cc:dd:ee:ff"
```

Los grupos de clientes aceptan `profile_id` de la misma forma mediante `PUT /api/client-groups/update?id=<id>`.

## Reglas de registro automático

Los perfiles deciden qué recibe un cliente; las reglas de registro deciden qué clientes reciben qué perfil, sin que nadie toque la interfaz admin. Una regla compara lo que Bootimus ya sabe de una máquina desde su primer arranque PXE: la dirección MAC, el inventario de hardware que comunica iPXE (fabricante, producto, número de serie, UUID) y el firmware con el que ha arrancado. La primera regla que coincide, por orden de prioridad, coloca al cliente en un grupo de clientes y un perfil de despliegue, puede marcarlo como estático y puede darle un nombre.

Las reglas se ejecutan cuando se descubre un cliente y de nuevo con cada informe de inventario mientras el cliente siga sin registrar. Como el inventario llega antes que la petición de menú del mismo arranque, una máquina recién estrenada recibe su perfil, y con él una acción de primer arranque, ya en el primer arranque.

### A qué afectan las reglas

Las reglas solo actúan sobre clientes descubiertos que ninguna persona haya gestionado todavía: clientes no estáticos sin grupo, sin perfil y sin una coincidencia de regla anterior. Dentro de eso, cada ajuste se aplica solo donde el cliente no tiene nada: un nombre existente se conserva aunque la regla tenga un patrón de nombre. Una vez registrado un cliente, no se vuelve a evaluar, así que los cambios manuales posteriores se mantienen. Desactivar o borrar una regla no deshace los registros que ha hecho.

### Condiciones

| Condición | Coincide cuando |
|-----------|--------------|
| Prefijo MAC | La MAC del cliente empieza por el prefijo; se ignoran los dos puntos, los guiones y las mayúsculas, así que `aa:bb:cc`, `AA-BB-CC` y `aabbcc` son lo mismo |
| El fabricante contiene | El fabricante del inventario contiene el texto, sin distinguir mayúsculas |
| El producto contiene | El producto del inventario contiene el texto, sin distinguir mayúsculas |
| El número de serie coincide | El número de serie coincide con la expresión regular de Go |
| Prefijo UUID | El UUID SMBIOS empieza por el prefijo |
| Firmware | `bios`, `uefi` o `arm64`, según la plataforma y la arquitectura que comunica iPXE |

Deben cumplirse todas las condiciones rellenadas. Una regla sin condiciones se rechaza.

### Patrones de nombre

El patrón de nombre se aplica a los clientes sin nombre y puede usar `{{MAC}}`, `{{MAC_SUFFIX}}` (los últimos seis dígitos hexadecimales), `{{SERIAL}}`, `{{PRODUCT}}`, `{{MANUFACTURER}}` y `{{HOSTNAME_SAFE}}`, que es el número de serie, o el sufijo MAC si no hay número de serie, reducido a letras minúsculas, dígitos y guiones para que sirva también como hostname. Los valores que vienen de la máquina se limpian antes de usarse: todo lo que no sean letras, dígitos, espacios y `. _ + -` se sustituye, y cada valor se corta a 64 caracteres.

### Probar las reglas

El editor de reglas muestra, mientras escribes, con cuántos clientes existentes coincidirían las condiciones, con los nombres que recibirían, y marca los que ya están gestionados. **Apply to existing clients** ejecuta todas las reglas habilitadas sobre los clientes descubiertos que todavía no se han colocado en ningún sitio, por ejemplo después de importar reglas en una instalación que ya tiene una acumulación de máquinas desconocidas. Cada coincidencia se registra en el log, se cuenta en la regla y se envía como evento de webhook `client.auto_enrolled` cuando ese evento está habilitado.

### Vía API

```bash
# Crear una regla: las máquinas Dell con UEFI van al grupo y perfil de laboratorio, pasan a estáticas y reciben un nombre según su número de serie
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-dell","priority":10,"enabled":true,"manufacturer_contains":"Dell","firmware":"uefi","client_group_id":1,"profile_id":1,"make_static":true,"name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules

# Simulacro contra los clientes que Bootimus ya conoce
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"manufacturer_contains":"Dell","firmware":"uefi","name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules/test

# Registrar los clientes descubiertos sin gestionar que estén acumulados
curl -X POST -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/enrolment-rules/apply
```
