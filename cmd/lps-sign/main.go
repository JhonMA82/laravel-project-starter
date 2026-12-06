// Command lps-sign generates release keys and signs the checksums manifest.
// It is a release tool, not part of the user-facing update path.
package main

import (
	"crypto/ed25519"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/JhonMA82/laravel-project-starter/internal/releasesign"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = keygen(os.Args[2:])
	case "sign":
		err = sign(os.Args[2:])
	case "verify":
		err = verify(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lps-sign:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: lps-sign keygen --private-out FILE --public-out FILE")
	fmt.Fprintln(os.Stderr, "       lps-sign sign --in FILE --out FILE [--key-file FILE]")
	fmt.Fprintln(os.Stderr, "       lps-sign verify --in FILE --sig FILE --public KEY")
	os.Exit(2)
}

func keygen(args []string) error {
	flags := flag.NewFlagSet("keygen", flag.ContinueOnError)
	privateOut := flags.String("private-out", "", "write the base64 private seed here")
	publicOut := flags.String("public-out", "", "write the base64 public key here")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *privateOut == "" || *publicOut == "" {
		return fmt.Errorf("--private-out and --public-out are required")
	}
	for _, path := range []string{*privateOut, *publicOut} {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists; refusing to overwrite a key", path)
		}
	}
	private, public, err := releasesign.Generate()
	if err != nil {
		return err
	}
	if err := os.WriteFile(*privateOut, []byte(private+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(*publicOut, []byte(public+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote the private seed and public key; store the private seed as LPS_RELEASE_SIGNING_KEY")
	return nil
}

func sign(args []string) error {
	flags := flag.NewFlagSet("sign", flag.ContinueOnError)
	in := flags.String("in", "", "checksums.txt to sign")
	out := flags.String("out", "", "signature file to write")
	keyFile := flags.String("key-file", "", "base64 private key file (default: LPS_RELEASE_SIGNING_KEY)")
	expect := flags.String("expect-public", "", "comma-separated public keys the signing key must match")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *in == "" || *out == "" {
		return fmt.Errorf("--in and --out are required")
	}
	encoded := strings.TrimSpace(os.Getenv("LPS_RELEASE_SIGNING_KEY"))
	if *keyFile != "" {
		data, err := os.ReadFile(*keyFile)
		if err != nil {
			return err
		}
		encoded = strings.TrimSpace(string(data))
	}
	if encoded == "" {
		return fmt.Errorf("no signing key: set LPS_RELEASE_SIGNING_KEY or pass --key-file")
	}
	private, err := releasesign.DecodePrivate(encoded)
	if err != nil {
		return err
	}
	manifest, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	signature := releasesign.Sign(private, manifest)
	if err := os.WriteFile(*out, []byte(signature+"\n"), 0o644); err != nil {
		return err
	}
	// Read the file back and verify it with the derived public key, so a broken
	// write or key mismatch fails here instead of publishing an unverifiable release.
	written, err := os.ReadFile(*out)
	if err != nil {
		return err
	}
	public := private.Public().(ed25519.PublicKey)
	if err := releasesign.Verify([]ed25519.PublicKey{public}, manifest, strings.TrimSpace(string(written))); err != nil {
		return fmt.Errorf("self-check failed: %w", err)
	}
	if *expect != "" {
		matched := false
		for _, value := range strings.Split(*expect, ",") {
			key, err := releasesign.DecodePublic(strings.TrimSpace(value))
			if err == nil && key.Equal(public) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("the signing key does not match LPS_RELEASE_PUBLIC_KEY")
		}
	}
	return nil
}

func verify(args []string) error {
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	in := flags.String("in", "", "checksums.txt to verify")
	sig := flags.String("sig", "", "detached signature file")
	public := flags.String("public", "", "base64 public key or a file containing it")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *in == "" || *sig == "" || *public == "" {
		return fmt.Errorf("--in, --sig and --public are required")
	}
	encoded := strings.TrimSpace(*public)
	if data, err := os.ReadFile(encoded); err == nil {
		encoded = strings.TrimSpace(string(data))
	}
	key, err := releasesign.DecodePublic(encoded)
	if err != nil {
		return err
	}
	manifest, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	signature, err := os.ReadFile(*sig)
	if err != nil {
		return err
	}
	if err := releasesign.Verify([]ed25519.PublicKey{key}, manifest, strings.TrimSpace(string(signature))); err != nil {
		return err
	}
	fmt.Println("signature verified")
	return nil
}
