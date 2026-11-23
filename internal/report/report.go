// Package report defines the payload sent upstream by the collector.
package report

import "time"

// Sample is the minimal report body.
type Sample struct {
	Host      string    `json:"host"`
	CapturedAt time.Time `json:"captured_at"`
	UptimeSec int64     `json:"uptime_sec"`
	Tags      []string  `json:"tags,omitempty"`
}

// New builds a report for host.
func New(host string, uptimeSec int64) Sample {
	return Sample{
		Host:       host,
		CapturedAt: time.Now().UTC(),
		UptimeSec:  uptimeSec,
	}
}

// Sample returns a deterministic fixture used by --dry-run output.
func Sample(host string) Sample {
	return New(host, 0)
}
