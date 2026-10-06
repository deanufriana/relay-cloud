// Command license-key prints a fresh Ed25519 signing key for LICENSE_SIGNING_KEY.
//
// The private key goes in the server's environment and never leaves it. The public key goes
// in the app, which is what lets a terminal verify a licence claim with no network: it can
// check a claim and it cannot mint one.
//
//	$ make license-key
//
// Losing this key means every terminal cannot verify a claim, so every terminal falls back
// to closed management features. Rotate it with a new key on the server and a new key in the
// app, in that order, or the app will reject claims signed by the new server.
package main

import (
	"fmt"
	"os"

	"gitlab.com/pos-system3031735/server/internal/platform/license"
)

func main() {
	signer, public, err := license.GenerateSigner()
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate key: %v\n", err)
		os.Exit(1)
	}

	// The private key is printed rather than the seed alone because the signer accepts
	// either, and the 64-byte form is what ed25519 signs with directly.
	private := signer.PrivateKeyBase64()

	fmt.Println("Add to the server's environment:")
	fmt.Printf("LICENSE_SIGNING_KEY=%s\n\n", private)
	fmt.Println("Embed in the app (src/services/license.ts, PUBLIC_KEY):")
	fmt.Printf("  %q\n", public)
	fmt.Println("\nThe private key is printed once. Losing it means re-issuing licences.")
}
