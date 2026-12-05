// Package scanner talks to a ClamAV daemon (clamd) using its INSTREAM protocol over TCP.
// ClamAV must be installed and running separately (see README). When CLAMAV_ADDR is empty,
// the scanner reports StatusUnavailable — it never pretends a file is clean.
package scanner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

type Status string

const (
	StatusClean       Status = "clean"
	StatusInfected    Status = "infected"
	StatusUnavailable Status = "unavailable"
	StatusError       Status = "error"
)

type Result struct {
	Status Status `json:"status"`
	Detail string `json:"detail"` // virus name when infected, error text otherwise
}

type Scanner interface {
	Scan(ctx context.Context, data []byte) Result
	Ping(ctx context.Context) error
}

// ClamAV implements Scanner against clamd at Addr (host:port, usually 127.0.0.1:3310).
type ClamAV struct {
	Addr    string
	Timeout time.Duration
}

const chunkSize = 64 * 1024

func NewClamAV(addr string) *ClamAV { return &ClamAV{Addr: addr, Timeout: 60 * time.Second} }

func (c *ClamAV) dial(ctx context.Context) (net.Conn, error) {
	if c.Addr == "" {
		return nil, errors.New("CLAMAV_ADDR not configured")
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(c.Timeout))
	return conn, nil
}

// Ping sends zPING and expects PONG.
func (c *ClamAV) Ping(ctx context.Context) error {
	conn, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("zPING\x00")); err != nil {
		return err
	}
	reply, err := bufio.NewReader(conn).ReadString('\x00')
	if err != nil && reply == "" {
		return err
	}
	if strings.TrimRight(reply, "\x00\n") != "PONG" {
		return fmt.Errorf("unexpected clamd reply %q", reply)
	}
	return nil
}

// Scan streams data to clamd: "zINSTREAM\0", then chunks of <uint32 big-endian length><bytes>,
// then a zero-length chunk. clamd replies "stream: OK" or "stream: <Name> FOUND".
func (c *ClamAV) Scan(ctx context.Context, data []byte) Result {
	if c.Addr == "" {
		return Result{Status: StatusUnavailable, Detail: "ClamAV is not configured (set CLAMAV_ADDR)"}
	}
	conn, err := c.dial(ctx)
	if err != nil {
		return Result{Status: StatusUnavailable, Detail: "ClamAV is not reachable: " + err.Error()}
	}
	defer conn.Close()
	w := bufio.NewWriter(conn)
	if _, err := w.WriteString("zINSTREAM\x00"); err != nil {
		return Result{Status: StatusError, Detail: err.Error()}
	}
	var size [4]byte
	for off := 0; off < len(data); off += chunkSize {
		end := min(off+chunkSize, len(data))
		binary.BigEndian.PutUint32(size[:], uint32(end-off))
		if _, err := w.Write(size[:]); err != nil {
			return Result{Status: StatusError, Detail: err.Error()}
		}
		if _, err := w.Write(data[off:end]); err != nil {
			return Result{Status: StatusError, Detail: err.Error()}
		}
	}
	binary.BigEndian.PutUint32(size[:], 0)
	if _, err := w.Write(size[:]); err != nil {
		return Result{Status: StatusError, Detail: err.Error()}
	}
	if err := w.Flush(); err != nil {
		return Result{Status: StatusError, Detail: err.Error()}
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(conn); err != nil && buf.Len() == 0 {
		return Result{Status: StatusError, Detail: err.Error()}
	}
	return parseReply(buf.String())
}

func parseReply(reply string) Result {
	reply = strings.TrimSpace(strings.TrimRight(reply, "\x00"))
	switch {
	case strings.HasSuffix(reply, "OK"):
		return Result{Status: StatusClean}
	case strings.HasSuffix(reply, "FOUND"):
		name := strings.TrimSuffix(strings.TrimPrefix(reply, "stream: "), " FOUND")
		return Result{Status: StatusInfected, Detail: name}
	default:
		return Result{Status: StatusError, Detail: reply}
	}
}
