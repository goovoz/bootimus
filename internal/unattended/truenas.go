package unattended

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"bootimus/internal/models"
)

const (
	TrueNASAdmin       = "truenas_admin"
	minTrueNASPassword = 6
)

var notInShellURL = regexp.MustCompile(`[^A-Za-z0-9/:._~?=%-]`)

//go:embed truenas_install.py
var trueNASInstaller string

func (f *Form) applyTrueNAS(setup, previous *models.InstallSetup, vault *Vault) error {
	setup.Layout, setup.Language, setup.Keyboard, setup.Timezone, setup.Commands = "", "", "", "", ""
	if len(f.Accounts) != 1 {
		return errors.New("TrueNAS is installed with one account; add the others in TrueNAS afterwards")
	}
	form := f.Accounts[0]
	account := models.InstallAccount{Username: TrueNASAdmin, Admin: true}
	if name := strings.TrimSpace(form.Username); name != "" && name != TrueNASAdmin {
		return fmt.Errorf("the first account of TrueNAS is always called %s", TrueNASAdmin)
	}
	form.Username = TrueNASAdmin
	if form.Password != "" && len(form.Password) < minTrueNASPassword {
		return fmt.Errorf("TrueNAS needs a password of at least %d characters", minTrueNASPassword)
	}
	if err := form.applyPassword(&account, setup.System, previous, vault); err != nil {
		return err
	}
	if !account.HasPassword() && !account.PasswordMissing {
		return fmt.Errorf("enter a password for %s", TrueNASAdmin)
	}
	setup.Accounts = []models.InstallAccount{account}
	return nil
}

func trueNASAnswer(m Machine) (string, error) {
	password := "********"
	if !m.Masked {
		opened, err := m.Vault.Open(m.Setup.Accounts[0].SealedPassword)
		if err != nil {
			return "", fmt.Errorf("the password for %s cannot be read on this server; enter it again", TrueNASAdmin)
		}
		password = opened
	}
	login, err := json.Marshal(map[string]string{"username": TrueNASAdmin, "password": password})
	if err != nil {
		return "", err
	}
	return "#!/bin/sh\n" + m.reporter() + `umask 077
give_up() {
	echo "Bootimus: $1"
	report failed "$1"
	systemctl start --no-block getty@tty1.service
	exit 0
}
mountpoint -q /cdrom || { mkdir -p /cdrom && mount --bind /run/live/medium /cdrom; } || give_up "Nothing was erased. The TrueNAS files were not found"
` + embed(DocumentDisk, m.diskScript()) + `
sh /tmp/bootimus-` + DocumentDisk + ` || { systemctl start --no-block getty@tty1.service; exit 0; }
` + embed("login.json", string(login)+"\n") + `
` + embed("install.py", trueNASInstaller) + `
systemctl start truenas-installer.service
python3 -I /tmp/bootimus-install.py "$(cat /tmp/bootimus-disk)" /tmp/bootimus-login.json /tmp/bootimus-result
[ -f /tmp/bootimus-result ] || echo "The TrueNAS installer stopped with an error" >/tmp/bootimus-result
rm -f /tmp/bootimus-login.json
result=$(cat /tmp/bootimus-result)
[ "$result" = installed ] || give_up "$result"
report completed ""
systemctl reboot
`, nil
}

func TrueNASParam(answerURL string) string {
	answerURL = notInShellURL.ReplaceAllStringFunc(answerURL, func(c string) string { return fmt.Sprintf("%%%02X", c[0]) })
	command := "/bin/sh -c 'curl -fsS --retry 30 --retry-delay 2 --retry-all-errors " + answerURL + "|sh'"
	return `systemd.run="` + strings.ReplaceAll(command, "%", "%%") + `" systemd.run_success_action=none systemd.run_failure_action=none`
}
