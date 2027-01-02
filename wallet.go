package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

type Wallet struct {
	privateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
	Address    string
}

func createWallet() (*Wallet, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	return &Wallet{
		privateKey: privateKey,
		PublicKey:  publicKey,
		Address:    generateAddress(publicKey),
	}, nil
}

func generateAddress(publicKey ed25519.PublicKey) string {
	if len(publicKey) != ed25519.PublicKeySize {
		return ""
	}

	hash := sha256.Sum256(publicKey)
	return "XPG" + hex.EncodeToString(hash[:20])
}

func (w *Wallet) Sign(data []byte) ([]byte, error) {
	if w == nil || len(w.privateKey) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid private key")
	}

	return ed25519.Sign(w.privateKey, data), nil
}

func verifySignature(publicKey ed25519.PublicKey, data, signature []byte) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}

	if len(signature) != ed25519.SignatureSize {
		return false
	}

	return ed25519.Verify(publicKey, data, signature)
}
