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
	fmt.Println("=== Submit Proposal and Vote ===")
	fmt.Println()

	// Step 1: Create proposal
	fmt.Println("1. Creating your proposal...")
	
	proposal := map[string]interface{}{
		"title":       "Community Treasury Fund Allocation",
		"description": "Allocate 50,000 tokens from treasury for community development initiatives including hackathons, educational content, and developer grants.",
		"fee":         1000,
	}

	proposalJSON, _ := json.Marshal(proposal)
	
	resp, err := http.Post("http://localhost:9000/dao/proposals", 
		"application/json", 
		bytes.NewBuffer(proposalJSON))
	
	if err != nil {
		fmt.Printf("❌ Error creating proposal: %v\n", err)
		fmt.Println("Make sure blockchain is running: cd projectx && make run")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode == 200 || resp.StatusCode == 201 {
		fmt.Println("✅ Proposal created successfully!")
		
		var result map[string]interface{}
		json.Unmarshal(body, &result)
		
		if proposalId, ok := result["proposalId"]; ok {
			fmt.Printf("   Proposal ID: %v\n", proposalId)
			
			// Step 2: Wait a moment then vote
			fmt.Println()
			fmt.Println("2. Voting on your proposal...")
			time.Sleep(2 * time.Second)
			
			vote := map[string]interface{}{
				"proposalId": proposalId,
				"choice":     "yes",
				"fee":        500,
			}
			
			voteJSON, _ := json.Marshal(vote)
			
			voteResp, err := http.Post("http://localhost:9000/dao/vote",
				"application/json",
				bytes.NewBuffer(voteJSON))
			
			if err != nil {
				fmt.Printf("❌ Error voting: %v\n", err)
				return
			}
			defer voteResp.Body.Close()
			
			voteBody, _ := io.ReadAll(voteResp.Body)
			
			if voteResp.StatusCode == 200 || voteResp.StatusCode == 201 {
				fmt.Println("✅ Vote cast successfully!")
				fmt.Printf("   Vote response: %s\n", string(voteBody))
			} else {
				fmt.Printf("❌ Vote failed (Status %d): %s\n", voteResp.StatusCode, string(voteBody))
			}
		}
	} else {
		fmt.Printf("❌ Proposal failed (Status %d): %s\n", resp.StatusCode, string(body))
	}
	
	fmt.Println()
	fmt.Println("3. Check results at: http://localhost:9000")
}