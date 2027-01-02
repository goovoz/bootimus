# 支持 HTTPS 的自定义 iPXE

内置的引导加载程序保持不变。可选的构建脚本使用 iPXE 修订版 `39a440d082a65a5b8e11e734cd6caf0991b70771`,为 BIOS 和 UEFI 启用了 HTTPS、POST 参数和掩码密码表单。这是一条用于内嵌证书信任和获得较新 iPXE 修复的可选升级路径;使用兼容的官方签名加载程序时,密码保护并不以它为前提。

UEFI 的网络引导和 USB 引导都使用 `ipxe-legacy`。它保留固件驱动,而不接管 USB 控制器。原生 USB 网卡驱动不包含在内。部署前请测试您的网卡、键盘和下一级引导加载程序;针对已报告的键盘回归问题,实体机验证仍未完成。

## 构建与安装

构建之前先选定要信任的公共证书。建议使用稳定的 CA 证书,并让其私钥远离引导服务器。部署中的自签名服务器证书也可以使用,但更换它就需要重新构建加载程序。

```sh
CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-modern /path/to/ca.pem
```

该脚本需要 Bash、OpenSSL、`sha256sum` 以及 Docker 或 Podman。如果输出目录已存在,它会拒绝运行。它只内嵌公共证书及其信任指纹,绝不内嵌私钥。将输出复制到 `<data>/bootloaders/modern/` 之前,请先核对 `SHA256SUMS`。先为一台测试客户端选择 `modern`。USB 测试请使用其中的 `bootimus.usb`;管理界面内置下载的 USB 镜像仍是旧的加载程序。

该构建保留了用于大型镜像的 HTTP range 修复。它固定了 mtools 版本和 iPXE 修订版;不需要任何实验性的 TLS 或密码编码补丁。

## 证书更换

按照[部署指南](deployment.md)的说明配置 Bootimus 的管理 HTTPS 证书和私钥。证书必须涵盖引导客户端所使用的服务器地址。请将中间证书与叶子证书一起提供。内嵌受信任的根证书可避免依赖外部的证书下载服务。这遵循 [iPXE 的证书配置](https://ipxe.org/crypto)。

在同一受信任 CA 下续期叶子证书不需要新的加载程序。轮换 CA 时,请将新旧两份公共 CA 证书都传给构建脚本,分发这些加载程序,然后再更换服务器证书。迁移完成后,去掉旧 CA 重新构建。轮换固定使用的自签名证书时,采用同样的重叠过渡流程。切勿为了让旧加载程序继续工作而禁用证书校验或启用过时的服务器密码套件。

## Secure Boot 与适用范围

构建脚本的所有输出都未签名。对于自行管理签名密钥的部署,可以选择启用 iPXE 的受限 Secure Boot 构建目标:

```sh
IPXE_SECURE_BOOT=1 CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-secure /path/to/ca.pem
```

这会生成一个 `modern-secureboot` 集。请在容器之外用您部署环境的签名密钥对其中的 UEFI 可执行文件签名,然后按照固件文档规定的步骤登记公共签名证书。例如,使用 `sbsigntool`:

```sh
sbsign --key /path/to/signing.key --cert /path/to/signing.pem --output /tmp/bootimus-secure/bootimus-signed.efi /tmp/bootimus-secure/bootimus.efi
sbverify --cert /path/to/signing.pem /tmp/bootimus-secure/bootimus-signed.efi
```

按 `manifest.json` 中的文件名部署签名后的副本,并在签名后重新生成 `SHA256SUMS`。对独立的 EFI 文件签名并不会更新 `bootimus.usb` 内的副本;该 USB 镜像仍未签名。不要用对普通的非受限构建签名来代替。请在强制启用 Secure Boot 的情况下测试后续的 shim、引导加载程序和内核,包括确认未签名的可执行文件会被拒绝。参见 [iPXE 的 Secure Boot 指南](https://ipxe.org/secboot)。

请保持 `secureboot-official` 不变。自定义签名并不能带来 Microsoft 的信任。官方签名的 iPXE v2.0.0 在提交表单时,字面的 `+` 字符不经转义就发送。Bootimus 的密码功能拒绝 `+` 和 ASCII 空格以避免有歧义的匹配,并拒绝 `;`,因为 iPXE 不对它转义,而 Go 的表单解析器会拒绝它。因此,未经改动的签名加载程序可以配合受信任的 HTTPS 使用。固定使用的较新修订版修复了加号编码,但 Bootimus 在仍支持旧加载程序期间会保留该限制。实体机上的 UEFI 键盘兼容性仍未验证。

HTTPS 证书信任与 Secure Boot 签名信任是两回事。内嵌脚本仍然通过 DHCP 发现 Bootimus,并通过 TFTP/HTTP 获取引导脚本,因此此方案假定部署网络是可信的。它不对该引导过程做认证,也不保护镜像下载。无法完成密码认证的加载程序必须停在受保护的菜单或镜像处,而不是回退到未受保护的引导。
