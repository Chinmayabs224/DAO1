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
	fmt.Println("=== API Test with Correct Parameters ===")

	// Create proposal with correct parameters
	proposal := map[string]interface{}{
		"title":         "API Test Proposal",
		"description":   "Testing API with correct parameters",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400, // 24 hours minimum
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   "022a4813a415f0e6ff9c2f6dda675c7634db73fbfc2a56a355fccf03f2c4288e",
	}

	proposalJSON, _ := json.Marshal(proposal)
	fmt.Printf("Creating proposal with 24-hour duration...\n")

	resp, err := http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error creating proposal: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("✅ Proposal creation response: %s\n", string(body))

	// Wait for block processing
	fmt.Println("\n⏳ Waiting 10 seconds for block processing...")
	time.Sleep(10 * time.Second)

	// Check proposals
	fmt.Println("\n🔍 Checking proposals...")
	resp2, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ Error checking proposals: %v\n", err)
		return
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	fmt.Printf("📋 Proposals: %s\n", string(body2))

	// Parse and count
	var proposals []interface{}
	if err := json.Unmarshal(body2, &proposals); err == nil {
		fmt.Printf("📊 Found %d proposal(s)\n", len(proposals))
		if len(proposals) > 0 {
			fmt.Println("🎉 SUCCESS! Proposal was created and is visible!")
		} else {
			fmt.Println("❌ Still no proposals visible")
		}
	}
}
