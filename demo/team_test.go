package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The scene without its agents: the code of Bob breaks because of Alice, and
// the demo says so unless Bob adapts it.
func TestTeamBranches(t *testing.T) {
	write := func(t *testing.T, dir, name, text string) {
		t.Helper()
		name = filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const cart = "package cart\n\nimport \"shop/catalog\"\n\nvar First = catalog.All()[0].Price\n"
	for name, adapts := range map[string]bool{"adapted": true, "forgotten": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tr := trees{t.TempDir()}
			if err := tr.prepare(); err != nil {
				t.Fatal(err)
			}
			if err := tr.check(); err != nil {
				t.Fatal(err)
			}
			write(t, tr.of("Alice"), "catalog/catalog.go", strings.ReplaceAll(shop, "Price float64", "PriceCents float64"))
			write(t, tr.of("Bob"), "cart/cart.go", cart)
			if err := tr.share(); err != nil {
				t.Fatal(err)
			}
			if adapts {
				write(t, tr.of("Bob"), "cart/cart.go", strings.ReplaceAll(cart, ".Price", ".PriceCents"))
			}
			if err := tr.join(); err != nil {
				t.Fatal(err)
			}
			if err := tr.check(); (err == nil) != adapts || err != nil && !strings.Contains(err.Error(), "Price undefined") {
				t.Fatal(err)
			}
		})
	}
}

func TestStep(t *testing.T) {
	for want, input := range map[string]map[string]any{
		"Write cart/cart.go": {"file_path": "/tmp/x/bob/cart/cart.go", "content": "package cart"},
		"Write go test ./..": {"command": "go test\n ./.."},
		"Write":              {},
	} {
		if got := step("Write", input); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
