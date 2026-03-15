package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

type Result struct {
	Phishing   int     `json:"phishing"`
	Confidence float64 `json:"confidence"`
	Source     string  `json:"source"`
}

var checkCmd = &cobra.Command{
	Use:   "check [url]",
	Short: "Check if a URL is phishing or safe",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]

		body := `{"url": "` + url + `"}`

		resp, err := http.Post(
			"http://localhost:5000/predict",
			"application/json",
			strings.NewReader(body),
		)
		if err != nil {
			fmt.Println("Error — is the Flask server running?", err)
			return
		}
		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading response:", err)
			return
		}

		var result Result
		json.Unmarshal(data, &result)
		confidence := result.Confidence * 100
		if result.Phishing == 1 {
			fmt.Printf("[!] PHISHING  %.0f%% confidence  (%s)\n", confidence, result.Source)
		} else {
			fmt.Printf("[✓] SAFE      %.0f%% confidence  (%s)\n", confidence, result.Source)
		}
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
