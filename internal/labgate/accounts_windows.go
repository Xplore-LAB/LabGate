//go:build !preview

package labgate

import (
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var netapi = windows.NewLazySystemDLL("netapi32.dll")
var userAdd = netapi.NewProc("NetUserAdd")
var setInfo = netapi.NewProc("NetUserSetInfo")
var delUser = netapi.NewProc("NetUserDel")
var addMembers = netapi.NewProc("NetLocalGroupAddMembers")

type userInfo1 struct {
	Name, Password *uint16
	Age, Privilege uint32
	Home, Comment  *uint16
	Flags          uint32
	Script         *uint16
}

func join(name string, sid *windows.SID) bool {
	g, e := windows.UTF16PtrFromString(name)
	if e != nil {
		return false
	}
	rc, _, _ := addMembers.Call(0, uintptr(unsafe.Pointer(g)), 0, uintptr(unsafe.Pointer(&sid)), 1)
	runtime.KeepAlive(sid)
	return rc == 0 || rc == 1378
}
func addUser(r Request, cfg config) Response {
	// No command processor. Only a new, initially disabled USER_PRIV_USER can be provisioned.
	if msg := validate(r); msg != "" {
		return failure(msg)
	}
	exists := failure("用户名已被占用，请换一个用户名。")
	bad := failure("开户失败，请联系工作站管理员。")
	if !cfg.matches() {
		return bad
	}
	if _, e := os.Lstat(filepath.Join("C:\\Users", r.User)); !os.IsNotExist(e) {
		return exists
	}
	machine, e := os.Hostname()
	if e != nil {
		return bad
	}
	users, e := windows.CreateWellKnownSid(windows.WinBuiltinUsersSid)
	if e != nil {
		return bad
	}
	ordinary, _, _, e := users.LookupAccount("")
	if e != nil {
		return bad
	}
	u, _ := windows.UTF16PtrFromString(r.User)
	pass, e := windows.UTF16FromString(r.Password)
	if e != nil {
		return bad
	}
	defer clear(pass)
	const normal uint32 = 0x200 | 1
	info := userInfo1{Name: u, Password: &pass[0], Privilege: 1, Comment: windows.StringToUTF16Ptr("LabGate enrollment"), Flags: normal | 2}
	rc, _, _ := userAdd.Call(0, 1, uintptr(unsafe.Pointer(&info)), 0)
	runtime.KeepAlive(info)
	switch rc {
	case 0:
	case 2224, 2223, 1316, 1379:
		return exists
	case 2245, 2246, 1325:
		return failure("密码未通过 Windows 本机策略检查，请换一个密码。")
	default:
		return bad
	}
	committed := false
	defer func() {
		if !committed {
			delUser.Call(0, uintptr(unsafe.Pointer(u)))
		}
		runtime.KeepAlive(u)
	}()
	sid, _, kind, e := windows.LookupSID("", machine+"\\"+r.User)
	if e != nil || kind != windows.SidTypeUser {
		return bad
	}
	full, _ := windows.UTF16PtrFromString(r.Name)
	rc, _, _ = setInfo.Call(0, uintptr(unsafe.Pointer(u)), 1011, uintptr(unsafe.Pointer(&full)), 0)
	runtime.KeepAlive(full)
	if rc != 0 || !join(ordinary, sid) || !join(group, sid) {
		return bad
	}
	if !cfg.matches() {
		return bad
	}
	flags := normal
	rc, _, _ = setInfo.Call(0, uintptr(unsafe.Pointer(u)), 1008, uintptr(unsafe.Pointer(&flags)), 0)
	if rc != 0 {
		return bad
	}
	committed = true
	return Response{true, "账户已创建"}
}
