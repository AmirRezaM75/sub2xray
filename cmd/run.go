package cmd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"sub2xray/internal/config"
	"sub2xray/internal/storage"
)

var runCmd = &cobra.Command{
	Use:   "run [node-name]",
	Short: "Run Xray with a specific node config (fzf picker if no name given)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		nodes, err := storage.LoadNodes()
		if err != nil {
			return err
		}
		if len(nodes) == 0 {
			return fmt.Errorf("no nodes — run 'sub2xray generate <url>' first")
		}

		var nodeName string

		if len(args) == 1 {
			nodeName = args[0]
		} else {
			// try fzf interactive picker
			if _, err := exec.LookPath("fzf"); err != nil {
				return fmt.Errorf("no node name given and fzf not found — provide a node name or install fzf")
			}

			// build fzf input: "Name (Xms)"
			var lines []string
			for _, n := range nodes {
				if n.LatencyMs > 0 && n.LatencyMs < 99999 {
					lines = append(lines, fmt.Sprintf("%s (%dms)", n.Name, n.LatencyMs))
				} else {
					lines = append(lines, n.Name)
				}
			}

			selected, err := fzfSelect(lines)
			if err != nil {
				return fmt.Errorf("fzf selection: %w", err)
			}
			// strip latency annotation if present
			if idx := strings.LastIndex(selected, " ("); idx != -1 {
				nodeName = selected[:idx]
			} else {
				nodeName = selected
			}
		}

		// find node by name
		var found *storage.NodeRef
		for i, n := range nodes {
			if strings.EqualFold(n.Name, nodeName) {
				found = &storage.NodeRef{Index: i, Node: nodes[i]}
				break
			}
		}
		if found == nil {
			return fmt.Errorf("node %q not found — run 'sub2xray list' to see available nodes", nodeName)
		}

		safeName := config.SanitizeName(found.Node.Name)
		configPath := storage.ConfigPath(safeName)

		// regenerate if missing
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			data, err := config.Generate(found.Node)
			if err != nil {
				return fmt.Errorf("generate config: %w", err)
			}
			if err := storage.SaveConfig(safeName, data); err != nil {
				return fmt.Errorf("save config: %w", err)
			}
		}

		fmt.Printf("Running node: %s\n", found.Node.Name)
		return runXray(configPath)
	},
}

func fzfSelect(options []string) (string, error) {
	input := strings.Join(options, "\n")
	c := exec.Command("fzf", "--ansi", "--reverse", "--height=40%")
	c.Stdin = bytes.NewBufferString(input)
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
