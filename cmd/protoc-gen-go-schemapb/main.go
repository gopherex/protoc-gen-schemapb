// Command protoc-gen-go-schemapb generates schemapb validators for Go
// messages produced by protoc-gen-go.
package main

import (
	"fmt"
	"os"

	"github.com/gopherex/protoc-gen-schemapb/internal/frontend"
	"github.com/gopherex/protoc-gen-schemapb/internal/gogen"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "protoc-gen-go-schemapb: unknown argument", os.Args[1])
		os.Exit(1)
	}

	if err := frontend.RunGo(os.Stdin, os.Stdout, gogen.Generate); err != nil {
		fmt.Fprintln(os.Stderr, "protoc-gen-go-schemapb:", err)
		os.Exit(1)
	}
}
