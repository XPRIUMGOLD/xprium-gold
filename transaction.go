package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

type Transaction struct {
	ID        string `json:"id"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient"`
	Amount    uint64 `json:"amount"`
	Nonce     uint64 `json:"nonce"`
}

func (tx Transaction) calculateID() string {
	tx.ID = ""
	data, _ := json.Marshal(tx)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func createTransaction(sender, recipient string, amount, nonce uint64) (Transaction, error) {
	tx := Transaction{
		Sender:    sender,
		Recipient: recipient,
		Amount:    amount,
		Nonce:     nonce,
	}

	tx.ID = tx.calculateID()

	if err := tx.Validate(); err != nil {
		return Transaction{}, err
	}

	return tx, nil
}

func (tx Transaction) Validate() error {
	if strings.TrimSpace(tx.Sender) == "" {
		return errors.New("sender is required")
	}

	if strings.TrimSpace(tx.Recipient) == "" {
		return errors.New("recipient is required")
	}

	if tx.Sender == tx.Recipient {
		return errors.New("sender and recipient must differ")
	}

	if tx.Amount == 0 {
		return errors.New("amount must be positive")
	}

	if tx.ID != tx.calculateID() {
		return errors.New("invalid transaction ID")
	}

	return nil
}
