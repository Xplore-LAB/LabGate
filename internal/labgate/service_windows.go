//go:build !preview

package labgate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows/svc"
)

var errService = errors.New("unverified enrollment service")

func listen(name, sid string) (net.Listener, error) {
	// Grant read/write but not FILE_CREATE_PIPE_INSTANCE. go-winio rejects remote clients.
	return winio.ListenPipe(name, &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + current() + ")(A;;0x12019b;;;" + sid + ")",
		InputBufferSize:    4096, OutputBufferSize: 4096,
	})
}

func submit(q input) result {
	bad := failure("注册服务未确认，请联系管理员核实后再试。")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, e := winio.DialPipeAccess(ctx, channel, 0x12019b)
	if e != nil {
		return bad
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	secure, e := checkEntry(conn, publicCert, channel)
	if e != nil || json.NewEncoder(secure).Encode(q) != nil {
		return bad
	}
	var reply result
	if json.NewDecoder(io.LimitReader(secure, 2048)).Decode(&reply) != nil {
		return bad
	}
	return reply
}

type brokerService struct{}

func (brokerService) Execute(_ []string, changes <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending, WaitHint: 10000}
	cfg, e := loadConfig()
	if e != nil {
		return true, 1001
	}
	raw, e := listen(channel, cfg.GateSID)
	if e != nil {
		return true, 1002
	}
	defer raw.Close()
	key, e := instanceIdentity(publicCert)
	if e != nil {
		return true, 1003
	}
	ln := secureListener(raw, key, channel)
	b := broker{create: func(q Request) Response { return addUser(q, cfg) }}
	stop := make(chan struct{})
	var inflight sync.WaitGroup
	go func() {
		defer close(stop)
		slots := make(chan struct{}, 6)
		for {
			conn, e := ln.Accept()
			if e != nil {
				return
			}
			select {
			case slots <- struct{}{}:
				inflight.Add(1)
				go func(c net.Conn) { defer inflight.Done(); defer func() { <-slots }(); b.serve(c) }(conn)
			default:
				conn.Close()
			}
		}
	}()
	state := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- state
	for {
		select {
		case <-stop:
			inflight.Wait()
			return true, 1004
		case r := <-changes:
			switch r.Cmd {
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending, WaitHint: 20000}
				ln.Close()
				<-stop
				inflight.Wait()
				return false, 0
			case svc.Interrogate:
				status <- state
			}
		}
	}
}
