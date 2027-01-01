package contract_test

import (
	"encoding/hex"
	"testing"

	kxerr "github.com/kerynex/kerynex-proto/errors"
	api "github.com/kerynex/kerynex-proto/gen/go/api/v1"
	"google.golang.org/protobuf/proto"
)

// The Kotlin and TypeScript clients decode these same wire examples.
func TestGrantWire(t *testing.T) {
	response := &api.GrantAgentAccessResponse{Grant: &api.AgentGrant{
		GrantId: 77, OwnerId: 42, AgentId: 27, ConversationId: 9007199254740993, MessageId: 1<<63 - 1, IncludeAttachment: true, ExpiresAt: 1900000000000,
	}}
	wire, err := proto.Marshal(response)
	if err != nil || hex.EncodeToString(wire) != "0a22084d102a181b20818080808080801028ffffffffffffffff7f30013880f0cc86a637" {
		t.Fatal("grant response changed")
	}
	var parsed api.GrantAgentAccessResponse
	if proto.Unmarshal(wire, &parsed) != nil || !proto.Equal(response, &parsed) {
		t.Fatal("grant round trip failed")
	}
	for _, tc := range []struct {
		err  error
		wire string
	}{
		{kxerr.ErrGrantDenied, "088f4712124147454e545f4752414e545f44454e494544"},
		{kxerr.ErrAttachmentConsent, "089047121b4154544143484d454e545f434f4e53454e545f5245515549524544"},
	} {
		details := kxerr.ToConnect(tc.err).Details()
		if len(details) != 1 || details[0].Type() != "shared.v1.ErrorDetail" || hex.EncodeToString(details[0].Bytes()) != tc.wire {
			t.Fatal("grant error detail changed")
		}
	}
}
