package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	fs.SetOutput(stderr)
	upOnly := fs.Bool("up-only", false, "show only interfaces that are up")
	asJSON := fs.Bool("json", false, "write JSON instead of a table")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	items, err := Collect(*upOnly)
	if err != nil {
		fmt.Fprintf(stderr, "ifacelist: %v\n", err)
		return 1
	}
	if *asJSON {
		err = WriteJSON(stdout, items)
	} else {
		err = WriteTable(stdout, items)
	}
	if err != nil {
		fmt.Fprintf(stderr, "ifacelist: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
