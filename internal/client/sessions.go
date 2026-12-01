package client

import (
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

func (c *Client) Ls(sessionID, path string) (*sliverpb.Ls, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.Ls(ctx, &sliverpb.LsReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
}

func (c *Client) Execute(sessionID, path string, args []string) (*sliverpb.Execute, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.Execute(ctx, &sliverpb.ExecuteReq{
		Path:    path,
		Args:    args,
		Output:  true,
		Request: &commonpb.Request{SessionID: sessionID},
	})
}
