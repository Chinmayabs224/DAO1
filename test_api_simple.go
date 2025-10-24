package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Testing API with simple proposal...")

	// Create a simple proposal
	proposal := map[string]interface{}{
		"title":         "API Test Proposal",
		"description":   "Testing if the API works with zero token threshold",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400,
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}

	proposalJSON, _ := json.Marshal(proposal)

	fmt.Println("Sending proposal to API...")
	resp, err := http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("❌ API returned status %d\n", resp.StatusCode)
		// Read response body for error details
		var errorResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorResp)
		fmt.Printf("   Error: %v\n", errorResp)
		return
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Printf("✅ Proposal created successfully\n")
	fmt.Printf("   Message: %s\n", result["message"])
	fmt.Printf("   TX Hash: %s\n", result["tx_hash"])

	// Wait for processing
	fmt.Println("\nWaiting for transaction to be processed...")

	for i := 0; i < 30; i++ {
		time.Sleep(1 * time.Second)

		resp, err := http.Get("http://localhost:9000/dao/proposals")
		if err != nil {
			fmt.Printf("❌ Error checking proposals: %v\n", err)
			continue
		}

		var proposals []interface{}
		json.NewDecoder(resp.Body).Decode(&proposals)
		resp.Body.Close()

		fmt.Printf("   Check %d: Found %d proposal(s)\n", i+1, len(proposals))

		if len(proposals) > 0 {
			fmt.Printf("✅ Success! Found proposals:\n")
			for j, p := range proposals {
				if pMap, ok := p.(map[string]interface{}); ok {
					fmt.Printf("   %d. %s\n", j+1, pMap["title"])
				}
			}
			return
		}
	}

	fmt.Println("❌ No proposals found after 30 seconds")
}
