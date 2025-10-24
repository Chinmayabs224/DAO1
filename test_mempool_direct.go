package main

import (
	"fmt"
	"time"

	"github.com/BOCK-CHAIN/BockChain/core"
	"github.com/BOCK-CHAIN/BockChain/crypto"
	"github.com/BOCK-CHAIN/BockChain/dao"
	"github.com/BOCK-CHAIN/BockChain/network"
	"github.com/BOCK-CHAIN/BockChain/types"
	"github.com/go-kit/log"
)

func main() {
	fmt.Println("Testing mempool directly...")

	// Create a blockchain and mempool
	logger := log.NewNopLogger()
	bc, err := core.NewBlockchain(logger, genesisBlock())
	if err != nil {
		fmt.Printf("❌ Error creating blockchain: %v\n", err)
		return
	}

	mempool := network.NewTxPool(1000)

	// Create a transaction
	privKey := crypto.GeneratePrivateKey()

	proposal := &dao.ProposalTx{
		Fee:          1000,
		Title:        "Direct Mempool Test",
		Description:  "Testing mempool directly",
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

	// Verify transaction
	if err := tx.Verify(); err != nil {
		fmt.Printf("❌ Transaction verification failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Transaction verification passed\n")

	// Add to mempool
	hash := tx.Hash(core.TxHasher{})
	if mempool.Contains(hash) {
		fmt.Printf("❌ Transaction already in mempool\n")
		return
	}

	mempool.Add(tx)
	fmt.Printf("✅ Transaction added to mempool\n")
	fmt.Printf("   Pending count: %d\n", mempool.PendingCount())

	// Test blockchain processing
	fmt.Printf("Testing blockchain transaction processing...\n")

	// Create a block with the transaction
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

	// Sign the block
	blockPrivKey := crypto.GeneratePrivateKey()
	if err := block.Sign(blockPrivKey); err != nil {
		fmt.Printf("❌ Error signing block: %v\n", err)
		return
	}

	fmt.Printf("✅ Block created with transaction\n")

	// Add block to blockchain
	if err := bc.AddBlock(block); err != nil {
		fmt.Printf("❌ Error adding block to blockchain: %v\n", err)
		return
	}

	fmt.Printf("✅ Block added to blockchain\n")

	// Check if proposal was processed
	daoState := bc.GetDAOState()
	fmt.Printf("DAO state proposals count: %d\n", len(daoState.Proposals))

	if len(daoState.Proposals) > 0 {
		fmt.Printf("✅ Success! Proposal was processed and stored in DAO state\n")
		for id, proposal := range daoState.Proposals {
			fmt.Printf("   Proposal ID: %s\n", id.String())
			fmt.Printf("   Title: %s\n", proposal.Title)
		}
	} else {
		fmt.Printf("❌ No proposals found in DAO state\n")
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
