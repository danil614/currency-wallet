package tests

import (
	"gw-currency-wallet/pkg"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	const pw = "secret"
	h, _ := pkg.HashPassword(pw)
	if !pkg.CheckPassword(h, pw) {
		t.Fatalf("password mismatch")
	}
}
