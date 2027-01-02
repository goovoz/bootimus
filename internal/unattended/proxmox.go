package unattended

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"bootimus/internal/models"
)

const (
	ProxmoxModeFile   = "auto-installer-mode.toml"
	ProxmoxStartParam = "proxmox-start-auto-installer"

	privateDomain = "internal"
	byID          = "/dev/disk/by-id/"
)

const proxmoxPrepare = `if grep -qs initramfs_options /etc/default/grub.d/installer.cfg; then
	sed -i 's/ vmlinuz\b//; s/ initrd=initrd\b//; s/ initramfs_options=size=90%//' /etc/default/grub.d/installer.cfg && update-grub
fi
command -v sudo >/dev/null || apt-get install -y sudo || { apt-get update; apt-get install -y sudo; } || echo "sudo could not be installed"
add_manager() {
	if command -v pveum >/dev/null; then
		pveum user add "$1@pam" && pveum acl modify / --users "$1@pam" --roles Administrator || stop "$1 could not be made an administrator of Proxmox"
	elif command -v proxmox-backup-manager >/dev/null; then
		proxmox-backup-manager user create "$1@pam" && proxmox-backup-manager acl update / Admin --auth-id "$1@pam" || stop "$1 could not be made an administrator of Proxmox"
	fi
}
`

var proxmoxKeyboards = map[string]string{
	"gb": "en-gb", "us": "en-us", "be": "fr-be", "br": "pt-br", "ch": "de-ch", "dk": "dk", "nl": "nl", "fi": "fi", "fr": "fr", "de": "de",
	"hu": "hu", "it": "it", "jp": "jp", "no": "no", "pl": "pl", "pt": "pt", "es": "es", "se": "se", "tr": "tr",
}

func ProxmoxMode(answerURL string) []byte {
	return []byte("mode = \"http\"\n\n[http]\nurl = " + tomlQuote(answerURL) + "\n")
}

func tomlQuote(value string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range value {
		switch {
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&out, `\u%04X`, r)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String()
}

func (m Machine) proxmoxDisk() (string, error) {
	choice, disk := m.disk()
	switch {
	case choice == models.InstallDiskOnly:
		return "", errors.New("the Proxmox installer cannot stop when a machine has several disks; choose the first disk, or name the disk")
	case choice == models.InstallDiskFirst:
		return "filter-match = \"any\"\nfilter.ID_BUS = \"[as]*\"\nfilter.DEVNAME = \"/dev/[!s]*\"\n", nil
	case strings.HasPrefix(disk, byID):
		return "filter.DEVLINKS = " + tomlQuote("*"+disk+"*") + "\n", nil
	case strings.Count(disk, "/") == 2:
		return "disk-list = [" + tomlQuote(disk) + "]\n", nil
	}
	return "", errors.New("the Proxmox installer needs a disk name such as /dev/sda, /dev/nvme0n1 or /dev/disk/by-id/...")
}

func proxmoxAnswer(m Machine) (string, error) {
	if m.Mirror != nil {
		return "", errors.New("a package mirror cannot be used to install Proxmox; choose none")
	}
	keyboard, ok := proxmoxKeyboards[m.Setup.Keyboard]
	if !ok {
		return "", fmt.Errorf("the Proxmox installer has no %s keyboard; choose another one, such as us", m.Setup.Keyboard)
	}
	disk, err := m.proxmoxDisk()
	if err != nil {
		return "", err
	}
	password := ""
	keys := []string{}
	for _, account := range m.Setup.Accounts {
		if !account.Admin {
			continue
		}
		password = cmp.Or(password, account.PasswordHash)
		for _, key := range account.SSHKeys {
			keys = append(keys, tomlQuote(key))
		}
	}
	if password == "" {
		return "", errors.New("give an administrator a password; Proxmox also uses it for root")
	}
	_, country, _ := strings.Cut(strings.ToLower(m.Setup.Language), "_")
	return fmt.Sprintf(`[global]
keyboard = %s
country = %s
fqdn = %s
mailto = %s
timezone = %s
root-password-hashed = %s
root-ssh-keys = [%s]

[network]
source = "from-dhcp"

[disk-setup]
filesystem = "ext4"
%s
[first-boot]
source = "from-url"
ordering = "fully-up"
url = %s
`, tomlQuote(keyboard), tomlQuote(country), tomlQuote(m.Hostname+"."+privateDomain), tomlQuote("root@"+m.Hostname+"."+privateDomain), tomlQuote(m.Setup.Timezone),
		tomlQuote(password), strings.Join(keys, ", "), disk, tomlQuote(m.DocumentURL+DocumentFinish)), nil
}

func (m Machine) firstBootScript() string {
	return "#!/bin/sh\n" + m.reporter() + `umask 077
rm -f /root/bootimus-result
` + embed(DocumentFinal, m.finalScript()) + `
/bin/sh /tmp/bootimus-` + DocumentFinal + `
code=$?
result=$(cat /root/bootimus-result 2>/dev/null)
rm -f /tmp/bootimus-` + DocumentFinal + ` /root/bootimus-result
if [ "$code" -eq 0 ]; then
	report completed ""
else
	report failed "${result:-The system was installed, but setting it up afterwards failed}"
fi
exit 0
`
}
