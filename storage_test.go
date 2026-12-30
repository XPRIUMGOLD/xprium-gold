package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveAndLoadBlockchain(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "blockchain.json")

	genesis := createGenesisBlock()
	blockchain := []Block{
		genesis,
		createBlock(genesis, "Test transaction"),
	}

	if err := saveBlockchain(filename, blockchain); err != nil {
		t.Fatal(err)
	}

	loaded, err := loadBlockchain(filename)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(blockchain, loaded) {
		t.Fatal("Loaded blockchain does not match")
	}
}

func TestSaveInvalidBlockchain(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "blockchain.json")

	if err := saveBlockchain(filename, []Block{}); err == nil {
		t.Fatal("Expected an error")
	}
}

func TestLoadMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.json")

	if _, err := loadBlockchain(filename); err == nil {
		t.Fatal("Expected an error")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "blockchain.json")

	if err := os.WriteFile(filename, []byte("invalid json"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadBlockchain(filename); err == nil {
		t.Fatal("Expected an error")
	}
}
func TestLoadInvalidBlockchain(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "blockchain.json")

	if err := os.WriteFile(filename, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := loadBlockchain(filename); err == nil {
		t.Fatal("Expected an error for invalid blockchain")
	}
}
