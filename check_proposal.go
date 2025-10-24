package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	fmt.Println("=== Checking Your DAO Proposals ===")
	fmt.Println()

	// Get all proposals
	resp, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("Error connecting to API: %v\n", err)
		fmt.Println("Make sure ProjectX blockchain is running: make run")
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("API Error (Status %d): %s\n", resp.StatusCode, string(body))
		return
	}

	// Parse JSON response
	var proposals []map[string]interface{}
	err = json.Unmarshal(body, &proposals)
	if err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		fmt.Printf("Raw response: %s\n", string(body))
		return
	}

	if len(proposals) == 0 {
		fmt.Println("No proposals found.")
		fmt.Println()
		fmt.Println("Create a proposal with:")
		fmt.Println(`curl -X POST http://localhost:9000/dao/proposals \`)
		fmt.Println(`  -H "Content-Type: application/json" \`)
		fmt.Println(`  -d '{"title": "Test Proposal", "description": "My first proposal", "fee": 1000}'`)
		return
	}

	fmt.Printf("Found %d proposal(s):\n", len(proposals))
	fmt.Println()

	for i, proposal := range proposals {
		fmt.Printf("Proposal #%d:\n", i+1)
		if id, ok := proposal["id"]; ok {
			fmt.Printf("  ID: %v\n", id)
		}
		if title, ok := proposal["title"]; ok {
			fmt.Printf("  Title: %v\n", title)
		}
		if desc, ok := proposal["description"]; ok {
			fmt.Printf("  Description: %v\n", desc)
		}
		if status, ok := proposal["status"]; ok {
			fmt.Printf("  Status: %v\n", status)
		}
		if votes, ok := proposal["votes"]; ok {
			fmt.Printf("  Votes: %v\n", votes)
		}
		fmt.Println()

		// Show how to vote on this proposal
		if id, ok := proposal["id"]; ok {
			fmt.Printf("Vote on this proposal:\n")
			fmt.Printf(`curl -X POST http://localhost:9000/dao/vote \`)
			fmt.Println()
			fmt.Printf(`  -H "Content-Type: application/json" \`)
			fmt.Println()
			fmt.Printf(`  -d '{"proposalId": "%v", "choice": "yes", "fee": 500}'`, id)
			fmt.Println()
			fmt.Println()
		}
	}
}