package subscription

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode"

	"sub2xray/internal/node"
)

func Fetch(subURL string) ([]node.Node, error) {
	resp, err := http.Get(subURL) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("fetch subscription: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	content := string(body)

	if decoded, ok := tryBase64(content); ok {
		content = decoded
	}

	var nodes []node.Node
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "vless://") {
			continue
		}
		n, err := node.ParseVlessURL(line)
		if err != nil {
			continue
		}
		nodes = append(nodes, n)
	}

	return nodes, nil
}

func tryBase64(s string) (string, bool) {
	s = strings.TrimSpace(s)
	// remove newlines that some encoders add
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")

	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return "", false
		}
	}

	result := string(decoded)
	// sanity check: result should be mostly printable ASCII
	printable := 0
	for _, r := range result {
		if unicode.IsPrint(r) || r == '\n' || r == '\r' {
			printable++
		}
	}
	if len(result) == 0 || float64(printable)/float64(len(result)) < 0.9 {
		return "", false
	}
	return result, true
}
