package client

import (
	"context"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

func (c *Client) longCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Minute)
}

func applyProtocolFlags(cfg *clientpb.ImplantConfig, c2url string) {
	switch {
	case strings.HasPrefix(c2url, "mtls://"):
		cfg.IncludeMTLS = true
	case strings.HasPrefix(c2url, "http://"), strings.HasPrefix(c2url, "https://"):
		cfg.IncludeHTTP = true
	case strings.HasPrefix(c2url, "dns://"):
		cfg.IncludeDNS = true
	case strings.HasPrefix(c2url, "wg://"):
		cfg.IncludeWG = true
	default:
		cfg.IncludeMTLS = true
	}
}

type Build struct {
	Name     string
	OS       string
	Arch     string
	Format   string
	IsBeacon bool
	MD5      string
}

func (c *Client) Builds() ([]Build, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.ImplantBuilds(ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]Build, 0, len(resp.GetConfigs()))
	for name, cfg := range resp.GetConfigs() {
		b := Build{
			Name:     name,
			OS:       cfg.GetGOOS(),
			Arch:     cfg.GetGOARCH(),
			Format:   cfg.GetFormat().String(),
			IsBeacon: cfg.GetIsBeacon(),
		}
		if builds := cfg.GetImplantBuilds(); len(builds) > 0 {
			b.MD5 = builds[0].GetMD5()
		}
		out = append(out, b)
	}
	return out, nil
}

type GenerateSpec struct {
	Name     string
	OS       string
	Arch     string
	Format   clientpb.OutputFormat
	IsBeacon bool
	Interval int64
	Jitter   int64

	C2URL string
}

func (c *Client) Generate(spec GenerateSpec) (string, error) {
	cfg := &clientpb.ImplantConfig{
		GOOS:     spec.OS,
		GOARCH:   spec.Arch,
		Format:   spec.Format,
		IsBeacon: spec.IsBeacon,
		C2:       []*clientpb.ImplantC2{{Priority: 0, URL: spec.C2URL}},
	}
	if spec.IsBeacon {
		cfg.BeaconInterval = spec.Interval * 1_000_000_000
		cfg.BeaconJitter = spec.Jitter * 1_000_000_000
	}
	applyProtocolFlags(cfg, spec.C2URL)

	ctx, cancel := c.longCtx()
	defer cancel()
	resp, err := c.rpc.Generate(ctx, &clientpb.GenerateReq{Name: spec.Name, Config: cfg})
	if err != nil {
		return "", err
	}
	return resp.GetImplantName(), nil
}
