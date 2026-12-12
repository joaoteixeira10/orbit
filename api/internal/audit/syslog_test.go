package audit

// Tests of syslog.go; the same file in Orbit, NTE and PKI Management.

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// readFrame reads one octet-counted message (RFC 6587 / 5425).
func readFrame(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	n, err := r.ReadString(' ')
	if err != nil {
		t.Fatalf("no frame: %v", err)
	}
	size, err := strconv.Atoi(strings.TrimSpace(n))
	if err != nil {
		t.Fatalf("frame length %q: %v", n, err)
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(r, b); err != nil {
		t.Fatalf("frame body: %v", err)
	}
	return string(b)
}

// checkMessage: RFC 5424, facility AUTH / INFO, the tag, MSGID audit, the line.
func checkMessage(t *testing.T, msg, tag, line string) {
	t.Helper()
	f := strings.SplitN(msg, " ", 8)
	if len(f) < 8 || f[0] != "<38>1" || f[3] != tag || f[5] != "audit" || f[6] != "-" || f[7] != line {
		t.Errorf("message = %q", msg)
	}
	if _, err := time.Parse(time.RFC3339Nano, f[1]); err != nil {
		t.Errorf("timestamp %q: %v", f[1], err)
	}
}

func TestSyslogTCP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no TCP here:", err)
	}
	defer ln.Close()
	got := make(chan string, 2)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		for range 2 {
			got <- readFrame(t, r)
		}
	}()
	w, where, err := DialSyslog(SyslogOptions{Addr: "tcp://" + ln.Addr().String(), Tag: "app"})
	if err != nil {
		t.Fatal(err)
	}
	if where != "tcp://"+ln.Addr().String() {
		t.Errorf("where = %q", where)
	}
	for _, line := range []string{`app audit {"action":"a"}`, `app audit {"action":"b"}`} {
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
		select {
		case m := <-got:
			checkMessage(t, m, "app", line)
		case <-time.After(3 * time.Second):
			t.Fatal("nothing arrived")
		}
	}
}

// TestSyslogReconnects: the server drops the connection (a restart); the next
// entry is sent on a new one, not lost into the closed socket.
func TestSyslogReconnects(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no TCP here:", err)
	}
	defer ln.Close()
	got := make(chan string, 2)
	closed := make(chan struct{})
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		got <- readFrame(t, bufio.NewReader(c))
		_ = c.Close() // the server goes away
		close(closed)
		c2, err := ln.Accept()
		if err != nil {
			return
		}
		defer c2.Close()
		got <- readFrame(t, bufio.NewReader(c2))
	}()
	w, _, err := DialSyslog(SyslogOptions{Addr: "tcp://" + ln.Addr().String(), Tag: "app"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("first"))
	<-got
	<-closed
	time.Sleep(50 * time.Millisecond) // the FIN reaches us
	if _, err := w.Write([]byte("second")); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-got:
		checkMessage(t, m, "app", "second")
	case <-time.After(5 * time.Second):
		t.Fatal("the entry after the drop was lost")
	}
}

// testPKI makes a CA, a server certificate for 127.0.0.1 and a client
// certificate, as PEM files in dir.
func testPKI(t *testing.T, dir string) (caFile string, server tls.Certificate, pool *x509.CertPool, clientCert, clientKey string) {
	t.Helper()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	pool = x509.NewCertPool()
	pool.AddCert(caCert)
	leaf := func(serial int64, cn string, usage x509.ExtKeyUsage, ip bool) ([]byte, *ecdsa.PrivateKey) {
		k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		tpl := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: cn},
			NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}}
		if ip {
			tpl.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
		}
		der, err := x509.CreateCertificate(rand.Reader, tpl, caCert, &k.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		return der, k
	}
	write := func(name, typ string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b}), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	caFile = write("ca.pem", "CERTIFICATE", caDER)
	sDER, sKey := leaf(2, "127.0.0.1", x509.ExtKeyUsageServerAuth, true)
	server = tls.Certificate{Certificate: [][]byte{sDER}, PrivateKey: sKey}
	cDER, cKey := leaf(3, "app", x509.ExtKeyUsageClientAuth, false)
	ck, _ := x509.MarshalECPrivateKey(cKey)
	return caFile, server, pool, write("client.pem", "CERTIFICATE", cDER), write("client.key", "EC PRIVATE KEY", ck)
}

