package cmd

import (
	"fmt"

	"github.com/aryanugroho/deskribe/cli/pkg/detect"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize Deskribe in the current directory",
	Long:  `Auto-detects Prisma, Gin, Chi, Express, golang-migrate, sqlc and writes deskribe.config.json.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Scanning repository...")
		stack, err := detect.Scan(".")
		if err != nil {
			fmt.Printf("Detection error: %v\n", err)
			return
		}
		cfg := detect.BuildConfig(stack)

		viper.Set("service", cfg.Service)
		viper.Set("monorepo", cfg.Monorepo)
		viper.Set("adapters", cfg.Adapters)
		viper.Set("parsers", cfg.Parsers)
		viper.Set("confidence_threshold", cfg.Threshold)
		viper.Set("cloud", cfg.Cloud)

		if err := viper.SafeWriteConfigAs("deskribe.config.json"); err != nil {
			fmt.Printf("Error writing config: %v\n", err)
		} else {
			fmt.Println("✔ deskribe.config.json generated successfully!")
			fmt.Printf("  -> Detected Parser: %s\n", cfg.Parsers.Database)
			fmt.Printf("  -> Detected Adapter: %s\n", cfg.Adapters.Framework)
		}
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
