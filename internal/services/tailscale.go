package services

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
)

type TailscaleStatus struct {
	Installed    bool
	Running      bool
	TailscaleIPs []string
	MagicDNSName string
}

func GetStatus(ctx context.Context) TailscaleStatus {
	path, err := exec.LookPath("tailscale")
	if err != nil {
		return TailscaleStatus{}
	}

	output, err := exec.CommandContext(ctx, path, "status", "--json").Output()
	if err != nil {
		return TailscaleStatus{Installed: true}
	}

	var response struct {
		BackendState string `json:"BackendState"`
		Self         struct {
			TailscaleIPs []string `json:"TailscaleIPs"`
			DNSName      string   `json:"DNSName"`
		} `json:"Self"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return TailscaleStatus{Installed: true}
	}

	return TailscaleStatus{
		Installed:    true,
		Running:      response.BackendState == "Running",
		TailscaleIPs: response.Self.TailscaleIPs,
		MagicDNSName: strings.TrimSuffix(strings.TrimSpace(response.Self.DNSName), "."),
	}
}
