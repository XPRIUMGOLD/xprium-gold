package main

import "testing"

func TestEmptyBlockchain(t *testing.T) {
    if validateBlockchain(nil) {
        t.Error("Empty blockchain must be invalid")
    }
}