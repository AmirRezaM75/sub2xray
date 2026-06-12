package cmd

import (
	"fmt"
	"sort"
	"sync"

	"github.com/spf13/cobra"

	"sub2xray/internal/latency"
	"sub2xray/internal/node"
	"sub2xray/internal/storage"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Benchmark all nodes and rank by latency",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		nodes, err := storage.LoadNodes()
		if err != nil {
			return err
		}

		fmt.Printf("Testing %d nodes...\n", len(nodes))

		const concurrency = 10
		sem := make(chan struct{}, concurrency)
		var mu sync.Mutex
		var wg sync.WaitGroup

		results := make([]node.Node, len(nodes))
		copy(results, nodes)

		for i := range results {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				d := latency.MeasureLatency(results[idx])
				ms := d.Milliseconds()

				mu.Lock()
				results[idx].LatencyMs = ms
				mu.Unlock()

				fmt.Printf("  %-40s %dms\n", truncate(results[idx].Name, 40), ms)
			}(i)
		}
		wg.Wait()

		sort.Slice(results, func(i, j int) bool {
			return results[i].LatencyMs < results[j].LatencyMs
		})

		if err := storage.SaveNodes(results); err != nil {
			return fmt.Errorf("save nodes: %w", err)
		}

		fmt.Println("\nRanking (fastest first):")
		for rank, n := range results {
			latStr := fmt.Sprintf("%dms", n.LatencyMs)
			if n.LatencyMs >= 99999 {
				latStr = "unreachable"
			}
			fmt.Printf("  %2d. %-40s %s\n", rank+1, truncate(n.Name, 40), latStr)
		}
		return nil
	},
}
