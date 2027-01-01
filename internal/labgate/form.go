package labgate

import "strings"

type style struct {
	badge, mint, sky, amber, muted, track, bright, reset string
}

func palette(on bool) style {
	if !on {
		return style{}
	}
	return style{
		badge: "\x1b[1;38;2;11;31;45;48;2;96;228;208m",
		mint:  "\x1b[38;2;96;228;208m", sky: "\x1b[38;2;127;192;255m",
		amber: "\x1b[38;2;255;199;107m", muted: "\x1b[38;2;151;172;196m",
		track: "\x1b[38;2;68;89;115m", bright: "\x1b[1m", reset: "\x1b[0m",
	}
}

func renderForm(ask func(string, bool) string, show func(string), send func(input) result, width int, color bool, server string, demo bool) bool {
	c := palette(color)
	cols := min(66, max(18, width-2))
	compact := cols < 56
	line := func(v string) { show(v + "\r\n") }
	rule := func() { line(c.track + strings.Repeat("─", cols) + c.reset) }
	step := func(num, title string) {
		line(c.sky + c.bright + " " + num + c.reset + c.bright + "  " + title + c.reset)
	}
	rail := c.track + "  │  " + c.reset
	tip := func(v string) { line(rail + c.muted + v + c.reset) }
	warn := func(v string) { line(c.amber + "  !  " + v + c.reset) }
	field := func(label string, hidden bool) string {
		return ask(rail+label+c.mint+"  ›  "+c.reset, hidden)
	}
	cancel := func() bool { line(c.muted + "  已取消注册。" + c.reset); return false }
	banner := c.badge + " LABGATE " + c.reset
	if compact {
		line(banner + c.bright + "  个人账户注册" + c.reset)
	} else {
		line(banner + c.bright + "  实验室工作站" + c.reset + strings.Repeat(" ", cols-35) + c.mint + "个人账户注册" + c.reset)
	}
	rule()
	if demo && cols >= 44 {
		line(c.muted + "  Enter 确认     Ctrl+C 取消     本地演示" + c.reset)
	} else if cols >= 44 {
		line(c.muted + "  Enter 确认     Ctrl+C 取消     限时 4 分钟" + c.reset)
	} else {
		line(" Enter 确认   Ctrl+C 取消")
	}
	for i := 0; i < 3; i++ {
		line("")
		step("01", "账户信息")
		name := field("真实姓名", false)
		if name == "" {
			return cancel()
		}
		user := field("用户名  ", false)
		if user == "" {
			return cancel()
		}
		if msg := validateIdentity(Request{Name: name, User: user}); msg != "" {
			warn(msg)
			continue
		}
		line("")
		step("02", "设置密码")
		if compact {
			tip(passwordHint())
			tip("输入时不显示字符")
		} else {
			tip(passwordHint() + "，输入时不显示字符。")
		}
		for j := 0; j < 3; j++ {
			pw := field("个人密码", true)
			if pw == "" {
				return cancel()
			}
			if msg := passwordRule(pw); msg != "" {
				warn(msg)
				continue
			}
			confirm := field("确认密码", true)
			if confirm == "" {
				return cancel()
			}
			if pw != confirm {
				warn("两次密码不一致，请重新输入。")
				continue
			}
			r := send(input{Name: name, User: user, Password: pw})
			if !r.OK {
				warn(r.Message)
				if strings.HasPrefix(r.Message, "密码") {
					continue
				}
				if strings.Contains(r.Message, "用户名") {
					break
				}
				return false
			}
			line("")
			rule()
			if demo {
				line(c.badge + " DEMO " + c.reset + " 模拟完成，未创建任何账号。")
				line(" 示例命令仅供参考。")
			} else {
				line(c.badge + " OK " + c.reset + c.bright + " 注册成功" + c.reset + c.muted + "   本次连接将自动关闭" + c.reset)
				if compact {
					line(" 请用刚设置的密码登录")
				} else {
					line(c.muted + " 请在自己的终端运行以下命令，输入刚设置的密码。" + c.reset)
				}
				line("")
			}
			line(c.mint + c.bright + "ssh " + user + "@" + server + c.reset)
			line("")
			return true
		}
	}
	return cancel()
}
