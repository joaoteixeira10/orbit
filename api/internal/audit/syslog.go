package audit

// The syslog transport for the audit copy (SYSLOG_ADDR). The same file in
// Orbit, NTE and PKI Management: it imports nothing of the app's.
//
//   /dev/log                 the local socket (unixgram)
//   host[:port], udp://…     UDP, port 514 (RFC 5426); no delivery guarantee
//   tcp://host[:port]        TCP, port 514 (RFC 6587, octet counting)
//   tls://host[:port]        TLS, port 6514 (RFC 5425): verified against
//                            SYSLOG_CA_FILE (else the system's CAs), with a
//                            client certificate when SYSLOG_CERT_FILE and
//                            SYSLOG_KEY_FILE are set
//
// Over TCP and TLS the messages are RFC 5424 (facility AUTH, severity INFO,
// MSGID "audit"); a dropped connection is noticed before the next entry and
// dialled again, with a few retries, so a log server's restart loses nothing.

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/syslog"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SyslogOptions are where the audit copy goes and how.
type SyslogOptions struct {
	Addr     string // SYSLOG_ADDR
	CAFile   string // SYSLOG_CA_FILE: the CA(s) the server's certificate must chain to (tls://)
	CertFile string // SYSLOG_CERT_FILE: a client certificate, for a server that asks for one (tls://)
	KeyFile  string // SYSLOG_KEY_FILE: its key
	Tag      string // the app's name in each message (APP-NAME / tag)
}

// syslogPRI is facility AUTH (4) and severity INFO (6): 4*8+6.
const syslogPRI = 38

// syslogRetries are the waits before each new dial when a write fails.
var syslogRetries = []time.Duration{0, time.Second, 2 * time.Second, 4 * time.Second}

// DialSyslog opens the transport SyslogOptions.Addr names. A stream (tcp://,
// tls://) is dialled now, so a wrong address or certificate stops the start.
// It also returns the address as it will be used, for the start's log line.
func DialSyslog(o SyslogOptions) (io.Writer, string, error) {
	addr := strings.TrimSpace(o.Addr)
	scheme := ""
	if i := strings.Index(addr, "://"); i >= 0 {
		scheme, addr = strings.ToLower(addr[:i]), addr[i+3:]
	}
	tlsFiles := o.CAFile != "" || o.CertFile != "" || o.KeyFile != ""
	if tlsFiles && scheme != "tls" {
		return nil, "", errors.New("SYSLOG_CA_FILE, SYSLOG_CERT_FILE and SYSLOG_KEY_FILE need a tls:// SYSLOG_ADDR")
	}
	switch {
	case scheme == "" && strings.HasPrefix(addr, "/"):
		w, err := syslog.Dial("unixgram", addr, syslog.LOG_INFO|syslog.LOG_AUTH, o.Tag)
		if err != nil {
			return nil, "", fmt.Errorf("syslog %s: %w", addr, err)
		}
		return w, addr, nil
	case scheme == "" || scheme == "udp":
		addr = withPort(addr, "514")
		w, err := syslog.Dial("udp", addr, syslog.LOG_INFO|syslog.LOG_AUTH, o.Tag)
		if err != nil {
			return nil, "", fmt.Errorf("syslog udp://%s: %w", addr, err)
		}
		return w, "udp://" + addr, nil
	case scheme == "tcp":
		addr = withPort(addr, "514")
		s := newStreamSyslog(o.Tag, func() (net.Conn, error) {
			return net.DialTimeout("tcp", addr, 10*time.Second)
		})
		if err := s.connect(); err != nil {
			return nil, "", fmt.Errorf("syslog tcp://%s: %w", addr, err)
		}
		return s, "tcp://" + addr, nil
	case scheme == "tls":
		addr = withPort(addr, "6514")
		cfg, err := syslogTLS(addr, o)
		if err != nil {
			return nil, "", err
		}
		s := newStreamSyslog(o.Tag, func() (net.Conn, error) {
			d := &net.Dialer{Timeout: 10 * time.Second}
			c, err := tls.DialWithDialer(d, "tcp", addr, cfg)
			if err != nil {
				return nil, err
			}
			if err := settled(c); err != nil {
				_ = c.Close()
				return nil, err
			}
			return c, nil
		})
		if err := s.connect(); err != nil {
			return nil, "", fmt.Errorf("syslog tls://%s: %w", addr, err)
		}
		return s, "tls://" + addr, nil
	}
	return nil, "", fmt.Errorf("SYSLOG_ADDR: unknown scheme %q (udp://, tcp://, tls:// or a socket path)", scheme)
}

