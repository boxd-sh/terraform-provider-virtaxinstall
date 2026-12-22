package provider

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The README's example is examples/readme, which the examples' check applies
// and gives to a release's installer: so it cannot go stale.
func TestTheReadmesExampleIsTheReadmeStack(t *testing.T) {
	root := filepath.Join("..", "..")
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	stack, err := os.ReadFile(filepath.Join(root, "examples", "readme", "main.tf"))
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(readme), "```hcl\n")
	if !found {
		t.Fatal("README.md has no hcl example")
	}
	example, _, found := strings.Cut(after, "```\n")
	if !found {
		t.Fatal("README.md's hcl example does not end")
	}
	if example != string(stack) {
		t.Fatal("README.md's example is not examples/readme/main.tf, word for word")
	}
}
