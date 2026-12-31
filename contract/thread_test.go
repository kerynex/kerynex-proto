package contract_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	api "github.com/kerynex/kerynex-proto/gen/go/api/v1"
	"github.com/kerynex/kerynex-proto/gen/go/api/v1/apiv1connect"
	shared "github.com/kerynex/kerynex-proto/gen/go/shared/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// Exercise the actual Connect codecs with IDs outside the exact JS number range.
const (
	conversationID = 1<<54 + 1
	rootID         = 1<<53 + 1
)

type threadHandler struct {
	apiv1connect.UnimplementedMessageServiceHandler
	want *api.GetThreadHistoryRequest
	page *api.GetThreadHistoryResponse
}

func (h threadHandler) GetThreadHistory(_ context.Context, req *connect.Request[api.GetThreadHistoryRequest]) (*connect.Response[api.GetThreadHistoryResponse], error) {
	if !proto.Equal(req.Msg, h.want) {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("unexpected cursor or thread: %v", req.Msg))
	}
	return connect.NewResponse(h.page), nil
}

func TestThreadHistoryRoundTrip(t *testing.T) {
	reply := func(id, parent int64) *shared.MessageEnvelope {
		return &shared.MessageEnvelope{
			ConversationId: conversationID,
			MessageId:      id,
			ReplyTo:        &shared.ReplyContext{MessageId: parent},
			ThreadRootId:   proto.Int64(rootID),
		}
	}
	root := &shared.MessageEnvelope{ConversationId: conversationID, MessageId: rootID}
	first := reply(rootID+2, rootID)
	nested := reply(rootID+4, first.MessageId)
	branch := reply(rootID+6, rootID)
	for _, tc := range []struct {
		name string
		req  *api.GetThreadHistoryRequest
		page *api.GetThreadHistoryResponse
	}{
		{"latest", &api.GetThreadHistoryRequest{Limit: 2},
			&api.GetThreadHistoryResponse{Root: root, Replies: []*shared.MessageEnvelope{branch, nested}, HasMore: true}},
		{"older", &api.GetThreadHistoryRequest{Cursor: &api.GetThreadHistoryRequest_BeforeMessageId{BeforeMessageId: nested.MessageId}},
			&api.GetThreadHistoryResponse{Root: root, Replies: []*shared.MessageEnvelope{first}}},
		{"newer-hidden-root", &api.GetThreadHistoryRequest{Cursor: &api.GetThreadHistoryRequest_AfterMessageId{AfterMessageId: first.MessageId}},
			&api.GetThreadHistoryResponse{Replies: []*shared.MessageEnvelope{nested, branch}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.req.ConversationId, tc.req.ThreadRootId = conversationID, rootID
			_, handler := apiv1connect.NewMessageServiceHandler(threadHandler{want: tc.req, page: tc.page})
			server := httptest.NewServer(handler)
			defer server.Close()
			for _, options := range [][]connect.ClientOption{nil, {connect.WithProtoJSON()}} {
				client := apiv1connect.NewMessageServiceClient(server.Client(), server.URL, options...)
				res, err := client.GetThreadHistory(t.Context(), connect.NewRequest(tc.req))
				if err != nil {
					t.Fatal(err)
				}
				if !proto.Equal(res.Msg, tc.page) {
					t.Fatalf("unexpected page: %v", res.Msg)
				}
			}
		})
	}
}

func TestThreadJSONContract(t *testing.T) {
	var req api.GetThreadHistoryRequest
	if err := protojson.Unmarshal([]byte(`{"beforeMessageId":"8","afterMessageId":"4"}`), &req); err == nil {
		t.Fatal("a page cannot have both cursor directions")
	}
	var send api.SendMessageRequest
	if err := protojson.Unmarshal([]byte(`{"threadRootId":"1","replyToMessageId":"3"}`), &send); err == nil {
		t.Fatal("a caller must not supply a thread root when sending")
	}
	var ack api.SendMessageResponse
	if err := protojson.Unmarshal([]byte(`{"messageId":"5","threadRootId":"1"}`), &ack); err != nil || ack.GetThreadRootId() != 1 {
		t.Fatalf("missing server-derived root: %v", err)
	}
}
