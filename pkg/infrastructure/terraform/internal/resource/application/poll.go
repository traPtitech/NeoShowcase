package application

import (
	"context"
	"time"

	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

const (
	applicationOperationTimeout = 10 * time.Minute
	buildPollInterval           = 11 * time.Second
)

type buildClient interface {
	GetBuilds(context.Context, *pb.ApplicationIdRequest) (*pb.GetBuildsResponse, error)
	GetBuild(context.Context, *pb.BuildIdRequest) (*pb.Build, error)
}

func snapshotBuildIDs(ctx context.Context, client buildClient, applicationID string) (map[string]struct{}, error) {
	builds, err := client.GetBuilds(ctx, &pb.ApplicationIdRequest{Id: applicationID})
	if err != nil {
		return nil, err
	}
	ids := make(map[string]struct{}, len(builds.GetBuilds()))
	for _, build := range builds.GetBuilds() {
		ids[build.GetId()] = struct{}{}
	}
	return ids, nil
}

func waitForNewBuild(ctx context.Context, client buildClient, applicationID, commit string, excluded map[string]struct{}) (*pb.Build, error) {
	return waitForNewBuildAtInterval(ctx, client, applicationID, commit, excluded, buildPollInterval)
}

func waitForNewBuildAtInterval(ctx context.Context, client buildClient, applicationID, commit string, excluded map[string]struct{}, interval time.Duration) (*pb.Build, error) {
	for {
		builds, err := client.GetBuilds(ctx, &pb.ApplicationIdRequest{Id: applicationID})
		if err != nil {
			return nil, err
		}
		if build := newestMatchingBuild(builds.GetBuilds(), commit, excluded); build != nil {
			return waitForBuildAtInterval(ctx, client, build, interval)
		}
		if err := waitForPoll(ctx, interval); err != nil {
			return nil, err
		}
	}
}

func waitForBuildAtInterval(ctx context.Context, client buildClient, initial *pb.Build, interval time.Duration) (*pb.Build, error) {
	build := initial
	for !terminalBuildStatus(build.GetStatus()) {
		if err := waitForPoll(ctx, interval); err != nil {
			return nil, err
		}
		var err error
		build, err = client.GetBuild(ctx, &pb.BuildIdRequest{BuildId: build.GetId()})
		if err != nil {
			return nil, err
		}
	}
	if build.GetStatus() != pb.BuildStatus_SUCCEEDED {
		return build, oops.Errorf("NeoShowcase build %q finished with status %s", build.GetId(), build.GetStatus())
	}
	return build, nil
}

func newestMatchingBuild(builds []*pb.Build, commit string, excluded map[string]struct{}) *pb.Build {
	var newest *pb.Build
	for _, build := range builds {
		if commit != "" && build.GetCommit() != commit {
			continue
		}
		if _, skip := excluded[build.GetId()]; skip {
			continue
		}
		if newest == nil || queuedAfter(build, newest) {
			newest = build
		}
	}
	return newest
}

func queuedAfter(candidate, current *pb.Build) bool {
	if candidate.GetQueuedAt() == nil {
		return false
	}
	if current.GetQueuedAt() == nil {
		return true
	}
	return candidate.GetQueuedAt().AsTime().After(current.GetQueuedAt().AsTime())
}

func terminalBuildStatus(status pb.BuildStatus) bool {
	switch status {
	case pb.BuildStatus_SUCCEEDED, pb.BuildStatus_FAILED, pb.BuildStatus_CANCELLED, pb.BuildStatus_SKIPPED:
		return true
	default:
		return false
	}
}

func waitForPoll(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
