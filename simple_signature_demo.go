package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

func main() {
	fmt.Println("=== How Signatures Work in ProjectX Blockchain ===")
	fmt.Println()

	// Step 1: Generate key pair
	fmt.Println("1. 🔑 Generate ECDSA Key Pair (P256 Curve)")
	privateKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	publicKeyBytes := elliptic.MarshalCompressed(privateKey.PublicKey, privateKey.PublicKey.X, privateKey.PublicKey.Y)
	
	fmt.Printf("   Private Key: %x\n", privateKey.D.Bytes())
	fmt.Printf("   Public Key:  %x\n", publicKeyBytes)
	fmt.Println()

	// Step 2: Create transaction data
	fmt.Println("2. 📝 Create Transaction Data")
	txData := "DAO Proposal: Increase block rewards by 15%"
	fmt.Printf("   Transaction: %s\n", txData)
	fmt.Println()

	// Step 3: Hash the data
	fmt.Println("3. 🔨 Hash Transaction with SHA256")
	hash := sha256.Sum256([]byte(txData))
	fmt.Printf("   SHA256 Hash: %x\n", hash)
	fmt.Println()

	// Step 4: Sign the hash
	fmt.Println("4. ✍️  Sign Hash with Private Key")
	r, s, _ := ecdsa.Sign(rand.Reader, privateKey, hash[:])
	fmt.Printf("   Signature R: %x\n", r.Bytes())
	fmt.Printf("   Signature S: %x\n", s.Bytes())
	fmt.Println()

	// Step 5: Verify signature
	fmt.Println("5. ✅ Verify Signature with Public Key")
	isValid := ecdsa.Verify(&privateKey.PublicKey, hash[:], r, s)
	fmt.Printf("   Signature Valid: %t\n", isValid)
	fmt.Println()

	// Step 6: Show what happens with wrong data
	fmt.Println("6. ❌ Demonstrate Tampering Detection")
	tamperedData := "DAO Proposal: Increase block rewards by 50%"
	tamperedHash := sha256.Sum256([]byte(tamperedData))
	
	fmt.Printf("   Original:  %s\n", txData)
	fmt.Printf("   Tampered:  %s\n", tamperedData)
	
	isTamperedValid := ecdsa.Verify(&privateKey.PublicKey, tamperedHash[:], r, s)
	fmt.Printf("   Tampered Signature Valid: %t\n", isTamperedValid)
	fmt.Println()

	// Step 7: Explain the process
	fmt.Println("7. 📚 How ProjectX Uses This:")
	fmt.Println("   • Every transaction is signed with your private key")
	fmt.Println("   • Network verifies signatures using your public key")
	fmt.Println("   • Your address is derived from your public key")
	fmt.Println("   • Only you can spend from your address")
	fmt.Println("   • Tampering is mathematically impossible")
	fmt.Println()

	// Step 8: Show address derivation
	fmt.Println("8. 🏠 Address Derivation")
	addressHash := sha256.Sum256(publicKeyBytes)
	address := addressHash[len(addressHash)-20:] // Last 20 bytes
	fmt.Printf("   Your Address: %x\n", address)
	fmt.Println()

	fmt.Println("=== Summary ===")
	fmt.Println("Private Key → Sign Transaction")
	fmt.Println("Public Key  → Verify Signature + Derive Address") 
	fmt.Println("Address     → Receive Tokens + Identify Account")
}