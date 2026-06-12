package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"sub2xray/internal/node"
)

const configsDir = "configs"

func EnsureConfigsDir() error {
	return os.MkdirAll(configsDir, 0o755)
}

func SaveNodes(nodes []node.Node) error {
	if err := EnsureConfigsDir(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(nodes, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal nodes: %w", err)
	}
	return os.WriteFile(filepath.Join(configsDir, "nodes.json"), data, 0o644)
}

func LoadNodes() ([]node.Node, error) {
	data, err := os.ReadFile(filepath.Join(configsDir, "nodes.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no nodes found — run 'sub2xray generate <url>' first")
		}
		return nil, fmt.Errorf("read nodes.json: %w", err)
	}
	var nodes []node.Node
	if err := json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("parse nodes.json: %w", err)
	}
	return nodes, nil
}

func SaveConfig(name string, data []byte) error {
	if err := EnsureConfigsDir(); err != nil {
		return err
	}
	path := filepath.Join(configsDir, name+".json")
	return os.WriteFile(path, data, 0o644)
}

func ConfigPath(name string) string {
	return filepath.Join(configsDir, name+".json")
}

// NodeRef is a convenience type for the run command to carry both index and node.
type NodeRef struct {
	Index int
	Node  node.Node
}
