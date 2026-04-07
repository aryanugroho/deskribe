package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/aryanugroho/deskribe/cli/pkg/infer"
	"github.com/aryanugroho/deskribe/cli/pkg/openapi"
	"github.com/aryanugroho/deskribe/cli/pkg/provider"
	"github.com/aryanugroho/deskribe/cli/pkg/provider/prisma"
	"github.com/aryanugroho/deskribe/cli/pkg/provider/sql"
	"github.com/aryanugroho/deskribe/cli/pkg/spec"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var runCmdString string
var relationMode string

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generates the unified deskribe.json spec",
	Long:  `Orchestrates runtime adapters and static parsers, merges output into deskribe.json, and produces an OpenAPI 3.x spec.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🚀 deskribe generate starting...")
		fmt.Println()

		unifiedSpec := &spec.DeskribeSpec{
			Service:     viper.GetString("service"),
			Version:     resolveGitSha(),
			GeneratedAt: time.Now(),
			API:         spec.APISpec{},
			Database:    spec.DatabaseSpec{},
		}

		// ── 1. Adapter Runtime Extraction ──────────────────────────
		if runCmdString != "" {
			fmt.Printf(">> Running adapter: %s\n", runCmdString)
			parts := strings.Fields(runCmdString)
			execCmd := exec.Command(parts[0], parts[1:]...)
			execCmd.Env = append(os.Environ(), "DESKRIBE_SCAN=true")

			var stdout, stderr bytes.Buffer
			execCmd.Stdout = &stdout
			execCmd.Stderr = &stderr
			if err := execCmd.Run(); err != nil {
				fmt.Printf("✗ Adapter execution failed: %v\n", err)
				if stderr.Len() > 0 {
					fmt.Println("  stderr:", stderr.String())
				}
			} else {
				apiData, err := os.ReadFile(".deskribe/api.json")
				if err != nil {
					fmt.Println("⚠ No .deskribe/api.json produced by adapter")
				} else {
					if err := json.Unmarshal(apiData, &unifiedSpec.API); err != nil {
						fmt.Printf("✗ Failed to parse api.json: %v\n", err)
					} else {
						fmt.Printf("✔ Captured %d API routes\n", len(unifiedSpec.API.Routes))
					}
				}
			}
		}

		// ── 2. Parser Static Extraction ────────────────────────────
		parserName := viper.GetString("parsers.database")
		if parserName != "" {
			parserPaths := viper.GetStringSlice("parsers.paths")

			var p provider.Parser
			if parserName == "prisma" {
				p = &prisma.Parser{}
			} else if parserName == "sqlc" || parserName == "golang-migrate" || parserName == "supabase" {
				p = &sql.Parser{}
			}

			if p != nil {
				fmt.Printf(">> Parsing database schemas: %s\n", p.Name())
				dbResult, err := p.ExtractDatabase(parserPaths)
				if err != nil {
					fmt.Printf("✗ Parser failed: %v\n", err)
				} else {
					unifiedSpec.Database = *dbResult
					fmt.Printf("✔ Extracted %d tables, %d explicit relations\n",
						len(dbResult.Tables), len(dbResult.Relations))
				}
			} else {
				fmt.Printf("⚠ Unknown parser: %s\n", parserName)
			}
		}

		// ── 3. Relation Auto-Inference ─────────────────────────────
		if relationMode != "strict" {
			inferred := infer.InferRelations(
				unifiedSpec.Database.Tables,
				unifiedSpec.Database.Relations,
			)
			if len(inferred) > 0 {
				unifiedSpec.Database.Relations = append(unifiedSpec.Database.Relations, inferred...)
				fmt.Printf("✔ Inferred %d additional relations (naming conventions)\n", len(inferred))
			}
		}

		// ── 4. Schema Coverage Report ──────────────────────────────
		fmt.Println()
		printCoverageReport(unifiedSpec)

		// ── 5. Write deskribe.json ─────────────────────────────────
		data, err := json.MarshalIndent(unifiedSpec, "", "  ")
		if err != nil {
			fmt.Printf("✗ JSON encoding failed: %v\n", err)
			return
		}

		if err := os.WriteFile("deskribe.json", append(data, '\n'), 0644); err != nil {
			fmt.Printf("✗ Failed to write deskribe.json: %v\n", err)
			return
		}
		fmt.Println()
		fmt.Println("✔ Written: deskribe.json")

		// ── 6. Write OpenAPI 3.x YAML ──────────────────────────────
		oaYaml := openapi.GenerateYAML(unifiedSpec)
		if err := os.WriteFile("openapi.yaml", []byte(oaYaml), 0644); err != nil {
			fmt.Printf("✗ Failed to write openapi.yaml: %v\n", err)
		} else {
			fmt.Println("✔ Written: openapi.yaml")
		}

		fmt.Println()
		fmt.Println("🎉 Generation complete!")
	},
}

func printCoverageReport(s *spec.DeskribeSpec) {
	total := len(s.API.Routes)
	if total == 0 {
		fmt.Println("Schema coverage: No routes captured")
		return
	}

	resolved := 0
	for _, r := range s.API.Routes {
		if r.RequestSchema != "" || r.ResponseSchema != "" {
			resolved++
		}
	}

	pct := 0
	if total > 0 {
		pct = (resolved * 100) / total
	}

	// Build a visual coverage bar (16 chars wide)
	barWidth := 16
	filled := (resolved * barWidth) / total
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	fmt.Printf("Schema coverage:\n")
	fmt.Printf("  %s  %d/%d routes have full schemas (%d%%)\n", bar, resolved, total, pct)

	unresolved := total - resolved
	if unresolved > 0 {
		fmt.Printf("  %d routes are unresolved (x-deskribe-unresolved)\n", unresolved)
		fmt.Println()
		fmt.Println("  To enrich a route:")
		fmt.Println("    Go:  w.SchemaRoute(\"POST\", \"/path\", RequestType{}, ResponseType{}, handler)")
		fmt.Println("    TS:  app.post('/path', schema('RequestType', 'ResponseType'), handler)")
	}
}

func resolveGitSha() string {
	shaCmd := exec.Command("git", "rev-parse", "HEAD")
	var sha bytes.Buffer
	shaCmd.Stdout = &sha
	if err := shaCmd.Run(); err == nil {
		return strings.TrimSpace(sha.String())
	}
	return "unknown"
}

func init() {
	generateCmd.Flags().StringVar(&runCmdString, "cmd", "", "Command to boot the app in scan mode (e.g. 'go run main.go')")
	generateCmd.Flags().StringVar(&relationMode, "relation", "auto", "Relation inference mode: 'auto' or 'strict'")
	rootCmd.AddCommand(generateCmd)
}
