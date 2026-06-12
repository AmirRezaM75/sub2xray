package node

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Node struct {
	Name        string            `json:"name"`
	Address     string            `json:"address"`
	Port        int               `json:"port"`
	UUID        string            `json:"uuid"`
	Security    string            `json:"security"`
	Network     string            `json:"network"`
	Host        string            `json:"host"`
	SNI         string            `json:"sni"`
	Fingerprint string            `json:"fingerprint"`
	ALPN        []string          `json:"alpn,omitempty"`
	Mode        string            `json:"mode,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	ExtraRaw    string            `json:"extra_raw,omitempty"`
	LatencyMs   int64             `json:"latency_ms,omitempty"`
}

type extraJSON struct {
	Headers map[string]string `json:"headers"`
}

func ParseVlessURL(raw string) (Node, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "vless://") {
		return Node{}, fmt.Errorf("not a vless URL")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return Node{}, fmt.Errorf("parse url: %w", err)
	}

	uuid := u.User.Username()
	if uuid == "" {
		return Node{}, fmt.Errorf("missing UUID")
	}

	hostname := u.Hostname()
	if hostname == "" {
		return Node{}, fmt.Errorf("missing host")
	}

	portStr := u.Port()
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return Node{}, fmt.Errorf("invalid port: %s", portStr)
	}

	name := u.Fragment
	if name == "" {
		name = hostname
	}
	name, _ = url.QueryUnescape(name)

	q := u.Query()

	node := Node{
		Name:        name,
		Address:     hostname,
		Port:        port,
		UUID:        uuid,
		Security:    q.Get("security"),
		Network:     q.Get("type"),
		Host:        q.Get("host"),
		SNI:         q.Get("sni"),
		Fingerprint: q.Get("fp"),
		Mode:        q.Get("mode"),
	}

	if alpnRaw := q.Get("alpn"); alpnRaw != "" {
		decoded, err := url.QueryUnescape(alpnRaw)
		if err != nil {
			decoded = alpnRaw
		}
		node.ALPN = strings.Split(decoded, ",")
	}

	if extraRaw := q.Get("extra"); extraRaw != "" {
		node.ExtraRaw = extraRaw
		decoded, err := url.QueryUnescape(extraRaw)
		if err == nil {
			var ex extraJSON
			if json.Unmarshal([]byte(decoded), &ex) == nil && len(ex.Headers) > 0 {
				node.Headers = ex.Headers
			}
		}
	}

	return node, nil
}
