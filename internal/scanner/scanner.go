// Package scanner runs the registered checks against a provider and assembles a
// report. Checks are independent and read-only, so they run concurrently with a
// bounded worker pool.
package scanner

import (
	"context"
	"sync"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	"github.com/amjad489/tiaki/internal/finding"
	"github.com/amjad489/tiaki/internal/report"
)

// maxConcurrency bounds simultaneous AWS API calls to stay well under service
// rate limits during a scan.
const maxConcurrency = 8

// Options controls a scan run.
type Options struct {
	// Only, when non-empty, restricts the scan to these check IDs.
	Only []string
	// GeneratedAt is an RFC3339 timestamp stamped onto the report. Supplied by
	// the caller so the scanner itself remains deterministic and testable.
	GeneratedAt string
	// Tool and Version identify the producer in the report.
	Tool    string
	Version string
}

// Run executes the selected checks against the provider and returns a report.
func Run(ctx context.Context, p *awsx.Provider, opts Options) report.Report {
	checks := selectChecks(opts.Only)

	sem := make(chan struct{}, maxConcurrency)
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		all []finding.Finding
	)
	for _, c := range checks {
		wg.Add(1)
		go func(c check.Check) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			fs := c.Run(ctx, p)
			mu.Lock()
			all = append(all, fs...)
			mu.Unlock()
		}(c)
	}
	wg.Wait()

	return report.Build(opts.Tool, opts.Version, p.AccountID, p.Region, opts.GeneratedAt, all)
}

// selectChecks returns the checks to run, honouring an optional allow-list.
func selectChecks(only []string) []check.Check {
	if len(only) == 0 {
		return check.All()
	}
	want := make(map[string]bool, len(only))
	for _, id := range only {
		want[id] = true
	}
	var out []check.Check
	for _, c := range check.All() {
		if want[c.ID()] {
			out = append(out, c)
		}
	}
	return out
}
