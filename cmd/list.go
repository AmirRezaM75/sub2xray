package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"sub2xray/internal/storage"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all parsed nodes from nodes.json",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		nodes, err := storage.LoadNodes()
		if err != nil {
			return err
		}

		fmt.Printf("%-40s %-30s %-6s %-8s %-8s %-25s %s\n",
			"NAME", "ADDRESS", "PORT", "SECURITY", "NETWORK", "HOST", "LATENCY")
		fmt.Printf("%-40s %-30s %-6s %-8s %-8s %-25s %s\n",
			"----", "-------", "----", "--------", "-------", "----", "-------")

		for _, n := range nodes {
			latency := "-"
			if n.LatencyMs > 0 {
				latency = fmt.Sprintf("%dms", n.LatencyMs)
			}
			fmt.Printf("%-40s %-30s %-6d %-8s %-8s %-25s %s\n",
				truncate(n.Name, 40),
				truncate(n.Address, 30),
				n.Port,
				n.Security,
				n.Network,
				truncate(n.Host, 25),
				latency,
			)
		}
		fmt.Printf("\nTotal: %d nodes\n", len(nodes))
		return nil
	},
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
