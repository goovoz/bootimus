# 部署配置与注册规则

部署配置是一组命名的设置,决定客户端引导到什么:镜像、安装方式(账户、磁盘、语言、软件包)、SAN 目标、引导加载程序集,以及可选的首次引导动作。把配置分配给客户端或客户端组后,每个成员在每次引导时都会获得这些设置。编辑配置后,更改会立即对所有成员生效,因为没有任何内容被复制到客户端上。已经装好系统的机器不会改变;安装设置只在下一次安装时生效。

## 目录

- [配置包含哪些内容](#配置包含哪些内容)
- [优先级](#优先级)
- [首次引导动作](#首次引导动作)
- [创建与分配配置](#创建与分配配置)
- [生效设置](#生效设置)
- [示例](#示例)
- [通过 API](#通过-api)
- [自动注册规则](#自动注册规则)

## 配置包含哪些内容

| 字段 | 引导时的作用 |
|-------|----------------|
| 镜像 | 始终出现在客户端菜单中,即使它是私有镜像,且不在客户端或组的允许列表中 |
| 安装设置 | 账户、磁盘、语言、软件包和收尾命令;Bootimus 据此生成应答文件。参见[无需编写文件即可安装](auto-install.md#无需编写文件即可安装) |
| 自动安装文件 | 您自己的应答文件,用来代替安装设置。用于支持无人值守安装的镜像,除非客户端有自己的文件 |
| SAN 目标和 "boot from SAN by default" | 在菜单中添加 SAN 条目;勾选后,该条目成为菜单超时后默认进入的条目 |
| 引导加载程序集 | 由 proxyDHCP 和 TFTP 提供给客户端的 iPXE 二进制文件 |
| 公开镜像 | 为成员显示或隐藏公开镜像,或者保持客户端自身的设置不变 |
| 首次引导动作 | 在客户端下次引导时,无人值守安装一次配置中的镜像,或部署一个 Clonezilla 磁盘镜像 |

## 优先级

每个字段单独解析,从最具体的来源到最宽泛的来源:

1. 客户端自身的值,即在客户端上设置的值。
2. 客户端的配置。
3. 客户端所在组的配置。
4. 客户端组自身的值,适用于组带有的字段(自动安装文件、引导加载程序集、SAN 目标)。
5. 全局默认值。

因此,设置了自己的引导加载程序集的客户端,即使其配置指定了另一个,也仍使用自己的;而组的配置只对既没有该值、也没有自己配置的客户端起作用。关闭了公开镜像的客户端,无论配置如何设置都保持关闭;显示公开镜像的客户端则遵循配置。

"boot from SAN by default" 标志是个例外:只要客户端、它的配置、组的配置或组中任何一方启用了它,它就处于启用状态。

## 首次引导动作

首次引导动作是为新机器准备的。引导过 Sidero Omni 或某个集群的[节点镜像](kubernetes.md)的机器永远不会自行获得首次引导动作,即使您已在那里将它移除。

**安装镜像。** 带有此配置的客户端第一次从网络引导时,无需任何人选择即安装配置中的镜像。这只进行一次。安装程序一旦取走其设置,这次安装就视为已使用,因此中途失败或从未回报结果的机器会从自己的磁盘引导,而不会再次被清除。要重新安装,请在 **Clients** 中勾选该机器并点击 **安装**。

使用安装设置时,机器会在开始前显示一个十秒钟的提示,并提供跳过的办法。使用您自己的自动安装文件时,在安装程序取走该文件之前,该镜像是默认菜单项。待执行的下次引导动作优先于该默认项。

> **引导网络上的任何人都可以请求安装。** 机器只能通过它自己上报的信息来识别,而同一网络上的程序可以上报同样的内容。启用首次引导安装后,任何匹配该客户端、组或注册规则的设备都会拿到安装设置,包括账户、密码哈希、SSH 密钥,以及您的命令或应答文件中的任何机密。现场没有人输入镜像密码,所以不会要求输入。请将引导网络与其他机器隔离,为这类安装使用专门的账户,并在事后更改或删除临时机密。如果只想把设置交给您选定的机器,请不要启用首次引导动作,而是为每台机器点击 **安装**。

**部署磁盘镜像。** 带有此配置的客户端第一次请求菜单时,Bootimus 会排入一个任务,用 Clonezilla 将所选的[磁盘镜像](disk-imaging.md)部署到客户端的第一块磁盘,并直接引导进入该任务。每个客户端和镜像的组合只排队一次;如果您改变主意,可以在 **Disk Images** 中取消。磁盘镜像功能必须已就绪(已启用 NFS 且已下载 Clonezilla 工具),否则会记录这次尝试并提供普通菜单。

## 创建与分配配置

1. 打开 **Clients** → **Deployment Profiles**,点击 **Add Deployment Profile**。
2. 选择您需要的镜像、安装方式、SAN 目标、引导加载程序集和首次引导动作;希望仍由客户端或组自行决定的项目留空即可。
3. 分配配置:编辑客户端,在 **Deployment Profile** 下选择该配置;或者编辑客户端组,让每个成员都继承它。

拥有自己配置的客户端会在客户端列表中以徽章显示。**复制** 会基于现有配置新建一个配置,并保留其中已保存的密码。删除配置会将它从所有使用它的客户端和组中清除,并取消正在等待它的安装。

## 生效设置

由于一个值可能来自多个地方,客户端编辑器会显示一个 **Effective settings** 区块,列出该机器实际生效的内容以及每个值的来源:客户端自身、它的配置、组的配置、组或默认值。同样的信息也可以通过 `GET /api/clients/effective?mac=<MAC>` 获取,菜单预览也会报告应用了哪个配置。

## 示例

**零接触安装 Ubuntu。** 创建一个包含 Ubuntu 镜像和安装设置、首次引导动作设为安装的配置,并分配给一个客户端组。加入该组的新机器会在下次 PXE 引导时自行安装,之后从自己的磁盘引导。

**不同机器使用不同账户。** 为每类机器创建一个配置,例如包含您团队 SSH 密钥的 `web-servers`,以及带共享学生账户的 `classroom`。将镜像留空,即可在每次点击 **安装** 时选择操作系统。

**实验室 iSCSI 引导。** 创建一个配置,指定实验室的 SAN 目标并勾选 "boot from SAN by default",然后分配给实验室的客户端组。这样每台实验室机器在菜单超时后都会进入其 iSCSI 磁盘,而菜单的其余部分仍可用于救援工作。

**部署黄金镜像。** 用 **Capture Disk** 捕获一台参考机器,然后创建一个首次引导动作为部署该磁盘镜像的配置。当某个客户端需要重装时,把该配置分配给它;部署任务会在它下次请求菜单时排队,并出现在 **Disk Images** 下。

## 通过 API

```bash
# 创建配置
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-ubuntu","image_filename":"ubuntu-24.04-live-server-amd64.iso","auto_install_file":"ubuntu/lab.yaml","first_boot_action":"install"}' \
  http://localhost:8081/api/deployment-profiles

# 创建带安装设置的配置
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"web-servers","setup":{"system":"linux","language":"en_GB","keyboard":"gb","timezone":"Europe/London","packages":["htop"],"accounts":[{"username":"ops","admin":true,"ssh_keys":["ssh-ed25519 AAAA..."]}]}}' \
  http://localhost:8081/api/deployment-profiles

# 清除两台机器并立即安装
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"clients":["aa:bb:cc:dd:ee:ff","aa:bb:cc:dd:ee:00"],"profile_id":2,"image_filename":"debian-13.iso","start":"now"}' \
  http://localhost:8081/api/installs/order

# 将配置分配给客户端
curl -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"profile_id":1}' "http://localhost:8081/api/clients?mac=aa:bb:cc:dd:ee:ff"

# 查看该客户端实际生效的设置以及每个值的来源
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/effective?mac=aa:bb:cc:dd:ee:ff"
```

客户端组以同样的方式通过 `PUT /api/client-groups/update?id=<id>` 接受 `profile_id`。

## 自动注册规则

部署配置决定客户端得到什么;注册规则决定哪些客户端得到哪个配置,全程无需任何人操作管理界面。规则依据 Bootimus 从机器第一次 PXE 引导起就掌握的信息进行匹配:MAC 地址、iPXE 上报的硬件清单(制造商、产品、序列号、UUID)以及引导所用的固件。按优先级顺序,第一条匹配的规则会把客户端放入某个客户端组和部署配置,还可以将其标记为静态客户端并为它命名。

规则在客户端被发现时运行,并且在客户端尚未注册期间,每次收到硬件清单上报时都会再次运行。由于硬件清单先于同一次引导的菜单请求到达,全新的机器在第一次引导时就能拿到它的配置,以及随之而来的首次引导动作。

### 规则会改动什么

规则只作用于还没有人管理过的发现客户端:非静态、没有组、没有配置、之前也没有匹配过规则的客户端。在此范围内,每项设置只在客户端该项为空时才应用:即使规则带有名称模式,现有名称也会保留。客户端一旦完成注册就不会再被评估,因此之后的手动更改会一直保留。禁用或删除规则不会撤销它已经完成的注册。

### 条件

| 条件 | 匹配情形 |
|-----------|--------------|
| MAC 前缀 | 客户端 MAC 以该前缀开头;冒号、短横线和大小写会被忽略,因此 `aa:bb:cc`、`AA-BB-CC` 和 `aabbcc` 等价 |
| 制造商包含 | 硬件清单中的制造商包含该文本,不区分大小写 |
| 产品包含 | 硬件清单中的产品名称包含该文本,不区分大小写 |
| 序列号匹配 | 序列号匹配该 Go 正则表达式 |
| UUID 前缀 | SMBIOS UUID 以该前缀开头 |
| 固件 | `bios`、`uefi` 或 `arm64`,取自 iPXE 上报的平台和架构 |

所有已填写的条件必须全部满足。没有任何条件的规则会被拒绝。

### 名称模式

名称模式应用于未命名的客户端,可以使用 `{{MAC}}`、`{{MAC_SUFFIX}}`(最后六位十六进制数字)、`{{SERIAL}}`、`{{PRODUCT}}`、`{{MANUFACTURER}}` 和 `{{HOSTNAME_SAFE}}`;后者是序列号(没有序列号时为 MAC 后缀)经处理后只保留小写字母、数字和短横线的形式,因此可以兼作主机名。来自机器的值在使用前会先清理:字母、数字、空格和 `. _ + -` 以外的字符都会被替换,每个值最多保留 64 个字符。

### 试运行规则

规则编辑器会在您输入时显示这些条件能匹配多少个现有客户端以及它们将获得的名称,并标出其中已被管理的客户端。**Apply to existing clients** 会对尚未被任何方式归置的发现客户端运行所有已启用的规则,例如在把规则导入一个已经积压了大量未知机器的安装环境之后。每次匹配都会记录日志、计入该规则,并在启用了 `client.auto_enrolled` webhook 事件时发送该事件。

### 通过 API

```bash
# 创建规则:UEFI 的 Dell 机器归入实验室组和配置,设为静态客户端,并以序列号命名
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-dell","priority":10,"enabled":true,"manufacturer_contains":"Dell","firmware":"uefi","client_group_id":1,"profile_id":1,"make_static":true,"name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules

# 针对 Bootimus 已知的客户端试运行
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"manufacturer_contains":"Dell","firmware":"uefi","name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules/test

# 注册积压的未管理发现客户端
curl -X POST -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/enrolment-rules/apply
```
