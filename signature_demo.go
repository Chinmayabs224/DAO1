package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
)

// Simplified types for demonstration
type Hash [32]byte
type PublicKey []byte
type Address [20]byte

type PrivateKey struct {
	key *ecdsa.PrivateKey
}

type Signature struct {
	R *big.Int
	S *big.Int
}

type Transaction struct {
	Data  []byte
	To    PublicKey
	Value uint64
	From  PublicKey
	Nonce int64
	Signature *Signature
}

// Generate private key
func GeneratePrivateKey() PrivateKey {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	return PrivateKey{key: key}
}

// Get public key from private key
func (k PrivateKey) PublicKey() PublicKey {
	return elliptic.MarshalCompressed(k.key.PublicKey, k.key.PublicKey.X, k.key.PublicKey.Y)
}

// Sign data with private key
func (k PrivateKey) Sign(data []byte) (*Signature, error) {
	r, s, err := ecdsa.Sign(rand.Reader, k.key, data)
	if err != nil {
		return nil, err
	}
	return &Signature{R: r, S: s}, nil
}

// Verify signature
func (sig Signature) Verify(pubKey PublicKey, data []byte) bool {
	x, y := elliptic.UnmarshalCompressed(elliptic.P256(), pubKey)
	key := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}
	return ecdsa.Verify(key, data, sig.R, sig.S)
}

// Hash transaction (same as ProjectX TxHasher)
func (tx *Transaction) Hash() Hash {
	buf := new(bytes.Buffer)
	buf.Write(tx.Data)
	buf.Write(tx.To)
	binary.Write(buf, binary.LittleEndian, tx.Value)
	if len(tx.From) > 0 {
		buf.Write(tx.From)
	}
	binary.Write(buf, binary.LittleEndian, tx.Nonce)
	return Hash(sha256.Sum256(buf.Bytes()))
}

// Sign transaction
func (tx *Transaction) Sign(privKey PrivateKey) error {
	hash := tx.Hash()
	sig, err := privKey.Sign(hash[:])
	if err != nil {
		return err
	}
	tx.From = privKey.PublicKey()
	tx.Signature = sig
	return nil
}

// Verify transaction signature
func (tx *Transaction) Verify() bool {
	if tx.Signature == nil {
		return false
	}
	hash := tx.Hash()
	return tx.Signature.Verify(tx.From, hash[:])
}

func main() {
	fmt.Println("=== ProjectX Signature Process Demonstration ===")
	fmt.Println()

	// Step 1: Generate keys
	fmt.Println("1. Generate Private/Public Key Pair")
	privKey := GeneratePrivateKey()
	pubKey := privKey.PublicKey()
	
	fmt.Printf("   Private Key: %x\n", privKey.key.D.Bytes())
	fmt.Printf("   Public Key:  %x\n", pubKey)
	fmt.Println()

	// Step 2: Create transaction
	fmt.Println("2. Create Transaction")
	recipientKey := GeneratePrivateKey()
	
	tx := &Transaction{
		Data:  []byte("DAO Proposal: Increase rewards"),
		To:    recipientKey.PublicKey(),
		Value: 1000,
		Nonce: 12345,
	}
	
	fmt.Printf("   Data:  %s\n", string(tx.Data))
	fmt.Printf("   To:    %x\n", tx.To)
	fmt.Printf("   Value: %d\n", tx.Value)
	fmt.Printf("   Nonce: %d\n", tx.Nonce)
	fmt.Println()

	// Step 3: Hash transaction
	fmt.Println("3. Hash Transaction (Before Signing)")
	hash := tx.Hash()
	fmt.Printf("   TX Hash: %x\n", hash)
	fmt.Println()

	// Step 4: Sign transaction
	fmt.Println("4. Sign Transaction")
	err := tx.Sign(privKey)
	if err != nil {
		panic(err)
	}
	
	fmt.Printf("   Signature R: %x\n", tx.Signature.R.Bytes())
	fmt.Printf("   Signature S: %x\n", tx.Signature.S.Bytes())
	fmt.Printf("   From:        %x\n", tx.From)
	fmt.Println()

	// Step 5: Verify signature
	fmt.Println("5. Verify Signature")
	isValid := tx.Verify()
	fmt.Printf("   Signature Valid: %t\n", isValid)
	fmt.Println()

	// Step 6: Demonstrate tampering detection
	fmt.Println("6. Demonstrate Tampering Detection")
	originalValue := tx.Value
	tx.Value = 9999 // Tamper with transaction
	
	fmt.Printf("   Original Value: %d\n", originalValue)
	fmt.Printf("   Tampered Value: %d\n", tx.Value)
	
	isTamperedValid := tx.Verify()
	fmt.Printf("   Tampered TX Valid: %t\n", isTamperedValid)
	
	// Restore original value
	tx.Value = originalValue
	fmt.Printf("   Restored TX Valid: %t\n", tx.Verify())
	fmt.Println()

	// Step 7: Show signature components
	fmt.Println("7. Signature Process Summary")
	fmt.Println("   ┌─────────────────┐")
	fmt.Println("   │ Transaction     │")
	fmt.Println("   │ Data + Metadata │")
	fmt.Println("   └─────────┬───────┘")
	fmt.Println("             │")
	fmt.Println("             ▼")
	fmt.Println("   ┌─────────────────┐")
	fmt.Println("   │ SHA256 Hash     │")
	fmt.Println("   │ (32 bytes)      │")
	fmt.Println("   └─────────┬───────┘")
	fmt.Println("             │")
	fmt.Println("             ▼")
	fmt.Println("   ┌─────────────────┐")
	fmt.Println("   │ ECDSA Sign      │")
	fmt.Println("   │ (R, S values)   │")
	fmt.Println("   └─────────┬───────┘")
	fmt.Println("             │")
	fmt.Println("             ▼")
	fmt.Println("   ┌─────────────────┐")
	fmt.Println("   │ Signed TX       │")
	fmt.Println("   │ Ready for       │")
	fmt.Println("   │ Broadcast       │")
	fmt.Println("   └─────────────────┘")
}