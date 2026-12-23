// Command build makes dist/noodles-bold-adventure.html, the whole game in one file.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nesbittryan/noodles-bold-adventure/internal/pack"
)

func main() {
	log.SetFlags(0)
	root, err := pack.Root()
	if err != nil {
		log.Fatal(err)
	}
	page, err := pack.Page(root)
	if err != nil {
		log.Fatal(err)
	}
	to := filepath.Join(root, "dist", "noodles-bold-adventure.html")
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(to, page, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s (%.1f MB)\n", to, float64(len(page))/1e6)
}
