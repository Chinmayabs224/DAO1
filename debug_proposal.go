package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	fmt.Println("=== Debugging Proposal Issue ===")
	fmt.Println()

	// Check if API is responding
	fmt.Println("1. Testing API connectivity...")
	resp, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ API not accessible: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("✅ API Response Status: %d\n", resp.StatusCode)
	fmt.Printf("✅ API Response Body: %s\n", string(body))
	
	// Parse response
	var proposals []interface{}
	if err := json.Unmarshal(body, &proposals); err != nil {
		fmt.Printf("❌ Failed to parse JSON: %v\n", err)
		return
	}
	
	fmt.Printf("✅ Proposals found: %d\n", len(proposals))
	
	if len(proposals) == 0 {
		fmt.Println()
		fmt.Println("🔍 Possible Issues:")
		fmt.Println("   1. Proposal transaction not processed by blockchain")
		fmt.Println("   2. DAO system not properly initialized")
		fmt.Println("   3. Transaction failed validation")
		fmt.Println("   4. Blockchain not running or restarted")
		fmt.Println()
		fmt.Println("💡 Solutions:")
		fmt.Println("   1. Check if blockchain is running: make run")
		fmt.Println("   2. Try creating proposal again")
		fmt.Println("   3. Check blockchain logs for errors")
	} else {
		fmt.Println()
		fmt.Println("✅ Proposals exist! Details:")
		for i, proposal := range proposals {
			fmt.Printf("   Proposal %d: %+v\n", i+1, proposal)
		}
	}
}