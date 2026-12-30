package main

import (
	"crypto/sha256"
	"fmt"
	"os"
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

func createGenesisBlock() Block {
	block := Block{
		Index:        0,
		Timestamp:    "2026-12-25T05:55:34Z",
		Data:         "XPRIUM GOLD Genesis Block",
		PreviousHash: "0",
	}

	block.Hash = calculateHash(block)
	return block
}

func createBlock(previous Block, data string) Block {
	block := Block{
		Index:        previous.Index + 1,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
		Data:         data,
		PreviousHash: previous.Hash,
	}

	block.Hash = calculateHash(block)
	return block
}

func validateBlockchain(blockchain []Block) bool {
	if len(blockchain) == 0 {
		return false
	}

	if blockchain[0] != createGenesisBlock() {
		return false
	}

	for i := 1; i < len(blockchain); i++ {
		current := blockchain[i]
		previous := blockchain[i-1]

		if current.Index != previous.Index+1 {
			return false
		}

		if current.Hash != calculateHash(current) {
			return false
		}

		if current.PreviousHash != previous.Hash {
			return false
		}
	}

	return true
}

func main() {
	filename := "blockchain.json"

	blockchain, err := loadBlockchain(filename)

	if os.IsNotExist(err) {
		genesis := createGenesisBlock()
		block1 := createBlock(genesis, "XPRIUM GOLD Block 1")
		block2 := createBlock(block1, "XPRIUM GOLD Block 2")

		blockchain = []Block{genesis, block1, block2}

		if err := saveBlockchain(filename, blockchain); err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println("Blockchain saved successfully.")
	} else if err != nil {
		fmt.Println(err)
		return
	} else {
		fmt.Println("Blockchain loaded successfully.")
	}

	fmt.Println("=== XPRIUM GOLD BLOCKCHAIN ===")

	for _, block := range blockchain {
		fmt.Println("------------------------------")
		fmt.Println("Index:", block.Index)
		fmt.Println("Timestamp:", block.Timestamp)
		fmt.Println("Data:", block.Data)
		fmt.Println("Previous Hash:", block.PreviousHash)
		fmt.Println("Hash:", block.Hash)
	}

	fmt.Println("Blockchain Valid:", validateBlockchain(blockchain))
}
