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
	fmt.Println("=== Test Faucet and Proposal Creation ===")

	// Step 1: Get tokens from faucet
	userAddress := "022a4813a415f0e6ff9c2f6dda675c7634db73fbfc2a56a355fccf03f2c4288e"

	fmt.Println("1. Getting tokens from faucet...")
	faucetReq := map[string]interface{}{
		"address": userAddress,
		"amount":  10000,
	}

	faucetJSON, _ := json.Marshal(faucetReq)
	resp, err := http.Post("http://localhost:9000/dao/token/faucet",
		"application/json",
		bytes.NewBuffer(faucetJSON))

	if err != nil {
		fmt.Printf("❌ Error calling faucet: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("💰 Faucet response: %s\n", string(body))

	// Step 2: Create proposal
	fmt.Println("\n2. Creating proposal...")
	proposal := map[string]interface{}{
		"title":         "Faucet Test Proposal",
		"description":   "Testing with faucet tokens",
		"proposal_type": 1,
		"voting_type":   1,
		"duration":      86400, // 24 hours
		"threshold":     50,
		"metadata_hash": "",
		"private_key":   userAddress,
	}

	proposalJSON, _ := json.Marshal(proposal)
	resp2, err := http.Post("http://localhost:9000/dao/proposal",
		"application/json",
		bytes.NewBuffer(proposalJSON))

	if err != nil {
		fmt.Printf("❌ Error creating proposal: %v\n", err)
		return
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	fmt.Printf("📝 Proposal response: %s\n", string(body2))

	// Step 3: Wait and check proposals
	fmt.Println("\n3. Waiting 10 seconds for processing...")
	time.Sleep(10 * time.Second)

	fmt.Println("\n4. Checking proposals...")
	resp3, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ Error checking proposals: %v\n", err)
		return
	}
	defer resp3.Body.Close()

	body3, _ := io.ReadAll(resp3.Body)
	fmt.Printf("📋 Proposals: %s\n", string(body3))

	// Parse and count
	var proposals []interface{}
	if err := json.Unmarshal(body3, &proposals); err == nil {
		fmt.Printf("📊 Found %d proposal(s)\n", len(proposals))
		if len(proposals) > 0 {
			fmt.Println("🎉 SUCCESS! The complete flow works!")
		} else {
			fmt.Println("❌ Still no proposals visible")
		}
	}
}
