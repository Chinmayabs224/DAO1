package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Testing transaction flow...")

	// Create a proposal
	proposal := map[string]interface{}{
		"title":         fmt.Sprintf("Mempool Test %d", time.Now().Unix()),
		"description":   "Testing if transactions reach the mempool",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400,
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   fmt.Sprintf("%064d", time.Now().Unix()%1000000),
	}

	proposalJSON, _ := json.Marshal(proposal)

	fmt.Println("Creating proposal...")
	resp, err := http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Printf("✅ Proposal created with hash: %s\n", result["tx_hash"])

	// Wait for a few block cycles
	fmt.Println("Waiting for transaction to be processed...")
	time.Sleep(15 * time.Second)

	// Check if proposal appears
	resp, err = http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ Error checking proposals: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var proposals []interface{}
	json.NewDecoder(resp.Body).Decode(&proposals)

	fmt.Printf("Found %d proposals\n", len(proposals))

	if len(proposals) > 0 {
		fmt.Println("✅ Success! Proposals are being processed correctly.")
		for i, p := range proposals {
			if pMap, ok := p.(map[string]interface{}); ok {
				fmt.Printf("  Proposal %d: %s\n", i+1, pMap["title"])
			}
		}
	} else {
		fmt.Println("❌ No proposals found. The transaction may not be reaching the blockchain or DAO processing.")
	}
}
