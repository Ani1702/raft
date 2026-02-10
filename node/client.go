package node

import (
	"context"
	"time"

	proto "github.com/DNahar74/raft/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn      *grpc.ClientConn
	rpcClient proto.RaftClient
}

// Connect creates a persistent connection to a peer
func Connect(address string) (*Client, error) {
	//? Creating server options
	//? Currently using insecure credentials
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	//?	Creating a new grpc client connection
	conn, err := grpc.NewClient(address, opts...)
	if err != nil {
		return nil, err
	}

	//? Creates a new proto raft client to use remote procedure calls
	client := proto.NewRaftClient(conn)

	return &Client{conn: conn, rpcClient: client}, nil
}
func (c *Client) SendRequestVote(ctx context.Context, req *proto.RequestVoteRequest) (*proto.RequestVoteResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	return c.rpcClient.RequestVote(ctx, req)
}

func (c *Client) SendAppendEntries(ctx context.Context, req *proto.AppendEntriesRequest) (*proto.AppendEntriesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	return c.rpcClient.AppendEntries(ctx, req)
}

func (c *Client) Close() error {
	err := c.conn.Close()
	if err != nil {
		return err
	}

	return nil
}
