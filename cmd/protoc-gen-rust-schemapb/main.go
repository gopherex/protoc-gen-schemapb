// Command protoc-gen-rust-schemapb generates Validate impls for prost messages.
package main

import (
	"flag"
	"fmt"
	"os"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/gopherex/protoc-gen-schemapb/internal/frontend"
	"github.com/gopherex/protoc-gen-schemapb/internal/rustgen"
)

func main() {
	var opts rustgen.Options

	var params flag.FlagSet
	params.Func("aggregate", "root Rust file that includes every emitted companion", opts.SetAggregate)

	generate := func(p *protogen.Plugin) error { return rustgen.Generate(p, opts) }
	if err := frontend.Run(os.Stdin, os.Stdout, protogen.Options{ParamFunc: params.Set}, generate); err != nil {
		fmt.Fprintln(os.Stderr, "protoc-gen-rust-schemapb:", err)
		os.Exit(1)
	}
}
