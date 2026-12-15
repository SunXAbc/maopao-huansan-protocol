package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestPublicProxyBoundaries(t *testing.T) {
	for _, h := range []string{"", "http://foo.example", "name@foo.example", "10.0.1.2", "192.168.33.1", "100.100.100.200", "127.0.0.1", "127.1", "localhost", "0.0.0.0", "::1", "::ffff:127.0.0.1", "fc00::7", "[fe80::4%eth0]", "169.254.169.254", "foo.local", "a.invalid", "192.0.2.19", "example.com:1212"} {
		if _, e := cleanProxy(proxyChange{Host: h, Port: 1080}, proxyConfig{}); e == nil {
			t.Fatal("invalid proxy accepted", h)
		}
	}
	cfg, e := cleanProxy(proxyChange{Host: " First.Example ", Port: 1234, Username: "customer", Password: rand.Text()}, proxyConfig{})
	if e != nil || cfg.Host != "first.example" {
		t.Fatal("proxy normalization")
	}
	if _, e := cleanProxy(proxyChange{Host: "second.example", Port: 1234, Username: "customer"}, cfg); e == nil {
		t.Fatal("credential reuse across different endpoints")
	}
	_, e = resolveProxy(context.Background(), cfg.Host, func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("10.0.0.1")}, nil
	})
	if e == nil {
		t.Fatal("mixed private DNS answer")
	}
}

// Local, single-request protocol fixture. It terminates TLS in-process and
// never dials or forwards to any network destination.
func fixture(conn net.Conn, config *tls.Config, auth bool, password string) error {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(6 * time.Second))
	read := func(n int) []byte {
		b := make([]byte, n)
		if _, e := io.ReadFull(conn, b); e != nil {
			return nil
		}
		return b
	}
	greeting := read(2)
	if len(greeting) != 2 || greeting[0] != 5 || len(read(int(greeting[1]))) == 0 {
		return errors.New("greeting")
	}
	if auth {
		conn.Write([]byte{5, 2})
		h := read(2)
		if len(h) != 2 || h[0] != 1 || string(read(int(h[1]))) != "sample" {
			return errors.New("account")
		}
		n := read(1)
		if len(n) != 1 || string(read(int(n[0]))) != password {
			return errors.New("proxy credential mismatch")
		}
		conn.Write([]byte{1, 0})
	} else {
		conn.Write([]byte{5, 0})
	}
	header := read(5)
	if len(header) != 5 || header[0] != 5 || header[1] != 1 || header[3] != 3 || string(read(int(header[4]))) != "api64.ipify.org" {
		return errors.New("expected fixed hostname")
	}
	port := read(2)
	if len(port) != 2 || binary.BigEndian.Uint16(port) != 443 {
		return errors.New("target port")
	}
	conn.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 0})
	secured := tls.Server(conn, config)
	req, e := http.ReadRequest(bufio.NewReader(secured))
	if e != nil {
		return e
	}
	if req.Method != "GET" || req.Host != "api64.ipify.org" || req.URL.Path != "/" || req.Header.Get("Cookie") != "" || req.Header.Get("Authorization") != "" || req.Header.Get("Proxy-Authorization") != "" {
		return errors.New("unexpected request headers")
	}
	body := "8.8.4.4"
	_, e = fmt.Fprintf(secured, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
	return e
}
func TestProxyHTTPS(t *testing.T) {
	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	for _, auth := range []bool{true, false} {
		ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
		cfg := proxyConfig{Host: "8.8.8.8", Port: 1080}
		if auth {
			cfg.Username = "sample"
			cfg.Password = rand.Text() + "@:#%"
		}
		tr, e := memberTransport(ctx, cfg)
		if e != nil {
			t.Fatal(e)
		}
		pool := x509.NewCertPool()
		pool.AddCert(server.Certificate())
		tr.TLSClientConfig.RootCAs = pool
		tr.TLSClientConfig.ServerName = "example.com"
		done := make(chan error, 1)
		tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			if address != "8.8.8.8:1080" {
				return nil, errors.New("unexpected direct connection")
			}
			a, b := net.Pipe()
			go func() { done <- fixture(b, server.TLS.Clone(), auth, cfg.Password) }()
			return a, nil
		}
		got, e := exitIP(ctx, tr)
		cancel()
		if e != nil || got != "8.8.4.4" {
			t.Fatal("SOCKS5 TLS request failed", e)
		}
		if e = <-done; e != nil {
			t.Fatal(e)
		}
	}
}
