package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	fmt.Println("=== Simple Proposal Test (Fixed) ===")

	// Create proposal with correct parameters
	proposal := map[string]interface{}{
		"title":         "Fixed Test Proposal",
		"description":   "Testing with correct 24-hour duration",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400, // 24 hours minimum
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   "022a4813a415f0e6ff9c2f6dda675c7634db73fbfc2a56a355fccf03f2c4288e",
	}

	proposalJSON, _ := json.MarshalIndent(proposal, "", "  ")
	fmt.Printf("Creating proposal:\n%s\n\n", string(proposalJSON))

	// Submit proposal
	resp, err := http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error submitting proposal: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Response Status: %s\n", resp.Status)
	fmt.Printf("Response Body: %s\n", string(body))

	if resp.StatusCode == 200 {
		fmt.Println("✅ Proposal submitted successfully!")
		fmt.Println("⏳ Waiting 15 seconds for processing...")

		for i := 1; i <= 3; i++ {
			time.Sleep(5 * time.Second)
			fmt.Printf(".")
		}
		fmt.Println()

		// Check if it appears in the list
		fmt.Println("🔍 Checking proposal list...")
		checkResp, err := http.Get("http://localhost:9000/dao/proposals")
		if err != nil {
			fmt.Printf("❌ Error checking proposals: %v\n", err)
			return
		}
		defer checkResp.Body.Close()

		checkBody, _ := io.ReadAll(checkResp.Body)
		fmt.Printf("Proposals list: %s\n", string(checkBody))

		// Parse the response
		var proposals []interface{}
		if err := json.Unmarshal(checkBody, &proposals); err == nil {
			if len(proposals) > 0 {
				fmt.Printf("🎉 SUCCESS! Found %d proposal(s)\n", len(proposals))
			} else {
				fmt.Println("❌ Still no proposals found")
			}
		} else {
			fmt.Printf("❌ Error parsing proposals: %v\n", err)
		}
	} else {
		fmt.Printf("❌ Proposal submission failed with status: %s\n", resp.Status)
	}
}
