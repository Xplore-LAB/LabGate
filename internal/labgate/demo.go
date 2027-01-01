package labgate

// The example host belongs to the documentation range. No broker is contacted.
func runDemo() bool {
	writeText("仅供演示，请输入虚构信息。不会创建账号。\r\n")
	return runForm("192.0.2.10", func(q input) result {
		return enroll(q, func(Request) Response { return Response{OK: true} })
	}, true)
}
