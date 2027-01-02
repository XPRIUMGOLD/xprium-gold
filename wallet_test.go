package main

import (
	"crypto/ed25519"
	"strings"
	"testing"
)

func newTestWallet(t *testing.T) *Wallet {
	t.Helper()

	wallet, err := createWallet()
	if err != nil {
		t.Fatal(err)
	}

	return wallet
}

func TestCreateWallet(t *testing.T) {
	wallet := newTestWallet(t)

	if len(wallet.privateKey) != ed25519.PrivateKeySize {
		t.Fatal("invalid private key size")
	}

	if len(wallet.PublicKey) != ed25519.PublicKeySize {
		t.Fatal("invalid public key size")
	}

	if !strings.HasPrefix(wallet.Address, "XPG") {
		t.Fatal("invalid address prefix")
	}

	if len(wallet.Address) != 43 {
		t.Fatal("invalid address length")
	}

	if wallet.Address != generateAddress(wallet.PublicKey) {
		t.Fatal("address mismatch")
	}
}

func TestUniqueWalletAddresses(t *testing.T) {
	first := newTestWallet(t)
	second := newTestWallet(t)

	if first.Address == second.Address {
		t.Fatal("duplicate wallet address")
	}
}

func TestWalletSignature(t *testing.T) {
	wallet := newTestWallet(t)
	data := []byte("XPRIUM GOLD")

	signature, err := wallet.Sign(data)
	if err != nil {
		t.Fatal(err)
	}

	if !verifySignature(wallet.PublicKey, data, signature) {
		t.Fatal("signature verification failed")
	}
}

func TestTamperedWalletData(t *testing.T) {
	wallet := newTestWallet(t)
	data := []byte("Original data")

	signature, err := wallet.Sign(data)
	if err != nil {
		t.Fatal(err)
	}

	if verifySignature(wallet.PublicKey, []byte("Modified data"), signature) {
		t.Fatal("tampered data accepted")
	}
}

func TestWrongPublicKey(t *testing.T) {
	first := newTestWallet(t)
	second := newTestWallet(t)
	data := []byte("Test transaction")

	signature, err := first.Sign(data)
	if err != nil {
		t.Fatal(err)
	}

	if verifySignature(second.PublicKey, data, signature) {
		t.Fatal("wrong public key accepted")
	}
}

func TestInvalidPrivateKey(t *testing.T) {
	wallet := &Wallet{}

	if _, err := wallet.Sign([]byte("test")); err == nil {
		t.Fatal("invalid private key accepted")
	}
}

func TestInvalidPublicKey(t *testing.T) {
	if generateAddress(nil) != "" {
		t.Fatal("invalid public key accepted")
	}

	if verifySignature(nil, []byte("test"), nil) {
		t.Fatal("invalid public key verified")
	}
}

func TestInvalidSignature(t *testing.T) {
	wallet := newTestWallet(t)

	if verifySignature(wallet.PublicKey, []byte("test"), []byte("invalid")) {
		t.Fatal("invalid signature accepted")
	}
}
