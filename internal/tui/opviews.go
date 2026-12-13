package tui

import (
	"fmt"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/protobuf/proto"
)

// renderPs formats a process listing. Owner and arch are shown when present so
// the operator can spot high-value targets (SYSTEM, injected arch, etc).
func renderPs(res *sliverpb.Ps) string {
	procs := res.GetProcesses()
	if len(procs) == 0 {
		return styleDim.Render("(no processes)")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s  %s  %s\n",
		styleFormLabel.Render(fmt.Sprintf("%-7s", "PID")),
		styleFormLabel.Render(fmt.Sprintf("%-7s", "PPID")),
		styleFormLabel.Render(fmt.Sprintf("%-20s", "OWNER")),
		styleFormLabel.Render("EXE"))
	for _, p := range procs {
		fmt.Fprintf(&b, "%-7d %-7d  %-20s  %s\n",
			p.GetPid(), p.GetPpid(), trunc(p.GetOwner(), 20), p.GetExecutable())
	}
	return b.String()
}

// renderIfconfig lists interfaces with their addresses, skipping the noise of
// down interfaces that carry no IPs.
func renderIfconfig(res *sliverpb.Ifconfig) string {
	ifaces := res.GetNetInterfaces()
	if len(ifaces) == 0 {
		return styleDim.Render("(no interfaces)")
	}
	var b strings.Builder
	for _, ni := range ifaces {
		mac := ni.GetMAC()
		head := styleGood.Render(ni.GetName())
		if mac != "" {
			head += styleDim.Render("  "+mac)
		}
		b.WriteString(head + "\n")
		for _, ip := range ni.GetIPAddresses() {
			fmt.Fprintf(&b, "    %s\n", ip)
		}
	}
	return b.String()
}

// renderNetstat renders the socket table, pairing each connection with the
// owning process when the implant reported one.
func renderNetstat(res *sliverpb.Netstat) string {
	entries := res.GetEntries()
	if len(entries) == 0 {
		return styleDim.Render("(no connections)")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s  %s  %s\n",
		styleFormLabel.Render(fmt.Sprintf("%-6s", "PROTO")),
		styleFormLabel.Render(fmt.Sprintf("%-24s", "LOCAL")),
		styleFormLabel.Render(fmt.Sprintf("%-24s", "REMOTE")),
		styleFormLabel.Render("STATE/PROC"))
	for _, e := range entries {
		proc := ""
		if p := e.GetProcess(); p != nil && p.GetExecutable() != "" {
			proc = fmt.Sprintf("%s/%d", p.GetExecutable(), p.GetPid())
		}
		fmt.Fprintf(&b, "%-6s %-24s  %-24s  %s %s\n",
			e.GetProtocol(), sockAddr(e.GetLocalAddr()), sockAddr(e.GetRemoteAddr()),
			e.GetSkState(), styleDim.Render(proc))
	}
	return b.String()
}

func sockAddr(a *sliverpb.SockTabEntry_SockAddr) string {
	if a == nil {
		return "-"
	}
	return fmt.Sprintf("%s:%d", a.GetIp(), a.GetPort())
}

// renderTaskContent decodes a completed beacon task's Response blob. Sliver
// sets the task Description to the RPC method name, so we dispatch on it,
// unmarshal into the matching sliverpb type and reuse the session renderers.
func renderTaskContent(task *clientpb.BeaconTask) string {
	resp := task.GetResponse()
	head := fmt.Sprintf("%s  %s\n\n", styleFormLabel.Render(task.GetDescription()), styleDim.Render(task.GetState()))
	if len(resp) == 0 {
		return head + styleDim.Render("(no response body)")
	}
	switch strings.ToLower(task.GetDescription()) {
	case "execute":
		var m sliverpb.Execute
		if proto.Unmarshal(resp, &m) == nil {
			out := string(m.GetStdout())
			if len(m.GetStderr()) > 0 {
				out += "\n[stderr]\n" + string(m.GetStderr())
			}
			if out == "" {
				out = styleDim.Render(fmt.Sprintf("(no output, exit status %d)", m.GetStatus()))
			}
			return head + out
		}
	case "ls":
		var m sliverpb.Ls
		if proto.Unmarshal(resp, &m) == nil {
			return head + newLsView(&m).render()
		}
	case "ps":
		var m sliverpb.Ps
		if proto.Unmarshal(resp, &m) == nil {
			return head + renderPs(&m)
		}
	case "ifconfig":
		var m sliverpb.Ifconfig
		if proto.Unmarshal(resp, &m) == nil {
			return head + renderIfconfig(&m)
		}
	case "netstat":
		var m sliverpb.Netstat
		if proto.Unmarshal(resp, &m) == nil {
			return head + renderNetstat(&m)
		}
	case "pwd", "cd":
		var m sliverpb.Pwd
		if proto.Unmarshal(resp, &m) == nil {
			return head + styleFormLabel.Render(m.GetPath())
		}
	}
	return head + styleDim.Render(fmt.Sprintf("(%d bytes, no decoder for %q)", len(resp), task.GetDescription()))
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n-1] + "…"
	}
	return s
}
