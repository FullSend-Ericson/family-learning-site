// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A body over the limit gets its answer (413) although the device is still sending: without reading the rest the connection breaks off,
// and the child sees "no connection" instead of "the page is full" (12-24, record_safety_test part ink). Go's own client hides this, so: by hand.
func TestTooLargeIsAnswered(t *testing.T) {
	stSite(t)
	oSess := sessions
	sessions = map[string]*Sess{}
	t.Cleanup(func() { sessions = oSess })
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()
	body := bytes.Repeat([]byte(" "), 12e6)
	for i := 0; i < 5; i++ {
		c, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(20 * time.Second))
		fmt.Fprintf(c, "POST /api/login HTTP/1.1\r\nHost: x\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n", len(body))
		if _, err := c.Write(body); err != nil {
			t.Fatalf("try %d: broken off while sending: %v", i, err)
		}
		r, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil {
			t.Fatalf("try %d: no answer: %v", i, err)
		}
		if r.StatusCode != 413 {
			t.Fatalf("try %d: %d", i, r.StatusCode)
		}
		c.Close()
	}
}
