package lookup

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect/v2"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

type lookupClient struct {
	pbconnect.APIServiceClient
	users []*pb.User
}

func (c lookupClient) GetUsers(context.Context, *emptypb.Empty) (*pb.GetUsersResponse, error) {
	return &pb.GetUsersResponse{Users: c.users}, nil
}

func TestUserNameMustMatchExactlyOnce(t *testing.T) {
	alice := &pb.User{Id: "1", Name: "alice"}
	other := &pb.User{Id: "2", Name: "alice"}
	for _, tc := range []struct {
		name      string
		users     []*pb.User
		query     string
		wantError bool
	}{
		{"exact", []*pb.User{alice}, "alice", false},
		{"case mismatch", []*pb.User{alice}, "Alice", true},
		{"missing", nil, "bob", true},
		{"ambiguous", []*pb.User{alice, other}, "alice", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, err := readUser(t.Context(), lookupClient{users: tc.users}, tc.query)
			if (err != nil) != tc.wantError {
				t.Fatalf("readUser returned %v, %v", value, err)
			}
			if !tc.wantError && value != (user{ID: "1", Name: "alice"}) {
				t.Errorf("unexpected user %v", value)
			}
		})
	}
}

func (lookupClient) GetRepositoryRefs(_ context.Context, req *pb.RepositoryIdRequest) (*pb.GetRepositoryRefsResponse, error) {
	if req.RepositoryId != "empty" {
		return nil, connect.NewError(connect.CodePermissionDenied, "not accessible")
	}
	return &pb.GetRepositoryRefsResponse{}, nil
}

func TestRefsDistinguishEmptyFromInaccessible(t *testing.T) {
	result, err := readRefs(t.Context(), lookupClient{}, "empty")
	if err != nil {
		t.Fatal(err)
	}
	if refs := result.(repositoryRefs).Refs; refs == nil || len(refs) != 0 {
		t.Errorf("expected empty map, got %#v", refs)
	}
	if _, err := readRefs(t.Context(), lookupClient{}, "private"); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("expected permission denied, got %v", err)
	}
}

func (lookupClient) GetBuild(_ context.Context, req *pb.BuildIdRequest) (*pb.Build, error) {
	at := timestamppb.New(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	return &pb.Build{Id: req.BuildId, Status: pb.BuildStatus_SUCCEEDED, QueuedAt: at,
		StartedAt:  &pb.NullTimestamp{Valid: false, Timestamp: at},
		FinishedAt: &pb.NullTimestamp{Valid: true, Timestamp: at}}, nil
}

func TestBuildTimestamps(t *testing.T) {
	result, err := readBuild(t.Context(), lookupClient{}, "one")
	if err != nil {
		t.Fatal(err)
	}
	b := result.(build)
	if b.ID != "one" || b.Status != "succeeded" || b.FinishedAt.ValueString() != "2026-01-01T12:00:00Z" || !b.StartedAt.IsNull() || !b.UpdatedAt.IsNull() {
		t.Errorf("unexpected build metadata %+v", b)
	}
}
