# Guía de auto-instalación

Lanza instalaciones desatendidas en Windows, Ubuntu, Debian, las distros de la familia Red Hat, openSUSE, Fedora CoreOS, Flatcar, Proxmox y TrueNAS. Suelta un archivo de configuración una vez, adjúntalo a una imagen, y cada arranque PXE termina la instalación sin una sola pulsación de tecla.

## Tabla de contenidos

- [Visión general](#visión-general)
- [Instalar sin escribir un archivo](#instalar-sin-escribir-un-archivo)
- [Editar el archivo completo](#editar-el-archivo-completo)
- [Elegir un archivo de respuestas de Windows en el arranque](#elegir-un-archivo-de-respuestas-de-windows-en-el-arranque)
- [Formatos soportados](#formatos-soportados)
- [La biblioteca de archivos](#la-biblioteca-de-archivos)
- [Adjuntar archivos](#adjuntar-archivos)
- [Orden de resolución](#orden-de-resolución)
- [Placeholders](#placeholders)
- [Variables](#variables)
- [Vista previa](#vista-previa)
- [Validación](#validación)
- [Ejemplos](#ejemplos)
- [No soportados](#no-soportados)
- [Informar de la finalización de la instalación](#informar-de-la-finalización-de-la-instalación)
- [Notas sobre Windows](#notas-sobre-windows)
- [API REST](#api-rest)
- [Solución de problemas](#solución-de-problemas)

## Visión general

Los configs de auto-instalación se almacenan en una biblioteca por distro bajo `data/autoinstall/`. Puedes:

- **Gestionar archivos en la UI** bajo la pestaña **Auto-Install** — crear, editar, subir, descargar y borrar configs sin tocar el filesystem.
- **Definir un default** por imagen (cada cliente que arranque esa imagen recibe el mismo config).
- **Override por cliente** o **por grupo de cliente** cuando una máquina necesita un config diferente (hostname distinto, layout de disco, rol, etc.).
- **Plantillar** con placeholders como `{{HOSTNAME}}` e `{{IP}}` resueltos al servir, usando la identidad del cliente que arranca, además de tus propias variables `{{VAR.name}}` definidas por cliente o por grupo.
- **Previsualizar** el resultado renderizado para cualquier cliente e imagen, y comprobar que los archivos YAML, XML y JSON están bien formados al guardarlos.

Bootimus sirve el archivo renderizado por HTTP en el endpoint de auto-instalación. Los instaladores Linux lo obtienen mediante un parámetro del kernel; para Windows, wimboot descarga la misma URL como un `initrd` adicional y lo inyecta en el RAM disk de WinPE como `AutoUnattend.xml`, de modo que `setup.exe /unattend:` lo recoge automáticamente (ver [Notas sobre Windows](#notas-sobre-windows)).

## Instalar sin escribir un archivo

No necesitas un archivo de respuestas para Ubuntu, Debian, Fedora, Rocky, AlmaLinux, CentOS Stream, Arch Linux, Windows, Proxmox ni TrueNAS. Describe el equipo en un [perfil de despliegue](../en/deployment-profiles.md) y Bootimus escribe el archivo.

1. Abre **Clients** → **Deployment Profiles** → **Add Deployment Profile** y elige **Rellenar los ajustes aquí**.
2. Añade una o varias cuentas, cada una con contraseña, claves SSH o ambas. Elige el disco, el idioma, el teclado, la zona horaria, paquetes adicionales, una [réplica de paquetes](package-mirrors.md) y los comandos finales. **Duplicar** copia un perfil, con sus contraseñas guardadas, cuando necesitas una variante.
3. En **Clients**, marca los equipos y pulsa **Instalar**. Elige **Ahora** para reiniciarlos por administración remota o despertarlos, o deja que la instalación empiece en su próximo arranque por red.

```bash
bootimus install web-01 web-02 --profile web-servers --start
bootimus install list
bootimus install cancel 12
```

**Se instala una sola vez.** Cada clic o comando permite una instalación y borra el disco. Después el equipo vuelve a arrancar desde su disco, aunque nunca informe del resultado. Una instalación que no empieza en 24 horas caduca. Sigue el progreso en **Tareas**: en espera, instalando, terminada, con errores o cancelada.

**Discos.** Si un equipo tiene más de un disco, la instalación se detiene por defecto sin borrar nada. Elige el primer disco o indica uno en el perfil, o indícalo al pulsar **Instalar**.

**Clave de producto de Windows.** Déjala en blanco para usar la clave de instalación que trae la ISO. Instala la edición elegida, pero no activa Windows; hazlo después.

**Contraseñas.** Para Linux, Bootimus guarda solo un hash. Windows y TrueNAS necesitan la propia contraseña, así que se guarda cifrada con una clave en `data/secrets.key`. Ninguna se vuelve a mostrar. Las copias de seguridad no incluyen esa clave: tras restaurar en otro servidor, vuelve a escribir las contraseñas de Windows y TrueNAS y las claves de producto, o copia tú el archivo. Los equipos piden sus ajustes por HTTP sin cifrar, y solo mientras su instalación está abierta: usa una red de arranque de confianza y, mejor, claves SSH. Un administrador con clave SSH y sin contraseña puede usar `sudo` sin ella.

**Proxmox** (Virtual Environment, Backup Server y Mail Gateway). La contraseña del primer administrador es también la de `root`. Los administradores entran en la interfaz web de Virtual Environment y Backup Server con el realm **Linux PAM**; en Mail Gateway, entra como `root`. El instalador de Proxmox no puede parar si hay varios discos, así que elige el primer disco, que omite las unidades USB, o indica uno. El sistema se instala en ext4 y conserva como fija la dirección que recibió por DHCP. Avisa a Bootimus la primera vez que arranca desde su propio disco, así que en ese momento aún debe poder alcanzarlo. Para usar ZFS u otra configuración de red, escribe [tu propio archivo de respuestas](#proxmox-ve-archivo-de-respuestas). Virtual Environment 9.3 se probó de principio a fin en un equipo con 6 GB de memoria; Backup Server y Mail Gateway usan el mismo instalador, pero no se han probado.

**TrueNAS.** Hay una sola cuenta, `truenas_admin`, con una contraseña de al menos 6 caracteres. Elige el disco del sistema; lo demás, como la zona horaria, los usuarios, los pools y los recursos compartidos, se configura después en TrueNAS. La instalación se detiene, sin borrar nada, si otro disco ya contiene un sistema TrueNAS. La ISO completa se queda en memoria, así que el equipo necesita 8 GB. Probado con TrueNAS 25.10.2.1.

**Antes de empezar.** Extrae los archivos de arranque de la imagen. Debian necesita además sus **archivos netboot**, y Windows necesita [SMB y Patch SMB](#notas-sobre-windows). Si una imagen de Windows contiene varias ediciones, indica una en el perfil. Arch Linux no se puede instalar así sobre LVM. Ubuntu carga toda su ISO en memoria, así que el equipo necesita más memoria que el tamaño de la ISO (consulta [Imágenes](images.md)). Pide las instalaciones en el servidor principal; una [réplica](multi-site.md) no las ejecuta.

## Editar el archivo completo

**Auto-Install** → **New File** tiene dos pestañas. **Ajustes** es el mismo formulario que en un perfil de despliegue. **Texto completo** es el archivo entero, que puedes cambiar como quieras.

1. En **Ajustes**, elige la imagen para el archivo y rellena el formulario. Para Windows, elige también UEFI o BIOS.
2. Abre **Texto completo** para ver el resultado y añadir lo que el formulario no cubra.
3. Guarda. Adjunta el archivo a una imagen, un grupo, un cliente o un perfil, como se explica en [Adjuntar archivos](#adjuntar-archivos).

Tus cambios se conservan cuando modificas los ajustes después. Si tú y los ajustes cambiasteis las mismas líneas, Bootimus muestra ambas y pregunta cuáles conservar. Los archivos que subes o escribes tú se abren solo en **Texto completo**. En un perfil de despliegue, **Editar el archivo completo** convierte sus ajustes en un archivo y usa ese archivo. Proxmox y TrueNAS no aparecen en esta lista. Instálalos con los ajustes de un perfil de despliegue o, para Proxmox, escribe [tu propio archivo](#proxmox-ve-archivo-de-respuestas).

```bash
bootimus install file web-servers --save web.cfg
bootimus install file desktops --image win11.iso --firmware bios --output autounattend.xml
```

**Contraseñas.** El archivo contiene lo que necesita el instalador: hashes de contraseñas en Linux, y contraseñas y claves de producto legibles en Windows. Bootimus marca estos archivos en la lista. Las máquinas los descargan sin iniciar sesión mientras estén adjuntos, así que cualquiera en la red puede leerlos. Los ajustes de un perfil solo se entregan mientras hay una instalación abierta; úsalos si no necesitas editar el archivo.

**En otro servidor.** Los ajustes guardados están protegidos con `data/secrets.key`. Sin esa clave el archivo sigue funcionando, pero solo se puede editar en **Texto completo**.

## Elegir un archivo de respuestas de Windows en el arranque

Para ofrecer varias configuraciones para una misma ISO de Windows:

1. Añade los archivos de respuestas XML en **Auto-Install**.
2. Abre las propiedades de la imagen, selecciona **Instalación automática** y marca los archivos en **Windows answer files offered at boot**.
3. Selecciona **Save Properties**. Al elegir esta imagen en iPXE se abre ahora un menú de archivos de respuestas.

El valor por defecto existente sigue disponible, incluidos los overrides de cliente, grupo y perfil de despliegue. Seleccionar otro archivo solo afecta a ese arranque; no cambia ningún valor por defecto guardado. Los placeholders y los callbacks de instalación funcionan como antes.

Los formularios de edición de cliente y de grupo de clientes tienen la misma lista de casillas. Una lista de cliente que no esté vacía sustituye a las listas del grupo y de la imagen; si no, la lista del grupo tiene prioridad sobre la de la imagen. Las listas vacías heredan. Sin ninguna lista en ningún nivel, el comportamiento automático existente no cambia.

Una lista configurada espera a que se elija explícitamente, también con las acciones de siguiente arranque y los arranques por perfil de despliegue. No tiene tiempo límite. Escape o **Back to boot menu** cancela; si una alternativa falta o se ha retirado, el arranque se detiene en lugar de cargar otra configuración. Las contraseñas del menú y de la imagen se siguen pidiendo antes del selector.

Esto requiere arrancar Windows con kernel/wimboot y ofrece hasta 32 archivos XML por lista. No parchea `boot.wim` ni cambia el archivo de respaldo SMB. El arranque SMB de Windows usa el archivo seleccionado que inyecta wimboot; un arranque WinPE personalizado también tiene que leer ese `AutoUnattend.xml` inyectado. Actualiza las réplicas antes de usar el selector.

Las APIs de imágenes, clientes y grupos de clientes aceptan `auto_install_choices`, un array de rutas de la biblioteca como `["windows/desktop.xml", "windows/kiosk.xml"]`. Envía `[]` para vaciar una lista. Las peticiones de arranque llevan un identificador `choice` opaco que se comprueba contra la lista actual; no pueden seleccionar una ruta arbitraria de la biblioteca.

## Formatos soportados

| Familia de distro | Formato | Extensión | Detectado como |
|--------------|--------|----------------|-------------|
| Windows (10/11/Server) | `autounattend.xml` | `.xml` | `autounattend` |
| Ubuntu (Server live, 20.04+) | cloud-init / autoinstall | `.yaml`, `.yml` | `autoinstall` |
| Debian | preseed | `.cfg` | `preseed` |
| Red Hat / Rocky / Fedora / Alma | kickstart | `.ks` | `kickstart` |
| openSUSE Leap 15 / SLES 15 | perfil AutoYaST | `.xml` bajo `opensuse/` | `autoyast` |
| openSUSE Leap 16 / Tumbleweed / SLES 16 | perfil Agama | `.json`, `.jsonnet` bajo `opensuse/` | `agama` |
| Fedora CoreOS / Flatcar | config Ignition | `.ign` | `ignition` |
| Proxmox VE | archivo de respuestas | `.toml` bajo `proxmox/` | `proxmox` |
| Arch Linux | script de shell | `.sh` bajo `arch/` | `script` |
| Cualquier otro | raw | cualquiera | `generic` |

El tipo se deriva de la extensión del archivo y del directorio de distro en el que vive, así que un archivo `.xml` es un documento autounattend bajo `windows/` pero un perfil AutoYaST bajo `opensuse/`. El tipo determina la etiqueta en la UI, la cabecera `Content-Type` cuando se sirve el archivo y el parámetro de kernel que añade el menú de arranque:

| Tipo | Parámetro de kernel añadido por el menú de arranque | `Content-Type` |
|------|------------------------------------------------------|----------------|
| `preseed` | `auto=true priority=critical url=<url>` | `text/plain` |
| `kickstart` | `inst.ks=<url>` | `text/plain` |
| `autoinstall` | `autoinstall ds=nocloud-net;s=<seed-url>/` | `text/yaml` |
| `autounattend` | ninguno (wimboot lo descarga como `initrd` adicional, mira [Notas sobre Windows](#notas-sobre-windows)) | `application/xml` |
| `autoyast` | `autoyast=<url>` | `application/xml` |
| `agama` | `inst.auto=<url>` | `application/json` |
| `ignition` | `ignition.config.url=<url> ignition.firstboot ignition.platform.id=metal` (Fedora CoreOS) o `flatcar.first_boot=1 ignition.config.url=<url>` (Flatcar) | `application/json` |
| `proxmox` | `proxmox-start-auto-installer` (Bootimus pone la dirección del archivo de respuestas en la ISO, mira [Proxmox VE](#proxmox-ve-archivo-de-respuestas)) | `application/toml` |
| `script` | `script=<url>` | `text/x-shellscript` |
| `generic` | ninguno | `text/plain` |

`<url>` es `http://<server>:8080/autoinstall/<image-filename>?mac=<mac>`. Un archivo `generic` se sirve cuando se pide, pero a ningún instalador se le informa de él; elige uno de los formatos específicos si quieres que el menú de arranque se lo pase al instalador.

## La biblioteca de archivos

Todos los archivos de auto-instalación viven bajo `data/autoinstall/<distro>/<filename>`:

```
data/autoinstall/
├── windows/
│   ├── kiosk.xml
│   └── server-2022.xml
├── ubuntu/
│   ├── default.yaml
│   └── lab-bench.yaml
├── debian/
│   └── server.cfg
├── rocky/
│   └── workstation.ks
├── opensuse/
│   ├── leap15.xml
│   └── leap16.jsonnet
├── coreos/
│   └── worker.ign
└── proxmox/
    └── answer.toml
```

El segmento `<distro>` debe coincidir con un ID de perfil de distro conocido (mira [Perfiles de distro](distro-profiles.md)). El directorio se crea automáticamente en el primer arranque.

### Añadir archivos vía la UI

Pestaña **Auto-Install** → **New File** abre el editor con un selector de distro, campo de nombre de archivo y un textarea amigable para sintaxis. **Upload File** acepta cualquier archivo local y lo suelta en la carpeta de distro elegida.

### Añadir archivos manualmente

Simplemente suéltalos:

```bash
mkdir -p data/autoinstall/ubuntu
cp my-autoinstall.yaml data/autoinstall/ubuntu/default.yaml
```

Aparecen en la UI inmediatamente — sin reinicio, sin scan.

## Adjuntar archivos

Los archivos de auto-instalación no tienen efecto hasta que los conectes. Hay tres lugares donde adjuntar uno:

### Imagen (default)

Pestaña **Images** → abre las **Properties** de una imagen → sección **Auto-Install** → elige un archivo. Cada cliente que arranque esta imagen recibe este config a menos que algo más específico lo sobrescriba.

### Cliente (override por máquina)

Pestaña **Clients** → abre un cliente → desplegable **Auto-Install File**. Usa esto cuando una máquina específica necesita un config diferente (p. ej., un servidor de build vs el resto de la flota del escritorio).

### Grupo de clientes (override por flota)

Pestaña **Groups** → abre un grupo → **Auto-Install File**. Se aplica a cada cliente del grupo. Útil para escenarios tipo "todos los workstations del laboratorio 3".

## Orden de resolución

Cuando un cliente pide su archivo de auto-instalación, Bootimus recorre esta jerarquía:

```
1. Per-client override        (Client.AutoInstallFile)
2. Per-group override         (ClientGroup.AutoInstallFile, if client is in a group)
3. Image default              (Image.AutoInstallFile)
4. Inline legacy script       (Image.AutoInstallScript — pre-0.1.58 setups)
5. → 404 (no auto-install configured)
```

La primera coincidencia no vacía gana. El endpoint registra la fuente desde la que sirvió:

```
Served auto-install script for ubuntu-24.04-live-server-amd64.iso \
  (source: client:b4:2e:99:01:5f:a3, type: autoinstall, size: 1247 bytes)
```

## Placeholders

Estos tokens se sustituyen por cliente al servir:

| Token | Reemplazado con |
|-------|---------------|
| `{{MAC}}` | Dirección MAC del cliente (minúsculas, separada por dos puntos) |
| `{{CLIENT_NAME}}` | Nombre amigable de la tabla de Clients |
| `{{HOSTNAME}}` | Igual que `{{CLIENT_NAME}}` (alias por claridad en los configs) |
| `{{INSTALL_HOSTNAME}}` | Nombre del cliente adaptado para servir como hostname, o `host-` y el final de la dirección MAC si no tiene |
| `{{CLIENT_GROUP}}` | Nombre del grupo del cliente, o vacío si no tiene ninguno |
| `{{IP}}` | IP del cliente que emitió la petición |
| `{{SERVER_ADDR}}` | Dirección del servidor Bootimus |
| `{{SERVER_PORT}}` | Puerto HTTP de arranque de Bootimus |
| `{{SERVER_URL}}` | `http://<SERVER_ADDR>:<SERVER_PORT>`, la misma URL base que usa el menú de arranque |
| `{{IMAGE_NAME}}` | Nombre de display de la imagen que arranca |
| `{{IMAGE_FILENAME}}` | Filename del ISO de la imagen que arranca |
| `{{IMAGE_URL}}` | URL del ISO tal como se sirve bajo `/isos/`, el mismo valor que el menú de arranque pasa como `iso-url=` |
| `{{CALLBACK_URL}}` | URL completa a la que llama el instalador para informar de la finalización, incluido un token de un solo uso (ver [Informar de la finalización de la instalación](#informar-de-la-finalización-de-la-instalación)) |
| `{{INSTALL_TOKEN}}` | El token a secas que hay detrás de `{{CALLBACK_URL}}`, para construir tu propia petición |
| `{{VAR.<name>}}` | La variable de cliente o de grupo llamada `<name>` (ver [Variables](#variables)) |

Los placeholders son sustitución de strings plana — sin escape. Cítalos apropiadamente para el formato objetivo (XML, YAML, etc.). Un placeholder sin valor se deja exactamente como está escrito y se registra como sin resolver cuando se sirve el archivo; usa la [Vista previa](#vista-previa) para detectarlos antes de que arranque una máquina.

## Variables

Los placeholders integrados cubren la identidad del cliente, pero la mayoría de flotas también necesitan valores que Bootimus no puede conocer: un rol, un número de rack, un dispositivo de disco, una URL de mirror. Las variables llenan ese hueco. Cada cliente y cada grupo de clientes lleva un conjunto de valores string con nombre, y todos ellos están disponibles en los archivos de auto-instalación como `{{VAR.<name>}}`.

- Los nombres usan solo letras, dígitos y guiones bajos (`role`, `rack_id`, `DISK`); el servidor rechaza cualquier otra cosa al guardar el cliente o el grupo.
- **Las variables de grupo son defaults** para cada miembro. **Las variables de cliente las sobreescriben** nombre a nombre, así que un grupo puede definir `role: worker` y una sola máquina `role: control-plane` mientras sigue heredando el `rack` del grupo.
- Un token `{{VAR.<name>}}` sin valor en ninguno de los dos niveles queda sin resolver.

Defínelas en la UI bajo **Clients** → abrir un cliente → **Variables de instalación automática**, o **Groups** → abrir un grupo → **Variables de instalación automática**: cada fila es un nombre y un valor, con **Añadir variable** y un botón de quitar por fila. Por la API, `variables` es un objeto de strings tanto en el payload del cliente como en el del grupo:

```bash
TOKEN=$(curl -fsS -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' | jq -er '.data.token')

# Defaults del grupo
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/client-groups/update?id=3" \
  -H "Content-Type: application/json" \
  -d '{"name":"lab-3","variables":{"role":"worker","rack":"3","disk":"/dev/sda"}}'

# Una máquina sobreescribe un único valor
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=b4:2e:99:01:5f:a3" \
  -H "Content-Type: application/json" \
  -d '{"variables":{"role":"control-plane"}}'
```

Enviar `"variables": null` en una actualización de cliente las borra; omitir la clave las deja sin cambios. `GET /api/clients` y `GET /api/client-groups` las devuelven bajo la misma clave.

Un kickstart que usa ambos niveles:

```
network --bootproto=dhcp --hostname={{HOSTNAME}}
ignoredisk --only-use={{VAR.disk}}
%post
echo "{{VAR.role}} in rack {{VAR.rack}} ({{CLIENT_GROUP}})" > /etc/machine-role
%end
```

La importación CSV bajo **Clients** no transporta variables; las variables existentes se conservan cuando una fila CSV actualiza un cliente.

## Vista previa

El editor bajo **Auto-Install** tiene una acción **Vista previa** para cualquier archivo guardado. Elige un cliente y, opcionalmente, una imagen, y el panel muestra el texto exacto que Bootimus serviría a esa máquina, en solo lectura, con un aviso que lista cada placeholder que quedó sin resolver. Sin cliente, los valores de cliente y grupo se renderizan vacíos; sin imagen, los placeholders `IMAGE_*` quedan sin resolver. `{{CALLBACK_URL}}` e `{{INSTALL_TOKEN}}` se renderizan con el token fijo `preview`, porque no se crea ningún registro de instalación.

El mismo renderizado está disponible por la API:

```bash
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/render?distro=ubuntu&filename=default.yaml&mac=b4:2e:99:01:5f:a3&image=ubuntu-24.04-live-server-amd64.iso"
```

```json
{"success":true,"data":{"content":"#cloud-config\n...","unresolved":["VAR.disk"]}}
```

`mac` e `image` son opcionales. Renderizar nunca escribe nada: no crea un registro de instalación ni mueve una instalación por sus estados.

## Validación

Cuando se guarda un archivo desde el editor o se sube, Bootimus comprueba que está bien formado según su extensión antes de escribirlo:

| Extensión | Comprobación |
|-----------|-------|
| `.yaml`, `.yml` | Se parsea como YAML (se permiten archivos multi-documento) |
| `.xml` | XML bien formado |
| `.json` | JSON válido |
| cualquier otra | Sin comprobar |

Primero se reemplaza cada placeholder por un valor dummy inocuo, de modo que `hostname: {{HOSTNAME}}` pasa aunque un `{{HOSTNAME}}` a secas no sea YAML válido por sí solo. Un fallo responde `400` con el mensaje del parser y, cuando el parser lo proporciona, el número de línea; el editor lo muestra inline bajo el contenido y ofrece **Guardar de todos modos** para los casos en que sabes más que el parser (por ejemplo, un archivo que es deliberadamente un fragmento). Por la API, pasa `"force": true` en el body de guardado o `force=true` como campo multipart en la subida para saltarte la comprobación.

La sustitución ocurre en el endpoint de auto-instalación, así que aplica a todos los formatos. El `autounattend.xml` de Windows también se renderiza para el cliente que arranca, porque wimboot lo descarga de ese endpoint al arrancar (ver [Notas sobre Windows](#notas-sobre-windows)); solo la copia de respaldo SMB sin renderizar que se describe allí se la salta.

## Ejemplos

### Ubuntu Server (cloud-init)

`data/autoinstall/ubuntu/default.yaml`:

```yaml
#cloud-config
autoinstall:
  version: 1
  identity:
    hostname: {{HOSTNAME}}
    username: ubuntu
    password: "$6$rounds=4096$..."  # mkpasswd -m sha-512
  ssh:
    install-server: true
    allow-pw: false
    authorized-keys:
      - ssh-ed25519 AAAA...
  storage:
    layout:
      name: lvm
  late-commands:
    - curtin in-target -- systemctl enable --now serial-getty@ttyS0.service
```

Bootimus añade el parámetro de arranque por sí mismo cuando hay un archivo de auto-instalación asociado, así que no hay que añadir nada a los parámetros de arranque de la imagen. El parámetro generado tiene este aspecto:

```
autoinstall ds=nocloud-net;s=http://<server>:8080/autoinstall/<image-filename>/mac/<mac>/
```

### Debian (preseed)

`data/autoinstall/debian/server.cfg`:

```
d-i debian-installer/locale string en_GB.UTF-8
d-i keyboard-configuration/xkb-keymap select gb
d-i netcfg/get_hostname string {{HOSTNAME}}
d-i netcfg/get_domain string lan
d-i partman-auto/method string lvm
d-i partman-auto/choose_recipe select atomic
d-i passwd/root-login boolean false
d-i passwd/user-fullname string Admin
d-i passwd/username string admin
d-i passwd/user-password-crypted password $6$rounds=4096$...
d-i pkgsel/include string openssh-server
d-i grub-installer/bootdev string default
d-i finish-install/reboot_in_progress note
```

### Rocky / Fedora (kickstart)

`data/autoinstall/rocky/workstation.ks`:

```
text
lang en_GB.UTF-8
keyboard gb
timezone Europe/London --utc
network --bootproto=dhcp --hostname={{HOSTNAME}}
rootpw --lock
user --name=admin --groups=wheel --password=$6$rounds=4096$... --iscrypted
sshkey --username=admin "ssh-ed25519 AAAA..."
bootloader --location=mbr
clearpart --all --initlabel
autopart --type=lvm
%packages
@^minimal-environment
openssh-server
%end
```

### Windows 11 / Server (autounattend)

`data/autoinstall/windows/kiosk.xml`: documento `<unattend>` estándar — mira la [referencia de autounattend de Microsoft](https://learn.microsoft.com/en-us/windows-hardware/customize/desktop/unattend/). Los placeholders funcionan dentro de cualquier nodo de texto cuando el cliente arranca mediante wimboot, que es como Bootimus arranca las imágenes de Windows:

```xml
<ComputerName>{{HOSTNAME}}</ComputerName>
```

### openSUSE Leap 15 / SLES 15 (AutoYaST)

`data/autoinstall/opensuse/leap15.xml`: un perfil AutoYaST estándar — mira la [guía de AutoYaST](https://doc.opensuse.org/projects/autoyast/). Bootimus añade `autoyast=<url>` a la línea del kernel. El perfil de openSUSE ya pasa `install=` apuntando a la ISO extraída, que es lo que levanta la red y proporciona el repositorio de instalación.

```xml
<?xml version="1.0"?>
<!DOCTYPE profile>
<profile xmlns="http://www.suse.com/1.0/yast2ns" xmlns:config="http://www.suse.com/1.0/configns">
  <networking>
    <dns>
      <hostname>{{HOSTNAME}}</hostname>
    </dns>
  </networking>
  <users config:type="list">
    <user>
      <username>root</username>
      <user_password>$6$rounds=4096$...</user_password>
      <encrypted config:type="boolean">true</encrypted>
    </user>
  </users>
</profile>
```

### openSUSE Leap 16 / Tumbleweed (Agama)

`data/autoinstall/opensuse/leap16.jsonnet` (o `.json`): un [perfil de Agama](https://agama-project.github.io/docs/user/profile). Bootimus añade `inst.auto=<url>`; Agama no necesita nada más en la línea de comandos para una instalación desatendida.

```jsonnet
{
  product: { id: 'Leap_16.1' },
  user: {
    fullName: 'Admin',
    userName: 'admin',
    hashedPassword: true,
    password: '$6$rounds=4096$...',
  },
  localization: { language: 'en_GB.UTF-8', keyboard: 'gb', timezone: 'Europe/London' },
  network: { connections: [{ id: 'wired', method4: 'auto' }] },
  storage: { drives: [{ partitions: [{ generate: 'default' }] }] },
  scripts: {
    post: [{ name: 'report', body: 'curl -fsS "{{CALLBACK_URL}}"' }],
  },
}
```

Agama solo entiende `inst.auto`; si tu medio de Leap 16 o Tumbleweed arranca Agama y adjuntas un archivo `.xml`, Bootimus pasará `autoyast=` y el instalador lo ignorará. Reserva los perfiles AutoYaST para los medios de Leap 15 y SLES 15.

### Fedora CoreOS / Flatcar (Ignition)

`data/autoinstall/coreos/worker.ign` o `data/autoinstall/flatcar/worker.ign`: un documento JSON de [Ignition](https://coreos.github.io/ignition/), normalmente generado desde Butane. Bootimus añade `ignition.config.url=<url> ignition.firstboot ignition.platform.id=metal` para Fedora CoreOS y `flatcar.first_boot=1 ignition.config.url=<url>` para Flatcar. El perfil `coreos` también pasa `coreos.live.rootfs_url=` apuntando al `rootfs.img` extraído de la ISO live.

```json
{
  "ignition": { "version": "3.4.0" },
  "passwd": {
    "users": [{ "name": "core", "sshAuthorizedKeys": ["ssh-ed25519 AAAA..."] }]
  },
  "storage": {
    "files": [{
      "path": "/etc/hostname",
      "mode": 420,
      "contents": { "source": "data:,{{HOSTNAME}}" }
    }]
  }
}
```

Esto arranca el sistema live con tu config aplicada. Para instalar en disco, añade `coreos.inst.install_dev=/dev/sda coreos.inst.ignition_url={{BASE_URL}}/autoinstall/{{FILENAME}}?mac={{MAC}}` a los parámetros de arranque de la imagen para que `coreos-installer` escriba la misma config en el sistema instalado. Ignition sigue aplicando la config primero al entorno live, así que esto encaja con configs que crean usuarios, claves y archivos; una config que particiona o formatea discos fallará en el sistema live y solo debería entregarse mediante `coreos.inst.ignition_url`.

### Proxmox VE (archivo de respuestas)

Proxmox Virtual Environment, Backup Server y Mail Gateway se instalan desde un `answer.toml` ([Automated Installation](https://pve.proxmox.com/wiki/Automated_Installation)). Usa la ISO tal como la descargaste. Cuando un equipo tiene un archivo de respuestas, Bootimus añade la dirección de ese archivo a la ISO mientras la envía e inicia el instalador automático. La ISO del servidor no cambia. Una ISO que hayas preparado tú con `proxmox-auto-install-assistant` también funciona.

1. Añade la ISO en **Images** y extrae sus archivos de arranque.

2. Crea `data/autoinstall/proxmox/answer.toml` y adjúntalo a la imagen, a un cliente o a un grupo:

   ```toml
   [global]
   keyboard = "en-gb"
   country = "gb"
   fqdn = "{{HOSTNAME}}.lan"
   mailto = "root@lan"
   timezone = "Europe/London"
   root-password-hashed = "$6$rounds=4096$..."
   root-ssh-keys = ["ssh-ed25519 AAAA..."]

   [network]
   source = "from-dhcp"

   [disk-setup]
   filesystem = "zfs"
   zfs.raid = "raid1"
   disk-list = ["sda", "sdb"]

   [post-installation-webhook]
   url = "{{CALLBACK_URL}}"
   ```

Al arrancar, el instalador envía con `POST` una descripción JSON del equipo a esa dirección. La dirección contiene la MAC con la que arrancó el equipo, así que Bootimus encuentra el archivo correcto, rellena los marcadores y lo devuelve como `application/toml`. Una ISO que hayas preparado tú puede no llevar la MAC en su URL. En ese caso Bootimus usa la primera interfaz de red de la descripción que coincida con un cliente conocido o, si no hay ninguna, el archivo de la imagen. La sección `[post-installation-webhook]` hace que el instalador llame a `{{CALLBACK_URL}}` al terminar, con lo que el registro de instalación del cliente pasa a `completed`.

## No soportados

Algunas distribuciones no tienen forma de recoger un archivo de instalación desatendida desde la línea de comandos del kernel, así que Bootimus no finge soportarlas. Los archivos de estas distros se siguen sirviendo como `generic`, pero nada le informa de ellos al instalador:

- **Alpine Linux** — `setup-alpine -f <answerfile>` es un comando que ejecutas tras el arranque; el instalador no tiene ningún gancho por parámetro de kernel para descargar uno.
- **NixOS** — la instalación es `nixos-install` dirigido por una configuración que escribes en el destino; la ISO live no tiene instalador desatendido.
- **FreeBSD** — los scripts de `bsdinstall` se leen del medio local o de `BSDINSTALL_SCRIPT` en el entorno, no de una URL en la línea de comandos del loader.

Para estas, arranca la imagen live y ejecuta el instalador desde una sesión SSH o un script personalizado.

## Informar de la finalización de la instalación

Bootimus sigue cada instalación desatendida desde el momento en que el cliente carga el kernel de la imagen. El registro pasa por cuatro estados:

| Estado | Se establece cuando |
|--------|---------------------|
| `booted` | El cliente descargó los archivos de arranque de la imagen y la imagen tiene un archivo de autoinstalación o un script inline |
| `installing` | El instalador descargó el archivo de autoinstalación |
| `completed` | El sistema instalado llamó a `{{CALLBACK_URL}}` |
| `failed` | El callback informó `status=failed`, o nada informó de vuelta dentro del timeout |

El estado actual se muestra en la columna **Install** de la tabla de Clients y el historial completo está en **Install History** dentro del editor de cliente. Las instalaciones que nunca informan se marcan como fallidas a las seis horas; cámbialo con `--install-timeout-hours` o `install_timeout_hours` en `bootimus.yaml`. Cada transición a `completed` o `failed` dispara un evento de webhook `install.completed` o `install.failed` cuando ese evento está habilitado en **Settings → Webhook**.

El callback es una petición HTTP normal, `GET` o `POST`, al puerto de arranque:

```
http://<server>:8080/install/callback?token=<token>&status=completed|failed&message=<optional text>
```

`{{CALLBACK_URL}}` ya contiene el token, así que a un script le basta con añadir `&status=failed&message=...`. Solo cuenta el primer informe de cada token; las llamadas posteriores responden `already recorded`.

### Kickstart (`%post`)

```
%post --log=/root/ks-post.log
curl -fsS "{{CALLBACK_URL}}" || curl -fsS "{{CALLBACK_URL}}&status=failed&message=post-script"
%end
```

### Preseed (`late_command`)

```
d-i preseed/late_command string in-target sh -c 'wget -qO- "{{CALLBACK_URL}}" || curl -fsS "{{CALLBACK_URL}}"'
```

### Ubuntu autoinstall / cloud-init

El módulo `phone_home` hace el POST tras el primer arranque, que es la señal más fiable:

```yaml
#cloud-config
autoinstall:
  version: 1
  user-data:
    phone_home:
      url: "{{CALLBACK_URL}}"
      post: [instance_id, hostname]
      tries: 10
```

O informa desde el entorno del instalador con `late-commands`:

```yaml
  late-commands:
    - curtin in-target --target=/target -- curl -fsS "{{CALLBACK_URL}}"
```

### Windows (`autounattend.xml`)

Añade un comando de primer inicio de sesión bajo `Microsoft-Windows-Shell-Setup`:

```xml
<FirstLogonCommands>
  <SynchronousCommand wcm:action="add">
    <Order>1</Order>
    <CommandLine>powershell -NoProfile -Command "Invoke-WebRequest -UseBasicParsing '{{CALLBACK_URL}}'"</CommandLine>
    <Description>Report install to Bootimus</Description>
  </SynchronousCommand>
</FirstLogonCommands>
```

Recuerda que `&` dentro de atributos o texto XML debe escribirse como `&amp;` si añades los parámetros `status` o `message`.

### Nodos Talos y Flatcar

Los nodos de Kubernetes inscritos a través de la pestaña **Kubernetes** ya informan mediante el flujo de machine config y los eventos `node.install_started` / `node.install_completed`. No necesitan callback. Consulta la [guía de Kubernetes](kubernetes.md).

### Consultar el historial

```bash
# History for one client
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/installs?mac=b4:2e:99:01:5f:a3"

# Recent installs across the fleet
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/installs?limit=50"
```

## Notas sobre Windows

Los nombres de los shares SMB incluyen un hash del nombre completo del archivo ISO para distinguir signos de puntuación, mayúsculas y minúsculas y nombres largos. Después de actualizar desde una versión con nombres de share sin hash, usa **Images → Patch SMB** en cada imagen de Windows antes de arrancarla. Esto actualiza la ruta del share embebida en `boot.wim`; las propiedades de la imagen marcan los parches antiguos como pendientes de volver a parchear.

Las imágenes de Windows arrancan mediante [wimboot](https://ipxe.org/wimboot), que inyecta cada archivo `initrd` adicional del script iPXE en el RAM disk de WinPE. Bootimus lo aprovecha para entregar el archivo de auto-instalación por cliente:

1. Cuando el cliente que arranca resuelve a un archivo autounattend (mediante el [orden de resolución](#orden-de-resolución) habitual: cliente, luego grupo, luego imagen), la sección de arranque iPXE generada añade `initrd http://<server>:<port>/autoinstall/<iso>?mac=<mac> AutoUnattend.xml` antes de `boot.wim`.
2. El endpoint de auto-instalación renderiza el archivo con los placeholders del cliente, exactamente igual que para los instaladores Linux.
3. wimboot deja el archivo en `X:\Windows\System32\AutoUnattend.xml` dentro de WinPE.
4. El `startnet.cmd` parcheado registra esa ruta en `HKLM\SYSTEM\Setup\UnattendFile` para los scripts que buscan el archivo de respuestas en WinPE y después lanza `setup.exe /unattend:X:\Windows\System32\AutoUnattend.xml`.

Como el archivo se resuelve y renderiza por cliente, los overrides por cliente y por grupo y los placeholders como `{{HOSTNAME}}` funcionan en Windows igual que en el resto. Los parámetros de arranque siguen pasándose a wimboot; evita `rawwim`, que desactiva la inyección de archivos.

**Respaldo SMB.** El parcheado solo coloca el archivo de respuestas de una imagen como `AutoUnattend.xml` en su share SMB cuando no contiene placeholders. `startnet.cmd` usa esa copia estática solo si wimboot no ha inyectado ningún archivo de respuestas. Las plantillas con `{{HOSTNAME}}` o `{{VAR.role}}` deben pasar por el endpoint por cliente; volver a parchear elimina cualquier copia compartida antigua. Desactivar o quitar el archivo de respuestas de la imagen también elimina la copia antigua en el siguiente parche.

Después de actualizar, usa una vez **Images → Patch SMB** en las imágenes SMB de Windows existentes para actualizar `startnet.cmd` y eliminar las copias antiguas de plantillas. Las modificaciones posteriores de una plantilla surten efecto en el siguiente arranque sin volver a parchear. Los cambios en el respaldo estático siguen requiriendo volver a parchear.

Sin un archivo autounattend en ningún nivel, Setup corre interactivamente como antes.

**Requisitos del directorio de datos.** Bootimus ejecuta su propio `smbd` con su estado bajo `data/smb`. Samba se niega a arrancar si ese directorio está en un sistema de archivos que no puede almacenar permisos Unix (exFAT, NTFS o un montaje CIFS), porque su directorio de locks se lee entonces como `0777` en vez de `0755`. Mantén el directorio de datos en un sistema de archivos Linux nativo como ext4 o XFS y asegúrate de que ningún otro servidor SMB del host escuche en el puerto 445. Bootimus comprueba ambas condiciones al arrancar y las muestra en **Server Info** → **Windows SMB**.

**Resiliencia ante reinicios.** WinPE reinicia a mitad de instalación y se reconecta desde la misma IP de cliente. La config Samba incluida define `reset on zero vc = yes` y desactiva oplocks para que el segundo `net use` no tropiece con estado de sesión obsoleto. Si has reemplazado `data/smb/smb.conf` con el tuyo, replica estos settings.

**Deshacer el parche.** El primer parche SMB guarda una copia intacta de `boot.wim` como `boot.wim.orig` a su lado. **Images** → **Unpatch SMB** restaura el original y elimina el share SMB de la imagen — la ISO arranca entonces exactamente como se subió. Las imágenes parcheadas por versiones antiguas de Bootimus no tienen copia de seguridad: re-extrae primero la imagen (lo que produce una copia intacta fresca) y luego quita el parche.

## API REST

Todo lo de la UI es también una llamada REST.

```bash
TOKEN=$(curl -fsS -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' | jq -er '.data.token')

# List all auto-install files
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/autoinstall-files

# Read a file
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/get?distro=ubuntu&filename=default.yaml"

# Crear o sobreescribir un archivo (responde 400 si el YAML, XML o JSON está mal formado; añade "force":true para guardar de todos modos)
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/autoinstall-files/save \
  -H "Content-Type: application/json" \
  -d '{"distro":"ubuntu","filename":"default.yaml","content":"#cloud-config\n..."}'

# Renderizar un archivo para un cliente y una imagen, listando los placeholders sin resolver
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/render?distro=ubuntu&filename=default.yaml&mac=b4:2e:99:01:5f:a3&image=ubuntu-24.04-live-server-amd64.iso"

# Upload a file
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/autoinstall-files/upload \
  -F "distro=windows" \
  -F "filename=kiosk.xml" \
  -F "file=@./kiosk.xml"

# Download
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/download?distro=ubuntu&filename=default.yaml" -o default.yaml

# Delete
curl -H "Authorization: Bearer $TOKEN" -X DELETE "http://localhost:8081/api/autoinstall-files/delete?distro=ubuntu&filename=default.yaml"
```

Adjuntar un archivo a una imagen:

```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu-24.04-live-server-amd64.iso" \
  -H "Content-Type: application/json" \
  -d '{"auto_install_file":"ubuntu/default.yaml"}'
```

Adjuntar un archivo a un cliente:

```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT http://localhost:8081/api/clients?mac=b4:2e:99:01:5f:a3 \
  -H "Content-Type: application/json" \
  -d '{"auto_install_file":"ubuntu/lab-bench.yaml"}'
```

El endpoint de auto-instalación que los clientes consultan al arrancar:

```
GET  /autoinstall/<image-filename>?mac=<mac>             # preseed, kickstart, autoyast, agama, ignition
GET  /autoinstall/<image-filename>/mac/<mac>/user-data   # Ubuntu autoinstall
GET  /autoinstall/<image-filename>/mac/<mac>/meta-data   # Ubuntu autoinstall
POST /autoinstall/<image-filename>?mac=<mac>             # Proxmox VE (JSON system information in the body)
```

El menú de arranque construye estas URLs con la dirección MAC del cliente para que los overrides por cliente se resuelvan correctamente; en Ubuntu, cloud-init añade `user-data` y `meta-data` por su cuenta. El instalador de Proxmox también envía con `POST` sus interfaces de red, y Bootimus las compara con la tabla de Clients cuando la URL no lleva MAC. Las peticiones `GET` sin dirección MAC, o con otra forma como `/autoinstall/<image-filename>/user-data`, devuelven 404.

## Solución de problemas

### 404 de `/autoinstall/...`

`no auto-install configuration for this image/client` — no hay nada adjuntado en ningún nivel de la cadena de resolución. O adjunta un archivo a la imagen, al cliente o a su grupo, o verifica que `auto_install_file` realmente apunta a un archivo que existe bajo `data/autoinstall/`.

### Placeholders renderizados literalmente

`{{HOSTNAME}}` apareciendo como la string literal en el sistema instalado significa que el archivo se sirvió antes de que se ejecutara la sustitución — normalmente porque el cliente arrancó solo por IP y la petición no incluyó un query param `mac`. Confirma que el menú de arranque está generando URLs del estilo `/autoinstall/<iso>?mac=<mac>` o `/autoinstall/<iso>/mac/<mac>/`.

En Windows, los placeholders literales significan que Setup usó la copia sin renderizar colocada en el share SMB en lugar del archivo que inyecta wimboot. Solo un share parcheado por una versión anterior conserva esa copia; **Re-patch SMB**, en las propiedades de la imagen, la elimina. Previsualiza el menú de arranque del cliente (ver [Previsualizar el menú de arranque de un cliente](clients.md#previsualizar-el-menú-de-arranque-de-un-cliente)) y comprueba que la sección de Windows contiene una línea `initrd .../autoinstall/<iso>?mac=<mac> AutoUnattend.xml`, y que los parámetros de arranque de la imagen no incluyen `rawwim`.

Un `{{VAR.<name>}}` que queda literal significa que ni el cliente ni su grupo definen esa variable, o que el nombre está escrito de otra forma (los nombres distinguen mayúsculas de minúsculas). Cada placeholder sin resolver se registra al servir el archivo, y la **Vista previa** del editor los lista para el cliente elegido antes de que arranque nada.

### Archivo equivocado servido

La resolución es de lo más específico a lo más general. Si un cliente tiene su propio override y no lo esperabas, ese es el motivo por el que el default a nivel de imagen no se usa. Revisa la línea de log del servidor:

```
Served auto-install script for ... (source: client:..., type: ..., size: ...)
```

El campo `source:` te dice exactamente qué slot ganó.

### El instalador de Proxmox dice que no puede descargar el archivo de respuestas

Comprueba que el cliente alcanza el puerto HTTP (8080 por defecto) y que hay un archivo `.toml` adjunto en algún nivel de la cadena de resolución o una instalación abierta para el equipo. El log del servidor muestra la petición y la fuente usada. Si preparaste la ISO tú, el nombre de archivo de su URL debe coincidir con la ISO subida. Un `400` significa que la URL no llevaba MAC y que la petición no incluía `network_interfaces`.

### Windows Setup corre interactivamente

- Debe resolverse un archivo autounattend para el cliente que arranca: adjunta uno a la imagen (propiedades de imagen → Auto-Install), al cliente o a su grupo.
- Previsualiza el menú de arranque del cliente y confirma que la sección de Windows contiene la línea `initrd .../autoinstall/<iso>?mac=<mac> AutoUnattend.xml`. Si no está, ningún archivo autounattend resolvió para esa MAC.
- Asegúrate de que los parámetros de arranque de la imagen no incluyen `rawwim`; impide que wimboot inyecte archivos en WinPE.
- Re-parchea `boot.wim` tras actualizar Bootimus para que `startnet.cmd` sepa buscar el archivo inyectado: **Images** → **Patch SMB**.
- Confirma que el share SMB es accesible desde el cliente (`net view \\<server>` desde WinPE); el instalador en sí sigue viniendo del share.

### "AutoUnattend.xml neither injected by wimboot nor staged on the share, running interactive setup"

Registrado por `startnet.cmd` cuando la imagen tiene un archivo autounattend adjunto pero ninguna de las dos vías de entrega produjo uno. Revisa en el log de Bootimus la petición `/autoinstall/<iso>?mac=...` del cliente en el momento del arranque (un 404 significa que no resolvió ningún archivo para ese cliente) y el paso de staging alrededor de la hora del patch. Vuelve a correr el patch SMB desde las propiedades de imagen.

### `Z:\setup.exe not found on the share`

`startnet.cmd` montó `Z:`, pero el listado que imprime muestra la carpeta de la imagen (`iso\`, `metadata.txt`) en lugar de los archivos del instalador. Bootimus siempre comparte la subcarpeta `iso` de la imagen, así que el cliente se ha conectado a otro servidor SMB en la misma dirección. Busca `SMB: smbd exited` en el log de Bootimus y revisa la línea **Windows SMB** en **Server Info**. La causa habitual es que el directorio de datos esté en un sistema de archivos sin permisos Unix, lo que hace que `smbd` termine con `invalid permissions on directory '.../smb/locks/msg.lock': has 0777 should be 0755` y que un Samba del sistema responda en el puerto 445 en su lugar. Mueve el directorio de datos a ext4 o XFS, detén el otro Samba y reinicia Bootimus.

### `net use falla tras reiniciar la VM`

Solucionado en 0.1.58 habilitando `reset on zero vc = yes` en la config Samba incluida. Si mantienes un `smb.conf` custom, añade:

```
reset on zero vc = yes
oplocks = no
kernel oplocks = no
level2 oplocks = no
strict locking = no
deadtime = 1
```

## Siguientes pasos

- Mira la [Gestión de imágenes](images.md) para adjuntar archivos a imágenes.
- Mira la [Gestión de clientes](clients.md) para overrides por cliente.
- Mira [Perfiles de distro](distro-profiles.md) para los IDs de perfil subyacentes que mapean a los subdirectorios de la biblioteca.
