package contract_test

import (
	"testing"

	api "github.com/kerynex/kerynex-proto/gen/go/api/v1"
	shared "github.com/kerynex/kerynex-proto/gen/go/shared/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestTaskAudience(t *testing.T) {
	desc := api.File_api_v1_task_service_proto
	methods := desc.Services().ByName("TaskService").Methods()
	for i := range methods.Len() {
		m := methods.Get(i)
		if proto.GetExtension(m.Options(), shared.E_SkipAuth) == true || proto.GetExtension(m.Options(), shared.E_UserOnly) != (m.Name() == "CreateTask") {
			t.Fatalf("unexpected task audience for %s", m.Name())
		}
	}
	for _, f := range []proto.Message{(&api.TaskProposal{}).ProtoReflect().Descriptor().Fields().ByName("content").Options(), (&api.TaskSnapshot{}).ProtoReflect().Descriptor().Fields().ByName("failure").Options()} {
		if proto.GetExtension(f, shared.E_Sensitive) != true {
			t.Fatal("task text is sensitive")
		}
	}
}

func TestTaskDecision(t *testing.T) {
	var q api.UpdateTaskRequest
	err := protojson.Unmarshal([]byte(`{"taskId":"9007199254740993","run":2,"version":"9007199254740995","action":"TASK_ACTION_APPROVE"}`), &q)
	if err != nil || q.TaskId != 9007199254740993 || q.Run != 2 || q.Version != 9007199254740995 || q.Action != api.TaskAction_TASK_ACTION_APPROVE || q.Proposal != nil {
		t.Fatal("decision must identify a single immutable proposal")
	}
}
