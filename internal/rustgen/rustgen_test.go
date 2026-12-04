package rustgen_test

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/gopherex/schemapb/go/schemapb"

	"github.com/gopherex/protoc-gen-schemapb/internal/rustgen"
	optionsv1 "github.com/gopherex/protoc-gen-schemapb/schemapb/options/v1"
)

func TestGeneratePackage(t *testing.T) {
	t.Parallel()

	files := []*descriptorpb.FileDescriptorProto{
		file("example/a.proto", "HTTPServer", "URLValue"),
		file("example/b.proto", "UserID", "Self"),
	}

	var first string

	for run := range 2 {
		if run == 1 {
			slices.Reverse(files)
		}

		names := []string{files[0].GetName(), files[1].GetName()}

		p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{FileToGenerate: names, ProtoFile: files})
		if err != nil {
			t.Fatal(err)
		}

		if err := rustgen.Generate(p, rustgen.Options{}); err != nil {
			t.Fatal(err)
		}

		result := p.Response().GetFile()
		if len(result) != 2 || result[0].GetName() != "r#type/v1/type.v1.schemapb.rs" {
			t.Fatalf("expected a single companion for the package: %v", result)
		}

		if run == 0 {
			first = result[0].GetContent()
		} else if first != result[0].GetContent() {
			t.Fatal("reversing request and descriptor order changed the Rust output")
		}

		for _, want := range []string{
			"crate::r#type::v1::HttpServer", "crate::r#type::v1::http_server::UrlValue",
			"crate::r#type::v1::UserId", "crate::r#type::v1::user_id::Self_",
			"crate::descriptor_pool()", `"type.v1.HTTPServer.URLValue"`,
		} {
			if !strings.Contains(result[0].GetContent(), want) {
				t.Errorf("missing %s", want)
			}
		}
	}
}

func file(path, parent, child string) *descriptorpb.FileDescriptorProto {
	return &descriptorpb.FileDescriptorProto{
		Name: proto.String(path), Package: proto.String("type.v1"), Syntax: proto.String("proto3"),
		Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/example/typev1")},
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: proto.String(parent), NestedType: []*descriptorpb.DescriptorProto{{Name: proto.String(child)}},
		}},
	}
}

func TestRejectsEditions(t *testing.T) {
	t.Parallel()

	input := file("edition.proto", "Envelope", "Inner")
	input.Syntax = proto.String("editions")
	input.Edition = descriptorpb.Edition_EDITION_2023.Enum()

	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{input.GetName()}, ProtoFile: []*descriptorpb.FileDescriptorProto{input},
	})
	if err != nil {
		t.Fatal(err)
	}

	err = rustgen.Generate(p, rustgen.Options{})
	if err == nil || !strings.Contains(err.Error(), "edition.proto") || !strings.Contains(err.Error(), "prost 0.14") {
		t.Fatalf("expected a prost Edition diagnostic, got %v", err)
	}
}

func TestIgnoresUnselectedEditionFile(t *testing.T) {
	t.Parallel()

	input, unused := file("api.proto", "Envelope", "Inner"), file("unused.proto", "Unused", "Inner")
	unused.Syntax = proto.String("editions")
	unused.Edition = descriptorpb.Edition_EDITION_2023.Enum()

	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{input.GetName()}, ProtoFile: []*descriptorpb.FileDescriptorProto{unused, input},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := rustgen.Generate(p, rustgen.Options{}); err != nil {
		t.Fatal(err)
	}

	if files := p.Response().GetFile(); len(files) != 2 || strings.Contains(files[0].GetContent(), "Unused") {
		t.Fatalf("the unselected descriptor must not emit a validator: %v", files)
	}
}

func TestInvalidConstraintsFailGeneration(t *testing.T) {
	t.Parallel()

	input := file("api.proto", "Record", "Inner")
	field := &descriptorpb.FieldDescriptorProto{
		Name: proto.String("value"), Number: proto.Int32(1),
		Label:   descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
		Type:    descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
		Options: &descriptorpb.FieldOptions{},
	}
	proto.SetExtension(field.GetOptions(), optionsv1.E_Field, &schemapb.Schema_Field{Required: true})
	input.MessageType[0].Field = []*descriptorpb.FieldDescriptorProto{field}

	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{input.GetName()}, ProtoFile: []*descriptorpb.FileDescriptorProto{input},
	})
	if err != nil {
		t.Fatal(err)
	}

	err = rustgen.Generate(p, rustgen.Options{})
	if err == nil || !strings.Contains(err.Error(), "Record.value") || !strings.Contains(err.Error(), "required needs field presence") {
		t.Fatalf("expected invalid required option to fail generation: %v", err)
	}
}

func TestAggregateContainsOnlyEmittedCompanions(t *testing.T) {
	t.Parallel()

	first := file("first.proto", "First", "Inner")
	last := file("last.proto", "Last", "Inner")
	last.Package = proto.String("zeta.v1")
	empty := file("empty.proto", "Unused", "Inner")
	empty.Package = proto.String("empty.v1")
	empty.MessageType = nil

	p, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{last.GetName(), empty.GetName(), first.GetName()},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{last, empty, first},
	})
	if err != nil {
		t.Fatal(err)
	}

	var opts rustgen.Options
	if err := opts.SetAggregate("schemapb.rs"); err != nil {
		t.Fatal(err)
	}

	if err := rustgen.Generate(p, opts); err != nil {
		t.Fatal(err)
	}

	files := p.Response().GetFile()
	if len(files) != 4 || files[2].GetName() != "schemapb.rs" {
		t.Fatalf("expected two companions and the aggregate: %v", files)
	}

	_, includes, _ := strings.Cut(files[2].GetContent(), "\n")
	if want := "include!(\"r#type/v1/type.v1.schemapb.rs\");\ninclude!(\"zeta/v1/zeta.v1.schemapb.rs\");\n"; includes != want {
		t.Fatalf("unexpected aggregate includes:\n%s", includes)
	}
}

func TestAggregateFilename(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "../outside.rs", "sub\\outside.rs", "/outside.rs", "out.txt", "mod.rs", "_.rs", "_.schemapb.rs"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var opts rustgen.Options
			if err := opts.SetAggregate(name); err == nil {
				t.Fatalf("accepted invalid filename %q", name)
			}
		})
	}
}
