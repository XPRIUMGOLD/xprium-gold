package main

import "testing"

func validTestTransaction() Transaction {
	tx := Transaction{
		Sender:    "Alice",
		Recipient: "Bob",
		Amount:    100,
	}
	tx.ID = tx.calculateID()
	return tx
}

func TestValidTransaction(t *testing.T) {
	tx := validTestTransaction()

	if err := tx.Validate(); err != nil {
		t.Fatalf("valid transaction rejected: %v", err)
	}
}

func TestEmptySender(t *testing.T) {
	tx := validTestTransaction()
	tx.Sender = ""
	tx.ID = tx.calculateID()

	if tx.Validate() == nil {
		t.Fatal("empty sender accepted")
	}
}

func TestEmptyRecipient(t *testing.T) {
	tx := validTestTransaction()
	tx.Recipient = ""
	tx.ID = tx.calculateID()

	if tx.Validate() == nil {
		t.Fatal("empty recipient accepted")
	}
}

func TestSameSenderAndRecipient(t *testing.T) {
	tx := validTestTransaction()
	tx.Recipient = tx.Sender
	tx.ID = tx.calculateID()

	if tx.Validate() == nil {
		t.Fatal("self transaction accepted")
	}
}

func TestZeroAmount(t *testing.T) {
	tx := validTestTransaction()
	tx.Amount = 0
	tx.ID = tx.calculateID()

	if tx.Validate() == nil {
		t.Fatal("zero amount accepted")
	}
}

func TestTamperedTransaction(t *testing.T) {
	tx := validTestTransaction()
	tx.Amount = 500

	if tx.Validate() == nil {
		t.Fatal("tampered transaction accepted")
	}
}

func TestInvalidTransactionID(t *testing.T) {
	tx := validTestTransaction()
	tx.ID = "invalid"

	if tx.Validate() == nil {
		t.Fatal("invalid transaction ID accepted")
	}
}
