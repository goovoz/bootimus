# 无人值守安装指南

跨 Windows、Ubuntu、Debian、Red Hat 系列发行版、openSUSE、Fedora CoreOS、Flatcar、Proxmox 和 TrueNAS 运行无人值守安装。配置文件丢进去一次,挂到镜像上,之后每次 PXE 引导都能在不按一次键的情况下完成安装。

## 目录

- [概述](#概述)
- [无需编写文件即可安装](#无需编写文件即可安装)
- [编辑完整文件](#编辑完整文件)
- [引导时选择 Windows 应答文件](#引导时选择-windows-应答文件)
- [支持的格式](#支持的格式)
- [文件库](#文件库)
- [挂载文件](#挂载文件)
- [解析顺序](#解析顺序)
- [占位符](#占位符)
- [变量](#变量)
- [预览](#预览)
- [校验](#校验)
- [示例](#示例)
- [不支持的发行版](#不支持的发行版)
- [报告安装完成](#报告安装完成)
- [Windows 注意事项](#windows-注意事项)
- [REST API](#rest-api)
- [故障排查](#故障排查)

## 概述

无人值守安装配置存储在 `data/autoinstall/` 下按发行版分类的文件库中。你可以:

- **在 UI 里管理文件** — 在 **Auto-Install** 标签页中创建、编辑、上传、下载、删除配置,无需触碰文件系统。
- **为镜像设置默认值** — 引导该镜像的每个客户端都得到同一份配置。
- **按客户端覆盖** 或 **按客户端组覆盖** — 当某台机器需要不同的配置时(不同的 hostname、磁盘布局、角色等)。
- **模板化** — 使用类似 `{{HOSTNAME}}` 和 `{{IP}}` 的占位符,在分发时根据正在引导的客户端身份解析,还可以使用按客户端或按组设置的自定义 `{{VAR.name}}` 变量。
- **预览** — 查看任意客户端和镜像的渲染结果,并在保存时对 YAML、XML 和 JSON 文件做格式校验。

Bootimus 通过 HTTP 在无人值守安装端点上提供渲染后的文件。Linux 安装程序通过内核参数获取它;对 Windows 而言,wimboot 会把同一个 URL 作为额外的 `initrd` 下载并以 `AutoUnattend.xml` 的名字注入 WinPE 的 RAM 盘,这样 `setup.exe /unattend:` 就能自动取用(见 [Windows 注意事项](#windows-注意事项))。

## 无需编写文件即可安装

安装 Ubuntu、Debian、Fedora、Rocky、AlmaLinux、CentOS Stream、Arch Linux、Windows、Proxmox 或 TrueNAS 时,无需应答文件。在[部署配置](../en/deployment-profiles.md)中描述机器,Bootimus 会生成该文件。

1. 打开 **Clients** → **Deployment Profiles** → **Add Deployment Profile**,选择**在此填写设置**。
2. 添加一个或多个账户,每个账户可使用密码、SSH 密钥或两者。选择磁盘、语言、键盘、时区、额外软件包、[软件包镜像](package-mirrors.md)以及收尾命令。需要变体时,**复制**会连同已保存的密码一起复制配置。
3. 在 **Clients** 中勾选机器并点击**安装**。选择**立即**可通过远程管理重启或唤醒机器,也可以等它们下次从网络启动时开始安装。

```bash
bootimus install web-01 web-02 --profile web-servers --start
bootimus install list
bootimus install cancel 12
```

**只安装一次。** 每次点击或命令只允许一次安装,并会清除磁盘。之后机器会重新从自己的磁盘启动,即使它从未回报结果。24 小时内未开始的安装会过期。可在**任务**中查看进度:等待中、正在安装、已完成、失败或已取消。

**磁盘。** 默认情况下,如果机器有多个磁盘,安装会停止且不清除任何内容。可在配置中选择第一个磁盘或指定磁盘,也可在点击**安装**时指定。

**Windows 产品密钥。** 留空则使用 ISO 自带的安装密钥。它会安装你选择的版本,但不会激活 Windows;请在安装后自行激活。

**密码。** 对于 Linux,Bootimus 只保存哈希。Windows 和 TrueNAS 需要密码本身,因此会用 `data/secrets.key` 中的密钥加密保存。两者都不会再次显示。备份不包含该密钥:在新服务器上恢复后,请重新输入 Windows 和 TrueNAS 的密码以及产品密钥,或自行复制该文件。机器通过未加密的 HTTP 获取设置,且仅在安装未结束时可以获取:请使用可信的启动网络,并优先使用 SSH 密钥。只有 SSH 密钥而没有密码的管理员可以免密码使用 `sudo`。

**Proxmox**(Virtual Environment、Backup Server 和 Mail Gateway)。第一个管理员的密码同时也是 `root` 的密码。管理员使用 realm **Linux PAM** 登录 Virtual Environment 和 Backup Server 的网页界面;在 Mail Gateway 中请以 `root` 登录。机器有多块磁盘时,Proxmox 安装程序无法停下,因此请选择第一块磁盘(会跳过 USB 设备)或指定一块磁盘。系统安装在 ext4 上,并把从 DHCP 获得的地址保留为固定地址。它在首次从自己的磁盘启动时回报,因此届时必须仍能访问 Bootimus。如需 ZFS 或其他网络设置,请编写[自己的应答文件](#proxmox-ve-应答文件)。Virtual Environment 9.3 已在 6 GB 内存的机器上完整测试;Backup Server 和 Mail Gateway 使用相同的安装程序,但尚未测试。

**TrueNAS。** 只有一个账户 `truenas_admin`,密码至少 6 个字符。请选择系统磁盘;时区、用户、存储池和共享等其他设置请之后在 TrueNAS 中完成。如果另一块磁盘上已有 TrueNAS 系统,安装会停止,不会擦除任何内容。整个 ISO 都保存在内存中,因此机器需要 8 GB 内存。已用 TrueNAS 25.10.2.1 测试。

**开始之前。** 先提取镜像的启动文件。Debian 还需要 **netboot 文件**,Windows 需要 [SMB 和 Patch SMB](#windows-注意事项)。如果 Windows 镜像包含多个版本,请在配置中指定一个。Arch Linux 不能以这种方式安装到 LVM。Ubuntu 会把整个 ISO 载入内存,因此机器的内存必须大于 ISO 的大小(参见[镜像](images.md))。请在主服务器上下达安装;[副本](multi-site.md)不会执行安装。

## 编辑完整文件

**Auto-Install** → **New File** 有两个标签页。**设置** 与部署配置中的表单相同。**原始文件** 是完整的文件,你可以随意修改。

1. 在 **设置** 中选择此文件对应的镜像并填写表单。对于 Windows,还要选择 UEFI 或 BIOS。
2. 打开 **原始文件** 查看结果,并添加表单未涵盖的内容。
3. 保存。将文件挂载到镜像、组、客户端或配置,参见[挂载文件](#挂载文件)。

以后更改设置时,你的修改会保留。如果你和设置更改了相同的行,Bootimus 会同时显示两者并询问保留哪一个。你上传或自己编写的文件只能在 **原始文件** 中打开。在部署配置中,**编辑完整文件** 会把其设置转换为文件,并改用该文件。Proxmox 和 TrueNAS 不在此列表中。请使用部署配置中的设置安装它们;对于 Proxmox,也可以编写[自己的文件](#proxmox-ve-应答文件)。

```bash
bootimus install file web-servers --save web.cfg
bootimus install file desktops --image win11.iso --firmware bios --output autounattend.xml
```

**密码。** 文件包含安装程序所需的内容:Linux 为密码哈希,Windows 为可读取的密码和产品密钥。Bootimus 会在列表中标记这些文件。只要文件处于挂载状态,机器无需登录即可获取,因此网络中的任何人都能读取。配置中的安装设置只在安装进行期间提供;如果不需要编辑文件,请优先使用它们。

**在另一台服务器上。** 保存的设置由 `data/secrets.key` 保护。没有该密钥时文件仍可使用,但只能在 **原始文件** 中编辑。

## 引导时选择 Windows 应答文件

要为一个 Windows ISO 提供多种配置:

1. 在 **Auto-Install** 中添加 XML 应答文件。
2. 打开镜像属性,选择 **Auto-Install**,在 **Windows answer files offered at boot** 下勾选文件。
3. 选择 **保存属性**。此后在 iPXE 中选择该镜像会打开应答文件菜单。

现有的默认文件仍然可选,包括客户端、组和部署配置的覆盖。选择其他文件只对本次引导生效,不会更改任何已保存的默认值。占位符和安装回调的工作方式与之前相同。

客户端和客户端组的编辑表单中有同样的复选框列表。非空的客户端列表会替换组和镜像的列表;否则组列表优先于镜像列表。空列表表示继承。如果任何级别都没有列表,现有的自动行为保持不变。

配置了列表后,会等待明确的选择,包括下次引导动作和部署配置引导。没有超时。按 Escape 或选择 **Back to boot menu** 可取消;缺失或已撤下的备选文件会使引导停止,而不是加载另一个配置。菜单密码和镜像密码仍在选择器之前生效。

此功能要求使用 Windows 内核/wimboot 引导,每个列表最多提供 32 个 XML 文件。它不会给 `boot.wim` 打补丁,也不会更改 SMB 回退文件。Windows SMB 启动使用由 wimboot 注入的所选文件;自定义 WinPE 启动过程也必须读取这个注入的 `AutoUnattend.xml`。使用该选择器前请先升级副本。

镜像、客户端和客户端组 API 接受 `auto_install_choices`,即由文件库路径组成的数组,例如 `["windows/desktop.xml", "windows/kiosk.xml"]`。发送 `[]` 可清空列表。引导请求携带一个不透明的 `choice` 标识符,并对照当前列表进行检查;它们无法选择任意的文件库路径。

## 支持的格式

| 发行版家族 | 格式 | 文件扩展名 | 识别为 |
|--------------|--------|----------------|-------------|
| Windows (10/11/Server) | `autounattend.xml` | `.xml` | `autounattend` |
| Ubuntu (Server live, 20.04+) | cloud-init / autoinstall | `.yaml`, `.yml` | `autoinstall` |
| Debian | preseed | `.cfg` | `preseed` |
| Red Hat / Rocky / Fedora / Alma | kickstart | `.ks` | `kickstart` |
| openSUSE Leap 15 / SLES 15 | AutoYaST profile | `opensuse/` 下的 `.xml` | `autoyast` |
| openSUSE Leap 16 / Tumbleweed / SLES 16 | Agama profile | `opensuse/` 下的 `.json`, `.jsonnet` | `agama` |
| Fedora CoreOS / Flatcar | Ignition 配置 | `.ign` | `ignition` |
| Proxmox VE | 应答文件 | `proxmox/` 下的 `.toml` | `proxmox` |
| Arch Linux | shell 脚本 | `arch/` 下的 `.sh` | `script` |
| 其他任何 | 原始格式 | 任意 | `generic` |

类型由文件的扩展名及其所在的发行版目录共同决定,因此同一个 `.xml` 文件在 `windows/` 下是 autounattend 文档,而在 `opensuse/` 下则是 AutoYaST profile。类型决定了 UI 内的标签、文件被服务时的 `Content-Type` 头,以及引导菜单添加的内核参数:

| 类型 | 引导菜单添加的内核参数 | `Content-Type` |
|------|------------------------------------------|----------------|
| `preseed` | `auto=true priority=critical url=<url>` | `text/plain` |
| `kickstart` | `inst.ks=<url>` | `text/plain` |
| `autoinstall` | `autoinstall ds=nocloud-net;s=<seed-url>/` | `text/yaml` |
| `autounattend` | 无(wimboot 将其作为额外的 `initrd` 获取,见 [Windows 注意事项](#windows-注意事项)) | `application/xml` |
| `autoyast` | `autoyast=<url>` | `application/xml` |
| `agama` | `inst.auto=<url>` | `application/json` |
| `ignition` | `ignition.config.url=<url> ignition.firstboot ignition.platform.id=metal`(Fedora CoreOS)或 `flatcar.first_boot=1 ignition.config.url=<url>`(Flatcar) | `application/json` |
| `proxmox` | `proxmox-start-auto-installer`(Bootimus 会把应答文件的地址写入 ISO,见 [Proxmox VE](#proxmox-ve-应答文件)) | `application/toml` |
| `script` | `script=<url>` | `text/x-shellscript` |
| `generic` | 无 | `text/plain` |

`<url>` 即 `http://<server>:8080/autoinstall/<image-filename>?mac=<mac>`。`generic` 文件在请求时会被提供,但不会告知任何安装程序;如果希望引导菜单把文件传给安装程序,请选用上述某种具体格式。

## 文件库

所有无人值守安装文件都位于 `data/autoinstall/<distro>/<filename>` 下:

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

`<distro>` 段必须匹配一个已知的发行版 profile ID(详见 [发行版 Profile](distro-profiles.md))。该目录在首次启动时自动创建。

### 通过 UI 添加文件

**Auto-Install** 标签 → **New File** 打开编辑器,内含发行版选择器、文件名输入框,以及对语法友好的文本区。**Upload File** 接受任意本地文件并放入所选的发行版文件夹。

### 手动添加文件

直接丢进去就行:

```bash
mkdir -p data/autoinstall/ubuntu
cp my-autoinstall.yaml data/autoinstall/ubuntu/default.yaml
```

它们会立即出现在 UI 中 — 无需重启,无需扫描。

## 挂载文件

无人值守安装文件在你将其挂到某处之前不会产生任何效果。有三处可以挂载:

### 镜像(默认值)

**Images** 标签 → 打开镜像的 **Properties** → **Auto-Install** 部分 → 选择一个文件。引导该镜像的每个客户端都会得到这份配置,除非有更具体的覆盖。

### 客户端(按机器覆盖)

**Clients** 标签 → 打开一个客户端 → **Auto-Install File** 下拉框。当某台特定机器需要不同配置时使用(例如,一台构建服务器 vs. 桌面机群的其余机器)。

### 客户端组(按机群覆盖)

**Groups** 标签 → 打开一个组 → **Auto-Install File**。适用于该组内的每个客户端。适合"实验室 3 的所有工作站"这类场景。

## 解析顺序

当客户端请求其无人值守安装文件时,Bootimus 会沿以下层级查找:

```
1. 按客户端覆盖              (Client.AutoInstallFile)
2. 按组覆盖                  (ClientGroup.AutoInstallFile, if client is in a group)
3. 镜像默认值                (Image.AutoInstallFile)
4. 内联旧版脚本              (Image.AutoInstallScript — pre-0.1.58 setups)
5. → 404 (no auto-install configured)
```

第一个非空匹配胜出。端点会记录它服务来源的日志:

```
Served auto-install script for ubuntu-24.04-live-server-amd64.iso \
  (source: client:b4:2e:99:01:5f:a3, type: autoinstall, size: 1247 bytes)
```

## 占位符

这些占位符会在分发时按客户端替换:

| 占位符 | 替换为 |
|-------|---------------|
| `{{MAC}}` | 客户端 MAC 地址(小写,冒号分隔) |
| `{{CLIENT_NAME}}` | Clients 表中的友好名称 |
| `{{HOSTNAME}}` | 同 `{{CLIENT_NAME}}`(在配置中更清晰的别名) |
| `{{INSTALL_HOSTNAME}}` | 转换为有效主机名的客户端名称;没有名称时为 `host-` 加 MAC 地址末尾 |
| `{{CLIENT_GROUP}}` | 客户端所属组的名称,没有组时为空 |
| `{{IP}}` | 发起请求的客户端 IP |
| `{{SERVER_ADDR}}` | Bootimus 服务器地址 |
| `{{SERVER_PORT}}` | Bootimus 的 HTTP 引导端口 |
| `{{SERVER_URL}}` | `http://<SERVER_ADDR>:<SERVER_PORT>`,与引导菜单使用的基础 URL 相同 |
| `{{IMAGE_NAME}}` | 正在引导的镜像的显示名 |
| `{{IMAGE_FILENAME}}` | 正在引导的镜像的 ISO 文件名 |
| `{{IMAGE_URL}}` | ISO 在 `/isos/` 下的访问 URL,与引导菜单作为 `iso-url=` 传递的值相同 |
| `{{CALLBACK_URL}}` | 安装程序用来报告完成的完整 URL,包含一次性令牌(见[报告安装完成](#报告安装完成)) |
| `{{INSTALL_TOKEN}}` | `{{CALLBACK_URL}}` 背后的裸令牌,用于构造你自己的请求 |
| `{{VAR.<name>}}` | 名为 `<name>` 的客户端或组变量(见[变量](#变量)) |

占位符是纯字符串替换 — 不做转义。请按目标格式(XML、YAML 等)适当地引用它们。没有值的占位符会按原文保留,并在分发文件时记录为未解析;使用[预览](#预览)可以在机器引导前发现这些问题。

## 变量

内置占位符覆盖了客户端的身份信息,但大多数机群还需要 Bootimus 无从得知的值:角色、机架编号、磁盘设备、镜像源 URL。变量正是为此而设。每个客户端和每个客户端组都带有一组命名的字符串值,每一个都可以在无人值守安装文件中以 `{{VAR.<name>}}` 的形式使用。

- 名称只能使用字母、数字和下划线(`role`、`rack_id`、`DISK`);保存客户端或组时,服务器会拒绝其他任何字符。
- **组变量是默认值**,适用于所有成员。**客户端变量逐个名称覆盖**它们:组可以设置 `role: worker`,某台机器单独设置 `role: control-plane`,同时仍然继承组的 `rack`。
- 两个层级都没有值的 `{{VAR.<name>}}` 保持未解析。

在 UI 中设置:**Clients** → 打开客户端 → **自动安装变量**,或 **Groups** → 打开组 → **自动安装变量**:每行是一个名称和一个值,有 **添加变量** 按钮和每行的删除按钮。通过 API,`variables` 在客户端和组的 payload 中都是一个字符串对象:

```bash
TOKEN=$(curl -fsS -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' | jq -er '.data.token')

# 组默认值
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/client-groups/update?id=3" \
  -H "Content-Type: application/json" \
  -d '{"name":"lab-3","variables":{"role":"worker","rack":"3","disk":"/dev/sda"}}'

# 某台机器覆盖单个值
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=b4:2e:99:01:5f:a3" \
  -H "Content-Type: application/json" \
  -d '{"variables":{"role":"control-plane"}}'
```

在客户端更新中发送 `"variables": null` 会清空变量;省略该键则保持不变。`GET /api/clients` 和 `GET /api/client-groups` 以同一个键返回它们。

同时使用两个层级的 kickstart:

```
network --bootproto=dhcp --hostname={{HOSTNAME}}
ignoredisk --only-use={{VAR.disk}}
%post
echo "{{VAR.role}} in rack {{VAR.rack}} ({{CLIENT_GROUP}})" > /etc/machine-role
%end
```

**Clients** 下的 CSV 导入不携带变量;CSV 行更新客户端时,现有变量会保留。

## 预览

**Auto-Install** 下的编辑器为任何已保存的文件提供 **预览** 操作。选择一个客户端,并可选地选择一个镜像,面板会以只读方式显示 Bootimus 将发送给该机器的确切文本,并用警告列出所有仍未解析的占位符。不选客户端时,客户端和组的值渲染为空;不选镜像时,`IMAGE_*` 占位符保持未解析。`{{CALLBACK_URL}}` 和 `{{INSTALL_TOKEN}}` 使用固定令牌 `preview` 渲染,因为不会创建安装记录。

同样的渲染也可以通过 API 获得:

```bash
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/render?distro=ubuntu&filename=default.yaml&mac=b4:2e:99:01:5f:a3&image=ubuntu-24.04-live-server-amd64.iso"
```

```json
{"success":true,"data":{"content":"#cloud-config\n...","unresolved":["VAR.disk"]}}
```

`mac` 和 `image` 都是可选的。渲染不会写入任何内容:不会创建安装记录,也不会改变安装的状态。

## 校验

从编辑器保存或上传文件时,Bootimus 会在写入之前按扩展名检查其格式是否正确:

| 扩展名 | 检查 |
|-----------|-------|
| `.yaml`、`.yml` | 作为 YAML 解析(允许多文档文件) |
| `.xml` | 格式正确的 XML |
| `.json` | 有效的 JSON |
| 其他 | 不检查 |

每个占位符都会先被替换为无害的占位值,因此 `hostname: {{HOSTNAME}}` 可以通过,尽管单独的 `{{HOSTNAME}}` 本身不是有效的 YAML。校验失败返回 `400`,附带解析器的消息以及(解析器提供时的)行号;编辑器会在内容下方内联显示,并提供 **仍然保存**,供你比解析器更清楚的情况使用(例如一个故意写成片段的文件)。通过 API,在保存请求体中传 `"force": true`,或在上传时以 multipart 字段传 `force=true`,即可跳过检查。

替换发生在无人值守安装端点上,因此对所有格式都生效。Windows 的 `autounattend.xml` 同样会按正在引导的客户端渲染,因为 wimboot 在引导时正是从该端点获取它(见 [Windows 注意事项](#windows-注意事项))。含占位符的模板绝不会作为共享的 SMB 回退文件暂存。

## 示例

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

只要附加了无人值守安装文件,Bootimus 就会自动添加该启动参数,无需在镜像的启动参数中手动添加。生成的参数如下:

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

`data/autoinstall/windows/kiosk.xml`:标准 `<unattend>` 文档 — 参见 [微软的 autounattend 参考](https://learn.microsoft.com/en-us/windows-hardware/customize/desktop/unattend/)。当客户端通过 wimboot 引导时(Bootimus 正是这样引导 Windows 镜像的),占位符在任何文本节点内都生效:

```xml
<ComputerName>{{HOSTNAME}}</ComputerName>
```

### openSUSE Leap 15 / SLES 15 (AutoYaST)

`data/autoinstall/opensuse/leap15.xml`:标准 AutoYaST profile — 参见 [AutoYaST 指南](https://doc.opensuse.org/projects/autoyast/)。Bootimus 会在内核命令行中添加 `autoyast=<url>`。openSUSE profile 已经传入了指向提取后 ISO 的 `install=`,正是它负责启用网络并提供安装仓库。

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

`data/autoinstall/opensuse/leap16.jsonnet`(或 `.json`):一份 [Agama profile](https://agama-project.github.io/docs/user/profile)。Bootimus 会添加 `inst.auto=<url>`;无人值守安装时 Agama 不再需要命令行上的其他任何参数。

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

Agama 只认 `inst.auto`;如果你的 Leap 16 或 Tumbleweed 介质引导的是 Agama,而你挂载的是 `.xml` 文件,Bootimus 会传入 `autoyast=`,安装程序则会忽略它。AutoYaST profile 请留给 Leap 15 和 SLES 15 介质使用。

### Fedora CoreOS / Flatcar (Ignition)

`data/autoinstall/coreos/worker.ign` 或 `data/autoinstall/flatcar/worker.ign`:一份 [Ignition](https://coreos.github.io/ignition/) JSON 文档,通常由 Butane 生成。Bootimus 会为 Fedora CoreOS 添加 `ignition.config.url=<url> ignition.firstboot ignition.platform.id=metal`,为 Flatcar 添加 `flatcar.first_boot=1 ignition.config.url=<url>`。`coreos` profile 还会传入 `coreos.live.rootfs_url=`,指向从 live ISO 中提取的 `rootfs.img`。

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

这样引导的 live 系统会应用你的配置。若要安装到磁盘,请在镜像的引导参数中加入 `coreos.inst.install_dev=/dev/sda coreos.inst.ignition_url={{BASE_URL}}/autoinstall/{{FILENAME}}?mac={{MAC}}`,让 `coreos-installer` 把同一份配置写入已安装的系统。Ignition 仍会先把配置应用到 live 环境,因此这适合创建用户、密钥和文件的配置;对磁盘分区或格式化的配置会在 live 系统中失败,只应通过 `coreos.inst.ignition_url` 分发。

### Proxmox VE (应答文件)

Proxmox Virtual Environment、Backup Server 和 Mail Gateway 通过 `answer.toml` 安装([Automated Installation](https://pve.proxmox.com/wiki/Automated_Installation))。直接使用下载的原始 ISO 即可。当机器有应答文件时,Bootimus 会在发送 ISO 的同时加入该文件的地址,并启动自动安装程序。服务器上的 ISO 不会改变。您自己用 `proxmox-auto-install-assistant` 制作的 ISO 也可以使用。

1. 在 **Images** 中添加 ISO,并提取其引导文件。

2. 创建 `data/autoinstall/proxmox/answer.toml` 并把它挂载到镜像、客户端或组:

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

引导时,安装程序会把机器的 JSON 描述以 `POST` 发送到该地址。地址中包含机器引导时使用的 MAC 地址,因此 Bootimus 能找到正确的文件,填入占位符,并以 `application/toml` 返回。您自己制作的 ISO,其 URL 中可能没有 MAC 地址。此时 Bootimus 使用描述中第一个与已知客户端匹配的网络接口;如果都不匹配,则使用镜像自身的文件。`[post-installation-webhook]` 部分会让安装程序在安装完成后调用 `{{CALLBACK_URL}}`,使该客户端的安装记录变为 `completed`。

## 不支持的发行版

有些发行版没有任何办法从内核命令行获取无人值守安装文件,因此 Bootimus 不会假装支持它们。这些发行版的文件仍会作为 `generic` 提供,但不会有任何东西告知安装程序:

- **Alpine Linux** — `setup-alpine -f <answerfile>` 是引导之后才运行的命令;安装程序没有可通过内核参数获取应答文件的钩子。
- **NixOS** — 安装由 `nixos-install` 驱动,依赖你写入目标系统的配置;live ISO 没有无人值守安装程序。
- **FreeBSD** — `bsdinstall` 脚本从本地介质或环境变量 `BSDINSTALL_SCRIPT` 读取,而不是从 loader 命令行上的 URL。

对于这些发行版,请改为引导 live 镜像,然后通过 SSH 会话或自定义脚本运行安装程序。

## 报告安装完成

Bootimus 从客户端加载镜像内核的那一刻起就跟踪每一次无人值守安装。记录会经历四种状态:

| 状态 | 设置时机 |
|------|----------|
| `booted` | 客户端已获取镜像的引导文件,且该镜像带有自动安装文件或内联脚本 |
| `installing` | 安装程序已获取自动安装文件 |
| `completed` | 已安装的系统调用了 `{{CALLBACK_URL}}` |
| `failed` | 回调报告了 `status=failed`,或在超时内没有任何回报 |

当前状态显示在 Clients 表的 **Install** 列,完整历史位于客户端编辑器的 **Install History** 下。从未回报的安装会在六小时后标记为失败;可用 `--install-timeout-hours` 或 `bootimus.yaml` 中的 `install_timeout_hours` 更改。只要在 **Settings → Webhook** 下启用了相应事件,每次转为 `completed` 或 `failed` 都会触发 `install.completed` 或 `install.failed` webhook 事件。

回调是一个发往引导端口的普通 HTTP 请求,`GET` 或 `POST` 均可:

```
http://<server>:8080/install/callback?token=<token>&status=completed|failed&message=<optional text>
```

`{{CALLBACK_URL}}` 已经包含了令牌,所以脚本只需追加 `&status=failed&message=...`。每个令牌只有第一次报告算数;之后的调用会返回 `already recorded`。

### Kickstart(`%post`)

```
%post --log=/root/ks-post.log
curl -fsS "{{CALLBACK_URL}}" || curl -fsS "{{CALLBACK_URL}}&status=failed&message=post-script"
%end
```

### Preseed(`late_command`)

```
d-i preseed/late_command string in-target sh -c 'wget -qO- "{{CALLBACK_URL}}" || curl -fsS "{{CALLBACK_URL}}"'
```

### Ubuntu autoinstall / cloud-init

`phone_home` 模块会在首次启动后发送请求,这是最可靠的信号:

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

或者用 `late-commands` 从安装程序环境中报告:

```yaml
  late-commands:
    - curtin in-target --target=/target -- curl -fsS "{{CALLBACK_URL}}"
```

### Windows(`autounattend.xml`)

在 `Microsoft-Windows-Shell-Setup` 下添加一条首次登录命令:

```xml
<FirstLogonCommands>
  <SynchronousCommand wcm:action="add">
    <Order>1</Order>
    <CommandLine>powershell -NoProfile -Command "Invoke-WebRequest -UseBasicParsing '{{CALLBACK_URL}}'"</CommandLine>
    <Description>Report install to Bootimus</Description>
  </SynchronousCommand>
</FirstLogonCommands>
```

请记住,如果追加 `status` 或 `message` 参数,XML 属性或文本中的 `&` 必须写成 `&amp;`。

### Talos 和 Flatcar 节点

通过 **Kubernetes** 标签页注册的 Kubernetes 节点已经通过机器配置流程以及 `node.install_started` / `node.install_completed` 事件进行报告。它们不需要回调。请参阅 [Kubernetes 指南](kubernetes.md)。

### 查询历史

```bash
# History for one client
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/installs?mac=b4:2e:99:01:5f:a3"

# Recent installs across the fleet
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/installs?limit=50"
```

## Windows 注意事项

SMB 共享名包含完整 ISO 文件名的哈希值,用于区分标点、大小写和长名称。从使用不带哈希的共享名的版本升级后,请在引导每个 Windows 镜像之前对它执行 **Images → Patch SMB**。这会更新内嵌在 `boot.wim` 中的共享路径;镜像属性会将旧补丁标记为需要重新打补丁。

Windows 镜像通过 [wimboot](https://ipxe.org/wimboot) 引导,它会把 iPXE 脚本中每个额外的 `initrd` 文件注入 WinPE 的 RAM 盘。Bootimus 借此按客户端分发无人值守安装文件:

1. 当正在引导的客户端解析到某个 autounattend 文件时(按常规的[解析顺序](#解析顺序):客户端、然后客户端组、然后镜像),生成的 iPXE 引导段会在 `boot.wim` 之前加入 `initrd http://<server>:<port>/autoinstall/<iso>?mac=<mac> AutoUnattend.xml`。
2. 无人值守安装端点用该客户端的占位符渲染文件,与 Linux 安装程序完全一致。
3. wimboot 把文件放在 WinPE 内的 `X:\Windows\System32\AutoUnattend.xml`。
4. 打过补丁的 `startnet.cmd` 会将该路径记录到 `HKLM\SYSTEM\Setup\UnattendFile`,供在 WinPE 中查找应答文件的脚本使用,然后启动 `setup.exe /unattend:X:\Windows\System32\AutoUnattend.xml`。

由于文件是按客户端解析和渲染的,按客户端和按客户端组的覆盖以及 `{{HOSTNAME}}` 之类的占位符在 Windows 上和其他地方一样有效。引导参数仍会传给 wimboot;请避免 `rawwim`,它会关闭文件注入。

**SMB 回退。** 只有当镜像的应答文件不含任何占位符时,打补丁操作才会将其作为 `AutoUnattend.xml` 暂存到该镜像的 SMB 共享上。只有在 wimboot 没有注入应答文件时,`startnet.cmd` 才使用这份静态副本。`{{HOSTNAME}}` 或 `{{VAR.role}}` 之类的模板必须经由按客户端的端点提供;重新打补丁会删除任何旧的共享副本。禁用或清除镜像的应答文件,也会在下次打补丁时删除旧副本。

升级后,请对现有的 Windows SMB 镜像执行一次 **Images → Patch SMB**,以更新 `startnet.cmd` 并删除旧的模板副本。之后对模板的修改会在下次引导时生效,无需重新打补丁。静态回退文件的更改仍然需要重新打补丁。

如果任何级别都没有挂载 autounattend 文件,Setup 会和以前一样以交互模式运行。

**数据目录要求。** Bootimus 运行自己的 `smbd`,其状态保存在 `data/smb` 下。如果该目录位于无法保存 Unix 权限的文件系统上(exFAT、NTFS 或 CIFS 挂载),Samba 会拒绝启动,因为其锁目录会被读成 `0777` 而不是 `0755`。请把数据目录放在 ext4 或 XFS 等原生 Linux 文件系统上,并确保主机上没有其他 SMB 服务监听 445 端口。Bootimus 会在启动时检查这两个条件,并在 **Server Info** → **Windows SMB** 中报告。

**重启韧性。** WinPE 在安装中途会重启并从同一个客户端 IP 重新连接。内置的 Samba 配置设置了 `reset on zero vc = yes` 并禁用了 oplocks,这样第二次 `net use` 不会被陈旧的会话状态卡住。如果你用自己的 `data/smb/smb.conf` 替换了默认配置,请同步这些设置。

**撤销补丁。** 第一次打 SMB 补丁时,会在旁边保留一份原始的 `boot.wim`,命名为 `boot.wim.orig`。**Images** → **移除 SMB 补丁** 会恢复原始文件并删除该镜像的 SMB 共享——之后 ISO 的引导行为与刚上传时完全一致。由旧版 Bootimus 打补丁的镜像没有备份:请先重新提取镜像(会生成一份新的原始副本),再移除补丁。

## REST API

UI 里的每件事也都是一次 REST 调用。

```bash
TOKEN=$(curl -fsS -X POST http://localhost:8081/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' | jq -er '.data.token')

# List all auto-install files
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/autoinstall-files

# Read a file
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/autoinstall-files/get?distro=ubuntu&filename=default.yaml"

# 创建或覆盖文件(YAML、XML 或 JSON 格式错误时返回 400;加上 "force":true 可仍然保存)
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/autoinstall-files/save \
  -H "Content-Type: application/json" \
  -d '{"distro":"ubuntu","filename":"default.yaml","content":"#cloud-config\n..."}'

# 为某个客户端和镜像渲染文件,并列出未解析的占位符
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

将文件挂载到镜像:

```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu-24.04-live-server-amd64.iso" \
  -H "Content-Type: application/json" \
  -d '{"auto_install_file":"ubuntu/default.yaml"}'
```

将文件挂载到客户端:

```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT http://localhost:8081/api/clients?mac=b4:2e:99:01:5f:a3 \
  -H "Content-Type: application/json" \
  -d '{"auto_install_file":"ubuntu/lab-bench.yaml"}'
```

客户端在启动时访问的无人值守安装端点:

```
GET  /autoinstall/<image-filename>?mac=<mac>             # preseed, kickstart, autoyast, agama, ignition
GET  /autoinstall/<image-filename>/mac/<mac>/user-data   # Ubuntu autoinstall
GET  /autoinstall/<image-filename>/mac/<mac>/meta-data   # Ubuntu autoinstall
POST /autoinstall/<image-filename>?mac=<mac>             # Proxmox VE (JSON system information in the body)
```

引导菜单会用客户端的 MAC 地址构造这些 URL,以便按客户端覆盖能正确解析;对于 Ubuntu,cloud-init 会自行追加 `user-data` 和 `meta-data`。Proxmox 安装程序还会以 `POST` 发送自己的网络接口;当 URL 中没有 MAC 地址时,Bootimus 会把它们与 Clients 表进行匹配。不带 MAC 地址或其他形式的 `GET` 请求(例如 `/autoinstall/<image-filename>/user-data`)会返回 404。

## 故障排查

### `/autoinstall/...` 返回 404

`no auto-install configuration for this image/client` — 解析链的任何层级都没有挂载文件。要么挂载到镜像、客户端或其所属组,要么检查 `auto_install_file` 是否真的指向 `data/autoinstall/` 下存在的某个文件。

### 占位符按字面输出

`{{HOSTNAME}}` 在已安装系统中显示为字面字符串,意味着文件在替换运行之前就被分发了 — 通常是因为客户端仅通过 IP 启动而请求未携带 `mac` 查询参数。确认引导菜单生成的 URL 形如 `/autoinstall/<iso>?mac=<mac>` 或 `/autoinstall/<iso>/mac/<mac>/`。

在 Windows 上,占位符按字面输出意味着 Setup 使用了 SMB 共享上暂存的未渲染副本,而不是 wimboot 注入的文件。只有旧版本修补过的共享中才会留有此类副本；镜像属性中的 **Re-patch SMB** 会将其删除。预览该客户端的引导菜单(见[预览客户端的引导菜单](clients.md#预览客户端的引导菜单)),检查 Windows 段中是否包含 `initrd .../autoinstall/<iso>?mac=<mac> AutoUnattend.xml` 这一行,并确认镜像的引导参数中没有 `rawwim`。

`{{VAR.<name>}}` 保持字面值,意味着客户端及其组都没有定义该变量,或者名称拼写不同(名称区分大小写)。每个未解析的占位符都会在分发文件时记录到日志,编辑器的 **预览** 也会在引导前针对所选客户端列出它们。

### 分发了错误的文件

解析是"最具体优先"。如果一个客户端有自己的覆盖而你并没意识到,这就是为什么镜像级默认没有被使用。检查服务器日志这一行:

```
Served auto-install script for ... (source: client:..., type: ..., size: ...)
```

`source:` 字段告诉你究竟是哪个槽位胜出。

### Proxmox 安装程序提示无法获取应答文件

请检查客户端能否访问 HTTP 端口(默认 8080),以及解析链的某个层级是否挂载了 `.toml` 文件,或者该机器是否有未结束的安装。服务器日志会显示该请求和使用的来源。如果 ISO 是您自己制作的,其 URL 中的文件名必须与上传的 ISO 一致。`400` 表示 URL 中没有 MAC 地址,并且请求中没有 `network_interfaces`。

### Windows Setup 交互式运行

- 正在引导的客户端必须能解析到一个 autounattend 文件:把它挂载到镜像(镜像属性 → Auto-Install)、客户端或其所属客户端组。
- 预览该客户端的引导菜单,确认 Windows 段包含 `initrd .../autoinstall/<iso>?mac=<mac> AutoUnattend.xml` 这一行。若没有,说明该 MAC 没有解析到任何 autounattend 文件。
- 确保镜像的引导参数中没有 `rawwim`;它会阻止 wimboot 向 WinPE 注入文件。
- 升级 Bootimus 后重新打补丁 `boot.wim`,让 `startnet.cmd` 知道去查找注入的文件:**Images** → **Patch SMB**。
- 确认 SMB 共享在客户端可达(在 WinPE 中执行 `net view \\<server>`);安装程序本身仍来自共享。

### "AutoUnattend.xml neither injected by wimboot nor staged on the share, running interactive setup"

由 `startnet.cmd` 在镜像挂载了 autounattend 文件但两条分发路径都没有产生文件时记录。检查 Bootimus 日志中客户端引导时的 `/autoinstall/<iso>?mac=...` 请求(404 表示该客户端没有解析到文件),以及打补丁时段附近的暂存步骤。从镜像属性重新执行 SMB 补丁。

### `Z:\setup.exe not found on the share`

`startnet.cmd` 已映射 `Z:`,但它打印的目录列表显示的是镜像文件夹(`iso\`、`metadata.txt`)而不是安装文件。Bootimus 始终共享镜像的 `iso` 子文件夹,所以客户端连接到了同一地址上的另一个 SMB 服务。检查 Bootimus 日志中是否有 `SMB: smbd exited`,并查看 **Server Info** 下的 **Windows SMB** 一行。常见原因是数据目录位于没有 Unix 权限的文件系统上,这会让 `smbd` 以 `invalid permissions on directory '.../smb/locks/msg.lock': has 0777 should be 0755` 退出,转而由系统的 Samba 在 445 端口应答。把数据目录移到 ext4 或 XFS,停止另一个 Samba,然后重启 Bootimus。

### `net use fails after VM reboot`

在 0.1.58 通过在内置 Samba 配置中启用 `reset on zero vc = yes` 已修复。如果你维护着自定义 `smb.conf`,请加入:

```
reset on zero vc = yes
oplocks = no
kernel oplocks = no
level2 oplocks = no
strict locking = no
deadtime = 1
```

## 下一步

- 参见 [镜像管理](images.md) 了解如何将文件挂载到镜像。
- 参见 [客户端管理](clients.md) 了解按客户端覆盖。
- 参见 [发行版 Profile](distro-profiles.md) 了解映射到文件库子目录的底层 profile ID。
