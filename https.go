package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

const publicAPI = "/huansan/api/"

type httpsConfig struct {
	Host, Certificate, Key string
}

// Load the certificate in place. A renewal can update the two files at
// different times. Only swap in a complete, matching pair.
func (cfg httpsConfig) load(name string) (*tls.Certificate, error) {
	pair, err := tls.LoadX509KeyPair(cfg.Certificate, cfg.Key)
	if err != nil {
		return nil, errors.New("cannot load HTTPS certificate pair")
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	now := time.Now()
	if err != nil || leaf.VerifyHostname(name) != nil || now.Before(leaf.NotBefore) || !now.Before(leaf.NotAfter) {
		return nil, errors.New("HTTPS certificate does not match the host or is out of date")
	}
	pair.Leaf = leaf
	return &pair, nil
}

func (c *Cloud) startHTTPS() error {
	b, err := os.ReadFile(filepath.Join(c.dir, "private", "public.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	var cfg httpsConfig
	if err != nil || json.Unmarshal(b, &cfg) != nil || !filepath.IsAbs(cfg.Certificate) || !filepath.IsAbs(cfg.Key) {
		return errors.New("invalid private/public.json")
	}
	name, port, err := net.SplitHostPort(cfg.Host)
	n, parseErr := strconv.ParseUint(port, 10, 16)
	if err != nil || parseErr != nil || n == 0 || n == 443 || strconv.Itoa(int(n)) != port || name == "" {
		return errors.New("HTTPS host requires an explicit non-default port")
	}
	pair, err := cfg.load(name)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp4", ":"+port)
	if err != nil {
		return err
	}
	c.publicHost = cfg.Host
	var active atomic.Pointer[tls.Certificate]
	active.Store(pair)
	srv := c.server()
	srv.TLSConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			cert := active.Load()
			if !time.Now().Before(cert.Leaf.NotAfter) {
				return nil, errors.New("HTTPS certificate expired")
			}
			return cert, nil
		},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := srv.ServeTLS(ln, "", ""); err != nil {
			log.Printf("HTTPS stopped: %v", err)
		}
	}()
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				next, err := cfg.load(name)
				if err != nil {
					log.Printf("HTTPS reload: %v", err)
				} else if !next.Leaf.Equal(active.Load().Leaf) {
					active.Store(next)
				}
			}
		}
	}()
	log.Print("Huansan Cloud https://", cfg.Host)
	return nil
}
