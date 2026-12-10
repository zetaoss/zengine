package appctx

import (
	"net"
	"sync/atomic"
	"testing"

	"github.com/zetaoss/zengine/goapp/app/config"
)

func TestGetDBRetriesAfterFailedOpen(t *testing.T) {
	cfg := &config.Config{}
	cfg.DB.Host = "127.0.0.1"
	c, err := NewAppContext(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:3306")
	if err != nil {
		t.Skipf("port 3306 is in use: %v", err)
	}
	var accepted atomic.Int32
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			accepted.Add(1)
			_ = conn.Close()
		}
	}()
	defer func() { _ = ln.Close() }()

	if _, err := c.GetDB(); err == nil {
		t.Fatal("GetDB succeeded against a listener that is not MySQL")
	}
	first := accepted.Load()
	if first == 0 {
		t.Fatal("GetDB did not dial")
	}
	if _, err := c.GetDB(); err == nil {
		t.Fatal("GetDB succeeded against a listener that is not MySQL")
	}
	if accepted.Load() == first {
		t.Fatal("the second GetDB did not dial again; a failed open must not be cached")
	}
}
