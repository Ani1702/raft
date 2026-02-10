package node

import (
	"context"
	"google.golang.org/grpc"
	"net"

	proto "github.com/DNahar74/raft/proto"
)

type Server struct {
	proto.UnimplementedRaftServer

	address string
	id      int

	raft *Raft
}

func Create(addr string, id int, peers []string) *Server {
	return &Server{address: addr, id: id, raft: NewRaft(id, peers)}
}

// RequestVote is the implementation of the RPC
func (s *Server) RequestVote(ctx context.Context, req *proto.RequestVoteRequest) (*proto.RequestVoteResponse, error) {
	//* Functionality to be implemented later
	//? Currently returning a dummy response
	return &proto.RequestVoteResponse{
		Term:        0,
		VoteGranted: false,
	}, nil
}

func (s *Server) AppendEntries(ctx context.Context, req *proto.AppendEntriesRequest) (*proto.AppendEntriesResponse, error) {
	//* Functionality to be implemented later
	//? Currently returning a dummy response
	return &proto.AppendEntriesResponse{
		Term:    0,
		Success: false,
	}, nil
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return err
	}

	var opts []grpc.ServerOption
	grpcServer := grpc.NewServer(opts...)

	proto.RegisterRaftServer(grpcServer, s)

	return grpcServer.Serve(listener) //*	This is a blocking call, so a select statement is unnecessary
}
