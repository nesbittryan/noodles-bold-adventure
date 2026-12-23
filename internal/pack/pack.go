// Package pack builds the whole game into one web page, which needs nothing else to run.
package pack

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Root finds the folder with go.mod in it.
func Root() (string, error) {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", fmt.Errorf("finding the project: %w", err)
	}
	mod := strings.TrimSpace(string(out))
	if filepath.Base(mod) != "go.mod" {
		return "", fmt.Errorf("run this from inside the project folder")
	}
	return filepath.Dir(mod), nil
}

// Page compiles the game and returns the finished page.
func Page(root string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "noodles")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	wasm := filepath.Join(dir, "game.wasm")
	build := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", wasm, "./cmd/web")
	build.Dir = root
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("compiling the game: %w", err)
	}
	code, err := os.ReadFile(wasm)
	if err != nil {
		return nil, err
	}
	var small bytes.Buffer
	z, _ := gzip.NewWriterLevel(&small, gzip.BestCompression)
	if _, err := z.Write(code); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	var glue []byte
	for _, place := range []string{"lib", "misc"} { // it moved in Go 1.24
		if glue, err = os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), place, "wasm", "wasm_exec.js")); err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("finding wasm_exec.js, which comes with Go: %w", err)
	}
	page, err := os.ReadFile(filepath.Join(root, "web", "index.html"))
	if err != nil {
		return nil, err
	}
	var fonts [2]string
	for i, name := range []string{"chakra-petch-500.woff2", "chakra-petch-700.woff2"} {
		b, err := os.ReadFile(filepath.Join(root, "web", name))
		if err != nil {
			return nil, err
		}
		fonts[i] = base64.StdEncoding.EncodeToString(b)
	}
	return []byte(strings.NewReplacer(
		"{{FONT}}", fonts[0], "{{BOLD}}", fonts[1],
		"{{EXEC}}", string(glue),
		"{{WASM}}", base64.StdEncoding.EncodeToString(small.Bytes()),
	).Replace(string(page))), nil
}
