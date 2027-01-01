//go:build !preview

package labgate

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/user"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	settings   = "/etc/labgate/settings"
	socketDir  = "/run/labgate"
	socketPath = socketDir + "/enroll.sock"
	forced     = "labgate signup"
)

var errConfig = errors.New("invalid LabGate settings or local identities")

type config struct {
	server            netip.Addr
	network           netip.Prefix
	uid, gid, members int
}

func addresses(host, cidr string) (config, error) {
	ip, e := netip.ParseAddr(host)
	netw, err := netip.ParsePrefix(cidr)
	if e != nil || err != nil || !ip.Is4() || !ip.IsPrivate() || !netw.Addr().Is4() || !netw.Addr().IsPrivate() || netw.Masked() != netw {
		return config{}, errConfig
	}
	for _, s := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		p := netip.MustParsePrefix(s)
		if p.Contains(netw.Addr()) && netw.Bits() >= p.Bits() {
			return config{server: ip, network: netw}, nil
		}
	}
	return config{}, errConfig
}

// Append at EOF on a clean host. Validate the effective configuration before
// enabling the locked gate. A second source/destination check runs in signup.
func (cfg config) rules() string {
	return fmt.Sprintf(`# BEGIN LabGate
Match User labjoin Address *,!%[1]s
    DenyUsers labjoin
Match User labjoin LocalAddress *,!%[2]s
    DenyUsers labjoin
Match User labjoin
    AuthenticationMethods password
    PasswordAuthentication yes
    PubkeyAuthentication no
    KbdInteractiveAuthentication no
    PermitEmptyPasswords no
    PermitTTY yes
    PermitUserRC no
    DisableForwarding yes
    PermitTunnel no
    MaxSessions 1
    ForceCommand labgate signup
Match Group labmembers Address *,!%[1]s
    DenyGroups labmembers
Match Group labmembers LocalAddress *,!%[2]s
    DenyGroups labmembers
Match Group labmembers
    PasswordAuthentication yes
    PermitEmptyPasswords no
Match all
# END LabGate
`, cfg.network, cfg.server)
}

func trusted(path string, dir bool) bool {
	var st unix.Stat_t
	mode := uint32(unix.S_IFREG)
	if dir {
		mode = unix.S_IFDIR
	}
	return unix.Lstat(path, &st) == nil && st.Mode&unix.S_IFMT == mode && st.Uid == 0 && st.Mode&0022 == 0
}

func loadConfig() (config, error) {
	if !trusted("/etc/labgate", true) || !trusted(settings, false) {
		return config{}, errConfig
	}
	data, err := os.ReadFile(settings)
	f := strings.Fields(string(data))
	if err != nil || len(data) > 512 || len(f) != 5 {
		return config{}, errConfig
	}
	cfg, err := addresses(f[0], f[1])
	if err != nil {
		return config{}, err
	}
	for i, v := range []*int{&cfg.uid, &cfg.gid, &cfg.members} {
		*v, err = strconv.Atoi(f[2+i])
		if err != nil || *v <= 0 || *v >= 65534 {
			return config{}, errConfig
		}
	}
	if cfg.gid == cfg.members || !cfg.matches() {
		return config{}, errConfig
	}
	return cfg, nil
}

func (cfg config) matches() bool {
	u, e := user.Lookup(gate)
	g, e2 := user.LookupGroup(gate)
	members, e3 := user.LookupGroup(group)
	if e != nil || e2 != nil || e3 != nil || u.Uid != strconv.Itoa(cfg.uid) || u.Gid != strconv.Itoa(cfg.gid) || g.Gid != u.Gid || members.Gid != strconv.Itoa(cfg.members) {
		return false
	}
	ids, err := u.GroupIds()
	return err == nil && len(ids) == 1 && ids[0] == u.Gid
}

func (cfg config) permits(connection string) bool {
	s := strings.Fields(connection)
	if len(s) != 4 || s[2] != cfg.server.String() || s[3] != "22" {
		return false
	}
	ip, err := netip.ParseAddr(s[0])
	return err == nil && cfg.network.Contains(ip)
}

func Run() {
	args := os.Args[1:]
	if len(args) == 3 && args[0] == "plan" {
		cfg, e := addresses(args[1], args[2])
		if e != nil {
			fmt.Fprintln(os.Stderr, "Use a private IPv4 server and canonical private client CIDR.")
			os.Exit(64)
		}
		fmt.Print(cfg.rules())
		return
	}
	if len(args) == 1 {
		switch args[0] {
		case "version":
			fmt.Println("LabGate", version)
			return
		case "demo":
			if !runDemo() {
				os.Exit(1)
			}
			return
		case "service":
			cfg, e := loadConfig()
			if os.Geteuid() != 0 || e != nil || serveLinux(cfg) != nil {
				fmt.Fprintln(os.Stderr, "Check LabGate service identity, settings and runtime directory.")
				os.Exit(2)
			}
			return
		}
	}
	// This binary is also labjoin's login shell. Only the fixed sshd
	// ForceCommand invocation is accepted, never a general shell command.
	if len(args) == 2 && args[0] == "-c" && args[1] == forced {
		cfg, e := loadConfig()
		if e != nil || os.Getuid() != cfg.uid || os.Geteuid() != cfg.uid || os.Getgid() != cfg.gid || os.Getenv("SSH_ORIGINAL_COMMAND") != "" || os.Getenv("SSH_TTY") == "" || !cfg.permits(os.Getenv("SSH_CONNECTION")) || unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0) != nil {
			fmt.Fprintln(os.Stderr, "Registration requires an approved interactive SSH session.")
			os.Exit(3)
		}
		time.AfterFunc(4*time.Minute, func() { os.Exit(1) })
		if !runForm(cfg.server.String(), submit, false) {
			os.Exit(5)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "LabGate | demo · version · plan SERVER CLIENT_CIDR · service")
	os.Exit(64)
}
