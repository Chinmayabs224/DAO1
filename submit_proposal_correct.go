package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	fmt.Println("=== Creating Your DAO Proposal ===")
	fmt.Println()

	// Load private key from environment variable for security
	privateKey := os.Getenv("PROPOSAL_PRIVATE_KEY")
	if privateKey == "" {
		fmt.Println("❌ Error: PROPOSAL_PRIVATE_KEY environment variable not set")
		fmt.Println("Set it with: export PROPOSAL_PRIVATE_KEY=your_key_here")
		return
	}

	// Create proposal with correct format
	proposal := map[string]interface{}{
		"title":         "Community Treasury Fund Allocation",
		"description":   "Allocate 50,000 tokens from treasury for community development initiatives including hackathons, educational content, and developer grants.",
		"proposal_type": 1,    // General governance
		"voting_type":   3,    // Token-weighted voting
		"duration":      604800, // 7 days in seconds
		"threshold":     51,   // 51% threshold
		"metadata_hash": "",   // Empty for now
		"private_key":   privateKey,
	}

	proposalJSON, _ := json.MarshalIndent(proposal, "", "  ")
	fmt.Printf("Proposal Data:\n%s\n", string(proposalJSON))
	fmt.Println()

	// Submit to correct endpoint
	resp, err := http.Post("http://localhost:9000/dao/proposal", 
		"application/json", 
		bytes.NewBuffer(proposalJSON))
	
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		fmt.Println("Make sure blockchain is running: cd projectx && make run")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	fmt.Printf("Response Status: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))
	
	if resp.StatusCode == 200 || resp.StatusCode == 201 {
		fmt.Println("✅ Proposal created successfully!")
		
		var result map[string]interface{}
		json.Unmarshal(body, &result)
		
		if txHash, ok := result["tx_hash"]; ok {
			fmt.Printf("   Transaction Hash: %v\n", txHash)
		}
	} else {
		fmt.Printf("❌ Proposal failed: %s\n", string(body))
	}
	
	fmt.Println()
	fmt.Println("Check your proposal at: http://localhost:9000")
}