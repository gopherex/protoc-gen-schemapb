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
	raw, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read request: %w", err)
	}

	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(raw, req); err != nil {
		return fmt.Errorf("decode request: %w", err)
	}

	for _, f := range req.GetProtoFile() {
		if f.GetOptions().GetGoPackage() == "" {
			if f.GetOptions() == nil {
				f.Options = &descriptorpb.FileOptions{}
			}

			f.Options.GoPackage = proto.String("schemapb.invalid/" + path.Dir(f.GetName()))
		}
	}

	plugin, err := opts.New(req)
	if err != nil {
		return fmt.Errorf("parse request: %w", err)
	}

	plugin.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL |
		pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS)
	plugin.SupportedEditionsMinimum = descriptorpb.Edition_EDITION_PROTO2
	plugin.SupportedEditionsMaximum = descriptorpb.Edition_EDITION_2023

	if err := generate(plugin); err != nil {
		plugin.Error(err)
	}

	out, err := proto.Marshal(plugin.Response())
	if err != nil {
		return fmt.Errorf("encode response: %w", err)
	}

	if _, err := output.Write(out); err != nil {
		return fmt.Errorf("write response: %w", err)
	}

	return nil
}
