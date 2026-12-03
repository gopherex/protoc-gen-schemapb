package frontend

import (
	"fmt"
	"io"
	"path"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

// Run invokes a non-Go backend. protogen still needs an import path for each
// file; the synthetic paths are never emitted by these backends.
func Run(input io.Reader, output io.Writer, opts protogen.Options, generate func(*protogen.Plugin) error) error {
	return run(input, output, opts, true, func(plugin *protogen.Plugin) *pluginpb.CodeGeneratorResponse {
		if err := generate(plugin); err != nil {
			plugin.Error(err)
		}

		return plugin.Response()
	})
}

// RunGo invokes a Go backend without making up package paths and lets the
// backend finish the formatted response before it is serialized.
func RunGo(input io.Reader, output io.Writer, respond func(*protogen.Plugin) *pluginpb.CodeGeneratorResponse) error {
	return run(input, output, protogen.Options{}, false, respond)
}

func run(
	input io.Reader, output io.Writer, opts protogen.Options, syntheticPaths bool,
	respond func(*protogen.Plugin) *pluginpb.CodeGeneratorResponse,
) error {
	raw, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read request: %w", err)
	}

	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(raw, req); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}

	if syntheticPaths {
		fillGoPaths(req)
	}

	plugin, err := opts.New(req)
	if err != nil {
		return fmt.Errorf("parse request: %w", err)
	}

	plugin.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL |
		pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS)
	plugin.SupportedEditionsMinimum = descriptorpb.Edition_EDITION_PROTO2
	plugin.SupportedEditionsMaximum = descriptorpb.Edition_EDITION_2023

	out, err := proto.Marshal(respond(plugin))
	if err != nil {
		return fmt.Errorf("encode response: %w", err)
	}

	if _, err := output.Write(out); err != nil {
		return fmt.Errorf("write response: %w", err)
	}

	return nil
}

func fillGoPaths(req *pluginpb.CodeGeneratorRequest) {
	for _, f := range req.GetProtoFile() {
		if f.GetOptions().GetGoPackage() == "" {
			if f.GetOptions() == nil {
				f.Options = &descriptorpb.FileOptions{}
			}

			f.Options.GoPackage = proto.String("schemapb.invalid/" + path.Dir(f.GetName()))
		}
	}
}
