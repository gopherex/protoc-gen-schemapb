package conformance_test

import (
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	sp "github.com/gopherex/schemapb/go/schemapb"

	fixture "github.com/gopherex/protoc-gen-schemapb/conformance/gen/go/conformance/v1"
)

func TestGeneratedPartialUpdate(t *testing.T) {
	t.Parallel()

	msg := &fixture.UpdateSettingsRequest{}
	if err := protojson.Unmarshal([]byte(`{"settings":{"language":"ru"},"updateMask":"language"}`), msg); err != nil {
		t.Fatal(err)
	}

	if err := msg.Validate(); err != nil {
		t.Fatal(err)
	}

	if result, err := msg.Resolve(); err != nil || result.Blocking() || msg.GetSettings().GetPrivacy() != nil {
		t.Fatalf("resolve changed unselected privacy: %v %v", result, err)
	}

	msg.UpdateMask.Paths = []string{"unknown"}

	result, err := msg.ValidateResult()
	if err != nil {
		t.Fatal(err)
	}

	if errors := result.GetErrors(); len(errors) != 1 || errors[0].GetPath() != "update_mask" ||
		errors[0].GetCode() != sp.ErrorCode_ERROR_CODE_INVALID_FIELD_MASK {
		t.Fatalf("expected mask refusal: %v", result)
	}
}
