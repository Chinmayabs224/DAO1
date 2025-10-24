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

func main() {
	fmt.Println("Testing transaction creation...")

	// Test 1: Create different private keys
	privKey1 := crypto.GeneratePrivateKey()
	privKey2 := crypto.GeneratePrivateKey()

	fmt.Printf("Private Key 1: %s\n", hex.EncodeToString([]byte(privKey1.PublicKey())))
	fmt.Printf("Private Key 2: %s\n", hex.EncodeToString([]byte(privKey2.PublicKey())))

	// Test 2: Create proposals with different data
	proposal1 := &dao.ProposalTx{
		Fee:          1000,
		Title:        "Test Proposal 1",
		Description:  "First test proposal",
		ProposalType: dao.ProposalType(1),
		VotingType:   dao.VotingType(1),
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400,
		Threshold:    50,
		MetadataHash: types.Hash{},
	}

	proposal2 := &dao.ProposalTx{
		Fee:          1000,
		Title:        "Test Proposal 2",
		Description:  "Second test proposal",
		ProposalType: dao.ProposalType(1),
		VotingType:   dao.VotingType(1),
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400,
		Threshold:    50,
		MetadataHash: types.Hash{},
	}

	// Test 3: Create transactions
	tx1 := &core.Transaction{
		TxInner: proposal1,
		To:      crypto.PublicKey{},
		Value:   0,
	}

	tx2 := &core.Transaction{
		TxInner: proposal2,
		To:      crypto.PublicKey{},
		Value:   0,
	}

	// Test 4: Sign transactions
	if err := tx1.Sign(privKey1); err != nil {
		fmt.Printf("❌ Error signing tx1: %v\n", err)
		return
	}

	if err := tx2.Sign(privKey2); err != nil {
		fmt.Printf("❌ Error signing tx2: %v\n", err)
		return
	}

	// Test 5: Check transaction hashes
	hash1 := tx1.Hash(core.TxHasher{})
	hash2 := tx2.Hash(core.TxHasher{})

	fmt.Printf("Transaction 1 hash: %s\n", hash1.String())
	fmt.Printf("Transaction 2 hash: %s\n", hash2.String())

	if hash1.String() == hash2.String() {
		fmt.Println("❌ Transaction hashes are the same - this indicates a problem!")
	} else {
		fmt.Println("✅ Transaction hashes are different - transaction creation is working")
	}
}
