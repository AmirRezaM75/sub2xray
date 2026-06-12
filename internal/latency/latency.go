package latency

import (
	"crypto/tls"
	"fmt"
	"time"

	"sub2xray/internal/node"
)

const unreachableMs = 99999

// MeasureLatency performs a TLS handshake to the node and returns the duration.
// Returns unreachableMs milliseconds on failure so the node sorts to the end.
func MeasureLatency(n node.Node) time.Duration {
	addr := fmt.Sprintf("%s:%d", n.Address, n.Port)
	sni := n.SNI
	if sni == "" {
		sni = n.Host
		if sni == "" {
			sni = n.Address
		}
	}

	start := time.Now()
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName:         sni,
		InsecureSkipVerify: false, //nolint:gosec
	})
	elapsed := time.Since(start)

	if err != nil {
		return unreachableMs * time.Millisecond
	}
	conn.Close()
	return elapsed
}
