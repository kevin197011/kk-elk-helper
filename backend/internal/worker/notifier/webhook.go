// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrBadWebhook is returned when a channel URL is not a public http(s) address.
var ErrBadWebhook = errors.New("Webhook 地址不允许")

// HTTP is the client used for Lark webhooks. It refuses private, loopback,
// and link-local destinations, including after DNS resolution.
func HTTP() *http.Client { return safeHTTP }

var safeHTTP = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialPublic(ctx, network, addr)
		},
	},
}

// CheckWebhookURL rejects non-public webhook targets before they are stored or sent.
func CheckWebhookURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return fmt.Errorf("%w：缺少主机名", ErrBadWebhook)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w：只接受 http 或 https", ErrBadWebhook)
	}
	if u.User != nil {
		return fmt.Errorf("%w：不能带用户名或密码", ErrBadWebhook)
	}
	host := u.Hostname()
	if host == "" || isBlockedName(host) {
		return fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
	}
	if ip := net.ParseIP(host); ip != nil {
		if blockedIP(ip) {
			return fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("%w：无法解析主机", ErrBadWebhook)
	}
	for _, ip := range ips {
		if blockedIP(ip.IP) {
			return fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
		}
	}
	return nil
}

func dialPublic(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if isBlockedName(host) {
		return nil, fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if ip := net.ParseIP(host); ip != nil {
		if blockedIP(ip) {
			return nil, fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("%w：无法解析主机", ErrBadWebhook)
	}
	var last error
	for _, ip := range ips {
		if blockedIP(ip.IP) {
			last = fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("%w：内网、本机或云元数据地址", ErrBadWebhook)
	}
	return nil, last
}

func isBlockedName(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(host), ".")
	switch h {
	case "localhost", "localhost.localdomain", "metadata", "metadata.google.internal":
		return true
	default:
		return false
	}
}

func blockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified()
}
