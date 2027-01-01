package labgate

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFlow(t *testing.T) {
	const valid = "837251"
	const diff = "Mistyped+6892Y"
	const alt = "AnOther_123#Test"
	for _, tc := range []struct {
		label   string
		answers []string
		ok      bool
		modes   string
	}{
		{"success", []string{"李小明", "lixiaoming", valid, valid}, true, "vvhh"},
		{"retry", []string{"李小明", "lixiaoming", valid, diff, valid, valid}, true, "vvhhhh"},
		{"abort", []string{"李小明", "lixiaoming", valid}, false, "vvhh"},
		{"mismatch", []string{"李小明", "lixiaoming", valid, diff}, false, "vvhhh"},
		{"short", []string{"李小明", "lixiaoming", "12345", valid, valid}, true, "vvhhh"},
		{"once", []string{"李小明", "lixiaoming", valid, valid, "李小明", "other", alt, alt}, true, "vvhh"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			var output strings.Builder
			steps := ""
			calls := 0
			ask := func(_ string, hide bool) string {
				pos := len(steps)
				if hide {
					steps += "h"
				} else {
					steps += "v"
				}
				if pos >= len(tc.answers) {
					return ""
				}
				return tc.answers[pos]
			}
			run := func(q input) result {
				return enroll(q, func(r Request) Response {
					calls++
					if r.User != "lixiaoming" || r.Name != "李小明" || r.Password != valid {
						t.Fatal("bad request")
					}
					return Response{OK: true}
				})
			}
			got := renderForm(ask, func(s string) { output.WriteString(s) }, run, 80, true, "192.0.2.10", false)
			if got != tc.ok || steps != tc.modes || calls > 1 || (calls == 1) != got {
				t.Fatal("unexpected form stage", steps, calls)
			}
			for _, part := range []string{valid, diff, alt, "初始密码"} {
				if strings.Contains(output.String(), part) {
					t.Fatal("secret or initial password present")
				}
			}
			if got && !strings.Contains(output.String(), "ssh lixiaoming@192.0.2.10") {
				t.Fatal("login instruction missing")
			}
		})
	}
}
func TestFlowFields(t *testing.T) {
	for _, user := range []string{"a", "administrator", "labjoin", "labregistrars", "bad user", "com1", "..", "guest", "users", "un&safe", "数字"} {
		if validateIdentity(Request{User: user, Name: "李小明"}) == "" {
			t.Fatal(user)
		}
	}
	for _, secret := range []string{"", "short", "甲乙丙丁戊", "Long654321\nNew", "bad\x00input", "bad\xffinput"} {
		r := enroll(input{"李小明", "lixiaoming", secret}, func(Request) Response { t.Fatal("invalid registration reached broker"); return Response{} })
		if r.OK {
			t.Fatal("invalid secret")
		}
	}
	s, _ := json.Marshal(result{OK: true})
	if strings.Contains(string(s), "Initial") || strings.Contains(string(s), "Password") {
		t.Fatal("secret fields in reply")
	}
}

func TestPersonalPasswordPolicy(t *testing.T) {
	for _, tc := range []struct{ label, password string }{
		{"six digits", "837251"},
		{"six letters", "abcdef"},
		{"six Unicode characters", "甲乙丙丁戊己"},
		{"includes name", "李小明321"},
		{"same as username", "nova26"},
		{"numeric ID", "20260123"},
		{"long passphrase", strings.Repeat("x", 101)},
	} {
		t.Run(tc.label, func(t *testing.T) {
			req := Request{Name: "李小明", User: "nova26", Password: tc.password}
			calls := 0
			reply := enroll(req, func(got Request) Response {
				calls++
				if got != req {
					t.Fatal("input changed before submission")
				}
				return Response{OK: true}
			})
			if !reply.OK || calls != 1 {
				t.Fatal("expected a single successful submission")
			}
		})
	}
}

func TestDemo(t *testing.T) {
	const secret = "李小明321"
	for _, width := range []int{42, 80} {
		inputs := []string{"李小明", "nova26", secret, secret}
		var output strings.Builder
		ok := renderForm(func(prompt string, hidden bool) string {
			output.WriteString(prompt)
			value := inputs[0]
			inputs = inputs[1:]
			if hidden != (value == secret) {
				t.Fatal("wrong echo mode")
			}
			return value
		}, func(s string) { output.WriteString(s) }, func(input) result { return result{OK: true} }, width, false, "192.0.2.10", true)
		v := output.String()
		if !ok || !strings.Contains(v, "未创建任何账号") || strings.Contains(v, "注册成功") || strings.Contains(v, secret) || strings.Contains(v, "\x1b") {
			t.Fatal("unsafe preview")
		}
		if !strings.Contains(v, "至少 6 个字符") || !strings.Contains(v, "ssh nova26@") {
			t.Fatal("expected the minimum length and chosen login name")
		}
	}
}
