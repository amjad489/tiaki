// Package check defines the Check contract every control test implements, plus
// a registry so checks self-register via package init. Adding a new check is a
// single new file that calls Register — no central list to edit.
package check

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/finding"
)

// Check evaluates one control expectation against an account and returns zero
// or more findings. A check must be read-only and must never panic on partial
// data; if it cannot complete it should return findings with StatusError rather
// than an error, so that a single missing permission does not abort the scan.
type Check interface {
	// ID is a stable, kebab-case identifier, e.g. "iam-root-mfa".
	ID() string
	// Title is a short human-readable name.
	Title() string
	// Category groups related checks in reports.
	Category() string
	// ControlIDs lists the NZISM/PSR control IDs this check maps to.
	ControlIDs() []string
	// Run performs the check against the provider.
	Run(ctx context.Context, p *awsx.Provider) []finding.Finding
}

var (
	mu       sync.RWMutex
	registry = map[string]Check{}
)

// Register adds a check to the global registry. It panics on duplicate IDs,
// which can only happen through a programming error and should fail the build's
// tests immediately.
func Register(c Check) {
	mu.Lock()
	defer mu.Unlock()
	if _, exists := registry[c.ID()]; exists {
		panic(fmt.Sprintf("tiaki: duplicate check ID %q", c.ID()))
	}
	registry[c.ID()] = c
}

// All returns every registered check, sorted by ID for deterministic runs.
func All() []Check {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Check, 0, len(registry))
	for _, c := range registry {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}

// Get returns a single check by ID.
func Get(id string) (Check, bool) {
	mu.RLock()
	defer mu.RUnlock()
	c, ok := registry[id]
	return c, ok
}
