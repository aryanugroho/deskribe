package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/aryanugroho/deskribe/cli/pkg/drift"
	"github.com/aryanugroho/deskribe/cli/pkg/spec"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Detects specification drift",
	Long:  `Compares current spec against the baseline in Git. Outputs human-readable drift report.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Analyzing specification drift natively...")

		// 1. Fetch current deskribe.json from disk
		data, err := os.ReadFile("deskribe.json")
		if err != nil {
			fmt.Printf("✗ Missing local deskribe.json. (Did you run 'deskribe generate'?). Error: %v\n", err)
			return
		}
		
		var currentSpec *spec.DeskribeSpec
		if err := json.Unmarshal(data, &currentSpec); err != nil {
			fmt.Printf("✗ Invalid deskribe.json structure natively detected: %v\n", err)
			return
		}

		// 2. Fetch baseline via Git natively dynamically mapping
		var baselineSpec *spec.DeskribeSpec
		gitCmd := exec.Command("git", "show", "HEAD:deskribe.json")
		var out bytes.Buffer
		gitCmd.Stdout = &out
		
		if err := gitCmd.Run(); err != nil {
			fmt.Println("⚠ Failed to load baseline spec from HEAD. Is deskribe.json checked into git?")
			// Provide empty baseline to highlight everything as "added"
			baselineSpec = &spec.DeskribeSpec{}
		} else {
			if err := json.Unmarshal(out.Bytes(), &baselineSpec); err != nil {
				fmt.Printf("⚠ Invalid baseline spec mapping in HEAD natively: %v\n", err)
				return
			}
		}

		// 3. Diff Engine Logic Comparison
		diffs := drift.DiffSpec(baselineSpec, currentSpec)

		fmt.Println("\n>> Drift Report:")
		for _, d := range diffs {
			fmt.Println(d)
		}
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
}
