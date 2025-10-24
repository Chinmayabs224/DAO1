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
	fmt.Println("=== Transaction Flow Debug ===")

	// Step 1: Check mempool before creating proposal
	fmt.Println("\n1. Checking mempool before proposal...")
	checkMempool()

	// Step 2: Create proposal
	fmt.Println("\n2. Creating proposal...")
	proposal := map[string]interface{}{
		"title":         "Debug Test Proposal",
		"description":   "Testing transaction flow",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      3600,
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   "022a4813a415f0e6ff9c2f6dda675c7634db73fbfc2a56a355fccf03f2c4288e",
	}

	proposalJSON, _ := json.Marshal(proposal)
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

	// Step 3: Check mempool after creating proposal
	fmt.Println("\n3. Checking mempool after proposal...")
	checkMempool()

	// Step 4: Wait for block creation and check multiple times
	fmt.Println("\n4. Monitoring for 30 seconds...")
	for i := 1; i <= 6; i++ {
		time.Sleep(5 * time.Second)
		fmt.Printf("\n--- Check %d (after %d seconds) ---\n", i, i*5)
		checkMempool()
		checkProposals()
	}
}

func checkMempool() {
	// This would require a mempool endpoint, which might not exist
	// For now, we'll just note this
	fmt.Println("📝 Mempool check (endpoint not available)")
}

func checkProposals() {
	resp, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ Error checking proposals: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("📋 Proposals: %s\n", string(body))

	// Parse and count
	var proposals []interface{}
	if err := json.Unmarshal(body, &proposals); err == nil {
		fmt.Printf("📊 Found %d proposal(s)\n", len(proposals))
	}
}
