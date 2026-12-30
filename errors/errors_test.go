package errors

import (
	"connectrpc.com/connect"
	"fmt"
	"testing"
)

func TestConnectErrorRoundTrip(t *testing.T) {
	base := ErrMessageNotFound
	err := ToConnect(fmt.Errorf("lookup: %w", base.WithMeta("resource", "message")))
	detail := Parse(err)
	if detail == nil || detail.ConnectCode != connect.CodeNotFound || detail.Name != base.Name || !Is(err, base) || detail.Metadata["resource"] != "message" {
		t.Fatal("business error details did not survive the Connect round trip")
	}
	if _, ok := base.Metadata["resource"]; ok {
		t.Fatal("WithMeta changed the shared error definition")
	}
}

func TestNonBusinessError(t *testing.T) {
	if ToConnect(nil) != nil || Parse(nil) != nil {
		t.Fatal("expected nil error")
	}
	err := ToConnect(fmt.Errorf("unexpected failure"))
	if err.Code() != connect.CodeInternal || Parse(err) != nil || Is(err, ErrMessageNotFound) {
		t.Fatal("unexpected business error detail")
	}
}
