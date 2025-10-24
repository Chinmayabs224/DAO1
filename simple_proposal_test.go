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
	fmt.Println("=== Simple Proposal Test ===")
	fmt.Println()

	// Create a very simple proposal
	proposal := map[string]interface{}{
		"title":         "Test Proposal",
		"description":   "Simple test proposal",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      3600, // 1 hour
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
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Response Status: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))
	
	if resp.StatusCode == 200 {
		fmt.Println("✅ Proposal submitted successfully!")
		
		// Wait a moment for processing
		fmt.Println("⏳ Waiting 3 seconds for processing...")
		time.Sleep(3 * time.Second)
		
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
		
		var proposals []interface{}
		if err := json.Unmarshal(checkBody, &proposals); err == nil {
			if len(proposals) > 0 {
				fmt.Printf("✅ Found %d proposal(s)!\n", len(proposals))
			} else {
				fmt.Println("❌ Still no proposals found - blockchain may not be processing DAO transactions")
			}
		}
	} else {
		fmt.Printf("❌ Proposal submission failed: %s\n", string(body))
	}
}