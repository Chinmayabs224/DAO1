package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Test 1: Check if API is responding
	fmt.Println("1. Testing API connectivity...")
	resp, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ API not accessible: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("❌ API returned status %d\n", resp.StatusCode)
		return
	}

	fmt.Println("✅ API is accessible")

	// Test 2: Create a proposal with unique data
	fmt.Println("\n2. Creating a unique proposal...")

	proposal := map[string]interface{}{
		"title":         fmt.Sprintf("Debug Proposal %d", time.Now().Unix()),
		"description":   fmt.Sprintf("Debug proposal created at %s", time.Now().Format(time.RFC3339)),
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400,
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   fmt.Sprintf("%064d", time.Now().Unix()%1000000), // Unique private key
	}

	proposalJSON, _ := json.Marshal(proposal)

	resp, err = http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error creating proposal: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("❌ Proposal creation failed with status %d\n", resp.StatusCode)
		return
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Printf("✅ Proposal created: %s\n", result["message"])
	fmt.Printf("   Transaction hash: %s\n", result["tx_hash"])

	// Test 3: Wait and check if proposal appears
	fmt.Println("\n3. Waiting for proposal to be processed...")

	for i := 0; i < 10; i++ {
		time.Sleep(2 * time.Second)

		resp, err := http.Get("http://localhost:9000/dao/proposals")
		if err != nil {
			fmt.Printf("❌ Error checking proposals: %v\n", err)
			continue
		}

		var proposals []interface{}
		json.NewDecoder(resp.Body).Decode(&proposals)
		resp.Body.Close()

		fmt.Printf("   Attempt %d: Found %d proposal(s)\n", i+1, len(proposals))

		if len(proposals) > 0 {
			fmt.Printf("✅ Found %d proposal(s)!\n", len(proposals))
			return
		}
	}

	fmt.Println("❌ No proposals found after 20 seconds - there may be an issue with transaction processing")
}
