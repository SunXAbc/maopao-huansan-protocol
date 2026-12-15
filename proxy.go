package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type proxyConfig struct {
	Host               string
	Port               int
	Username, Password string
}

type proxyChange struct {
	Action, Revision   string
	Host               string
	Port               int
	Username, Password string
}

type proxyView struct {
	Revision, Host, Username string
	Port                     int
	HasPassword, Enabled     bool
	CheckedAt                *time.Time
	ExitIP                   string
	LatencyMS                int
}

type proxyRow struct {
	proxyView
	config proxyConfig
}

// The backup key is kept outside the database. Use separate key material and
// bind every encrypted record to its owner, even inside an encrypted snapshot.
func (c *Cloud) proxyAEAD(owner string, create bool) (cipher.AEAD, error) {
	k, err := c.rootKey(create)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, []byte(k))
	mac.Write([]byte("huansan/proxy/v1/" + owner))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
func (c *Cloud) encryptProxy(owner string, config proxyConfig) ([]byte, error) {
	a, err := c.proxyAEAD(owner, true)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	n := make([]byte, a.NonceSize())
	rand.Read(n)
	return a.Seal(n, n, b, []byte(owner)), nil
}
func (c *Cloud) proxyRow(ctx context.Context, owner string) (proxyRow, error) {
	var row proxyRow
	var blob []byte
	err := c.db.QueryRow(ctx, "select revision,sealed,enabled,checked_at,exit_ip,latency_ms from member_proxies where owner=$1", owner).Scan(&row.Revision, &blob, &row.Enabled, &row.CheckedAt, &row.ExitIP, &row.LatencyMS)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, nil
	}
	if err != nil {
		return row, err
	}
	a, err := c.proxyAEAD(owner, false)
	bad := fault{503, "无法读取代理配置，请联系管理员检查原有密钥"}
	if err != nil || len(blob) < a.NonceSize()+a.Overhead() {
		return row, bad
	}
	raw, err := a.Open(nil, blob[:a.NonceSize()], blob[a.NonceSize():], []byte(owner))
	if err != nil || json.Unmarshal(raw, &row.config) != nil {
		return row, bad
	}
	row.Host = row.config.Host
	row.Port = row.config.Port
	row.Username = row.config.Username
	row.HasPassword = row.config.Password != ""
	return row, nil
}

var hostLabel = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var excludedNetworks = func() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{
		"0.0.0.0/8", "100.64.0.0/10", "169.254.0.0/16", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "168.63.129.16/32",
		"2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20",
	} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()
var globalV6 = netip.MustParsePrefix("2000::/3")

