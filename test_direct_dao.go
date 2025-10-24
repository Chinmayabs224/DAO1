package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/BOCK-CHAIN/BockChain/core"
	"github.com/BOCK-CHAIN/BockChain/crypto"
	"github.com/BOCK-CHAIN/BockChain/dao"
	"github.com/BOCK-CHAIN/BockChain/types"
	kitlog "github.com/go-kit/log"
)

func main() {
	fmt.Println("=== Direct DAO Test ===")

	// Create a simple blockchain
	logger := kitlog.NewLogfmtLogger(os.Stderr)

	// Create genesis block
	header := &core.Header{
		Version:   1,
		DataHash:  types.Hash{},
		Height:    0,
		Timestamp: time.Now().Unix(),
	}

	genesisBlock, err := core.NewBlock(header, nil)
	if err != nil {
		log.Fatal("Failed to create genesis block:", err)
	}

	// Create blockchain
	bc, err := core.NewBlockchain(logger, genesisBlock)
	if err != nil {
		log.Fatal("Failed to create blockchain:", err)
	}

	// Get DAO instance
	daoInstance := bc.GetDAO()

	fmt.Println("✅ Blockchain and DAO created")

	// Create a test user
	privKey := crypto.GeneratePrivateKey()
	pubKey := privKey.PublicKey()

	fmt.Printf("👤 Test user: %s\n", pubKey.String())

	// Give the user some tokens
	tokenState := bc.GetDAOTokenState()
	tokenState.Mint(pubKey.String(), 10000)
	fmt.Printf("💰 Minted 10000 tokens for user\n")

	// Check initial proposals
	proposals := daoInstance.ListAllProposals()
	fmt.Printf("📋 Initial proposals: %d\n", len(proposals))

	// Create a proposal transaction
	proposalTx := &dao.ProposalTx{
		Fee:          200,
		Title:        "Direct Test Proposal",
		Description:  "Testing direct DAO interaction",
		ProposalType: dao.ProposalTypeGeneral,
		VotingType:   dao.VotingTypeSimple,
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400, // 24 hours minimum
		Threshold:    50,
		MetadataHash: types.Hash{},
	}

	// Create blockchain transaction
	tx := &core.Transaction{
		TxInner: proposalTx,
		From:    pubKey,
		To:      crypto.PublicKey{}, // DAO contract address
		Value:   0,
	}

	if err := tx.Sign(privKey); err != nil {
		log.Fatal("Failed to sign transaction:", err)
	}

	fmt.Println("✅ Transaction created and signed")

	// Create a block with this transaction
	currentHeader, err := bc.GetHeader(bc.Height())
	if err != nil {
		log.Fatal("Failed to get current header:", err)
	}

	block, err := core.NewBlockFromPrevHeader(currentHeader, []*core.Transaction{tx})
	if err != nil {
		log.Fatal("Failed to create block:", err)
	}

	// Sign the block
	validatorKey := crypto.GeneratePrivateKey()
	if err := block.Sign(validatorKey); err != nil {
		log.Fatal("Failed to sign block:", err)
	}

	fmt.Println("✅ Block created and signed")

	// Add block to blockchain
	if err := bc.AddBlock(block); err != nil {
		log.Fatal("Failed to add block:", err)
	}

	fmt.Println("✅ Block added to blockchain")

	// Check proposals again
	proposals = daoInstance.ListAllProposals()
	fmt.Printf("📋 Final proposals: %d\n", len(proposals))

	if len(proposals) > 0 {
		fmt.Printf("🎉 Success! Proposal created: %s\n", proposals[0].Title)
	} else {
		fmt.Println("❌ No proposals found after processing")
	}
}
