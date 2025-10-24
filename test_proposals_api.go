package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Testing DAO Proposals API...")

	// Wait a moment for server to be ready
	time.Sleep(2 * time.Second)

	// Test the proposals endpoint
	resp, err := http.Get("http://localhost:9000/dao/proposals")
	if err != nil {
		fmt.Printf("❌ Error connecting to API: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ API Response Status: %s\n", resp.Status)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return
	}

	fmt.Printf("📄 Response Body: %s\n", string(body))

	if len(body) == 0 || string(body) == "null" || string(body) == "[]" {
		fmt.Println("⚠️  No proposals found - this is expected if no proposals have been created yet")
	} else {
		fmt.Println("✅ Proposals data received successfully")
	}
}
