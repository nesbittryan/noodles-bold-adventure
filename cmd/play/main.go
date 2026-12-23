// Command play builds the game, serves it on this computer only, and opens it in the browser.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"

	"github.com/nesbittryan/noodles-bold-adventure/internal/pack"
)

func main() {
	log.SetFlags(0)
	port := flag.Int("port", 8080, "which port to serve it on")
	quiet := flag.Bool("quiet", false, "do not open the browser")
	flag.Parse()
	root, err := pack.Root()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Building...")
	page, err := pack.Page(root)
	if err != nil {
		log.Fatal(err)
	}
	where, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatalf("port %d is taken, try -port 8090: %v", *port, err)
	}
	url := fmt.Sprintf("http://localhost:%d", *port)
	fmt.Println("Playing at", url, "(Ctrl+C to stop)")
	if !*quiet {
		browse(url)
	}
	log.Fatal(http.Serve(where, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})))
}

func browse(url string) {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name = "open"
	}
	_ = exec.Command(name, args...).Start() // if it does not open, the address is on the screen
}
