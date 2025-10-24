package main

import (
	"fmt"
	"time"

	"github.com/BOCK-CHAIN/BockChain/core"
	"github.com/BOCK-CHAIN/BockChain/crypto"
	"github.com/BOCK-CHAIN/BockChain/dao"
	"github.com/BOCK-CHAIN/BockChain/types"
)

func main() {
	fmt.Println("Testing transaction verification...")

	// Create a private key
	privKey := crypto.GeneratePrivateKey()
	fmt.Printf("Private key created: %s\n", privKey.PublicKey().String())

	// Create a proposal transaction
	proposal := &dao.ProposalTx{
		Fee:          1000,
		Title:        "Test Proposal",
		Description:  "Testing transaction verification",
		ProposalType: dao.ProposalType(1),
		VotingType:   dao.VotingType(1),
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400,
		Threshold:    50,
		MetadataHash: types.Hash{},
	}

	// Create transaction
	tx := &core.Transaction{
		TxInner: proposal,
		To:      crypto.PublicKey{},
		Value:   0,
	}

	fmt.Printf("Transaction created with TxInner type: %T\n", tx.TxInner)

	// Sign transaction
	if err := tx.Sign(privKey); err != nil {
		fmt.Printf("❌ Error signing transaction: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction signed successfully\n")
	fmt.Printf("   From: %s\n", tx.From.String())
	fmt.Printf("   Hash: %s\n", tx.Hash(core.TxHasher{}).String())

	// Verify transaction
	if err := tx.Verify(); err != nil {
		fmt.Printf("❌ Transaction verification failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction verification passed\n")

	// Test DAO transaction detection
	fmt.Printf("Testing DAO transaction detection...\n")

	// Simulate the blockchain's isDAOTransaction check
	isDAO := false
	switch tx.TxInner.(type) {
	case dao.ProposalTx:
		isDAO = true
		fmt.Printf("✅ Transaction recognized as dao.ProposalTx\n")
	case *dao.ProposalTx:
		isDAO = true
		fmt.Printf("✅ Transaction recognized as *dao.ProposalTx\n")
	default:
		fmt.Printf("❌ Transaction not recognized as DAO transaction. Type: %T\n", tx.TxInner)
	}

	if isDAO {
		fmt.Printf("✅ Transaction would be processed as DAO transaction\n")
	} else {
		fmt.Printf("❌ Transaction would NOT be processed as DAO transaction\n")
	}
}