func publicAddress(addr netip.Addr) bool {
	ip := addr.Unmap()
	if addr.Zone() != "" || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !globalV6.Contains(ip) {
		return false
	}
	for _, p := range excludedNetworks {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

var invalidProxy = reject("请填写公网 SOCKS5 主机和 1–65535 的端口，地址中不含协议、路径或登录信息")

func cleanProxy(in proxyChange, old proxyConfig) (proxyConfig, error) {
	h := strings.ToLower(strings.TrimSpace(in.Host))
	if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") && strings.Contains(h, ":") {
		h = h[1 : len(h)-1]
	}
	if !between(in.Port, 1, 65535) || len(h) > 253 || h == "" {
		return proxyConfig{}, invalidProxy
	}
	if addr, err := netip.ParseAddr(h); err == nil {
		if !publicAddress(addr) {
			return proxyConfig{}, invalidProxy
		}
		h = addr.Unmap().String()
	} else {
		labels := strings.Split(h, ".")
		if len(labels) < 2 {
			return proxyConfig{}, invalidProxy
		}
		for _, l := range labels {
			if !hostLabel.MatchString(l) {
				return proxyConfig{}, invalidProxy
			}
		}
		top := labels[len(labels)-1]
		switch top {
		case "localhost", "local", "internal", "lan", "home", "arpa", "onion", "invalid", "test":
			return proxyConfig{}, invalidProxy
		}
		if !strings.ContainsAny(top, "abcdefghijklmnopqrstuvwxyz") {
			return proxyConfig{}, invalidProxy
		}
	}
	user := strings.TrimSpace(in.Username)
	pass := in.Password
	if user != "" && pass == "" && old.Host == h && old.Port == in.Port && old.Username == user {
		pass = old.Password
	}
	if (user == "") != (pass == "") {
		return proxyConfig{}, reject("请同时填写代理用户名、密码。更换地址、端口或用户名后需重新输入密码")
	}
	for _, s := range []string{user, pass} {
		if len(s) > 255 || !utf8.ValidString(s) || strings.IndexFunc(s, unicode.IsControl) >= 0 {
			return proxyConfig{}, reject("代理用户名和密码各限 255 字节，不能含控制字符")
		}
	}
	return proxyConfig{Host: h, Port: in.Port, Username: user, Password: pass}, nil
}

type lookupIPs func(context.Context, string, string) ([]netip.Addr, error)

func resolveProxy(ctx context.Context, host string, lookup lookupIPs) (netip.Addr, error) {
	if ip, e := netip.ParseAddr(host); e == nil {
		if !publicAddress(ip) {
			return netip.Addr{}, invalidProxy
		}
		return ip.Unmap(), nil
	}
	ips, err := lookup(ctx, "ip", host+".")
	if err != nil || len(ips) == 0 {
		return netip.Addr{}, reject("代理域名解析失败，请核对地址")
	}
	selected := ips[0].Unmap()
	for _, ip := range ips {
		if !publicAddress(ip) {
			return netip.Addr{}, invalidProxy
		}
		if !selected.Is4() && ip.Unmap().Is4() {
			selected = ip.Unmap()
		}
	}
	return selected, nil
}

// Each request uses only the current member's proxy. Resolve the proxy once,
// pin its public IP, and let SOCKS5 resolve the remote service hostname.
func memberTransport(ctx context.Context, cfg proxyConfig) (*http.Transport, error) {
	ip, err := resolveProxy(ctx, cfg.Host, net.DefaultResolver.LookupNetIP)
	if err != nil {
		return nil, err
	}
	endpoint := net.JoinHostPort(ip.String(), strconv.Itoa(cfg.Port))
	u := &url.URL{Scheme: "socks5h", Host: endpoint}
	if cfg.Username != "" {
		u.User = url.UserPassword(cfg.Username, cfg.Password)
	}
	dial := &net.Dialer{Timeout: 5 * time.Second}
	return &http.Transport{
		Proxy: http.ProxyURL(u),
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr != endpoint {
				return nil, invalidProxy
			}
			return dial.DialContext(ctx, "tcp", endpoint)
		},
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 6 * time.Second,
		DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 16384,
	}, nil
}

const exitURL = "https://api64.ipify.org/"

var checkFailed = reject("代理检测失败，请检查服务商地址、认证信息、IP 白名单和出口连通性。未切换到直连")
var probeSlots = make(chan struct{}, 4)

