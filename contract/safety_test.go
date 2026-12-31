package contract_test

import (
	"testing"

	api "github.com/kerynex/kerynex-proto/gen/go/api/v1"
	shared "github.com/kerynex/kerynex-proto/gen/go/shared/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestSafetyAudience(t *testing.T) {
	methods := api.File_api_v1_safety_service_proto.Services().ByName("SafetyService").Methods()
	if methods.Len() != 8 {
		t.Fatal("unexpected safety surface")
	}
	for i := range methods.Len() {
		method := methods.Get(i)
		if proto.GetExtension(method.Options(), shared.E_UserOnly) != true {
			t.Errorf("%s must require a user session", method.Name())
		}
	}
}
func TestSafetyConsent(t *testing.T) {
	var grant api.GrantAgentAccessRequest
	if err := protojson.Unmarshal([]byte(`{"conversationId":"9007199254740993","messageId":"9223372036854775807","agentId":27,"ttlSeconds":3600}`), &grant); err != nil {
		t.Fatal(err)
	}
	if grant.ConversationId != 9007199254740993 || grant.MessageId != 1<<63-1 || grant.IncludeAttachment || grant.TtlSeconds != 3600 {
		t.Fatal("unexpected grant scope")
	}
	if (&api.DeleteAccountRequest{}).GetConfirm() {
		t.Fatal("deletion requires explicit confirmation")
	}
}

func TestHelpAudienceAndSecrets(t *testing.T) {
	desc := api.File_api_v1_safety_service_proto
	methods := desc.Services().ByName("HelpService").Methods()
	if methods.Len() != 4 {
		t.Fatal("unexpected help surface")
	}
	for i := range methods.Len() {
		m := methods.Get(i)
		if proto.GetExtension(m.Options(), shared.E_SkipAuth) != true {
			t.Errorf("unexpected login requirement on %s", m.Name())
		}
	}
	for i := range desc.Messages().Len() {
		fields := desc.Messages().Get(i).Fields()
		for n := range fields.Len() {
			f := fields.Get(n)
			switch f.Name() {
			case "code", "challenge", "email", "response", "detail", "receipt":
				if f.Message() == nil && proto.GetExtension(f.Options(), shared.E_Sensitive) != true {
					t.Errorf("unmarked private field %s", f.FullName())
				}
			}
		}
	}
}
