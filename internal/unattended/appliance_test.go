package unattended

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"bootimus/internal/autoinstall"
	"bootimus/internal/models"
)

func proxmoxMachine(t *testing.T) Machine {
	t.Helper()
	m := testMachine(t, autoinstall.DistroProxmox)
	form := linuxForm()
	form.DiskChoice, form.Accounts[0].Password, form.Commands = models.InstallDiskFirst, "root pa'ss", "echo '{{HOSTNAME}}'\n"
	m.Setup = mustSetup(t, form, m.Vault)
	return m
}

func TestProxmoxAnswer(t *testing.T) {
	m := proxmoxMachine(t)
	answer := document(t, m, DocumentAnswer)
	for _, want := range []string{
		`keyboard = "en-gb"`, `country = "gb"`, `fqdn = "web-01.internal"`, `timezone = "Europe/London"`, `filter.DEVNAME = "/dev/[!s]*"`,
		`root-password-hashed = "` + m.Setup.Accounts[0].PasswordHash + `"`, testKey, `url = "` + m.DocumentURL + DocumentFinish + `"`,
	} {
		if !strings.Contains(answer, want) {
			t.Errorf("the answer lacks %s:\n%s", want, answer)
		}
	}
	if strings.Contains(answer, "pa'ss") {
		t.Error("the answer holds a password as text")
	}
	checkShell(t, "sh", DocumentFinish, document(t, m, DocumentFinish))
	final := m.finalScript()
	checkShell(t, "sh", DocumentFinal, final)
	if !strings.Contains(final, "add_manager 'ops'") || strings.Contains(final, "add_manager 'student'") {
		t.Errorf("only administrators may manage Proxmox:\n%s", final)
	}
	if strings.Contains(final, "/etc/hostname") {
		t.Error("Proxmox sets its own hostname, and a cluster breaks when it changes")
	}
}

func TestProxmoxDisks(t *testing.T) {
	m := proxmoxMachine(t)
	for disk, want := range map[string]string{
		"/dev/nvme0n1":               `disk-list = ["/dev/nvme0n1"]`,
		"/dev/disk/by-id/ata-Disk_1": `filter.DEVLINKS = "*/dev/disk/by-id/ata-Disk_1*"`,
		"/dev/disk/by-path/pci-0":    "",
	} {
		m.Disk = disk
		answer, err := m.Document(DocumentAnswer)
		if (want == "") != (err != nil) || !strings.Contains(answer, want) {
			t.Errorf("%s: %v\n%s", disk, err, answer)
		}
	}
	m.Disk, m.Setup.DiskChoice = "", models.InstallDiskOnly
	if _, err := m.Document(DocumentAnswer); err == nil || !strings.Contains(err.Error(), "several disks") {
		t.Errorf("only one disk = %v", err)
	}
}