func exitIP(ctx context.Context, t *http.Transport) (string, error) {
	defer t.CloseIdleConnections()
	client := http.Client{Transport: t, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, exitURL, nil)
	if err != nil {
		return "", checkFailed
	}
	res, err := client.Do(req)
	if err != nil {
		return "", checkFailed
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", checkFailed
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 81))
	if err != nil || len(b) > 80 {
		return "", checkFailed
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(b)))
	if err != nil || !publicAddress(ip) {
		return "", checkFailed
	}
	return ip.Unmap().String(), nil
}
func (c *Cloud) checkProxy(ctx context.Context, owner string, cfg proxyConfig) (string, error) {
	select {
	case probeSlots <- struct{}{}:
		defer func() { <-probeSlots }()
	default:
		return "", fault{429, "当前检测较多，请稍后重试"}
	}
	if c.blocked("proxy:" + owner) {
		return "", fault{429, "检测次数已达上限，三分钟后再试"}
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if c.probeOverride != nil {
		return c.probeOverride(ctx, cfg)
	}
	t, err := memberTransport(ctx, cfg)
	if err != nil {
		return "", err
	}
	return exitIP(ctx, t)
}

// Only the authenticated owner may read, update, or test this configuration.
// No client-controlled target, forwarding port or generic tunneling endpoint.
func (c *Cloud) proxySettings(ctx context.Context, u Account, r *http.Request) (proxyView, error) {
	row, err := c.proxyRow(ctx, u.ID)
	if err != nil {
		return proxyView{}, err
	}
	if r.Method == http.MethodGet {
		return row.proxyView, nil
	}
	var in proxyChange
	if err = decode(r, &in); err != nil {
		return proxyView{}, err
	}
	stale := fault{409, "另一个页面已更改配置，请刷新代理设置后再试"}
	if row.Revision != in.Revision {
		return proxyView{}, stale
	}
	if !u.active() && in.Action != "clear" && in.Action != "disable" {
		return proxyView{}, expired
	}
	op := ""
	var probeError error
	switch in.Action {
	case "save", "enable", "test":
		cfg, e := cleanProxy(in, row.config)
		if e != nil {
			return proxyView{}, e
		}
		row.config = cfg
		row.Enabled = in.Action == "enable"
		row.CheckedAt = nil
		row.ExitIP = ""
		row.LatencyMS = 0
		op = "保存代理（停用）"
		if in.Action != "save" {
			start := time.Now()
			ip, e := c.checkProxy(ctx, u.ID, cfg)
			if e != nil {
				return proxyView{}, e
			}
			now := time.Now()
			row.CheckedAt = &now
			row.ExitIP = ip
			row.LatencyMS = max(1, int(time.Since(start).Milliseconds()))
			if in.Action == "test" {
				return proxyView{CheckedAt: &now, ExitIP: ip, LatencyMS: row.LatencyMS}, nil
			}
			op = "启用代理"
		}
	case "refresh":
		if !row.Enabled {
			return proxyView{}, reject("尚未启用代理")
		}
		start := time.Now()
		ip, e := c.checkProxy(ctx, u.ID, row.config)
		var problem fault
		if errors.As(e, &problem) && problem.code == 429 {
			return proxyView{}, e
		}
		now := time.Now()
		row.CheckedAt = &now
		row.ExitIP = ip
		row.LatencyMS = max(1, int(time.Since(start).Milliseconds()))
		if e != nil {
			probeError = e
		}
		op = "检测代理出口"
	case "disable", "clear":
		if row.Revision == "" {
			return proxyView{}, reject("没有已保存的配置")
		}
		row.Enabled = false
		row.CheckedAt = nil
		row.ExitIP = ""
		row.LatencyMS = 0
		op = "停用代理"
		if in.Action == "clear" {
			op = "清除代理"
		}
	default:
		return proxyView{}, reject("无效的代理操作")
	}
	tx, err := c.db.Begin(ctx)
	if err != nil {
		return proxyView{}, err
	}
	defer tx.Rollback(ctx)
	// Verify the browser session again after the network call and serialize
	// competing edits with updates to the same member.
	current, err := authenticate(ctx, tx, r)
	if err != nil || current.ID != u.ID || current.MustChange {
		return proxyView{}, unauth
	}
	if !current.active() && in.Action != "disable" && in.Action != "clear" {
		return proxyView{}, expired
	}
	var rev string
	if err = tx.QueryRow(ctx, "select coalesce((select revision from member_proxies where owner=$1),'')", u.ID).Scan(&rev); err != nil {
		return proxyView{}, err
	}
	if rev != in.Revision {
		return proxyView{}, stale
	}
	if in.Action == "clear" {
		_, err = tx.Exec(ctx, "delete from member_proxies where owner=$1", u.ID)
		row = proxyRow{}
	} else {
		raw, e := c.encryptProxy(u.ID, row.config)
		if e != nil {
			return proxyView{}, e
		}
		row.Revision = rand.Text()
		row.Host = row.config.Host
		row.Port = row.config.Port
		row.Username = row.config.Username
		row.HasPassword = row.config.Password != ""
		_, err = tx.Exec(ctx, "insert into member_proxies(owner,revision,sealed,enabled,checked_at,exit_ip,latency_ms) values($1,$2,$3,$4,$5,$6,$7) on conflict(owner) do update set revision=$2,sealed=$3,enabled=$4,checked_at=$5,exit_ip=$6,latency_ms=$7", u.ID, row.Revision, raw, row.Enabled, row.CheckedAt, row.ExitIP, row.LatencyMS)
	}
	if err != nil {
		return proxyView{}, err
	}
	if in.Action != "refresh" {
		if err = audit(ctx, tx, u.ID, u.ID, op, "SOCKS5"); err != nil {
			return proxyView{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return proxyView{}, err
	}
	if probeError != nil {
		return proxyView{}, probeError
	}
	return row.proxyView, nil
}
