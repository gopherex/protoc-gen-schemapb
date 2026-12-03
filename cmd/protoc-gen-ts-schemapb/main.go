// Command protoc-gen-ts-schemapb generates schemapb validators for
// TypeScript messages produced by protoc-gen-es (protobuf-es v2).
//
// Parameters: import_extension=none|js|ts (as protoc-gen-es, default none),
// runtime_module=<module> (default @gopherex/schemapb),
// target=ts|js|dts or a + combination (as protoc-gen-es, default ts).
package main

import (
	"flag"
	"fmt"
	"os"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/gopherex/protoc-gen-schemapb/internal/frontend"
	"github.com/gopherex/protoc-gen-schemapb/internal/tsgen"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "protoc-gen-ts-schemapb:", err)
		os.Exit(1)
	}
}

func run() error {
	var opts tsgen.Options

	var flags flag.FlagSet

	flags.Func("import_extension", "none, js or ts", func(v string) error { return opts.Set("import_extension", v) })
	flags.Func("runtime_module", "runtime module", func(v string) error { return opts.Set("runtime_module", v) })
	flags.Func("target", "ts", func(v string) error { return opts.Set("target", v) })

	err := frontend.Run(os.Stdin, os.Stdout, protogen.Options{ParamFunc: flags.Set}, func(plugin *protogen.Plugin) error {
		for _, file := range plugin.Files {
			if file.Generate {
				if err := tsgen.GenerateFile(plugin, file, opts); err != nil {
					return fmt.Errorf("%s: %w", file.Desc.Path(), err)
				}
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("run TypeScript generator: %w", err)
	}

	return nil
}
