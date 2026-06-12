package config

import (
	"encoding/json"
	"regexp"
	"strings"

	"sub2xray/internal/node"
)

// ---- Xray JSON schema structs ----

type xrayConfig struct {
	Log       logBlock   `json:"log"`
	Inbounds  []inbound  `json:"inbounds"`
	Outbounds []outbound `json:"outbounds"`
}

type logBlock struct {
	LogLevel string `json:"loglevel"`
}

type inboundSettings struct {
	UDP bool `json:"udp"`
}

type inbound struct {
	Port     int               `json:"port"`
	Listen   string            `json:"listen"`
	Protocol string            `json:"protocol"`
	Settings *inboundSettings  `json:"settings,omitempty"`
}

type outbound struct {
	Protocol       string         `json:"protocol"`
	Settings       vlessSettings  `json:"settings"`
	StreamSettings streamSettings `json:"streamSettings"`
}

type vlessSettings struct {
	Vnext []vnext `json:"vnext"`
}

type vnext struct {
	Address string      `json:"address"`
	Port    int         `json:"port"`
	Users   []vlessUser `json:"users"`
}

type vlessUser struct {
	ID         string `json:"id"`
	Encryption string `json:"encryption"`
}

type streamSettings struct {
	Network       string         `json:"network"`
	Security      string         `json:"security"`
	TLSSettings   *tlsSettings   `json:"tlsSettings,omitempty"`
	XHTTPSettings *xhttpSettings `json:"xhttpSettings,omitempty"`
}

type tlsSettings struct {
	ServerName  string   `json:"serverName"`
	ALPN        []string `json:"alpn,omitempty"`
	Fingerprint string   `json:"fingerprint,omitempty"`
}

type xhttpSettings struct {
	Host    string            `json:"host,omitempty"`
	Mode    string            `json:"mode,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// Generate produces the Xray JSON config bytes for a node.
func Generate(n node.Node) ([]byte, error) {
	cfg := xrayConfig{
		Log: logBlock{LogLevel: "warning"},
		Inbounds: []inbound{
			{Port: 1080, Listen: "127.0.0.1", Protocol: "socks", Settings: &inboundSettings{UDP: true}},
			{Port: 10809, Listen: "127.0.0.1", Protocol: "http"},
		},
	}

	stream := streamSettings{
		Network:  n.Network,
		Security: n.Security,
	}

	if n.Security == "tls" {
		alpn := n.ALPN
		if len(alpn) == 0 {
			alpn = []string{"h2"}
		}
		stream.TLSSettings = &tlsSettings{
			ServerName:  n.SNI,
			ALPN:        alpn,
			Fingerprint: n.Fingerprint,
		}
	}

	if n.Network == "xhttp" {
		stream.XHTTPSettings = &xhttpSettings{
			Host:    n.Host,
			Mode:    n.Mode,
			Headers: n.Headers,
		}
	}

	ob := outbound{
		Protocol: "vless",
		Settings: vlessSettings{
			Vnext: []vnext{
				{
					Address: n.Address,
					Port:    n.Port,
					Users: []vlessUser{
						{ID: n.UUID, Encryption: "none"},
					},
				},
			},
		},
		StreamSettings: stream,
	}

	cfg.Outbounds = []outbound{ob}

	return json.MarshalIndent(cfg, "", "  ")
}

var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9._-]`)

// replaceFlagEmojis converts flag emojis to their ISO 3166-1 alpha-2 country codes.
// Each flag is two Regional Indicator Symbol Letters (U+1F1E6–U+1F1FF).
func replaceFlagEmojis(s string) string {
	runes := []rune(s)
	var out []rune
	const riBase rune = 0x1F1E6
	for i := 0; i < len(runes); {
		r := runes[i]
		if r >= riBase && r <= riBase+25 && i+1 < len(runes) {
			r2 := runes[i+1]
			if r2 >= riBase && r2 <= riBase+25 {
				out = append(out, 'A'+(r-riBase), 'A'+(r2-riBase))
				i += 2
				continue
			}
		}
		out = append(out, r)
		i++
	}
	return string(out)
}

// SanitizeName converts a node name to a safe filename.
func SanitizeName(name string) string {
	name = strings.TrimSpace(name)
	name = replaceFlagEmojis(name)
	safe := unsafeChars.ReplaceAllString(name, "_")
	if safe == "" {
		safe = "node"
	}
	return safe
}
