package releasesign

import (
	"crypto/ed25519"
	"strings"
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	private, public, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	key, err := DecodePrivate(private)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := DecodePublic(public)
	if err != nil {
		t.Fatal(err)
	}
	manifest := []byte("abc  lps_0.2.0_linux_amd64.tar.gz\n")
	signature := Sign(key, manifest)
	if err := Verify([]ed25519.PublicKey{pub}, manifest, signature); err != nil {
		t.Fatal(err)
	}
	if err := Verify([]ed25519.PublicKey{pub}, append(manifest, 'x'), signature); err == nil {
		t.Fatal("tampered manifest verified")
	}
	_, other, _ := Generate()
	otherKey, _ := DecodePublic(other)
	if err := Verify([]ed25519.PublicKey{otherKey}, manifest, signature); err == nil {
		t.Fatal("another key verified the signature")
	}
	if !strings.Contains(string(signature), "=") && len(signature) == 0 {
		t.Fatal("empty signature")
	}
}
