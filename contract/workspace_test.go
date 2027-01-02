package contract_test

import (
	"testing"

	api "github.com/kerynex/kerynex-proto/gen/go/api/v1"
	shared "github.com/kerynex/kerynex-proto/gen/go/shared/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestWorkspaceAccess(t *testing.T) {
	desc := api.File_api_v1_workspace_service_proto
	methods := desc.Services().ByName("WorkspaceService").Methods()
	for i := range methods.Len() {
		m := methods.Get(i)
		agent := m.Name() == "ReadTaskMemory"
		if proto.GetExtension(m.Options(), shared.E_SkipAuth) == true || proto.GetExtension(m.Options(), shared.E_UserOnly) != !agent || proto.GetExtension(m.Options(), shared.E_AgentOnly) != agent {
			t.Fatalf("wrong audience for %s", m.Name())
		}
	}
	for message, fields := range map[protoreflect.Name][]protoreflect.Name{
		"ChatStateRequest": {"draft"}, "ChatStateResponse": {"draft"},
		"InboxSettingsRequest": {"keywords"}, "InboxSettingsResponse": {"keywords"},
		"FindSourcesRequest": {"query"}, "SourceHit": {"excerpt"}, "DraftRevision": {"content", "removed", "added"},
		"ScopedMemory": {"text"}, "SetMemoryRequest": {"text"}, "ReadTaskMemoryResponse": {"text"},
	} {
		for _, key := range fields {
			if proto.GetExtension(desc.Messages().ByName(message).Fields().ByName(key).Options(), shared.E_Sensitive) != true {
				t.Fatalf("unprotected %s.%s", message, key)
			}
		}
	}
}

func TestInviteAccess(t *testing.T) {
	desc := api.File_api_v1_group_service_proto
	methods := desc.Services().ByName("GroupService").Methods()
	for _, name := range []protoreflect.Name{"SetGroupAdmin", "GroupInvite", "JoinByInvite"} {
		m := methods.ByName(name)
		if proto.GetExtension(m.Options(), shared.E_UserOnly) != true || proto.GetExtension(m.Options(), shared.E_SkipAuth) == true {
			t.Fatalf("wrong audience for %s", name)
		}
	}
	for _, name := range []protoreflect.Name{"GroupInviteResponse", "JoinByInviteRequest"} {
		if proto.GetExtension(desc.Messages().ByName(name).Fields().ByName("token").Options(), shared.E_Sensitive) != true {
			t.Fatalf("unprotected %s.token", name)
		}
	}
}
