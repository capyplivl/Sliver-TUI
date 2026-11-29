package client

import (
	"context"
	"fmt"
	"time"

	"github.com/bishopfox/sliver/client/assets"
	"github.com/bishopfox/sliver/client/transport"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

const defaultTimeout = 10 * time.Second

type Client struct {
	rpc    rpcpb.SliverRPCClient
	conn   *grpc.ClientConn
	config *assets.ClientConfig

	ServerVersion string

	Operator string
}

func Connect(configPath string) (*Client, error) {
	cfg, err := assets.ReadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", configPath, err)
	}
	rpc, conn, err := transport.MTLSConnect(cfg)
	if err != nil {
		return nil, fmt.Errorf("mTLS connect %s:%d: %w", cfg.LHost, cfg.LPort, err)
	}
	c := &Client{rpc: rpc, conn: conn, config: cfg, Operator: cfg.Operator}
	ver, err := c.Version()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("handshake: %w", err)
	}
	c.ServerVersion = ver
	return c, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), defaultTimeout)
}

func (c *Client) Version() (string, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	v, err := c.rpc.GetVersion(ctx, &commonpb.Empty{})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch), nil
}

func (c *Client) Sessions() ([]*clientpb.Session, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.GetSessions(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetSessions(), nil
}

func (c *Client) Beacons() ([]*clientpb.Beacon, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.GetBeacons(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetBeacons(), nil
}

func (c *Client) Jobs() ([]*clientpb.Job, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.GetJobs(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetActive(), nil
}

func (c *Client) Operators() ([]*clientpb.Operator, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.GetOperators(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetOperators(), nil
}

func (c *Client) Loot() ([]*clientpb.Loot, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.LootAll(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return resp.GetLoot(), nil
}
