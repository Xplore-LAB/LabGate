//go:build !preview

package labgate

import (
	"encoding/json"
	"io"
	"net"
	"sync"
	"time"
)

// A shared entrance is not proof of identity. Bound account creation per service instance.
type broker struct {
	mu     sync.Mutex
	recent []time.Time
	create func(Request) Response
}

func (b *broker) provision(q Request, now time.Time) Response {
	b.mu.Lock()
	defer b.mu.Unlock()
	for len(b.recent) > 0 && !b.recent[0].After(now.Add(-time.Hour)) {
		b.recent = b.recent[1:]
	}
	if len(b.recent) >= 6 {
		return failure("本小时注册名额已满，请联系管理员。")
	}
	reply := enroll(q, b.create)
	if reply.OK {
		b.recent = append(b.recent, now)
	}
	return reply
}

func (b *broker) serve(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	var q Request
	d := json.NewDecoder(io.LimitReader(c, 8192))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil {
		return
	}
	reply := b.provision(q, time.Now())
	c.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_ = json.NewEncoder(c).Encode(reply)
}