func withPort(addr, port string) string {
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return addr
	}
	return net.JoinHostPort(strings.Trim(addr, "[]"), port)
}

// syslogTLS is the client side of tls://: TLS 1.2 or newer, the server's name
// checked against its certificate, the CA file if given.
func syslogTLS(addr string, o SyslogOptions) (*tls.Config, error) {
	host, _, _ := net.SplitHostPort(addr)
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host}
	if o.CAFile != "" {
		pem, err := os.ReadFile(o.CAFile)
		if err != nil {
			return nil, fmt.Errorf("SYSLOG_CA_FILE: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("SYSLOG_CA_FILE %s: no PEM certificate in it", o.CAFile)
		}
		cfg.RootCAs = pool
	}
	if (o.CertFile == "") != (o.KeyFile == "") {
		return nil, errors.New("SYSLOG_CERT_FILE and SYSLOG_KEY_FILE go together")
	}
	if o.CertFile != "" {
		pair, err := tls.LoadX509KeyPair(o.CertFile, o.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("SYSLOG_CERT_FILE / SYSLOG_KEY_FILE: %w", err)
		}
		cfg.Certificates = []tls.Certificate{pair}
	}
	return cfg, nil
}

// tlsSettle is how long a new TLS connection waits for the server's verdict.
var tlsSettle = 500 * time.Millisecond

// settled waits for the server's verdict on a new TLS connection. With TLS 1.3
// the client's handshake ends before the server has checked the client's
// certificate: a server that refuses it (none, or the wrong one) says so just
// after, and without this wait every entry would go into a closed connection.
func settled(c *tls.Conn) error {
	_ = c.SetReadDeadline(time.Now().Add(tlsSettle))
	var b [1]byte
	_, err := c.Read(b[:])
	_ = c.SetReadDeadline(time.Time{})
	var ne net.Error
	if err == nil || (errors.As(err, &ne) && ne.Timeout()) {
		return nil
	}
	return fmt.Errorf("the server refused the connection: %w", err)
}

// streamSyslog writes RFC 5424 messages, octet-counted, over a TCP or TLS
// connection it keeps open and dials again when it drops.
type streamSyslog struct {
	mu   sync.Mutex
	dial func() (net.Conn, error)
	conn net.Conn
	tag  string
	host string
	pid  string
}

func newStreamSyslog(tag string, dial func() (net.Conn, error)) *streamSyslog {
	host, _ := os.Hostname()
	if host == "" {
		host = "-"
	}
	if tag == "" {
		tag = "-"
	}
	return &streamSyslog{dial: dial, tag: tag, host: host, pid: strconv.Itoa(os.Getpid())}
}

func (s *streamSyslog) connect() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connectLocked()
}

func (s *streamSyslog) connectLocked() error {
	if s.conn != nil {
		return nil
	}
	c, err := s.dial()
	if err != nil {
		return err
	}
	s.conn = c
	return nil
}

// alive reports whether the server is still there. A syslog server never
// writes back, so a read that ends in anything but a timeout means it closed.
func (s *streamSyslog) alive() bool {
	_ = s.conn.SetReadDeadline(time.Now().Add(time.Millisecond))
	var b [1]byte
	_, err := s.conn.Read(b[:])
	_ = s.conn.SetReadDeadline(time.Time{})
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func (s *streamSyslog) drop() {
	if s.conn != nil {
		_ = s.conn.Close()
		s.conn = nil
	}
}

// frame is one message: RFC 5424, then its length in front (RFC 6587 / 5425).
func (s *streamSyslog) frame(p []byte) []byte {
	msg := fmt.Sprintf("<%d>1 %s %s %s %s audit - %s", syslogPRI,
		time.Now().UTC().Format("2006-01-02T15:04:05.000000Z07:00"), s.host, s.tag, s.pid,
		strings.TrimRight(string(p), "\n"))
	return []byte(strconv.Itoa(len(msg)) + " " + msg)
}

// Write sends one entry. When the connection dropped it dials again, waiting
// a little longer each time; after the last try the error comes back (the
// entry stays in the database).
func (s *streamSyslog) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	msg := s.frame(p)
	var err error
	for _, wait := range syslogRetries {
		time.Sleep(wait)
		if s.conn != nil && !s.alive() {
			s.drop()
		}
		if err = s.connectLocked(); err != nil {
			continue
		}
		_ = s.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err = s.conn.Write(msg); err == nil {
			return len(p), nil
		}
		s.drop()
	}
	return 0, err
}
