package grpc

import (
	"context"

	"connectrpc.com/connect/v2"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/domain/web"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb"
)

func (s *APIService) CreateMCPToken(ctx context.Context, req *pb.CreateMCPTokenRequest) (*pb.CreateMCPTokenResponse, error) {
	if s.personalTokens == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP token management is disabled")
	}
	key, err := s.personalTokens.Create(ctx, web.GetUser(ctx), req.Name, req.ApplicationIds, req.ReadBuilds, req.ControlApplications, int(req.LifetimeDays))
	if err != nil {
		return nil, handleUseCaseError(err)
	}
	info, _ := connect.CallInfoForServerContext(ctx)
	info.ResponseHeader().Set("Cache-Control", "no-store")
	return &pb.CreateMCPTokenResponse{Token: key}, nil
}

func (s *APIService) GetMCPTokens(ctx context.Context, _ *emptypb.Empty) (*pb.GetMCPTokensResponse, error) {
	if s.personalTokens == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP token management is disabled")
	}
	tokens, err := s.personalTokens.List(ctx, web.GetUser(ctx).ID)
	if err != nil {
		return nil, handleUseCaseError(err)
	}
	res := &pb.GetMCPTokensResponse{}
	for _, t := range tokens {
		res.Tokens = append(res.Tokens, &pb.MCPToken{
			Id: t.ID, Name: t.Name, ApplicationIds: t.ApplicationIDs,
			ReadBuilds: t.HasScope(domain.MCPScopeReadBuilds), ControlApplications: t.HasScope(domain.MCPScopeControlApplications),
			ExpiresAt: timestamppb.New(t.ExpiresAt),
		})
	}
	return res, nil
}

func (s *APIService) RevokeMCPToken(ctx context.Context, req *pb.RevokeMCPTokenRequest) (*emptypb.Empty, error) {
	if s.personalTokens == nil {
		return nil, connect.NewError(connect.CodeUnimplemented, "MCP token management is disabled")
	}
	if err := s.personalTokens.Revoke(ctx, web.GetUser(ctx).ID, req.Id); err != nil {
		return nil, handleUseCaseError(err)
	}
	return &emptypb.Empty{}, nil
}
