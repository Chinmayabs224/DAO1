package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type ProposalRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Fee          int64  `json:"fee"`
	ProposalType byte   `json:"proposalType"`
	VotingType   byte   `json:"votingType"`
	StartTime    int64  `json:"startTime"`
	EndTime      int64  `json:"endTime"`
	Threshold    uint64 `json:"threshold"`
}

func main() {
	// Create a sample proposal for increasing block rewards
	now := time.Now().Unix()
	
	proposal := ProposalRequest{
		Title:        "Increase Block Rewards by 15%",
		Description:  "This proposal aims to increase block rewards from the current rate to support network security and incentivize more validators to join the network. The increase will help maintain decentralization and ensure robust network operation as we scale.",
		Fee:          1000, // Fee in smallest unit
		ProposalType: 0x04, // Parameter type proposal
		VotingType:   0x03, // Token-weighted voting
		StartTime:    now + 3600,    // Start in 1 hour
		EndTime:      now + 604800,  // End in 7 days
		Threshold:    51,    // 51% threshold for passing
	}

	// Convert to JSON for API call
	jsonData, err := json.MarshalIndent(proposal, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Sample DAO Proposal ===")
	fmt.Println()
	fmt.Printf("Proposal JSON:\n%s\n", string(jsonData))
	fmt.Println()
	fmt.Println("=== cURL Command to Submit ===")
	fmt.Printf(`curl -X POST http://localhost:9000/dao/proposals \
  -H "Content-Type: application/json" \
  -d '%s'`, string(jsonData))
	fmt.Println()
	fmt.Println()
	fmt.Println("=== Alternative Simple Proposal ===")
	
	// Simple proposal format (matching README example)
	simpleProposal := map[string]interface{}{
		"title":       "Community Treasury Fund Allocation",
		"description": "Allocate 50,000 tokens from treasury for community development initiatives including hackathons, educational content, and developer grants.",
		"fee":         1000,
	}
	
	simpleJSON, _ := json.MarshalIndent(simpleProposal, "", "  ")
	fmt.Printf("Simple JSON:\n%s\n", string(simpleJSON))
	fmt.Println()
	fmt.Printf(`curl -X POST http://localhost:9000/dao/proposals \
  -H "Content-Type: application/json" \
  -d '%s'`, string(simpleJSON))
	fmt.Println()
}