// Command license-key prints a new Ed25519 signing key for LICENSE_SIGNING_KEY.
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

	private := signer.PrivateKeyBase64()

	fmt.Println("Add to the server's environment:")
	fmt.Printf("LICENSE_SIGNING_KEY=%s\n\n", private)
	fmt.Println("Embed in the app (src/services/license.ts, PUBLIC_KEY):")
	fmt.Printf("  %q\n", public)
	fmt.Println("\nThe private key is printed once. Losing it means re-issuing licences.")
}
