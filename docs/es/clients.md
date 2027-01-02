#  Guía de gestión de clientes

Guía completa para gestionar clientes de arranque en red con control de acceso basado en MAC.

##  Tabla de contenidos

- [Visión general](#visión-general)
- [Página de detalle del cliente](#página-de-detalle-del-cliente)
- [Añadir clientes](#añadir-clientes)
- [Permisos de cliente](#permisos-de-cliente)
- [Imágenes públicas vs privadas](#imágenes-públicas-vs-privadas)
- [Estadísticas de cliente](#estadísticas-de-cliente)
- [Operaciones en masa](#operaciones-en-masa)
- [Next Boot Action](#next-boot-action)
- [Previsualizar el menú de arranque de un cliente](#previsualizar-el-menú-de-arranque-de-un-cliente)
- [Arrancar desde iSCSI o AoE](#arrancar-desde-iscsi-o-aoe)
- [Perfiles de despliegue](#perfiles-de-despliegue)
- [Wake-on-LAN](#wake-on-lan)
- [Control de energía BMC](#control-de-energía-bmc)
- [Consola remota](#consola-remota)
- [Inventario de hardware](#inventario-de-hardware)
- [Solución de problemas](#solución-de-problemas)

## Visión general

Bootimus usa control de acceso basado en direcciones MAC para gestionar qué clientes pueden arrancar y a qué ISOs pueden acceder. Esto da un control granular sobre tu entorno de arranque en red.

### Conceptos clave

- **Client**: Un dispositivo de arranque en red identificado por dirección MAC
- **Static client**: Creado manualmente o promovido desde descubierto — un registro permanente
- **Discovered client**: Creado automáticamente cuando un dispositivo desconocido arranca por PXE (como un lease DHCP)
- **Enabled**: El cliente puede arrancar (aparece en el menú de arranque)
- **Disabled**: El cliente no puede arrancar (bloqueado del acceso al menú de arranque)
- **Assigned Images**: Cuando un cliente tiene imágenes asignadas, ve **solo esas imágenes** (no la lista pública completa)
- **Show Public Images**: Cuando se habilita junto con imágenes asignadas, el cliente ve tanto las asignadas como las públicas
- **Next Boot Action**: Un override de imagen de arranque de un solo uso que se auto-limpia tras usarse
- **Bootloader Set**: Un override opcional del bootloader inicial para este cliente
- **Variables de instalación automática**: Valores con nombre disponibles para los archivos de auto-instalación como `{{VAR.<name>}}`; las variables de grupo son defaults y las de cliente las sobreescriben (ver [Auto-Install](auto-install.md#variables))

### Auto-descubrimiento de clientes

Cuando un dispositivo desconocido arranca por PXE, Bootimus crea automáticamente un registro de cliente **discovered** con:
- Dirección MAC de la petición PXE
- Inventario de hardware (CPU, memoria, fabricante, número de serie, NIC)
- Habilitado con imágenes públicas visibles por defecto

Los clientes descubiertos aparecen en la tabla de clientes con un badge "Discovered". Puedes promoverlos a clientes estáticos usando el botón **"Make Static"**, que los registra como entradas permanentes. Si un cliente previamente borrado vuelve a arrancar por PXE, se restaura automáticamente.

### Modos de base de datos

**Modo SQLite**:
- Clientes almacenados en base de datos SQLite
- Asignaciones de imagen almacenadas en el campo JSON `allowed_images`
- Perfecto para despliegues de un solo servidor

**Modo PostgreSQL**:
- Clientes almacenados en base de datos PostgreSQL
- Las asignaciones de imagen usan una tabla de relación muchos-a-muchos
- Mejor rendimiento para despliegues grandes

## Página de detalle del cliente

Al hacer click en una fila de la lista de clientes se abre la página de detalle de ese cliente en lugar del formulario de edición. La página se puede enlazar (`#clients/<mac>` en la barra de direcciones) y el botón de atrás del navegador vuelve a la lista.

La página muestra:

- **Cabecera**: nombre, dirección MAC, estático o descubierto, estado de habilitación, estado de registro, el estado de la última instalación desatendida, la acción de siguiente arranque pendiente si la hay y el grupo de clientes.
- **Acciones**: Edit (abre el formulario de edición habitual), Make Static, Wake, Next Boot, Instalar (borra la máquina y la [instala de forma desatendida](auto-install.md#instalar-sin-escribir-un-archivo)), control de energía BMC con el estado de energía en vivo, Open Console, Preview Menu, Capture Disk, Deploy Image y Delete. Los usuarios de solo lectura ven la página sin los botones que cambian algo.
- **Resumen**: último arranque, número de arranques, conjunto de bootloaders, imágenes permitidas, target SAN, archivo de auto-instalación, ajustes BMC y marcas de tiempo.
- **Aprovisionamiento**: grupo de clientes, siguiente arranque pendiente, estado de instalación y pertenencia a un clúster Kubernetes, seguidos del perfil de despliegue en vigor (el propio del cliente o el heredado de su grupo, con enlace a la pestaña Deployment Profiles), la regla de registro que registró al cliente con la hora en que ocurrió (o "manually added" en los clientes estáticos) y una tabla de ajustes efectivos con la imagen, el archivo de auto-instalación, el target SAN, el conjunto de bootloaders, la visibilidad de las imágenes públicas, la acción de primer arranque y la imagen de disco, junto con el origen de cada valor: el propio cliente, su perfil, el perfil del grupo, el grupo o el valor por defecto. Un cliente descubierto que ninguna regla ni persona haya colocado todavía muestra a los administradores un botón **Re-evaluate rules**, que vuelve a ejecutar las reglas de registro habilitadas.
- **Actividad**: recuentos de arranques, instalaciones desatendidas, trabajos de imágenes de disco y envíos de inventario.
- **Hardware**: el inventario más reciente, con una vista de historial que resalta los valores que han cambiado entre envíos.
- **Instalaciones**: los registros de instalaciones desatendidas con su estado y sus mensajes.
- **Cronología**: todos los eventos registrados del cliente, unificados y de más reciente a más antiguo: intentos de arranque, progreso de instalación, trabajos de imágenes de disco, peticiones proxyDHCP que aún conserve el registrador de PXE Debug y, para administradores, entradas del registro de auditoría sobre este cliente. **Load more** carga entradas más antiguas.

La cronología también está disponible desde la API:

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&limit=50"

# Next page using the cursor from the previous response
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&before=2026-10-25T09:00:00Z"
```

Cada elemento tiene `time`, `kind` (`boot`, `install`, `disk`, `dhcp` o `audit`), `title`, `detail` y `status` (`ok`, `failed`, `pending` o `info`).

## Añadir clientes

### Vía interfaz web

1. Navega al panel admin: `http://your-server:8081`
2. Haz click en la pestaña **"Clients"**
3. Haz click en el botón **"Add Client"**
4. Rellena los detalles:
   - **MAC Address**: `00:11:22:33:44:55` (requerido)
   - **Name**: Nombre amigable (p. ej., "Lab Server 1")
   - **Description**: Detalles adicionales (opcional)
   - **Enabled**: Marca para permitir el arranque
5. Haz click en **"Create Client"**

### Vía API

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

### Formato de dirección MAC

Bootimus acepta direcciones MAC en estos formatos:
- `00:11:22:33:44:55` (separada por dos puntos, preferido)
- `00-11-22-33-44-55` (separada por guiones, auto-convertida)
- `001122334455` (sin separadores, auto-convertida)

Todos los formatos se normalizan a minúsculas separadas por dos puntos.

## Permisos de cliente

### Seleccionar un conjunto de bootloaders

El conjunto de bootloaders que se usa en la descarga PXE inicial se resuelve en este orden:

1. Conjunto de bootloaders del cliente
2. Conjunto de bootloaders del grupo de clientes
3. Conjunto de bootloaders activo globalmente

Selecciona un conjunto en el diálogo de edición del cliente, o deja **Default (global setting)** para heredar del grupo y después del ajuste global.

La selección por cliente y por grupo de clientes requiere el servidor proxyDHCP integrado de Bootimus, porque usa la dirección MAC de la petición PXE para anunciar un nombre de archivo de arranque que incluye el conjunto. Los servidores DHCP externos siguen anunciando su nombre de archivo configurado de forma estática y, por tanto, usan el conjunto activo globalmente.

### Asignar imágenes a un cliente

**Vía interfaz web**:
1. Haz click en **"Edit"** en la fila del cliente
2. Selecciona imágenes del desplegable multi-selección
3. Haz click en **"Update Client"**

**Vía API**:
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

### Ver permisos de cliente

**Vía interfaz web**:
- Las imágenes asignadas del cliente se muestran en el modal de edición

**Vía API**:
```bash
# Get client details including assigned images
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq
```

**Respuesta**:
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

## Imágenes públicas vs privadas

### Imágenes públicas

Las imágenes públicas están disponibles para **todos los clientes**, incluso los no registrados.

**Casos de uso**:
-  ISOs de rescate/recuperación
-  Herramientas de diagnóstico de red
-  Imágenes de despliegue comunes
-  Entornos de lab abiertos

**Hacer imagen pública**:
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": true}'
```

### Imágenes privadas

Las imágenes privadas están **disponibles solo para clientes asignados**.

**Casos de uso**:
-  Imágenes sensibles o con licencia
-  Despliegues específicos por cliente
-  Entornos restringidos
-  Imágenes beta/test

**Hacer imagen privada**:
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=windows.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": false}'
```

### Matriz de control de acceso

| Estado del cliente | Lo que ve |
|--------------|---------------|
| **Habilitado + Asignado** | Solo sus imágenes asignadas |
| **Habilitado + Sin asignaciones** | Todas las imágenes públicas |
| **Deshabilitado** | Todas las imágenes públicas |
| **No registrado** | Todas las imágenes públicas |

## Estadísticas de cliente

Bootimus registra estadísticas de arranque para cada cliente:

- **Boot Count**: Número total de intentos de arranque
- **Last Boot**: Timestamp del arranque más reciente
- **Success Rate**: Porcentaje de arranques exitosos

### Ver estadísticas

**Vía interfaz web**:
- Estadísticas mostradas en la tabla de clientes

**Vía API**:
```bash
# Get all clients with statistics
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | jq '.data[] | {name, boot_count, last_boot}'

# Get top clients by boot count
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data | sort_by(.boot_count) | reverse | .[0:10] | .[] | {name, boot_count}'
```

### Logs de arranque

Visualiza logs de arranque detallados por cliente:

```bash
# Filter boot logs by MAC address
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'
```

## Operaciones en masa

### Añadir clientes en masa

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

### Asignar imágenes en masa

```bash
#!/bin/bash
# bulk-assign-images.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Assign Ubuntu and Debian to all servers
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

### Habilitar/deshabilitar en masa

```bash
#!/bin/bash
# bulk-enable.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Get all clients and enable them
macs=$(curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[].mac_address')

for mac in $macs; do
  curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=$mac" \
    -H "Content-Type: application/json" \
    -d '{"enabled":true}'
  echo "Enabled $mac"
done
```

### Exportar lista de clientes

```bash
#!/bin/bash
# export-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

echo "MAC Address,Name,Description,Enabled,Boot Count,Last Boot"

curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[] | [.mac_address, .name, .description, .enabled, .boot_count, .last_boot] | @csv'
```

### Importar clientes desde CSV

```bash
#!/bin/bash
# import-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"
CSV_FILE="clients.csv"

# Skip header line and process CSV
tail -n +2 "$CSV_FILE" | while IFS=',' read -r mac name description enabled; do
  # Remove quotes from CSV values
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

## Next Boot Action

Establece una imagen de arranque de un solo uso para un cliente. En el próximo arranque PXE, el cliente arranca esa imagen sin esperar en el menú. La acción se auto-limpia tras usarse — los arranques siguientes vuelven a la normalidad.

### Vía interfaz web

1. Haz click en **"Next Boot"** en la fila de un cliente
2. Selecciona una imagen del desplegable
3. Haz click en **"Set Next Boot"** para solo establecer la imagen, o **"Set & Wake"** para enviar también un paquete Wake-on-LAN

### Vía API

```bash
# Set next boot image
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":"ubuntu-24.04.iso"}'

# Clear next boot action
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":""}'
```

### Comportamiento

- El cliente arranca la imagen directamente, sin esperar en el menú
- También funciona cuando el menú de red está bloqueado con contraseña. El resto del menú sigue bloqueado. Las imágenes con contraseña propia y los destinos SAN siguen esperando a que alguien desbloquee el menú
- Si el cliente no arranca antes de que se consuma la acción, el next boot se limpia en la primera petición PXE
- Los grupos vacíos se ocultan del menú cuando un cliente tiene imágenes asignadas

## Previsualizar el menú de arranque de un cliente

Genera el script iPXE exacto que recibirá un cliente sin esperar a que arranque por PXE. La previsualización no tiene efectos secundarios: no se escribe nada en el log de arranque, la acción de next boot del cliente no se consume y el estado de inscripción en clúster se deja intacto.

### Vía interfaz web

- Haz click en **"Preview Menu"** en la fila de un cliente, o
- Abre **Boot Menu** → **Preview as Client** e introduce una dirección MAC (o deja `unknown` para un cliente no registrado). El emulador junto a los ajustes carga el menú de ese cliente; **Open with script** lo abre junto con el script

La previsualización se abre en un emulador que ejecuta el script como lo hace iPXE, en una pantalla de 80 por 25 caracteres. Una segunda vista contiene el script con sus botones **Copy** y **Download**. El modal también muestra si la MAC es un cliente registrado, si recibiría el menú normal o un arranque de instalación de clúster, y cualquier imagen de next boot pendiente.

### Usar el emulador

- Haz click en la pantalla o llega a ella con Tab y usa las flechas, Re Pág, Av Pág, Inicio, Fin, Intro, Esc y las teclas de acceso rápido como en un cliente. También puedes hacer click en una entrada o usar los botones **Up**, **Down**, **Enter** y **Esc**. Tab o Mayús+Tab sale de la pantalla.
- La entrada seleccionada y su posición aparecen escritas bajo la pantalla, y los lectores de pantalla pueden leer todo el menú como texto.
- La cuenta atrás está detenida hasta que haces click en **Run the countdown**, así que no se elige nada mientras lees. El texto bajo la pantalla dice qué entrada arrancaría un cliente.
- Elegir una entrada termina con un resultado: el kernel con sus argumentos y archivos adicionales, el disco de red, el programa al que el cliente cedería el control o un reinicio. No se descarga ni se arranca nada. **Carry on as if it failed** sigue el tratamiento de errores del propio script.
- **Firmware** cambia entre UEFI y BIOS, para los scripts que los tratan de forma distinta.
- Lo que el emulador no puede reproducir aparece bajo la pantalla: comandos desconocidos, ajustes de cliente sin valor conocido, imágenes y colores exactos. Un script que nunca se detiene se termina tras 2000 comandos.

En la página **Boot Menu**, el emulador también muestra los ajustes que aún no has guardado, marcados como no guardados. Una contraseña nueva hay que guardarla antes de probarla.

El emulador sigue los cargadores iPXE actuales. El antiguo conjunto `default` no tiene formularios de contraseña, así que los clientes que lo usan no pueden mostrar esas peticiones. La pantalla de un cliente también puede verse distinta por su resolución, su fuente y los caracteres fuera de ASCII.

### Probar contraseñas

Los administradores pueden escribir una contraseña real en una petición emulada. Bootimus la comprueba con el mismo código que responde a los clientes y el menú continúa como en un cliente: una contraseña incorrecta se rechaza y la correcta desbloquea el menú o la imagen. Funciona con la contraseña del menú, las contraseñas de imagen y las imágenes visibles en el menú bloqueado.

- Las contraseñas se envían en el cuerpo de una petición HTTPS, nunca en una URL, y no se registran ni se conservan en el navegador. Sin HTTPS de administración, el emulador muestra el menú "unavailable" que reciben los clientes.
- Cada usuario tiene un límite de 20 pruebas por minuto. Se cuentan aparte de los clientes, así que probar nunca bloquea a un cliente.
- Los usuarios de solo lectura ven la petición, pero probar una contraseña requiere un administrador.

### Vía API

```bash
# Preview for a specific client
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/menu-preview?mac=00:11:22:33:44:55"

# Preview the anonymous menu an unregistered client gets
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients/menu-preview
```

Los datos de la respuesta contienen `mac`, `known_client`, `client_name`, `next_boot_image`, `kind` (`menu` o `install`), `script` y `script_url`, la dirección desde la que lo cargaría un cliente. El parámetro opcional `draft` acepta un objeto JSON con ajustes de Boot Menu sin guardar (`title`, `menu_timeout`, `default_menu_item`, `locked_menu_local_boot`, `locked_menu_timeout`). Los usuarios de solo lectura pueden llamar a este endpoint. Las contraseñas de los destinos SAN aparecen enmascaradas para ellos.

## Arrancar desde iSCSI o AoE

Los clientes pueden arrancar un sistema operativo que vive en un disco SAN en lugar de en uno local. Bootimus entrega el disco al firmware con el comando `sanboot` de iPXE, así que aquí funciona cualquier cosa que pueda arrancar desde una SAN con iPXE: targets iSCSI y ATA-over-Ethernet, e imágenes de disco en bruto servidas por HTTP. Bootimus no aloja los discos; apunta un target a un servidor de almacenamiento que ya tengas.

### Definir un target

**Clients** → **SAN Targets** → **Add SAN Target**:

| Campo | Significado |
|-------|-------------|
| Name | Se muestra en el menú de arranque como "Boot from SAN: *nombre*" |
| SAN URI | La URI SAN de iPXE, por ejemplo `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`, `aoe:e0.0` o `http://10.0.0.5/disk.img` |
| Initiator IQN | Opcional. `{{MAC}}` se sustituye por la dirección MAC del cliente sin dos puntos, de modo que un mismo target puede servir a muchos clientes con nombres de iniciador distintos |
| CHAP | Usuario y contraseña opcionales, más credenciales CHAP inversas (mutuas) si el target las exige |

El formato de la URI iSCSI es `iscsi:<server>:<protocol>:<port>:<lun>:<iqn>`. Deja vacíos el protocolo, el puerto y la LUN para usar los valores por defecto, como en el ejemplo anterior.

### Asignar un target

Abre un cliente (o un grupo de clientes) y elige el target en **SAN Target**. Un cliente sin target propio hereda el del grupo. El menú del cliente gana una entrada "Boot from SAN"; marca **Boot from SAN by default** para que sea la entrada a la que cae el menú cuando vence el timeout, de modo que una máquina reiniciada vuelva a levantarse directamente desde la SAN. Una imagen de next boot pendiente sigue teniendo prioridad, y las imágenes habituales siguen siendo seleccionables.

Para un arranque SAN puntual elige el target en **Next Boot**; aparece después de las imágenes y se limpia tras un arranque como cualquier otra acción de next boot.

### Targets de ejemplo

Un target Linux con `tgt`:

```bash
sudo tgtadm --lld iscsi --op new --mode target --tid 1 -T iqn.2024-01.lan:disk0
sudo tgtadm --lld iscsi --op new --mode logicalunit --tid 1 --lun 1 -b /srv/iscsi/disk0.img
sudo tgtadm --lld iscsi --op bind --mode target --tid 1 -I ALL
```

URI del target: `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`

Con LIO (`targetcli`) crea un backstore fileio o block, un iqn, una LUN y un portal, y o bien desactiva la autenticación para el TPG o bien define `userid`/`password` (y `mutual_userid`/`mutual_password`) para que coincidan con los campos CHAP de aquí.

**Windows** se instala y arranca desde iSCSI a través del SAN hook de iPXE: arranca el instalador de Windows desde el menú mientras el cliente tiene un target asignado, y el instalador ve el disco iSCSI como una unidad local. Tras la instalación marca **Boot from SAN by default** para que la máquina vuelva a él en cada arranque. Windows necesita el driver de red de la NIC desde la que arrancó; la mayoría de NICs Intel y Realtek modernas están cubiertas por el instalador.

### Salvedades

- Las credenciales CHAP se colocan en el script iPXE, que el cliente que arranca descarga por HTTP plano. Trata la red de arranque como de confianza, igual que ya haces con los archivos de respuesta de autoinstalación.
- El `sanboot` de iPXE requiere un bootloader en el disco SAN; no instala nada.
- Los usuarios de solo lectura ven los targets pero no las contraseñas CHAP.

## Perfiles de despliegue

Cuando varios clientes deban tener la misma imagen, cuentas y ajustes de instalación, target SAN o conjunto de bootloaders, pon esos ajustes en un perfil de despliegue y asigna el perfil a los clientes o a su grupo en lugar de rellenar cada cliente. Los ajustes propios de un cliente siempre ganan a los de su perfil, y el perfil del cliente gana al de su grupo. El editor de clientes muestra los ajustes resultantes en **Effective settings**. Consulta la [guía de perfiles de despliegue](deployment-profiles.md) para ver la precedencia, las acciones de primer arranque y ejemplos, y su sección de [reglas de registro automático](deployment-profiles.md#reglas-de-registro-automático) para colocar automáticamente las máquinas recién descubiertas en un grupo y un perfil.

## Wake-on-LAN

Envía un paquete mágico WOL para despertar un cliente remotamente. Combina con **Next Boot** para despertar una máquina y hacer que arranque en una imagen específica.

### Despertar un grupo

**Wake All (WOL)** despierta a los miembros habilitados usando la dirección de broadcast guardada en el grupo, o la predeterminada del servidor si el campo está vacío. Los botones **Wake** individuales usan la predeterminada del servidor, así que revisa el valor del grupo si despertar clientes sueltos funciona pero despertar el grupo no.

Bootimus envía el primer paquete antes de informar de que el despertar del grupo ha comenzado. Si ese envío falla, el error aparece en la UI y no se intenta con los demás miembros. En caso contrario, los paquetes restantes se envían en segundo plano con el intervalo de escalonado configurado. Revisa las entradas `ClientGroup wake` del log del servidor para ver fallos posteriores. Que el envío sea correcto no confirma que una máquina haya despertado.

### Vía API

```bash
# Wake a client
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55"

# Wake with custom broadcast address
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"broadcast_addr":"192.168.1.255"}'
```

## Control de energía BMC

Los clientes con un controlador de gestión de placa base (BMC) se pueden encender, apagar y reiniciar desde el diálogo de edición del cliente, desde las acciones en masa del grupo de clientes y desde las tareas programadas. Se admiten dos protocolos:

| Protocolo | Hardware habitual | Puerto por defecto | Notas |
|---|---|---|---|
| **Redfish** (por defecto) | Servidores con iDRAC, iLO, XClarity, OpenBMC o cualquier otro BMC con DMTF Redfish | 443 | HTTPS con autenticación básica |
| **Intel AMT** | Equipos de sobremesa de empresa y mini PC con Intel vPro, como la gama Dell OptiPlex Micro | 16992 (16993 con TLS) | Autenticación HTTP digest; antes hay que aprovisionar AMT en la configuración del firmware (MEBx) |

El host BMC siempre se configura por cliente, porque cada BMC tiene su propia dirección. El protocolo, el puerto, el usuario, la contraseña y la opción *Skip TLS verify* se pueden configurar por cliente o heredar del grupo de clientes, así que en una flota de máquinas idénticas las credenciales solo se introducen una vez.

En Intel AMT el puerto determina el transporte: déjalo en blanco o pon 16992 para HTTP sin cifrar, o pon 16993 para TLS. Marca *Skip TLS verify* cuando la máquina use su certificado autofirmado.

### Acciones de energía

Los mismos nombres de acción sirven para los dos protocolos:

| Acción | Redfish | Intel AMT |
|---|---|---|
| `On` | On | Power On |
| `ForceOff` | ForceOff | Power Off (Soft) |
| `ForceRestart` | ForceRestart | Master Bus Reset |
| `GracefulShutdown` | GracefulShutdown | Power Off (Soft, Graceful) |
| `GracefulRestart` | GracefulRestart | Master Bus Reset (Graceful) |

En Intel AMT las acciones ordenadas (graceful) solo se ofrecen mientras la máquina está encendida y el [Intel Local Manageability Service](https://github.com/intel/lms) se está ejecutando en el sistema operativo. Bootimus comprueba los estados que la máquina anuncia en ese momento e informa de un error claro en lugar de recurrir a un apagado forzado.

### Vía API

```bash
# Set the protocol and credentials on a client
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients/update?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"bmc_protocol":"amt","ipmi_host":"192.168.1.50","ipmi_username":"admin","ipmi_password":"secret"}'

# Query the power state
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/power/status?mac=00:11:22:33:44:55"

# Send a power action
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/power?mac=00:11:22:33:44:55&action=On"
```

`bmc_protocol` acepta `redfish` o `amt`. Déjalo vacío en un cliente para heredar el protocolo del grupo; si está vacío en todas partes, se usa Redfish.

## Consola remota

Los clientes con un host BMC configurado tienen un botón **Open Console** en el diálogo de edición del cliente y un botón **Console** en la lista de clientes. Abre una consola serie interactiva en el navegador, transmitida a través de Bootimus por un WebSocket, de modo que se puede seguir una máquina durante el POST, la configuración del firmware y el instalador sin tener un monitor conectado. La consola es solo para administradores, una sesión por cliente a la vez, y se cierra tras 30 minutos sin actividad.

| Protocolo | Transporte | Requisitos |
|---|---|---|
| **Intel AMT** | Serial-over-LAN a través del servicio de redirección de AMT, implementado de forma nativa por Bootimus en el puerto 16994 (16995 cuando el cliente usa el puerto de gestión TLS 16993) | SOL y el listener de redirección habilitados en MEBx bajo *Remote Control*, o en la UI web de AMT bajo *Remote Control* → *Redirection*; el mismo usuario y contraseña que el control de energía |
| **Redfish** | IPMI Serial-over-LAN ejecutando `ipmitool sol activate` en el host de Bootimus | `ipmitool` en el `PATH` (la imagen Docker lo incluye), el puerto UDP 623 accesible en el BMC y SOL habilitado para el usuario del BMC. El puerto Redfish no se usa para la consola |

La consola serie solo muestra lo que el firmware o el sistema operativo escriben en el puerto serie. En la mayoría de servidores eso implica habilitar *Console Redirection* en la configuración de la BIOS o UEFI, y en Linux añadir `console=ttyS0,115200` (o `ttyS1`, según la placa) a la línea de comandos del kernel. Las máquinas con Intel AMT redirigen COM1 a 115200 baudios en cuanto se habilita SOL. Si la pantalla se queda en blanco, pulsa Intro; si no aparece nada durante el arranque, la redirección de consola no está activada en el firmware.

Las pulsaciones de teclas se envían tal cual, así que los atajos de terminal habituales funcionan. Cerrar el diálogo o hacer click en **Disconnect** termina la sesión y, en IPMI, desactiva el payload SOL en el BMC para que la siguiente conexión empiece limpia.

### Vía API

El endpoint es un WebSocket en `/api/clients/console?mac=...` en el puerto admin. Los navegadores no pueden enviar una cabecera `Authorization` en un WebSocket, así que el JWT se pasa como segunda entrada de `Sec-WebSocket-Protocol` después de `bearer`, o como parámetro de query `token`. Los frames binarios llevan la salida de la consola y las pulsaciones; los frames de texto de Bootimus son mensajes de estado JSON como `{"type":"connected","message":"..."}`.

```bash
# websocat example: interactive console for a client
websocat --binary "ws://localhost:8081/api/clients/console?mac=00:11:22:33:44:55&token=$TOKEN"
```

## Inventario de hardware

Bootimus recoge información de hardware de los clientes PXE durante el arranque, incluyendo:
- CPU, memoria, plataforma y arquitectura
- Fabricante, nombre de producto y número de serie
- UUID e info del chip NIC
- Dirección IP

Visualiza el inventario desde el modal **Edit & Assign Images** de cualquier cliente, o usa la API:

```bash
# Latest inventory
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory?mac=00:11:22:33:44:55"

# Inventory history
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory/history?mac=00:11:22:33:44:55&limit=10"
```

## Solución de problemas

### El cliente no ve el menú de arranque

**Síntomas**: El cliente arranca pero muestra un menú vacío o "No boot images available"

**Causas posibles**:
1. El cliente está deshabilitado
2. No hay imágenes públicas disponibles
3. No hay imágenes asignadas al cliente
4. Todas las imágenes están deshabilitadas

**Solución**:
```bash
# Check client status
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Enable client
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"enabled":true}'

# Check available images
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/images | jq '.data[] | {filename, enabled, public}'

# Make images public
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public":true,"enabled":true}'
```

### Boot from Local Disk vuelve al menú o se detiene

**Síntomas**: Al elegir **Boot from Local Disk** (o al dejar que el menú agote el tiempo sobre esa entrada) aparece "Network setup failed", se vuelve al menú o la máquina se queda en un prompt del firmware en lugar de arrancar el sistema operativo del disco.

**Cómo funciona**: iPXE no puede arrancar directamente un sistema operativo local en UEFI, así que Bootimus devuelve el control al firmware. En clientes BIOS el menú prueba primero `sanboot --drive 0x80`, que arranca directamente el primer disco duro. En clientes UEFI iPXE sale con un estado de fallo para que el firmware pase a la siguiente entrada de su orden de arranque. Los clientes que encadenan bootloaders de Bootimus publicados antes de que se introdujera este comportamiento necesitan el `bootimus.efi`, `ipxe.efi` o `undionly.kpxe` actualizado; Bootimus los sirve automáticamente por TFTP y HTTP.

**Lista de comprobación**:
1. Pon la entrada de arranque por red en primer lugar y el disco local en segundo en el orden de arranque del firmware. El firmware solo continúa hasta el disco si hay otra entrada después de PXE.
2. En UEFI, asegúrate de que el disco tenga una entrada de arranque (por ejemplo `EFI/BOOT/BOOTX64.EFI` o una entrada registrada de Windows Boot Manager). Algunos firmwares se detienen en una pantalla de configuración cuando iPXE sale y no hay nada más que arrancar.
3. Si sirves tu propia build de iPXE en lugar de los bootloaders incluidos, añade el mismo tratamiento al script que encadena `menu.ipxe`: cuando la cadena vuelva, comprueba `isset ${localboot}` y haz `exit 1`.

### Dirección MAC no detectada

**Síntomas**: Los logs de arranque muestran dirección MAC "unknown"

**Causas posibles**:
1. iPXE no puede detectar la dirección MAC desde la interfaz de red
2. El cliente usa múltiples interfaces de red

**Solución**:
```bash
# Check boot logs for actual IP address
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | jq '.data[] | {mac_address, ip_address}'

# Register client by IP if MAC is unknown
# (Note: Less reliable, IP may change)
```

### Las imágenes asignadas no aparecen

**Síntomas**: El cliente solo puede ver imágenes públicas, no las asignadas

**Causas posibles**:
1. Cliente no habilitado
2. Imágenes no habilitadas
3. Formato de dirección MAC equivocado
4. Problema de sincronización de base de datos

**Solución**:
```bash
# Verify client exists and is enabled
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Verify image assignments
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | \
  jq '.data.allowed_images'

# Re-assign images
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address":"00:11:22:33:44:55",
    "image_filenames":["ubuntu.iso","debian.iso"]
  }'

# Check database directly (SQLite)
sqlite3 data/bootimus.db "SELECT * FROM clients WHERE mac_address='00:11:22:33:44:55';"
```

### Error de cliente duplicado

**Síntomas**: "Client already exists" o error de constraint UNIQUE

**Causa**: La dirección MAC ya está registrada

**Solución**:
```bash
# Find existing client
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'

# Update existing client instead
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name","enabled":true}'

# Or delete and re-create
curl -H "Authorization: Bearer $TOKEN" -X DELETE "http://localhost:8081/api/clients?mac=00:11:22:33:44:55"
```

## Estadísticas de arranque de Raspberry Pi nativo / TFTP

Una Pi que arranca directamente desde su firmware nunca pide un menú iPXE ni una imagen de arranque por HTTP, así que esas peticiones no pueden actualizar sus estadísticas. Para contar estos arranques:

1. Registra el cliente por su dirección MAC y abre **Clients → Edit**.
2. En **Native TFTP boot file** pon la ruta exacta del kernel que aparece en el log TFTP, por ejemplo `ec84083c/kernel7.img`. Incluye el directorio propio de ese cliente.
3. Guarda y vuelve a arrancar el cliente. **Boot Count**, **Last Boot** y la cronología de actividad se actualizan cuando termina la transferencia del kernel.

Usa un archivo de kernel, no `config.txt`, `cmdline.txt` ni un archivo de firmware: esos pueden pedirse durante la detección sin que haya un arranque. Los nombres de kernel personalizados también sirven. Cada ruta de petición solo puede pertenecer a un cliente. Un nombre de archivo compartido en la raíz no permite identificar a un cliente; configura antes un directorio específico por número de serie u otro prefijo TFTP único. El campo de la API es `native_tftp_boot_file`; una cadena vacía lo desactiva.

Esto funciona con DHCP externo y relays porque no deduce la MAC a partir de la IP de origen ni del número de serie de la Pi. Solo cambia las estadísticas, no DHCP, las rutas TFTP, los permisos de imágenes ni la protección con contraseña. El cliente sigue siendo **Static** si se registró manualmente; esa etiqueta no indica si ha arrancado.

Una entrada de actividad correcta significa que **el archivo configurado se ha transferido**, no que el sistema operativo haya arrancado. Las transferencias fallidas no cuentan. Las transferencias adicionales en los 30 segundos siguientes a la transferencia contada se descartan, también tras reiniciar el servidor; un reinicio real dentro de esa ventana también se descarta, porque TFTP no tiene identificador de sesión de arranque. Las réplicas llevan sus propias estadísticas de transferencia.

## Siguientes pasos

-  Configura la [Gestión de imágenes](images.md) para añadir ISOs
-  Usa la [Consola admin](admin.md) para gestión
-  Configura el [DHCP](dhcp.md) para arranque en red
-  Visualiza los [Logs de arranque](admin.md#logs-de-arranque) para monitorización
