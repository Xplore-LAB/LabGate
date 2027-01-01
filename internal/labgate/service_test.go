//go:build !preview

package labgate

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAdmissionLimit(t *testing.T) {
	q := Request{"示例用户", "exampleuser", "OnlyForTests_842!"}
	now := time.Now()
	var calls atomic.Int32
	b := broker{create: func(Request) Response { calls.Add(1); return Response{OK: true} }}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); b.provision(q, now) }()
	}
	wg.Wait()
	if calls.Load() != 6 || !b.provision(q, now.Add(time.Hour)).OK {
		t.Fatal("incorrect hourly limit")
	}
}
