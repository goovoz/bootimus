<p align="center">
  <img src="logos/bootimus_logo_none_bg.png" alt="bootimus">
</p>

<p align="center">
  A PXE and HTTP boot server with a web interface, in a single binary.
</p>

<p align="center">
  <a href="https://github.com/garybowers/bootimus/releases/latest"><img src="https://img.shields.io/github/v/release/garybowers/bootimus" alt="Latest release"></a>
  <a href="https://hub.docker.com/r/garybowers/bootimus"><img src="https://img.shields.io/docker/pulls/garybowers/bootimus" alt="Docker pulls"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/garybowers/bootimus" alt="Licence"></a>
  <a href="https://github.com/sponsors/garybowers"><img src="https://img.shields.io/badge/sponsor-GitHub-ea4aaa?logo=githubsponsors&logoColor=white" alt="Sponsor"></a>
</p>

Drop in some ISOs, network-boot a machine, pick one from the menu. Bootimus brings its own iPXE bootloaders, TFTP and HTTP servers and database, and it can sit next to your existing DHCP server without changing it. When picking from a menu gets old, it can also install machines by itself.

![The image list in the web interface](docs/screenshots/images.png)

> [!NOTE]
> Bootimus is not at 1.0 yet. Expect the odd rough edge, and please [open an issue](https://github.com/garybowers/bootimus/issues) when you find one. [What is left before 1.0](#roadmap)

Website: [bootimus.com](https://bootimus.com/)

## Features

**Booting**

- Boots ISOs of most Linux distributions, Windows, WinPE rescue disks and the BSDs. See [what works](#supported-distributions)
- BIOS, UEFI, Secure Boot with Microsoft-signed bootloaders, and Raspberry Pi 3 and 4
- Built-in proxyDHCP, so your router needs no PXE settings
- Submenus you arrange by dragging, boot passwords, and a menu preview that runs in the browser
- iSCSI and AoE boot, NFS for live ISOs that don't fit in RAM, and your own iPXE script per image
- GParted, Clonezilla, Memtest86+ and [other tools](#boot-tools) one click away

**Installing**

- Unattended installs of Ubuntu, Debian, Fedora, Rocky, AlmaLinux, CentOS Stream, Arch, Windows, Proxmox and TrueNAS: fill in accounts, SSH keys, disk and packages, tick the machines and click Install
- An editor for kickstart, preseed, autoinstall and autounattend.xml files, as a form or as the raw file
- Capture a disk with Clonezilla and restore it to one machine or a whole group
- Kubernetes nodes with Talos or Flatcar, or joined to Sidero Omni (not yet tested with a real Omni account)
- Local mirrors of pacman, apt and rpm repositories, with snapshots and packages you can hold back

**Managing machines**

- New machines show up by themselves. Rules can name them and put them in the right group
- Choose which images each machine or group may boot, and what it boots next
- Wake-on-LAN, Redfish and Intel AMT power control, and a serial console in the browser
- Hardware inventory, boot history and live logs

**Running it**

- SQLite by default, or PostgreSQL
- LDAP, Active Directory and OpenID Connect sign-in, two-factor codes, a read-only role and an audit log
- REST API with an OpenAPI document, API tokens, webhooks and Prometheus metrics
- Backups, read-only replicas for branch sites, and the configuration as one YAML file you can keep in Git
- A web interface in eight languages that works with a keyboard and a screen reader

## Screenshots

| | |
|---|---|
| ![Client list](docs/screenshots/clients.png) | ![Boot menu with preview](docs/screenshots/boot-menu.png) |
| Machines, their groups and how their installs are going | The boot menu, with a preview you can click through |
| ![Answer file editor](docs/screenshots/answer-file.png) | ![The page of one machine](docs/screenshots/client.png) |
| A preseed file made from a form, still editable by hand | One machine, in the light theme |

## Quick Start

### Docker (Recommended)

```bash
# Create data directory
mkdir -p data

# Run with SQLite (no database container needed)
docker run -d \
  --name bootimus \
  --cap-add NET_BIND_SERVICE \
  -p 69:69/udp \
  -p 8080:8080/tcp \
  -p 8081:8081/tcp \
  -p 10809:10809/tcp \
  -v $(pwd)/data:/data \
  garybowers/bootimus:latest

# Check logs for admin password
docker logs bootimus | grep "Password"

# Access admin interface
open http://localhost:8081
```

Then add an ISO in the web interface, and turn on network boot on a machine. If nothing else on your network answers PXE requests, let Bootimus do it with the [built-in proxyDHCP](#dhcp-configuration). On Docker that needs host or macvlan networking.

On Unraid, install the "bootimus" app and give it its own IP address on a custom network. There are [icons for your dashboard](logos/) too.

### Standalone Binary

```bash
# Download binary
wget https://github.com/garybowers/bootimus/releases/latest/download/bootimus-linux-amd64
wget https://github.com/garybowers/bootimus/releases/latest/download/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
chmod +x bootimus-linux-amd64

# Run (SQLite mode - no database required)
./bootimus-linux-amd64 serve

# Admin panel: http://localhost:8081
```

Install `bsdtar` (`libarchive-tools` on Debian/Ubuntu, `libarchive` on Arch and Fedora) alongside the binary. Bootimus uses it to extract ISOs with their full Rock Ridge and Joliet file names; without it, extraction falls back to a built-in reader that can shorten long names on some ISOs, which breaks RPM repositories. The Docker image already includes it.

### Docker Compose

```bash
git clone https://github.com/garybowers/bootimus
cd bootimus
docker compose up -d
```

### Appliance Image

Pre-built appliance images (Alpine Linux with Bootimus preinstalled) are attached to each [GitHub release](https://github.com/garybowers/bootimus/releases) for amd64 and arm64: a raw `.img.xz` to flash to a USB stick, a `.qcow2` for Proxmox VE or KVM, and a `.vmdk` for VMware or VirtualBox. See the [USB Appliance guide](docs/en/appliance.md).

### Archlinux aur packages

[![bootimus](https://img.shields.io/aur/version/bootimus?label=bootimus)](https://aur.archlinux.org/packages/bootimus/)
[![bootimus-bin](https://img.shields.io/aur/version/bootimus-bin?label=bootimus-bin)](https://aur.archlinux.org/packages/bootimus-bin/)

bootimus is available on the [AUR](https://wiki.archlinux.org/index.php/Arch_User_Repository):
- [bootimus](https://aur.archlinux.org/packages/bootimus/) (release package with systemd integration)
- [bootimus-bin](https://aur.archlinux.org/packages/bootimus-bin/) (standalone binary release package)

You can install it using your [AUR helper](https://wiki.archlinux.org/index.php/AUR_helpers) of choice.

Example:
```shell
$ yay -Sy bootimus

# Edit /etc/bootimus/bootimus.yaml with your preference

# And start the service
$ systemctl start bootimus
```

## Documentation

The guides are available in [English](docs/en), [Deutsch](docs/de), [Español](docs/es), [Français](docs/fr), [Русский](docs/ru) and [简体中文](docs/zh-CN).

- **[Deployment Guide](docs/en/deployment.md)** - Docker, binary, networking, and storage
- **[Image Management](docs/en/images.md)** - Upload ISOs, extract kernels, netboot support
- **[USB Appliance](docs/en/appliance.md)** - Flashable Alpine+bootimus image for portable PXE servers, with pre-built images attached to each release
- **[Admin Console](docs/en/admin.md)** - Web UI and REST API reference
- **[DHCP Configuration](docs/en/dhcp.md)** - Configure your DHCP server
- **[Auto-Install](docs/en/auto-install.md)** - Install from a form, or with your own autounattend.xml, cloud-init, kickstart, preseed
- **[Client Management](docs/en/clients.md)** - MAC-based access control, auto-discovery, next boot
- **[Multi-Site](docs/en/multi-site.md)** - Read-only branch replicas that mirror a primary
- **[Disk Imaging](docs/en/disk-imaging.md)** - Capture a client's disk with Clonezilla and deploy it to one client or a whole group
- **[Kubernetes](docs/en/kubernetes.md)** - Boot machines into Sidero Omni from a PXE link, or into your own Talos and Flatcar clusters
- **[Package Mirrors](docs/en/package-mirrors.md)** - Local pacman, apt and rpm repositories with snapshots, update approval and held packages
- **[App Releases](docs/en/releases.md)** - Version preparation, release checks and prerelease publishing
- **[Deployment Profiles](docs/en/deployment-profiles.md)** - Profiles that bundle image, install settings, SAN target, bootloader set and first-boot action, and rules that enrol new machines into them
- **[Authentication](docs/en/authentication.md)** - JWT auth, LDAP/Active Directory and OIDC single sign-on setup
- **[Distro Profiles](docs/en/distro-profiles.md)** - Data-driven distro detection and boot params
- **[Secure Boot](docs/en/secure-boot.md)** - The Microsoft-signed bootloader set for clients with UEFI Secure Boot enabled
- **[Boot Menu Passwords](docs/en/boot-passwords.md)** - Password protection for the network-boot menu and for individual images
- **[Custom iPXE with HTTPS](docs/en/custom-ipxe.md)** - Optional builder for iPXE loaders with HTTPS and embedded certificate trust
- **[Raspberry Pi Netboot](docs/en/raspberry-pi.md)** - Netboot Pi 3 and Pi 4 family boards with no SD card

## Supported Distributions

### Arch-based
- Arch Linux, Omarchy, CachyOS, EndeavourOS, Manjaro, Garuda, Artix, BlackArch, Parabola, SteamOS, SystemRescue

### Debian/Ubuntu-based
- Ubuntu (all flavours), Debian, Linux Mint, Pop!_OS, Kali, Parrot, Zorin, elementary OS, MX Linux, antiX, Devuan, PureOS, Deepin, LMDE, Tails, Raspberry Pi OS, TrueNAS SCALE, Proxmox

**Omarchy** (new, feedback welcome) installs from its ISO over NBD, so clients must reach port 10809 on the server. See the [Image Management Guide](docs/en/images.md#omarchy).

**Proxmox** and **TrueNAS** can install themselves too. Both load their whole ISO into memory: allow 6 GB for Proxmox VE 9.3 and 8 GB for TrueNAS 25.10. See [Install Without Writing a File](docs/en/auto-install.md#install-without-writing-a-file).

### Red Hat-based
- Fedora, Fedora Silverblue, Fedora CoreOS, Bazzite, CentOS, Rocky Linux, AlmaLinux, Oracle Linux, Nobara, Mageia

### Other Linux
- openSUSE, NixOS, Alpine, Gentoo, Void, Slackware, Solus, Tiny Core, Clear Linux, Flatcar Container Linux

### Other
- FreeBSD, DragonFly BSD
- **OpenBSD and NetBSD** (new, feedback welcome) — booted through their own PXE loaders served over TFTP, see the [Image Management Guide](docs/en/images.md#openbsd-and-netbsd)
- **Windows 7**, and **WinPE / rescue media** such as Strelec and Active@ Boot Disk, see the [Image Management Guide](docs/en/images.md#winpe-and-rescue-media)
- **Windows 10/11** (via wimboot) — optional unattended install via SMB (see the [Windows Unattended Install](#windows-unattended-install---windows-smb) section). Needs `samba` on the host if enabled.

For distributions not in this list, the **generic boot scanner** automatically walks the ISO filesystem to find kernel and initrd files and attempts to extract boot parameters from syslinux/grub configuration files.

Need to add a new distro? Create a **custom distro profile** from the admin UI — no code change required. See the [Distro Profiles Guide](docs/en/distro-profiles.md). You can also contribute profiles to the official list via pull request.

## Boot Tools

Bootimus includes a built-in tools system for diagnostic and utility software. Tools can be downloaded and enabled from the admin UI under the **Tools** section. When enabled, they appear in a **Tools** submenu in the PXE boot menu.

| Tool | Description |
|------|-------------|
| **GParted Live** | Partition editor for managing disk partitions |
| **Clonezilla Live** | Disk cloning and imaging |
| **Memtest86+** | Memory testing and diagnostics |
| **SystemRescue** | Full rescue toolkit (file recovery, disk repair, network tools) |
| **ShredOS** | Secure disk wiping based on nwipe |
| **Netboot.xyz** | Chainloads into hundreds of OS installers and tools |

Download URLs are shown in the UI and can be overridden to point at local mirrors or newer versions.

### Custom Tools

You can add your own PXE-bootable tools via the **"+ Add Custom Tool"** button in the Tools section. Custom tools support:

- **Boot methods**: Kernel/initrd, chain (EFI), or memdisk
- **Archive types**: ZIP, single binary, or ISO
- **Boot parameters**: With `{{HTTP_URL}}` placeholder for server URL substitution
- **Download from URL**: Specify any HTTP/HTTPS URL for the tool files

## ISO Organisation

ISOs can be organised into groups by placing them in subdirectories:

```
data/isos/
├── ubuntu-24.04.iso              # ungrouped, appears in main menu
├── linux/                        # creates "linux" group
│   ├── debian-12.iso             # in "linux" submenu
│   └── servers/                  # creates "servers" subgroup
│       └── truenas-scale.iso     # in "linux > servers" submenu
└── windows/                      # creates "windows" group
    └── win11.iso                 # in "windows" submenu
```

Groups are auto-created on startup and when scanning for ISOs. They can also be managed manually via the admin UI.

`{data-dir}/isos/` is the default location. Set `--iso-dir` to keep ISOs and their extracted boot files on another disk; see [Separate ISO and Bootloader Directories](docs/en/deployment.md#separate-iso-and-bootloader-directories).

## Bootloader Management

Bootimus ships with embedded iPXE bootloaders for UEFI (x86_64, ARM64) and Legacy BIOS. You can also use custom bootloader sets:

1. Create a subfolder in `{data-dir}/bootloaders/` (e.g. `ipxe-custom/`), or in the directory set with `--bootloaders-dir`
2. Place your custom bootloader files in it
3. Select the set from the **Bootloaders** section in the admin UI

The built-in set is always available as a fallback. Files not present in the active custom set are served from the built-in set automatically.

When the built-in proxyDHCP server is enabled, clients can override the global
set from the **Clients** page. Client settings take precedence over client-group
settings, which take precedence over the globally active set. External DHCP
servers cannot apply MAC-specific Bootimus settings and continue to use the
globally active set.

## DHCP Configuration

Bootimus has two options for the DHCP side of PXE.

### Option 1: Built-in proxyDHCP (recommended)

Bootimus ships with a built-in proxyDHCP responder. Enable it and your existing DHCP server (router, Pi-hole, Windows DHCP, anything) needs **zero PXE configuration** — it keeps handing out IPs as normal, and Bootimus answers only the PXE-specific bits on the same broadcast domain.

```bash
bootimus serve --proxy-dhcp
# or: BOOTIMUS_PROXY_DHCP_ENABLED=true
```

Binds UDP/67; needs `CAP_NET_BIND_SERVICE` or root. Off by default so existing installs aren't surprised.

### Option 2: Configure your DHCP server manually

If you'd rather keep PXE config on your existing DHCP server, point it at Bootimus. Example for ISC DHCP:

```conf
subnet 192.168.1.0 netmask 255.255.255.0 {
    range 192.168.1.100 192.168.1.200;
    next-server 192.168.1.10;  # Bootimus server IP

    # Chain to HTTP after iPXE loads
    if exists user-class and option user-class = "iPXE" {
        filename "http://192.168.1.10:8080/menu.ipxe";
    }
    # UEFI systems
    elsif option arch = 00:07 or option arch = 00:09 {
        filename "ipxe.efi";
    }
    # Legacy BIOS
    else {
        filename "undionly.kpxe";
    }
}
```

See [DHCP Configuration Guide](docs/en/dhcp.md) for Dnsmasq, MikroTik, Ubiquiti, and more.

## Windows Unattended Install (`--windows-smb`)

Off by default. When enabled, bootimus starts an isolated `smbd` child process that exposes each extracted Windows ISO as a read-only guest SMB share, and patches the WinPE `boot.wim` so `setup.exe` auto-mounts that share and runs — no manual `net use` from the WinPE prompt, no keyboard input after PXE.

### Dependency

This feature requires **Samba** on the host. The Docker image ships `samba` out of the box. Standalone Linux users install it manually:

```bash
# Debian / Ubuntu
sudo apt install samba

# Arch
sudo pacman -S samba

# Fedora / RHEL
sudo dnf install samba
```

If `smbd` isn't in `PATH`, the feature self-disables with a clear log line and the rest of bootimus runs normally — nothing else depends on samba.

### Additional requirements

- `wimlib-imagex` (already required for Windows driver injection).
- Port 445 reachable from clients. Windows' `net use` ignores non-445 SMB ports, so `--windows-smb-port` is for testing only.
- `smbd` listens on `--bind-interface` when it is set. Otherwise it binds to `--server-addr` if that address belongs to this host, and listens on all interfaces when it does not (for example under Kubernetes, where the advertised address is a node or service IP the pod does not own).
- If running standalone with `setcap` instead of root, grant `smbd` the same capability so the forked child can bind 445:

  ```bash
  sudo setcap 'cap_net_bind_service=+eip' /usr/sbin/smbd
  ```

  (Docker users skip this — the image runs as root.)

### Enabling

```bash
# Standalone
./bootimus serve --windows-smb

# Config file (bootimus.yaml)
windows_smb:
  enabled: true
  port: 445
```

**Docker Compose** — uncomment both the env var and the port mapping in [docker-compose.yml](docker-compose.yml):

```yaml
services:
  bootimus:
    environment:
      BOOTIMUS_WINDOWS_SMB_ENABLED: "true"
    ports:
      - "445:445/tcp"
```

### Admin UI

- **Settings tab** shows live SMB status: `Enabled (N shares, port 445)`, `Disabled`, or `Requested but unavailable` if `smbd` is missing.
- Patched Windows ISOs get an **SMB** chip in the image list.
- The image-properties panel gains a **Patch SMB** / **Re-patch SMB** button for applying (or re-applying) the boot.wim patch without re-extracting.

## Troubleshooting

### Permission Denied on Port 67 or 69

Bootimus binds privileged UDP ports: 69 for TFTP, and 67 if `--proxy-dhcp` is enabled.

```bash
# Run as root
sudo ./bootimus serve

# Or grant capabilities once to the binary
sudo setcap 'cap_net_bind_service=+ep' ./bootimus

# Or use Docker with NET_BIND_SERVICE (default image already runs as root)
docker run --cap-add NET_BIND_SERVICE ...

# Or use a non-privileged TFTP port
./bootimus serve --tftp-port 6969
```

### Address Already in Use on Port 67

Another DHCP server is already bound to UDP 67, most often dnsmasq started by libvirt, NetworkManager or Docker Desktop. Check with `ss -lunp 'sport = :67'`. Bind Bootimus to your LAN interface only and the two coexist:

```bash
./bootimus serve --proxy-dhcp --bind-interface enp2s0
```

The same setting is `bind_interface` in `bootimus.yaml` or `BOOTIMUS_BIND_INTERFACE`.

### Client Not Booting / No PXE Offer

Most common first-time PXE failures:

```bash
# 1. Check Bootimus is seeing the client's DHCP request
docker logs bootimus | grep -E 'proxyDHCP|TFTP'

# 2. Same broadcast domain — PXE DHCP is L2 broadcast.
#    In Docker, the container must use macvlan/ipvlan or network_mode: host.
#    The default bridge network will NOT work; docker0 traps broadcasts.

# 3. Two DHCP servers advertising PXE? Pick one.
#    If proxyDHCP is enabled, strip PXE options from your router's DHCP.

# 4. Firewall
sudo ufw allow 67/udp    # proxyDHCP (if enabled)
sudo ufw allow 69/udp    # TFTP
sudo ufw allow 8080/tcp  # HTTP boot

# 5. Check the client can reach HTTP
curl -v http://<bootimus-ip>:8080/menu.ipxe
```

### No ISOs in Menu

```bash
# Check data directory
ls -la data/isos/

# Scan for ISOs via API
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/scan

# Enable public access to images
curl -H "Authorization: Bearer $TOKEN" -X PUT http://localhost:8081/api/images?filename=ubuntu.iso \
  -H "Content-Type: application/json" \
  -d '{"public": true, "enabled": true}'
```

### Live ISO Stops with "No space left on device"

Ubuntu, Linux Mint and other casper-based live ISOs are downloaded into the client's RAM during boot. When the image's kernel command line has no `root=` argument, that download goes into a tmpfs limited to half of the machine's memory, and `wget` fails part-way through with this message. Images extracted with Bootimus v0.1.27 to v0.1.82 are affected.

**Fix**: add `root=/dev/ram0` to the image's boot parameters, or update Bootimus and click **Re-detect** in the image properties. If the client does not have the RAM to hold the ISO at all, start Bootimus with `--nfs-enabled` and set the image's boot method to **NFS Mount**. See [Memory Requirements for Casper Live ISOs](docs/en/images.md#memory-requirements-for-casper-live-isos).

### UEFI Secure Boot Enabled on Target

Bootimus ships a built-in `secureboot-official` bootloader set — a Microsoft-signed shim chain that stock Secure Boot firmware trusts out of the box, with no certificate enrolment on clients.

**Fix**: select the `secureboot-official` set on the Bootloaders page (external DHCP servers must advertise `ipxe-shimx64.efi` to UEFI clients), and use extracted kernel/initrd boot for your images. See the [Secure Boot guide](docs/en/secure-boot.md) for the full walkthrough and limitations (NBD/NFS boots and distros without Secure Boot support still need it disabled).

### Forgotten Admin Password

```bash
# Prints a fresh random password to the logs, then continues starting
./bootimus serve --reset-admin-password

# Via Docker: set a new password in the running container (prompts for it)
docker exec -it bootimus /bootimus user set-password admin
```

### Database Connection Failed

```bash
# Check SQLite database
ls -la data/bootimus.db

# For PostgreSQL, test connection
psql -h localhost -U bootimus -d bootimus
```

## Security Considerations

- **Read-only TFTP**: TFTP server is read-only (no write operations)
- **Path sanitisation**: All file paths sanitised to prevent directory traversal
- **MAC address verification**: ISOs served only to authorised clients
- **Admin authentication**: JWT token-based auth with bcrypt password hashing, optional LDAP/AD backend, OIDC single sign-on and TOTP two-factor for local accounts
- **Brute-force protection**: Repeated failed logins lock the account and the client address for an escalating period
- **Scoped API tokens**: Read-only or admin tokens for automation, hashed at rest and revocable
- **Admin TLS**: HTTPS on the admin port with your own certificate or a generated self-signed one
- **Separate admin port**: Admin interface isolated from boot network
- **Audit logs**: All boot attempts logged with client/image/success tracking, and every admin change recorded with user, action and result

## Roadmap

Most of what 1.0 needs is built. What it needs now is testing on more real machines: most automated tests run in virtual machines, and those can't show how a real network card, server board or storage box behaves.

- Test disk imaging, remote consoles, remote power control, iSCSI and BSD booting on real hardware
- Boot Ubuntu 26.04 with the NFS boot method
- Later: colour themes for the boot menu, once the iPXE builds allow it

Tested on real hardware so far: Lenovo ThinkPad T14s Gen 4 (AMD), Lenovo ThinkPad X1 Carbon Gen 9 and Star Labs StarBook Mk VI.

If you try it on something else, [tell us how it went](https://github.com/garybowers/bootimus/issues). [Sponsoring](https://github.com/sponsors/garybowers) helps buy test hardware: servers with remote management, different network cards, storage and ARM boards.

## Building from Source

```bash
# Clone repository
git clone https://github.com/garybowers/bootimus
cd bootimus

# Build and run locally
make build
make run

# Build container image locally
make docker-build

# Start services via docker compose
make docker-up

# Build all platform binaries for GitHub release
make release

# Build and push multi-arch container to Docker Hub
make docker-push

# Push amd64 only (faster, skips arm64 QEMU emulation)
make docker-push PLATFORMS=linux/amd64
```

Run `make help` for all available targets.

## Contributing

Bug reports, hardware test results and pull requests are all welcome. Have a look at [CONTRIBUTING.md](CONTRIBUTING.md) first. For security problems, see the [security policy](SECURITY.md).

## AI disclosure

I've used Claude CLI to help with some parts of this project - mostly making the web UI pretty, as I'm NOT a frontend developer. I also used it to generate the docs, but I review them manually - no automatically-generated AI code goes into the project without review from myself.

## Licence

Apache 2.0, see [LICENSE](LICENSE). Copyright 2025-2027 Bootimus Contributors.
