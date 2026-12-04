package rustgen_test

import (
	"fmt"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/gopherex/schemapb/go/schemapb"

	"github.com/gopherex/protoc-gen-schemapb/internal/rustgen"
	optionsv1 "github.com/gopherex/protoc-gen-schemapb/schemapb/options/v1"
)

// Independent consumers share one large annotated type in a different proto package.
func catalogRequest(consumers int) *pluginpb.CodeGeneratorRequest {
	common := file("common.proto", "Shared", "Nested")
	common.Package = proto.String("library.v1")
	common.MessageType[0].NestedType = nil
	common.MessageType[0].Options = &descriptorpb.MessageOptions{}
	proto.SetExtension(common.GetMessageType()[0].GetOptions(), optionsv1.E_Message, &optionsv1.MessageOptions{
		Description: proto.String(strings.Repeat("schema option ", 4096)),
	})

	api := file("api.proto", "Consumer", "Nested")
	api.Dependency = []string{common.GetName()}

	api.MessageType = make([]*descriptorpb.DescriptorProto, 0, consumers)
	for i := range consumers {
		api.MessageType = append(api.MessageType, &descriptorpb.DescriptorProto{
			Name: proto.String(fmt.Sprintf("Consumer%d", i)),
			Field: []*descriptorpb.FieldDescriptorProto{{
				Name: proto.String("shared"), Number: proto.Int32(1),
				Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Type:  descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(), TypeName: proto.String(".library.v1.Shared"),
			}},
		})
	}

	api.SourceCodeInfo = &descriptorpb.SourceCodeInfo{Location: []*descriptorpb.SourceCodeInfo_Location{{
		Path: []int32{4, 0}, Span: []int32{0, 0, 1}, LeadingComments: proto.String("Unneeded private documentation."),
	}}}

	return &pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{api.GetName(), common.GetName()},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{common, api},
	}
}

func generated(tb testing.TB, request *pluginpb.CodeGeneratorRequest) []*pluginpb.CodeGeneratorResponse_File {
	tb.Helper()

	plugin, err := protogen.Options{}.New(request)
	if err != nil {
		tb.Fatal(err)
	}

	if err := rustgen.Generate(plugin, rustgen.Options{}); err != nil {
		tb.Fatal(err)
	}

	response := plugin.Response()
	if response.GetError() != "" {
		tb.Fatal(response.GetError())
	}

	return response.GetFile()
}

func TestRuntimeCatalogStoresSharedSchemasOnce(t *testing.T) {
	t.Parallel()

	files := generated(t, catalogRequest(9))
	for _, file := range files {
		if file.GetName() != "schemapb.schemas.binpb" {
			if strings.Contains(file.GetContent(), `\x`) || !strings.Contains(file.GetContent(), "include_bytes!") {
				t.Errorf("%s does not reference the binary catalog", file.GetName())
			}

			continue
		}

		var catalog schemapb.Schema
		if err := proto.Unmarshal([]byte(file.GetContent()), &catalog); err != nil {
			t.Fatal(err)
		}

		if got := len(catalog.GetDefs()); got != 10 {
			t.Fatalf("catalog contains %d definitions, want 10", got)
		}

		if got := strings.Count(file.GetContent(), strings.Repeat("schema option ", 4096)); got != 1 {
			t.Fatalf("definition was stored %d times, want once", got)
		}

		if strings.Contains(file.GetContent(), "Unneeded private documentation.") {
			t.Fatal("catalog contains an inferred source comment")
		}

		if got := catalog.GetDefs()["type.v1.Consumer0"].GetFields()[0].GetRef().GetName(); got != "library.v1.Shared" {
			t.Errorf("consumer ref = %q", got)
		}

		return
	}

	t.Fatal("missing shared binary catalog")
}

func BenchmarkSharedCatalog(b *testing.B) {
	request := catalogRequest(40)

	b.ReportAllocs()

	var size int
	for b.Loop() {
		size = 0
		for _, file := range generated(b, request) {
			size += len(file.GetContent())
		}
	}

	b.ReportMetric(float64(size), "output-B/op")
}

func TestRuntimeCatalogInternsAnyVariants(t *testing.T) {
	t.Parallel()

	request := catalogRequest(2)
	files := request.GetProtoFile()

	const anyFile = "google/protobuf/any.proto"

	api := files[1]
	api.Dependency = append(api.Dependency, anyFile)
	request.ProtoFile = append([]*descriptorpb.FileDescriptorProto{
		protodesc.ToFileDescriptorProto(anypb.File_google_protobuf_any_proto),
	}, files...)

	for _, msg := range api.GetMessageType() {
		field := msg.GetField()[0]
		field.TypeName = proto.String(".google.protobuf.Any")
		field.Options = &descriptorpb.FieldOptions{}
		proto.SetExtension(field.GetOptions(), optionsv1.E_Any, &optionsv1.AnyOptions{
			Types: []string{"library.v1.Shared"},
		})
	}

	for _, file := range generated(t, request) {
		if file.GetName() != "schemapb.schemas.binpb" {
			continue
		}

		if got := strings.Count(file.GetContent(), strings.Repeat("schema option ", 4096)); got != 1 {
			t.Fatalf("Any target was stored %d times, want once", got)
		}

		return
	}

	t.Fatal("missing shared binary catalog")
}