// TestSyslogTLS: tls:// checks the server against SYSLOG_CA_FILE and shows
// the client certificate to a server that requires one.
func TestSyslogTLS(t *testing.T) {
	caFile, server, pool, cert, key := testPKI(t, t.TempDir())
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{server}, ClientCAs: pool,
		ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Skip("no TCP here:", err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	peer := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		tc := c.(*tls.Conn)
		if err := tc.Handshake(); err != nil {
			peer <- "handshake: " + err.Error()
			return
		}
		peer <- tc.ConnectionState().PeerCertificates[0].Subject.CommonName
		got <- readFrame(t, bufio.NewReader(tc))
	}()
	w, where, err := DialSyslog(SyslogOptions{Addr: "tls://" + ln.Addr().String(), CAFile: caFile, CertFile: cert, KeyFile: key, Tag: "app"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(where, "tls://") {
		t.Errorf("where = %q", where)
	}
	if _, err := w.Write([]byte(`app audit {"action":"ca.create"}`)); err != nil {
		t.Fatal(err)
	}
	if p := <-peer; p != "app" {
		t.Fatalf("server saw client %q", p)
	}
	select {
	case m := <-got:
		checkMessage(t, m, "app", `app audit {"action":"ca.create"}`)
	case <-time.After(3 * time.Second):
		t.Fatal("nothing arrived")
	}
}

// TestSyslogTLSWrongCA: a server whose certificate doesn't chain to the CA
// file stops the start (nothing is sent to it).
func TestSyslogTLSWrongCA(t *testing.T) {
	_, server, _, _, _ := testPKI(t, t.TempDir())
	otherCA, _, _, _, _ := testPKI(t, t.TempDir())
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{server}})
	if err != nil {
		t.Skip("no TCP here:", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.(*tls.Conn).Handshake()
			_ = c.Close()
		}
	}()
	_, _, err = DialSyslog(SyslogOptions{Addr: "tls://" + ln.Addr().String(), CAFile: otherCA, Tag: "app"})
	if err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("want a certificate error, got %v", err)
	}
}

// TestSyslogTLSNoClientCert: a server that requires a client certificate and
// gets none refuses after the handshake (TLS 1.3); the start must fail, not
// send every entry into a closed connection.
func TestSyslogTLSNoClientCert(t *testing.T) {
	caFile, server, pool, _, _ := testPKI(t, t.TempDir())
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{server}, ClientCAs: pool,
		ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13,
	})
	if err != nil {
		t.Skip("no TCP here:", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.(*tls.Conn).Handshake()
			_ = c.Close()
		}
	}()
	_, _, err = DialSyslog(SyslogOptions{Addr: "tls://" + ln.Addr().String(), CAFile: caFile, Tag: "app"})
	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("want the server's refusal, got %v", err)
	}
}

func TestSyslogBadSettings(t *testing.T) {
	for _, o := range []SyslogOptions{
		{Addr: "ftp://logs.example.org"},
		{Addr: "logs.example.org:514", CAFile: "/ca.pem"},
		{Addr: "tcp://logs.example.org", CertFile: "/c.pem", KeyFile: "/c.key"},
		{Addr: "tls://logs.example.org", CertFile: "/c.pem"},
		{Addr: "tls://logs.example.org", CAFile: "/does/not/exist.pem"},
	} {
		if _, _, err := DialSyslog(o); err == nil {
			t.Errorf("%+v: want an error", o)
		}
	}
}

func TestWithPort(t *testing.T) {
	for in, want := range map[string]string{
		"logs.example.org":      "logs.example.org:514",
		"logs.example.org:1514": "logs.example.org:1514",
		"[::1]":                 "[::1]:514",
		"[::1]:601":             "[::1]:601",
	} {
		if got := withPort(in, "514"); got != want {
			t.Errorf("withPort(%q) = %q, want %q", in, got, want)
		}
	}
}
