package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestAccessModes(t *testing.T) {
	c := &Cloud{dir: t.TempDir(), host: "127.0.0.1:18762"}
	if err := c.startHTTPS(); err != nil || c.publicHost != "" {
		t.Fatal("optional HTTPS should stay disabled")
	}
	c.publicHost = "cloud.example:18443"
	pub := "https://" + c.publicHost
	for _, tc := range []struct {
		method, target, origin string
		status                 int
	}{
		{"GET", "http://" + c.host + "/", "", 200},
		{"GET", pub + "/", "", 200},
		{"GET", pub + "/admin", "", 200},
		{"GET", pub + "/admin/", "", 200},
		{"GET", "http://" + c.host + "/admin", "", 200},
		{"GET", "http://" + c.publicHost + "/", "", 403},
		{"GET", "https://" + c.host + "/", "", 403},
		{"GET", pub + "/api/status", "", 404},
		{"POST", pub + publicAPI + "login", "", 403},
		{"POST", pub + publicAPI + "login", "https://cloud.example", 403},
		{"POST", pub + publicAPI + "setup", pub, 403},
		{"POST", pub + publicAPI + "admin/setup", pub, 403},
	} {
		req := httptest.NewRequest(tc.method, tc.target, nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Huansan", "1")
		w := httptest.NewRecorder()
		c.handler().ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatalf("%s: %d", tc.target, w.Code)
		}
		if tc.status == 200 && req.TLS != nil && !strings.Contains(w.Header().Get("Content-Security-Policy"), "wss://"+c.publicHost) {
			t.Fatal("missing WSS policy")
		}
	}
}

func testHTTPSLogin(t *testing.T, c *Cloud, password string) {
	s := httptest.NewUnstartedServer(c.handler())
	c.publicHost = s.Listener.Addr().String()
	s.StartTLS()
	defer s.Close()
	cl := s.Client()
	cl.Timeout = 8 * time.Second
	cl.Jar, _ = cookiejar.New(nil)
	const adminRoot = publicAPI + "admin/"
	base := s.URL + adminRoot
	body, _ := json.Marshal(Input{Name: "owner", Password: password})
	req, _ := http.NewRequest("POST", base+"login", bytes.NewReader(body))
	req.Header.Set("Origin", s.URL)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Huansan", "1")
	res, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || len(res.Cookies()) != 1 {
		t.Fatal("HTTPS login", res.StatusCode)
	}
	ck := res.Cookies()[0]
	if !ck.Secure || !ck.HttpOnly || ck.Path != adminRoot || ck.SameSite != http.SameSiteStrictMode || ck.Name == cookieName {
		t.Fatal("cookie scope")
	}
	// The Go cookie jar treats loopback as a secure origin even over HTTP.
	// Exercise the transport restriction with an offline, non-loopback URL.
	external, _ := url.Parse("https://cloud.example:18443" + adminRoot + "me")
	cl.Jar.SetCookies(external, res.Cookies())
	if len(cl.Jar.Cookies(external)) != 1 {
		t.Fatal("missing HTTPS cookie")
	}
	for _, other := range []string{s.URL + publicAPI + "me", s.URL + "/api/status", "http://cloud.example:18443" + adminRoot + "me"} {
		u, _ := url.Parse(other)
		if len(cl.Jar.Cookies(u)) != 0 {
			t.Fatal("unexpected cookie scope")
		}
	}
	me, err := cl.Get(base + "me")
	if err != nil {
		t.Fatal(err)
	}
	defer me.Body.Close()
	if me.StatusCode != 200 {
		t.Fatal("HTTPS session", me.StatusCode)
	}
	d := websocket.Dialer{HandshakeTimeout: 5 * time.Second, Jar: cl.Jar, TLSClientConfig: cl.Transport.(*http.Transport).TLSClientConfig.Clone()}
	conn, _, err := d.Dial("wss://"+c.publicHost+adminRoot+"live", http.Header{"Origin": {s.URL}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	var msg struct{ Me Account }
	if err = conn.ReadJSON(&msg); err != nil || msg.Me.Name != "owner" {
		t.Fatal("live", err)
	}
}
