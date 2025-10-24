package main

import (
	"encoding/hex"
	"fmt"
	"time"

	"github.com/BOCK-CHAIN/BockChain/core"
	"github.com/BOCK-CHAIN/BockChain/crypto"
	"github.com/BOCK-CHAIN/BockChain/dao"
	"github.com/BOCK-CHAIN/BockChain/types"
)

// Mimic the privateKeyFromHex function from the API
func privateKeyFromHex(hexStr string) (crypto.PrivateKey, error) {
	b, err := hex.DecodeString(hexStr)
	if err != nil {
		return crypto.PrivateKey{}, fmt.Errorf("invalid private key hex format")
	}

	if len(b) != 32 {
		return crypto.PrivateKey{}, fmt.Errorf("private key must be 32 bytes, got %d", len(b))
	}

	// Pad with zeros if necessary
	if len(b) < 32 {
		padded := make([]byte, 32)
		copy(padded[32-len(b):], b)
		b = padded
	}

	// Create our private key from the bytes
	privKey, err := crypto.NewPrivateKeyFromBytes(b)
	if err != nil {
		return crypto.PrivateKey{}, fmt.Errorf("failed to create private key: %v", err)
	}
	return privKey, nil
}

func main() {
	fmt.Println("Testing API transaction creation process...")

	// Mimic exactly what the API does
	hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	// Parse private key (same as API)
	privKey, err := privateKeyFromHex(hexKey)
	if err != nil {
		fmt.Printf("❌ Error parsing private key: %v\n", err)
		return
	}

	fmt.Printf("✅ Private key parsed: %s\n", privKey.PublicKey().String())

	// Parse metadata hash (same as API)
	var metadataHash types.Hash
	// Empty metadata hash in our test

	// Create proposal transaction (same as API)
	proposalTx := &dao.ProposalTx{
		Fee:          1000, // Fixed fee for now
		Title:        "API Mimic Test",
		Description:  "Testing API transaction creation",
		ProposalType: dao.ProposalType(1),
		VotingType:   dao.VotingType(1),
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400,
		Threshold:    50,
		MetadataHash: metadataHash,
	}

	// Create and sign transaction (same as API)
	tx := &core.Transaction{
		TxInner: proposalTx,
		To:      crypto.PublicKey{}, // DAO contract address
		Value:   0,
	}

	if err := tx.Sign(privKey); err != nil {
		fmt.Printf("❌ Error signing transaction: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction created and signed\n")
	fmt.Printf("   Hash: %s\n", tx.Hash(core.TxHasher{}).String())
	fmt.Printf("   From: %s\n", tx.From.String())
	fmt.Printf("   TxInner type: %T\n", tx.TxInner)

	// Verify transaction
	if err := tx.Verify(); err != nil {
		fmt.Printf("❌ Transaction verification failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction verification passed\n")

	// Test DAO transaction detection
	switch tx.TxInner.(type) {
	case *dao.ProposalTx:
		fmt.Printf("✅ Transaction recognized as *dao.ProposalTx\n")
	default:
		fmt.Printf("❌ Transaction not recognized as DAO transaction. Type: %T\n", tx.TxInner)
	}

	fmt.Printf("\nThis transaction should work the same as the API creates.\n")
	fmt.Printf("If this works but the API doesn't, there's an issue with the server's transaction processing.\n")
}
