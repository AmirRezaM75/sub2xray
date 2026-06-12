package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"sub2xray/internal/config"
	"sub2xray/internal/storage"
)

var fastestAutoRun bool

var fastestCmd = &cobra.Command{
	Use:   "fastest",
	Short: "Select fastest node and optionally run Xray",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		nodes, err := storage.LoadNodes()
		if err != nil {
			return err
		}

		// find node with lowest positive latency
		best := -1
		for i, n := range nodes {
			if n.LatencyMs <= 0 || n.LatencyMs >= 99999 {
				continue
			}
			if best == -1 || n.LatencyMs < nodes[best].LatencyMs {
				best = i
			}
		}

		if best == -1 {
			return fmt.Errorf("no tested nodes found — run 'sub2xray test' first")
		}

		n := nodes[best]
		fmt.Printf("Fastest node: %s (%dms)\n", n.Name, n.LatencyMs)
		fmt.Printf("  Address:  %s:%d\n", n.Address, n.Port)
		fmt.Printf("  Network:  %s\n", n.Network)
		fmt.Printf("  Security: %s\n", n.Security)

		data, err := config.Generate(n)
		if err != nil {
			return fmt.Errorf("generate config: %w", err)
		}
		if err := storage.SaveConfig("fastest", data); err != nil {
			return fmt.Errorf("save fastest.json: %w", err)
		}
		fmt.Println("Config saved to configs/fastest.json")

		if fastestAutoRun {
			return runXray("configs/fastest.json")
		}
		return nil
	},
}

func init() {
	fastestCmd.Flags().BoolVarP(&fastestAutoRun, "run", "r", false, "automatically run Xray with fastest config")
}

func runXray(configPath string) error {
	xrayBin, err := exec.LookPath("xray")
	if err != nil {
		return fmt.Errorf("xray not found in PATH — install xray-core first")
	}
	fmt.Printf("Starting xray: %s run -c %s\n", xrayBin, configPath)
	c := exec.Command(xrayBin, "run", "-c", configPath)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
