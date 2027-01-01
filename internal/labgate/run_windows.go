//go:build !preview

package labgate

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

const (
	version = "0.1.0-preview.1"
	home    = "C:\\ProgramData\\LabGate"
	gate    = "labjoin"

	serviceName = "LabGateEnroll"
	channel     = "\\\\.\\pipe\\LabGate-enroll-v1"
)

type config struct {
	Server, GateSID, GroupSID string
}

func current() string {
	u, e := windows.GetCurrentProcessToken().GetTokenUser()
	if e != nil {
		return ""
	}
	return u.User.Sid.String()
}

func lookupLocal(name, expected string, kind uint32) bool {
	host, e := os.Hostname()
	if e != nil || expected == "" {
		return false
	}
	sid, _, k, e := windows.LookupSID("", host+"\\"+name)
	return e == nil && k == kind && sid.String() == expected
}

func (cfg config) matches() bool {
	return lookupLocal(gate, cfg.GateSID, windows.SidTypeUser) &&
		lookupLocal(group, cfg.GroupSID, windows.SidTypeAlias)
}

func loadConfig() (config, error) {
	var cfg config
	data, e := os.ReadFile(home + "\\settings.json")
	if e != nil || len(data) > 4096 || json.Unmarshal(data, &cfg) != nil {
		return config{}, errors.New("missing or invalid settings")
	}
	addr, e := netip.ParseAddr(cfg.Server)
	if e != nil || !addr.Is4() || !addr.IsPrivate() || !cfg.matches() {
		return config{}, errors.New("invalid server address or account bindings")
	}
	return cfg, nil
}

// Run dispatches the selected LabGate command.
func Run() {
	if len(os.Args) != 2 {
		fmt.Println("LabGate | demo · version · signup · service")
		return
	}
	switch os.Args[1] {
	case "version":
		fmt.Println("LabGate", version)
	case "demo":
		if !runDemo() {
			os.Exit(1)
		}
	case "service":
		if current() != "S-1-5-18" || svc.Run(serviceName, brokerService{}) != nil {
			os.Exit(2)
		}
	case "signup":
		cfg, e := loadConfig()
		if e != nil || current() != cfg.GateSID {
			os.Exit(3)
		}
		if os.Getenv("SSH_ORIGINAL_COMMAND") != "" {
			writeText("仅限注册，不能执行其他命令。\r\n")
			os.Exit(4)
		}
		time.AfterFunc(4*time.Minute, func() { os.Exit(1) })
		if !runForm(cfg.Server, submit, false) {
			os.Exit(5)
		}
	default:
		fmt.Fprintln(os.Stderr, "Unknown command. Try labgate demo.")
		os.Exit(64)
	}
}
