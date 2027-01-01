package application

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

type pollingBuildClient struct {
	start       time.Time
	lists, gets []time.Duration
}

func (c *pollingBuildClient) GetBuilds(context.Context, *pb.ApplicationIdRequest) (*pb.GetBuildsResponse, error) {
	c.lists = append(c.lists, time.Since(c.start))
	builds := []*pb.Build{{Id: "old", Commit: "commit", Status: pb.BuildStatus_SUCCEEDED}}
	if len(c.lists) > 1 {
		builds = append(builds, &pb.Build{Id: "new", Commit: "commit", Status: pb.BuildStatus_QUEUED})
	}
	return &pb.GetBuildsResponse{Builds: builds}, nil
}

func (c *pollingBuildClient) GetBuild(_ context.Context, req *pb.BuildIdRequest) (*pb.Build, error) {
	c.gets = append(c.gets, time.Since(c.start))
	return &pb.Build{Id: req.GetBuildId(), Status: pb.BuildStatus_SUCCEEDED}, nil
}

func TestWaitForNewBuildPollsUntilSuccess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &pollingBuildClient{start: time.Now()}
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		final, err := waitForNewBuild(ctx, client, "application", "commit", map[string]struct{}{"old": {}})
		if err != nil {
			t.Fatal(err)
		}
		if final.GetId() != "new" || final.GetStatus() != pb.BuildStatus_SUCCEEDED {
			t.Fatalf("unexpected build %v", final)
		}
		if !slices.Equal(client.lists, []time.Duration{0, 11 * time.Second}) || !slices.Equal(client.gets, []time.Duration{22 * time.Second}) {
			t.Fatalf("list times %v, status times %v, want lists at 0s and 11s and status at 22s", client.lists, client.gets)
		}
	})
}

func TestWaitForBuildRejectsUnsuccessfulTerminalStatus(t *testing.T) {
	for _, status := range []pb.BuildStatus{pb.BuildStatus_FAILED, pb.BuildStatus_CANCELLED, pb.BuildStatus_SKIPPED} {
		t.Run(status.String(), func(t *testing.T) {
			_, err := waitForBuild(t.Context(), &pollingBuildClient{}, &pb.Build{Id: "build", Status: status})
			if err == nil {
				t.Fatalf("expected an error for %s", status)
			}
		})
	}
}

func TestWaitForNewBuildCancelsDuringPoll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		client := &pollingBuildClient{start: time.Now()}
		done := make(chan error, 1)
		go func() {
			_, err := waitForNewBuild(ctx, client, "application", "commit", map[string]struct{}{"old": {}})
			done <- err
		}()
		synctest.Wait()
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		if time.Since(client.start) != 0 || len(client.lists) != 1 || len(client.gets) != 0 {
			t.Fatal("cancellation should interrupt the first poll without waiting for the next tick")
		}
	})
}
