package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Address [20]uint8

func (a Address) String() string {
	b := make([]byte, 20)
	for i := 0; i < 20; i++ {
		b[i] = a[i]
	}
	return hex.EncodeToString(b)
}

func AddressFromBytes(b []byte) Address {
	var value [20]uint8
	for i := 0; i < 20; i++ {
		value[i] = b[i]
	}
	return Address(value)
}

func main() {
	// Generate private key using ECDSA P256 (same as ProjectX)
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}

	// Convert private key to hex string
	privateKeyBytes := privateKey.D.Bytes()
	privateKeyHex := hex.EncodeToString(privateKeyBytes)

	// Generate public key (compressed format)
	publicKeyBytes := elliptic.MarshalCompressed(privateKey.PublicKey, privateKey.PublicKey.X, privateKey.PublicKey.Y)
	publicKeyHex := hex.EncodeToString(publicKeyBytes)

	// Generate address from public key (SHA256 hash, last 20 bytes)
	hash := sha256.Sum256(publicKeyBytes)
	address := AddressFromBytes(hash[len(hash)-20:])

	fmt.Println("=== ProjectX Blockchain Wallet Credentials ===")
	fmt.Println()
	fmt.Printf("Private Key: %s\n", privateKeyHex)
	fmt.Printf("Public Key:  %s\n", publicKeyHex)
	fmt.Printf("Address:     %s\n", address.String())
	fmt.Println()
	fmt.Println("IMPORTANT: Keep your private key secure and never share it!")
	fmt.Println("You can use these credentials to connect to your ProjectX blockchain.")
}