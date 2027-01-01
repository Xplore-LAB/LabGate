package labgate

import (
	"strings"
	"testing"
)

func TestTakenNameRetriesWithoutExposingSecrets(t *testing.T) {
	first, second := "TestOnly_alpha36#", "TestOnly_beta47#"
	fields := []string{"李小明", "lixiaoming", first, first, "李小明", "lixiaoming2", second, second}
	var output strings.Builder
	calls := 0
	ok := renderForm(func(prompt string, hidden bool) string {
		if len(fields) == 0 {
			t.Fatal("unexpected prompt")
		}
		value := fields[0]
		fields = fields[1:]
		if hidden != (value == first || value == second) {
			t.Fatal("wrong echo mode")
		}
		return value
	}, func(s string) { output.WriteString(s) }, func(q input) result {
		calls++
		if calls == 1 {
			return failure("用户名已被占用，请换一个用户名。")
		}
		if q.User != "lixiaoming2" || q.Password != second {
			t.Fatal("stale input")
		}
		return result{OK: true}
	}, 80, true, "192.0.2.10", false)
	text := output.String()
	if !ok || calls != 2 || len(fields) != 0 || !strings.Contains(text, "ssh lixiaoming2@192.0.2.10") || strings.Contains(text, first) || strings.Contains(text, second) {
		t.Fatal("incorrect duplicate handling")
	}
}

func TestClosedRegistrationNoFallback(t *testing.T) {
	values := []string{"李小明", "lixiaoming", "TestOnly_5678!", "TestOnly_5678!"}
	var output strings.Builder
	got := renderForm(func(_ string, _ bool) string {
		if len(values) == 0 {
			t.Fatal("unexpected retry")
		}
		s := values[0]
		values = values[1:]
		return s
	}, func(s string) { output.WriteString(s) }, func(input) result {
		return failure("注册服务未确认，请联系管理员核实后再试。")
	}, 42, false, "192.0.2.10", false)
	if got || strings.Contains(output.String(), "注册成功") || strings.Contains(output.String(), "ssh ") {
		t.Fatal("unsafe fallback")
	}
}
