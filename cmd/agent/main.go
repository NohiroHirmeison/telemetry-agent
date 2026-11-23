// Command agent is the telemetry-agent entry point.
//
// This snapshot only resolves and prints configuration. The transport layer is
// not implemented: there is no net/http, net, or os/exec import anywhere in
// this repository.
package main

import (
	"flag"
	"fmt"
	"os"

	"telemetry-agent/internal/config"
	"telemetry-agent/internal/report"
)

func main() {
	configPath := flag.String("config", "config/endpoints.yaml", "path to relay configuration")
	dryRun := flag.Bool("dry-run", false, "print the resolved configuration and exit")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "agent: %v\n", err)
		os.Exit(1)
	}

	if !*dryRun {
		fmt.Fprintln(os.Stderr, "agent: collection loop is not implemented in this snapshot")
		os.Exit(2)
	}

	fmt.Printf("agent_id            %s\n", cfg.AgentID)
	fmt.Printf("primary relay       %s:%d (%s)\n", cfg.Primary.Host, cfg.Primary.Port, cfg.Primary.Transport)
	fmt.Printf("fallback relays     %d configured\n", len(cfg.Fallbacks))
	fmt.Printf("beacon interval     %ds\n", cfg.Beacon.IntervalSeconds)
	fmt.Printf("staging base        %s\n", cfg.Staging.BaseURL)
	fmt.Printf("verify checksum     %t\n", cfg.Staging.VerifyChecksum)
	fmt.Printf("report sample       %+v\n", report.Sample("pilot-01"))
}
