package service

import "testing"

func TestGenerateSignVerify(t *testing.T) {
	svc := NewCryptoService()
	_, _, privHex, pubHex, err := svc.GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}
	msg := "hello did"
	sig, err := svc.SignMessage(privHex, msg)
	if err != nil {
		t.Fatalf("SignMessage failed: %v", err)
	}
	ok, err := svc.VerifySignature(pubHex, msg, sig)
	if err != nil {
		t.Fatalf("VerifySignature failed: %v", err)
	}
	if !ok {
		t.Fatalf("expected valid signature")
	}
}
