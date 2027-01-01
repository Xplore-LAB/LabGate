package labgate

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const group = "labmembers"
const minPasswordChars = 6

func passwordHint() string {
	return "至少 " + strconv.Itoa(minPasswordChars) + " 个字符"
}

type Request struct{ Name, User, Password string }
type Response struct {
	OK      bool
	Message string
}
type input = Request
type result = Response

var accountName = regexp.MustCompile("^[a-z][a-z0-9]{1,19}$")

func failure(msg string) Response { return Response{false, msg} }
func validate(r Request) string {
	if msg := validateIdentity(r); msg != "" {
		return msg
	}
	return passwordRule(r.Password)
}
func validateIdentity(r Request) string {
	if !accountName.MatchString(r.User) {
		return "用户名须为 2–20 位小写字母或数字，以字母开头。"
	}
	switch r.User {
	case "administrators", "administrator", "defaultuser0", "defaultaccount", "labjoin", "labgate", "labregistrars", "guest", "system", "root", "admin", "public", "default", "users", "con", "prn", "aux", "nul", "allusers", "networkservice", "localservice", group:
		return "该名称已被保留，请更换用户名。"
	}
	if regexp.MustCompile("^(com|lpt)[0-9]$").MatchString(r.User) {
		return "该名称已被保留，请更换用户名。"
	}
	if !utf8.ValidString(r.Name) || utf8.RuneCountInString(r.Name) < 2 || utf8.RuneCountInString(r.Name) > 40 || strings.TrimSpace(r.Name) != r.Name {
		return "请填写真实姓名（2–40 个字符）。"
	}
	for _, c := range r.Name {
		if !unicode.IsLetter(c) && c != ' ' && c != '·' && c != '-' {
			return "请填写真实姓名。"
		}
	}
	return ""
}
func passwordRule(secret string) string {
	if !utf8.ValidString(secret) {
		return "密码输入无效，请重新输入。"
	}
	if utf8.RuneCountInString(secret) < minPasswordChars {
		return "密码" + passwordHint() + "。"
	}
	for _, c := range secret {
		if unicode.IsControl(c) {
			return "密码不能包含控制字符。"
		}
	}
	return ""
}

func enroll(req Request, create func(Request) Response) Response {
	if msg := validate(req); msg != "" {
		return failure(msg)
	}
	return create(req)
}
