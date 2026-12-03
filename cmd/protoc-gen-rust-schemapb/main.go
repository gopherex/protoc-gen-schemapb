// Command protoc-gen-rust-schemapb generates Validate impls for prost messages.
package main

import (
	"fmt"
	"os"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/gopherex/protoc-gen-schemapb/internal/frontend"
	"github.com/gopherex/protoc-gen-schemapb/internal/rustgen"
)

func main() {
	if err := frontend.Run(os.Stdin, os.Stdout, protogen.Options{}, rustgen.Generate); err != nil {
		fmt.Fprintln(os.Stderr, "protoc-gen-rust-schemapb:", err)
		os.Exit(1)
	}
}
