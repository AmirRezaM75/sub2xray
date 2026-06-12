package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"sub2xray/internal/config"
	"sub2xray/internal/storage"
	"sub2xray/internal/subscription"
)

var generateCmd = &cobra.Command{
	Use:   "generate <subscription-url>",
	Short: "Fetch subscription URL and generate Xray configs",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		subURL := args[0]
		fmt.Fprintf(os.Stderr, "Fetching subscription from %s...\n", subURL)

		nodes, err := subscription.Fetch(subURL)
		if err != nil {
			return err
		}
		if len(nodes) == 0 {
			return fmt.Errorf("no valid VLESS nodes found in subscription")
		}

		if err := storage.EnsureConfigsDir(); err != nil {
			return err
		}

		saved := 0
		for i := range nodes {
			nodes[i].Name = config.SanitizeName(nodes[i].Name)
			n := nodes[i]
			data, err := config.Generate(n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skip %q: generate config: %v\n", n.Name, err)
				continue
			}
			if err := storage.SaveConfig(n.Name, data); err != nil {
				fmt.Fprintf(os.Stderr, "skip %q: save config: %v\n", n.Name, err)
				continue
			}
			saved++
		}

		if err := storage.SaveNodes(nodes); err != nil {
			return fmt.Errorf("save nodes.json: %w", err)
		}

		fmt.Printf("Parsed %d nodes, saved %d configs to configs/\n", len(nodes), saved)
		return nil
	},
}
