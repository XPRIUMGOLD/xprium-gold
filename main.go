package main

import (
	"crypto/sha256"
	"fmt"
	"time"
)

type Block struct {
	Index        int
	Timestamp    string
	Data         string
	PreviousHash string
	Hash         string
}

func calculateHash(block Block) string {
	record := fmt.Sprintf("%d|%s|%s|%s",
		block.Index,
		block.Timestamp,
		block.Data,
		block.PreviousHash,
	)

	return fmt.Sprintf("%x", sha256.Sum256([]byte(record)))
}

func main() {
	genesis := Block{
		Index:        0,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
		Data:         "XPRIUM GOLD Genesis Block",
		PreviousHash: "0",
	}

	genesis.Hash = calculateHash(genesis)

	fmt.Println("=== XPRIUM GOLD ===")
	fmt.Println("Genesis Block Created")
	fmt.Println("Index:", genesis.Index)
	fmt.Println("Timestamp:", genesis.Timestamp)
	fmt.Println("Data:", genesis.Data)
	fmt.Println("Previous Hash:", genesis.PreviousHash)
	fmt.Println("Hash:", genesis.Hash)
}