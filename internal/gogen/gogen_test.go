package gogen_test

import (
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/gopherex/protoc-gen-schemapb/internal/gogen"
	optionsv1 "github.com/gopherex/protoc-gen-schemapb/schemapb/options/v1"
)

func schemaRequest(size int) *pluginpb.CodeGeneratorRequest {
	const name = "example.proto"

	message := &descriptorpb.DescriptorProto{
		Name:    proto.String("Example"),
		Options: &descriptorpb.MessageOptions{},
	}
	proto.SetExtension(message.GetOptions(), optionsv1.E_Message, &optionsv1.MessageOptions{
		Description: proto.String(strings.Repeat("a", size)),
	})

	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{name},
		Parameter:      proto.String("paths=source_relative"),
		ProtoFile: []*descriptorpb.FileDescriptorProto{{
			Name:        proto.String(name),
			Syntax:      proto.String("proto3"),
			Package:     proto.String("example.v1"),
			Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/fixture;fixture")},
			MessageType: []*descriptorpb.DescriptorProto{message},
		}},
	}
}

func BenchmarkLargeSchema(b *testing.B) {
	request := schemaRequest(256 << 10)

	b.ReportAllocs()

	for b.Loop() {
		plugin, err := protogen.Options{}.New(request)
		if err != nil {
			b.Fatal(err)
		}

		response := gogen.Generate(plugin)
		if response.GetError() != "" || len(response.GetFile()) != 1 {
			b.Fatalf("unexpected generation response: %s", response.GetError())
		}
	}
}

func TestSchemaExpansionPreservesCodeAndComments(t *testing.T) {
	t.Parallel()

	const name = `example_"\xffschemapb:0".proto`

	request := schemaRequest(120)
	request.ProtoFile[0].Name = proto.String(name)
	request.FileToGenerate = []string{name}

	plugin, err := protogen.Options{}.New(request)
	if err != nil {
		t.Fatal(err)
	}

	response := gogen.Generate(plugin)
	if response.GetError() != "" || len(response.GetFile()) != 1 {
		t.Fatalf("unexpected generation response: %s", response.GetError())
	}

	want, err := os.ReadFile("testdata/literal.go.golden")
	if err != nil {
		t.Fatal(err)
	}

	if got := response.GetFile()[0].GetContent(); got != string(want) {
		t.Fatalf("Go source differs from the legacy output:\n%s", got)
	}
}