func TestProxmoxSaysWhatToFix(t *testing.T) {
	for want, change := range map[string]func(*Machine){
		"password": func(m *Machine) { m.Setup.Accounts[0].PasswordHash = "" },
		"keyboard": func(m *Machine) { m.Setup.Keyboard = "gr" },
		"mirror":   func(m *Machine) { m.Mirror = &models.PackageMirror{Name: "debian"} },
	} {
		m := proxmoxMachine(t)
		change(&m)
		if _, err := m.Document(DocumentAnswer); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestProxmoxMode(t *testing.T) {
	if got := string(ProxmoxMode(`http://10.0.0.1:8080/a"b`)); got != "mode = \"http\"\n\n[http]\nurl = \"http://10.0.0.1:8080/a\\\"b\"\n" {
		t.Errorf("mode file:\n%s", got)
	}
}

func trueNASForm() Form {
	return Form{System: models.InstallSystemTrueNAS, Accounts: []AccountForm{{Password: `se"cret'1`}}}
}

func TestTrueNASSetup(t *testing.T) {
	vault := NewVault(t.TempDir())
	setup := mustSetup(t, trueNASForm(), vault)
	saved, _ := json.Marshal(setup)
	shown, _ := json.Marshal(FormOf(setup))
	if strings.Contains(string(saved)+string(shown), "cret") || len(setup.Accounts) != 1 || setup.Accounts[0].Username != TrueNASAdmin {
		t.Fatalf("setup = %s", saved)
	}
	form := trueNASForm()
	form.Accounts[0].Password, form.Accounts[0].HasPassword = "", true
	if again, err := form.Setup(setup, vault); err != nil || again.Accounts[0].SealedPassword != setup.Accounts[0].SealedPassword {
		t.Errorf("a saved password is not kept: %v", err)
	}
	for want, change := range map[string]func(*Form){
		"at least 6":   func(f *Form) { f.Accounts[0].Password = "short" },
		"enter a pass": func(f *Form) { f.Accounts[0].Password = "" },
		TrueNASAdmin:   func(f *Form) { f.Accounts[0].Username = "ops" },
		"one account":  func(f *Form) { f.Accounts = append(f.Accounts, AccountForm{Username: "b", Password: "secret1"}) },
	} {
		form := trueNASForm()
		change(&form)
		if _, err := form.Setup(nil, vault); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestTrueNASAnswer(t *testing.T) {
	m := testMachine(t, autoinstall.DistroTrueNAS)
	m.Setup = mustSetup(t, trueNASForm(), m.Vault)
	script := document(t, m, DocumentAnswer)
	checkShell(t, "sh", "TrueNAS answer", script)
	for _, want := range []string{"more than one disk", `"password":"se\"cret'1"`, "truenas-installer.service"} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %s", want)
		}
	}
	m.Masked = true
	if strings.Contains(document(t, m, DocumentAnswer), "cret'1") {
		t.Error("the preview shows the password")
	}
}

func TestTrueNASParam(t *testing.T) {
	param := TrueNASParam("http://10.0.0.1:8080/autoinstall/True%20NAS$(x)'.iso?mac=aa:bb")
	if want := "http://10.0.0.1:8080/autoinstall/True%%20NAS%%24%%28x%%29%%27.iso?mac=aa:bb|sh'\""; !strings.Contains(param, want) {
		t.Errorf("parameter = %s", param)
	}
}

func TestTrueNASInstallerCalls(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not installed")
	}
	for name, tc := range map[string]struct {
		disks   string
		failure string
		want    string
		calls   []string
	}{
		"installs":         {`[{"name":"sda","zfs_members":[]},{"name":"sdb","zfs_members":[{"pool":"tank"}]}]`, "", "installed", []string{"list_disks", "system_info", "install"}},
		"reports failures": {`[{"name":"sda"}]`, "Command sgdisk\\n failed", "Command sgdisk failed", []string{"list_disks", "system_info", "install"}},
		"unknown disk":     {`[{"name":"sdb"}]`, "", "Nothing was erased. TrueNAS cannot be installed on sda", []string{"list_disks"}},
		"second system":    {`[{"name":"sda"},{"name":"sdb","zfs_members":[{"pool":"boot-pool"}]}]`, "", "Nothing was erased. Another TrueNAS system is on sdb, so remove or erase it first", []string{"list_disks"}},
	} {
		t.Run(name, func(t *testing.T) {
			fake := startFakeInstaller(t, tc.disks, tc.failure)
			dir := t.TempDir()
			login, result, script := filepath.Join(dir, "login"), filepath.Join(dir, "result"), filepath.Join(dir, "install.py")
			for path, content := range map[string]string{login: `{"username":"truenas_admin","password":"secret1"}`, script: strings.Replace(trueNASInstaller, "port=8080", "port="+strconv.Itoa(fake.port), 1)} {
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			out, err := exec.Command(python, "-I", script, "/dev/sda", login, result).CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if got, _ := os.ReadFile(result); string(got) != tc.want {
				t.Errorf("result = %q, want %q", got, tc.want)
			}
			fake.listener.Close()
			if calls := <-fake.calls; !slices.Equal(calls, tc.calls) {
				t.Errorf("calls = %v", calls)
			}
			if name == "installs" && (!strings.Contains(string(out), "[50%] Copying") || !strings.Contains(fake.install, `"set_pmbr": false`) || !strings.Contains(fake.install, `"disks": ["sda"]`)) {
				t.Errorf("install = %s\n%s", fake.install, out)
			}
		})
	}
}

type fakeInstaller struct {
	listener net.Listener
	port     int
	calls    chan []string
	install  string
}

func startFakeInstaller(t *testing.T, disks, failure string) *fakeInstaller {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	fake := &fakeInstaller{listener: listener, port: listener.Addr().(*net.TCPAddr).Port, calls: make(chan []string, 1)}
	go func() {
		var calls []string
		defer func() { fake.calls <- calls }()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		request, err := http.ReadRequest(reader)
		if err != nil {
			return
		}
		sum := sha1.Sum([]byte(request.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
		for {
			text, err := readClientFrame(reader)
			if err != nil {
				return
			}
			var call struct {
				ID     int    `json:"id"`
				Method string `json:"method"`
			}
			if json.Unmarshal(text, &call) != nil {
				return
			}
			calls = append(calls, call.Method)
			result := disks + strings.Repeat(" ", 70000)
			switch call.Method {
			case "system_info":
				result = `{"efi":true}`
			case "install":
				fake.install, result = string(text), "null"
				writeServerFrame(conn, `{"jsonrpc":"2.0","method":"installation_progress","params":[{"progress":0.5,"message":"Copying"}]}`)
			}
			if call.Method == "install" && failure != "" {
				writeServerFrame(conn, fmt.Sprintf(`{"id":%d,"error":{"message":"%s"}}`, call.ID, failure))
				continue
			}
			writeServerFrame(conn, fmt.Sprintf(`{"id":%d,"result":%s}`, call.ID, result))
		}
	}()
	return fake
}

func readClientFrame(reader io.Reader) ([]byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(reader, head); err != nil {
		return nil, err
	}
	size := int(head[1] & 0x7f)
	if size == 126 {
		if _, err := io.ReadFull(reader, head); err != nil {
			return nil, err
		}
		size = int(binary.BigEndian.Uint16(head))
	}
	body := make([]byte, 4+size)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	for i := range size {
		body[4+i] ^= body[i%4]
	}
	return body[4:], nil
}

func writeServerFrame(conn io.Writer, text string) {
	head := []byte{0x81, byte(len(text))}
	switch {
	case len(text) > 65535:
		head = binary.BigEndian.AppendUint64([]byte{0x81, 127}, uint64(len(text)))
	case len(text) > 125:
		head = binary.BigEndian.AppendUint16([]byte{0x81, 126}, uint16(len(text)))
	}
	conn.Write(append(head, text...))
}
