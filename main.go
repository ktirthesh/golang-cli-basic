package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "hello":
		helloCmd(os.Args[2:])
	case "fetch":
		fetchCmd(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown Command: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}
func usage() {
	fmt.Println(`Usage:
  hellocli hello [--name NAME]
  hellocli fetch --url URL [--timeout SECONDS]

Commands:
  hello   Print a greeting
  fetch   Call a JSON API and pretty-print the response`)
}
func helloCmd(args []string) {
	fs := flag.NewFlagSet("hello", flag.ExitOnError)
	name := fs.String("name", "World", "name_to_greet")
	_ = fs.Parse(args)

	fmt.Printf("Hello, %s!\n", *name)
}

func fetchCmd(args []string) {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	url := fs.String("url", "", "Url to fetch (expect JSON)")
	timeout := fs.Int("timeout", 10, "timeout in seconds")
	_ = fs.Parse(args)

	if *url == "" {
		fmt.Fprintln(os.Stderr, "fetch: --url is required")
		fs.Usage()
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, *url, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		fmt.Fprintf(os.Stderr, "HTTP %d: %s \n", resp.StatusCode, body)
		os.Exit(1)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var any interface{}
	if err := json.Unmarshal(raw, &any); err == nil {
		b, _ := json.MarshalIndent(any, "", " ")
		fmt.Println(string(b))
		return
	}
	fmt.Println(string(raw))
}
