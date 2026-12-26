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