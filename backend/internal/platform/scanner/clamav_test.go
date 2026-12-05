package scanner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
)

// fakeClamd speaks enough of the clamd protocol to test the client.
func fakeClamd(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				cmd, _ := r.ReadString(0)
				switch cmd {
				case "zPING\x00":
					c.Write([]byte("PONG\x00"))
				case "zINSTREAM\x00":
					var data []byte
					for {
						var n uint32
						if binary.Read(r, binary.BigEndian, &n) != nil || n == 0 {
							break
						}
						chunk := make([]byte, n)
						io.ReadFull(r, chunk)
						data = append(data, chunk...)
					}
					if bytes.Contains(data, []byte("EICAR")) {
						c.Write([]byte("stream: Eicar-Test-Signature FOUND\x00"))
					} else {
						c.Write([]byte("stream: OK\x00"))
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func TestClamAVProtocol(t *testing.T) {
	c := NewClamAV(fakeClamd(t))
	ctx := context.Background()
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if r := c.Scan(ctx, []byte("a normal pdf")); r.Status != StatusClean {
		t.Fatalf("clean file: %+v", r)
	}
	if r := c.Scan(ctx, []byte("X5O!P%@AP EICAR test")); r.Status != StatusInfected || r.Detail != "Eicar-Test-Signature" {
		t.Fatalf("infected file: %+v", r)
	}
}

func TestClamAVNotConfiguredIsNeverClean(t *testing.T) {
	if r := NewClamAV("").Scan(context.Background(), []byte("x")); r.Status != StatusUnavailable {
		t.Fatalf("unconfigured scanner must report unavailable, got %+v", r)
	}
	if r := NewClamAV("127.0.0.1:1").Scan(context.Background(), []byte("x")); r.Status == StatusClean {
		t.Fatal("unreachable scanner reported clean")
	}
}
