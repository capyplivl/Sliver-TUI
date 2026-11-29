package client

import (
	"context"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

func (c *Client) Events(ctx context.Context) (<-chan *clientpb.Event, error) {
	stream, err := c.rpc.Events(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make(chan *clientpb.Event, 64)
	go func() {
		defer close(out)
		for {
			ev, err := stream.Recv()
			if err != nil {
				return
			}
			select {
			case out <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, nil
}
