package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func saveBlockchain(filename string, blockchain []Block) error {
	if !validateBlockchain(blockchain) {
		return fmt.Errorf("invalid blockchain")
	}

	data, err := json.MarshalIndent(blockchain, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0600)
}

func loadBlockchain(filename string) ([]Block, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var blockchain []Block

	if err := json.Unmarshal(data, &blockchain); err != nil {
		return nil, err
	}

	if !validateBlockchain(blockchain) {
		return nil, fmt.Errorf("invalid blockchain")
	}

	return blockchain, nil
}
