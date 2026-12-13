package client

import (
	"context"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

// Target is a session or a beacon. Sliver's post-exploitation RPCs are the
// same for both; only the commonpb.Request differs: a session call blocks for
// output, a beacon call is async and returns a task id.
type Target struct {
	ID       string
	IsBeacon bool
}

func (t Target) request() *commonpb.Request {
	r := &commonpb.Request{Timeout: 30}
	if t.IsBeacon {
		r.BeaconID = t.ID
		r.Async = true
	} else {
		r.SessionID = t.ID
	}
	return r
}

// opCtx gives interactive ops more room than the default handshake timeout,
// since the server blocks until the implant answers.
func (c *Client) opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

// ShellArgv wraps a raw command line in the target OS shell so pipes,
// redirects and globbing work — the practical "shell" of a one-shot C2 client.
func ShellArgv(osName, line string) (string, []string) {
	if strings.EqualFold(osName, "windows") {
		return "C:\\Windows\\System32\\cmd.exe", []string{"/C", line}
	}
	return "/bin/sh", []string{"-c", line}
}

func (c *Client) Execute(t Target, path string, args []string) (*sliverpb.Execute, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Execute(ctx, &sliverpb.ExecuteReq{
		Path:    path,
		Args:    args,
		Output:  true,
		Request: t.request(),
	})
}

func (c *Client) Ls(t Target, path string) (*sliverpb.Ls, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Ls(ctx, &sliverpb.LsReq{
		Path:    path,
		Request: t.request(),
	})
}

func (c *Client) Ps(t Target) (*sliverpb.Ps, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Ps(ctx, &sliverpb.PsReq{Request: t.request()})
}

func (c *Client) Pwd(t Target) (*sliverpb.Pwd, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Pwd(ctx, &sliverpb.PwdReq{Request: t.request()})
}

func (c *Client) Cd(t Target, path string) (*sliverpb.Pwd, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Cd(ctx, &sliverpb.CdReq{Path: path, Request: t.request()})
}

func (c *Client) Ifconfig(t Target) (*sliverpb.Ifconfig, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Ifconfig(ctx, &sliverpb.IfconfigReq{Request: t.request()})
}

func (c *Client) Netstat(t Target) (*sliverpb.Netstat, error) {
	ctx, cancel := c.opCtx()
	defer cancel()
	return c.rpc.Netstat(ctx, &sliverpb.NetstatReq{
		TCP:       true,
		UDP:       true,
		IP4:       true,
		IP6:       true,
		Listening: true,
		Request:   t.request(),
	})
}

// KillSession terminates a live session's implant.
func (c *Client) KillSession(id string, force bool) error {
	ctx, cancel := c.ctx()
	defer cancel()
	_, err := c.rpc.Kill(ctx, &sliverpb.KillReq{
		Force:   force,
		Request: &commonpb.Request{SessionID: id},
	})
	return err
}
