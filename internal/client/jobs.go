package client

import "github.com/bishopfox/sliver/protobuf/clientpb"

func (c *Client) StartMTLSListener(host string, port uint32) (*clientpb.ListenerJob, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.StartMTLSListener(ctx, &clientpb.MTLSListenerReq{Host: host, Port: port})
}

func (c *Client) StartHTTPSListener(host string, port uint32) (*clientpb.ListenerJob, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.StartHTTPSListener(ctx, &clientpb.HTTPListenerReq{
		Host:   host,
		Port:   port,
		Secure: true,
	})
}

func (c *Client) StartDNSListener(domains []string, port uint32, canaries bool) (*clientpb.ListenerJob, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.StartDNSListener(ctx, &clientpb.DNSListenerReq{
		Domains:  domains,
		Port:     port,
		Canaries: canaries,
	})
}

func (c *Client) StartWGListener(port, nport, keyport uint32) (*clientpb.ListenerJob, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.StartWGListener(ctx, &clientpb.WGListenerReq{
		Port:    port,
		NPort:   nport,
		KeyPort: keyport,
	})
}

func (c *Client) KillJob(id uint32) error {
	ctx, cancel := c.ctx()
	defer cancel()
	_, err := c.rpc.KillJob(ctx, &clientpb.KillJobReq{ID: id})
	return err
}
