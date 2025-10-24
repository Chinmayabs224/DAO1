package main

import (
	"fmt"
	"os"
	"time"

	"github.com/BOCK-CHAIN/BockChain/core"
	"github.com/BOCK-CHAIN/BockChain/crypto"
	"github.com/BOCK-CHAIN/BockChain/dao"
	"github.com/BOCK-CHAIN/BockChain/types"
	"github.com/go-kit/log"
)

func main() {
	fmt.Println("Testing blockchain transaction processing directly...")

	// Create a blockchain with real logger
	logger := log.NewLogfmtLogger(log.NewSyncWriter(os.Stderr))
	bc, err := core.NewBlockchain(logger, genesisBlock())
	if err != nil {
		fmt.Printf("❌ Error creating blockchain: %v\n", err)
		return
	}

	// Create a transaction
	privKey := crypto.GeneratePrivateKey()
	userAddress := privKey.PublicKey().String()

	// Give the user enough tokens to create a proposal (minimum is 1000)
	daoInstance := bc.GetDAO()
	err = daoInstance.InitialTokenDistribution(map[string]uint64{
		userAddress: 5000, // Give 5000 tokens, well above the 1000 minimum
	})
	if err != nil {
		fmt.Printf("❌ Error distributing tokens: %v\n", err)
		return
	}

	fmt.Printf("✅ Distributed 5000 tokens to user: %s\n", userAddress)

	proposal := &dao.ProposalTx{
		Fee:          1000,
		Title:        "Direct Blockchain Test",
		Description:  "Testing blockchain processing directly",
		ProposalType: dao.ProposalType(1),
		VotingType:   dao.VotingType(1),
		StartTime:    time.Now().Unix(),
		EndTime:      time.Now().Unix() + 86400,
		Threshold:    50,
		MetadataHash: types.Hash{},
	}

	tx := &core.Transaction{
		TxInner: proposal,
		To:      crypto.PublicKey{},
		Value:   0,
	}

	if err := tx.Sign(privKey); err != nil {
		fmt.Printf("❌ Error signing transaction: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction created and signed\n")
	fmt.Printf("   Hash: %s\n", tx.Hash(core.TxHasher{}).String())
	fmt.Printf("   TxInner type: %T\n", tx.TxInner)

	// Check DAO state before processing
	daoState := bc.GetDAOState()
	proposalCountBefore := len(daoState.Proposals)
	fmt.Printf("DAO state before: %d proposals\n", proposalCountBefore)

	// Test isDAOTransaction
	fmt.Printf("Testing isDAOTransaction...\n")

	// We need to access the blockchain's method, but it's not exported
	// Let's simulate it
	isDAO := false
	switch tx.TxInner.(type) {
	case dao.ProposalTx, *dao.ProposalTx:
		isDAO = true
	}

	if isDAO {
		fmt.Printf("✅ Transaction recognized as DAO transaction\n")
	} else {
		fmt.Printf("❌ Transaction NOT recognized as DAO transaction\n")
	}

	// Create a block with the transaction and add it
	prevHeader, err := bc.GetHeader(bc.Height())
	if err != nil {
		fmt.Printf("❌ Error getting previous header: %v\n", err)
		return
	}

	block, err := core.NewBlockFromPrevHeader(prevHeader, []*core.Transaction{tx})
	if err != nil {
		fmt.Printf("❌ Error creating block: %v\n", err)
		return
	}

	blockPrivKey := crypto.GeneratePrivateKey()
	if err := block.Sign(blockPrivKey); err != nil {
		fmt.Printf("❌ Error signing block: %v\n", err)
		return
	}

	fmt.Printf("Adding block to blockchain...\n")
	if err := bc.AddBlock(block); err != nil {
		fmt.Printf("❌ Error adding block: %v\n", err)
		return
	}

	fmt.Printf("✅ Block added successfully\n")

	// Check DAO state after processing
	proposalCountAfter := len(daoState.Proposals)
	fmt.Printf("DAO state after: %d proposals\n", proposalCountAfter)

	if proposalCountAfter > proposalCountBefore {
		fmt.Printf("✅ Success! Proposal was processed\n")
		for id, proposal := range daoState.Proposals {
			fmt.Printf("   Proposal ID: %s\n", id.String())
			fmt.Printf("   Title: %s\n", proposal.Title)
		}
	} else {
		fmt.Printf("❌ Proposal was not processed\n")
		fmt.Printf("   Before: %d proposals, After: %d proposals\n", proposalCountBefore, proposalCountAfter)
		fmt.Printf("This suggests an issue in the blockchain's handleTransaction method\n")
	}
}

func genesisBlock() *core.Block {
	header := &core.Header{
		Version:   1,
		DataHash:  types.Hash{},
		Height:    0,
		Timestamp: 000000,
	}

	b, err := core.NewBlock(header, nil)
	if err != nil {
		panic(err)
	}

	coinbase := crypto.PublicKey{}
	tx := core.NewTransaction(nil)
	tx.From = coinbase
	tx.To = coinbase
	tx.Value = 10_000_000
	b.Transactions = append(b.Transactions, tx)

	privKey := crypto.GeneratePrivateKey()
	if err := b.Sign(privKey); err != nil {
		panic(err)
	}

	return b
}
