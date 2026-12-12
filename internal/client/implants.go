package client

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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
	C2       string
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
		if c2 := cfg.GetC2(); len(c2) > 0 {
			b.C2 = c2[0].GetURL()
		}
		out = append(out, b)
	}
	return out, nil
}

type GenerateSpec struct {
	Name      string
	OS        string
	Arch      string
	Format    clientpb.OutputFormat
	IsBeacon  bool
	Interval  int64
	Jitter    int64
	C2URL     string
	Obfuscate bool
	Evasion   bool
	Debug     bool
	Reconnect int64
	SaveDir   string
}

type GenResult struct {
	Name string
	File *commonpb.File
}

func (c *Client) Generate(spec GenerateSpec) (GenResult, error) {
	cfg := &clientpb.ImplantConfig{
		GOOS:             spec.OS,
		GOARCH:           spec.Arch,
		Format:           spec.Format,
		IsBeacon:         spec.IsBeacon,
		ObfuscateSymbols: spec.Obfuscate,
		Evasion:          spec.Evasion,
		Debug:            spec.Debug,
		TemplateName:     "sliver",
		HTTPC2ConfigName: "default",
		C2:               []*clientpb.ImplantC2{{Priority: 0, URL: spec.C2URL}},
	}
	switch spec.Format {
	case clientpb.OutputFormat_SHARED_LIB:
		cfg.IsSharedLib = true
	case clientpb.OutputFormat_SERVICE:
		cfg.IsService = true
	case clientpb.OutputFormat_SHELLCODE:
		cfg.IsShellcode = true
	}
	if spec.Reconnect > 0 {
		cfg.ReconnectInterval = spec.Reconnect * 1_000_000_000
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
		return GenResult{}, err
	}
	return GenResult{Name: resp.GetImplantName(), File: resp.GetFile()}, nil
}

func SaveBuild(dir string, file *commonpb.File) (string, error) {
	if file == nil {
		return "", fmt.Errorf("server returned no file")
	}
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, filepath.Base(file.GetName()))
	if err := os.WriteFile(path, file.GetData(), 0o600); err != nil {
		return "", err
	}
	return path, nil
}
