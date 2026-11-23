// Package config loads the relay/beacon settings for the agent.
//
// The loader is intentionally dependency-free: it understands the small subset
// of YAML used by config/endpoints.yaml (key/value pairs, lists, two-space
// nesting) and nothing else. No networking lives in this package.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Endpoint is a relay the agent may report to.
type Endpoint struct {
	Host      string
	Port      int
	Transport string
}

// Beacon holds scheduling parameters for reporting.
type Beacon struct {
	IntervalSeconds int
	Jitter          float64
}

// Staging describes where staged artefacts are referenced from.
type Staging struct {
	BaseURL        string
	Manifest       string
	VerifyChecksum bool
}

// Config is the resolved agent configuration.
type Config struct {
	AgentID    string
	Primary    Endpoint
	Fallbacks  []string
	Beacon     Beacon
	Staging    Staging
	SourcePath string
}

// Load reads path and returns the parsed configuration.
func Load(path string) (Config, error) {
	handle, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer handle.Close()

	cfg := Config{SourcePath: path}
	scanner := bufio.NewScanner(handle)
	section := ""
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasSuffix(trimmed, ":") && !strings.HasPrefix(line, " ") {
			section = strings.TrimSuffix(trimmed, ":")
			continue
		}
		if strings.HasPrefix(trimmed, "- ") {
			cfg.Fallbacks = append(cfg.Fallbacks, strings.TrimSpace(trimmed[2:]))
			continue
		}
		parts := strings.SplitN(trimmed, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		switch section + "." + key {
		case ".agent_id":
			cfg.AgentID = value
		case "primary_relay.host":
			cfg.Primary.Host = value
		case "primary_relay.port":
			cfg.Primary.Port, _ = strconv.Atoi(value)
		case "primary_relay.transport":
			cfg.Primary.Transport = value
		case "beacon.interval_seconds":
			cfg.Beacon.IntervalSeconds, _ = strconv.Atoi(value)
		case "beacon.jitter":
			cfg.Beacon.Jitter, _ = strconv.ParseFloat(value, 64)
		case "staging.base_url":
			cfg.Staging.BaseURL = value
		case "staging.manifest":
			cfg.Staging.Manifest = value
		case "staging.verify_checksum":
			cfg.Staging.VerifyChecksum = value == "true"
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return cfg, nil
}
