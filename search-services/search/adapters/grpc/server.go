package grpc

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/core"
)

func NewServer(log *slog.Logger, service core.Searcher) *Server {
	return &Server{log: log, service: service}
}

type Server struct {
	searchpb.UnimplementedSearchServer
	service core.Searcher
	log     *slog.Logger
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return nil, nil
}

func (s *Server) Search(ctx context.Context, in *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	comics, err := s.service.Search(ctx, in.GetPhrase(), int(in.GetLimit()))
	if err != nil {
		s.log.Error("gRPC search:",
			"phrase", in.GetPhrase(),
			"limit", in.GetLimit(),
			"error", err,
		)
		if errors.Is(err, core.ErrBadArguments) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, status.Error(codes.Internal, "failed to perform search")
	}

	pbComics := make([]*searchpb.Comic, len(comics))
	for i, c := range comics {
		pbComics[i] = &searchpb.Comic{Id: int64(c.Id), Url: c.Url}
	}

	return &searchpb.SearchReply{Comics: pbComics}, nil
}
