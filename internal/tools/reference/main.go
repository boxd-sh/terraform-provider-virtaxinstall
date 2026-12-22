// Command reference writes the registry's documentation under docs/ from the
// provider's own table and the examples under examples/; run it from the
// repository's root. With -print it prints the data source's reference alone
// on standard output.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/boxd-sh/terraform-provider-virtaxinstall/internal/provider"
)

func main() {
	print := flag.Bool("print", false, "print the data source's reference alone on standard output")
	flag.Parse()
	if *print {
		fmt.Print(provider.Reference())
		return
	}
	read := func(path string) string {
		text, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		return string(text)
	}
	pages := provider.Docs(
		read(filepath.Join("examples", "provider", "provider.tf")),
		read(filepath.Join("examples", "data-sources", "virtaxinstall_cluster_config", "data-source.tf")),
	)
	for name, text := range pages {
		path := filepath.Join("docs", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
