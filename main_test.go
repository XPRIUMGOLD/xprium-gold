package main

import "testing"

func TestEmptyBlockchain(t *testing.T) {
	if validateBlockchain(nil) {
		t.Error("Empty blockchain must be invalid")
	}
}

func TestGenesisBlock(t *testing.T) {
	genesis := createGenesisBlock()

	if !validateBlockchain([]Block{genesis}) {
		t.Error("Genesis block must be valid")
	}
}

func TestValidBlockchain(t *testing.T) {
	genesis := createGenesisBlock()
	block1 := createBlock(genesis, "Test Block 1")
	block2 := createBlock(block1, "Test Block 2")

	blockchain := []Block{genesis, block1, block2}

	if !validateBlockchain(blockchain) {
		t.Error("Blockchain must be valid")
	}
}

func TestTamperedBlockchain(t *testing.T) {
	genesis := createGenesisBlock()
	block1 := createBlock(genesis, "Original Data")
	blockchain := []Block{genesis, block1}

	blockchain[1].Data = "Modified Data"

	if validateBlockchain(blockchain) {
		t.Error("Tampered blockchain must be invalid")
	}
}

func TestInvalidGenesisBlock(t *testing.T) {
	genesis := createGenesisBlock()
	genesis.Data = "Invalid Genesis"
	genesis.Hash = calculateHash(genesis)

	if validateBlockchain([]Block{genesis}) {
		t.Error("Invalid genesis must be rejected")
	}
}

func TestInvalidBlockIndex(t *testing.T) {
	genesis := createGenesisBlock()
	block1 := createBlock(genesis, "Test Block")
	block1.Index = 5
	block1.Hash = calculateHash(block1)

	if validateBlockchain([]Block{genesis, block1}) {
		t.Error("Invalid block index must be rejected")
	}
}

func TestInvalidPreviousHash(t *testing.T) {
	genesis := createGenesisBlock()
	block1 := createBlock(genesis, "Test Block")
	block1.PreviousHash = "invalid"
	block1.Hash = calculateHash(block1)

	if validateBlockchain([]Block{genesis, block1}) {
		t.Error("Invalid previous hash must be rejected")
	}
}
