// Package releasesign signs and verifies the release checksum manifest with
// Ed25519. The public keys are the update trust anchor; nothing here talks to a
// network or stores a key.
package releasesign

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

// Generate returns a new base64 private key (32-byte seed) and its public key.
func Generate() (private, public string, err error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(key.Seed()), base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)), nil
}

// DecodePrivate accepts a base64 32-byte seed or a 64-byte private key.
func DecodePrivate(encoded string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	default:
		return nil, fmt.Errorf("private key is %d bytes; want %d or %d", len(raw), ed25519.SeedSize, ed25519.PrivateKeySize)
	}
}

// DecodePublic accepts a base64 Ed25519 public key.
func DecodePublic(encoded string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key is %d bytes; want %d", len(raw), ed25519.PublicKeySize)
	}
	return ed25519.PublicKey(raw), nil
}

// Sign returns the base64 detached signature of data.
func Sign(private ed25519.PrivateKey, data []byte) string {
	return base64.StdEncoding.EncodeToString(ed25519.Sign(private, data))
}

// Verify accepts the signature when any trusted key validated it.
func Verify(publicKeys []ed25519.PublicKey, data []byte, signature string) error {
	raw, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	if len(raw) != ed25519.SignatureSize {
		return errors.New("signature has the wrong size")
	}
	for _, key := range publicKeys {
		if ed25519.Verify(key, data, raw) {
			return nil
		}
	}
	return errors.New("checksums.txt signature does not match any trusted release key")
}
