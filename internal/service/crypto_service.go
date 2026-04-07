package service

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
)

type CryptoService struct{}

func NewCryptoService() *CryptoService {
	return &CryptoService{}
}

func (s *CryptoService) GenerateKeyPair() (*ecdsa.PrivateKey, *ecdsa.PublicKey, string, string, error) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, "", "", err
	}
	publicKey := &privateKey.PublicKey
	pubHex := hex.EncodeToString(elliptic.Marshal(elliptic.P256(), publicKey.X, publicKey.Y))
	privHex := hex.EncodeToString(privateKey.D.Bytes())
	return privateKey, publicKey, privHex, pubHex, nil
}

func (s *CryptoService) SignMessage(privateKeyHex string, message string) (string, error) {
	privBytes, err := hex.DecodeString(privateKeyHex)
	if err != nil {
		return "", err
	}
	d := new(big.Int).SetBytes(privBytes)
	curve := elliptic.P256()
	if d.Sign() <= 0 || d.Cmp(curve.Params().N) >= 0 {
		return "", errors.New("invalid private key scalar")
	}

	privateKey := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve}, D: d}
	privateKey.PublicKey.X, privateKey.PublicKey.Y = curve.ScalarBaseMult(d.Bytes())

	hash := sha256.Sum256([]byte(message))
	sig, err := ecdsa.SignASN1(rand.Reader, privateKey, hash[:])
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sig), nil
}

func (s *CryptoService) VerifySignature(publicKeyHex string, message string, signatureHex string) (bool, error) {
	pubBytes, err := hex.DecodeString(publicKeyHex)
	if err != nil {
		return false, err
	}
	x, y := elliptic.Unmarshal(elliptic.P256(), pubBytes)
	if x == nil || y == nil {
		return false, errors.New("invalid public key")
	}
	sigBytes, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false, err
	}
	hash := sha256.Sum256([]byte(message))
	publicKey := &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	return ecdsa.VerifyASN1(publicKey, hash[:], sigBytes), nil
}
