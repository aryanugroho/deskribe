package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

var pushMessage string

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push specification natively to Deskribe Portal",
	Long:  `Uploads deskribe.json to the configured synchronization API securely mapping outputs.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🚀 deskribe push executing natively...")

		data, err := os.ReadFile("deskribe.json")
		if err != nil {
			fmt.Printf("✗ Missing local deskribe.json explicitly (did you run 'deskribe generate'?): %v\n", err)
			return
		}

		// Inject ADR message into payload if provided
		var payload map[string]interface{}
		if err := json.Unmarshal(data, &payload); err == nil {
			if pushMessage != "" {
				payload["adr_message"] = pushMessage
				data, _ = json.Marshal(payload)
			}
		}

		token := os.Getenv("DESKRIBE_TOKEN")
		if token == "" {
			fmt.Println("⚠ Warning: DESKRIBE_TOKEN not set. Push may be rejected by enterprise-enabled portals.")
		}

		targetURL := "http://localhost:3030/api/v1/sync"
		
		fmt.Printf(">> Transmitting securely (%d bytes) to %s API natively...\n", len(data), targetURL)
		
		req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(data))
		if err != nil {
			fmt.Printf("✗ Failed to create request: %v\n", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
		}

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("✗ Post transmission failed securely: %v\n", err)
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			fmt.Printf("✗ Portal rejected connection cleanly: [HTTP %d] %s\n", resp.StatusCode, string(body))
		} else {
			fmt.Println(">> 🎉 Specification synced perfectly across upstream bounds!")
			fmt.Printf(">> Response: %s\n", string(body))
		}
	},
}

func init() {
	pushCmd.Flags().StringVarP(&pushMessage, "message", "m", "", "Record an Architectural Decision Record (ADR) message with this push")
	rootCmd.AddCommand(pushCmd)
}
