package report

import (
	"fmt"
	"io"
	"os"

	"github.com/amjad489/tiaki/internal/finding"
)

// ANSI colour helpers. Colour is disabled when output is not a terminal or when
// NO_COLOR is set (https://no-color.org).
var useColor = os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)

func colorize(code, s string) string {
	if !useColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func statusBadge(st finding.Status) string {
	switch st {
	case finding.StatusPass:
		return colorize("32", "PASS ")
	case finding.StatusFail:
		return colorize("31", "FAIL ")
	case finding.StatusWarn:
		return colorize("33", "WARN ")
	case finding.StatusError:
		return colorize("35", "ERROR")
	default:
		return colorize("36", "INFO ")
	}
}

// WriteTerminal renders a human-friendly summary and per-finding detail.
func WriteTerminal(w io.Writer, r Report) {
	fmt.Fprintf(w, "\n%s %s\n", colorize("1;36", "Tiaki"), r.Tool)
	fmt.Fprintf(w, "%s\n", colorize("2", "AWS technical readiness assessment — NZISM/PSR selected controls"))
	fmt.Fprintf(w, "Account: %s   Region: %s   Catalog: %s\n", r.AccountID, r.Region, r.CatalogVersion)
	fmt.Fprintf(w, "Generated: %s\n\n", r.GeneratedAt)

	s := r.Summary
	fmt.Fprintf(w, "%s  %s  %s  %s  %s\n",
		colorize("32", fmt.Sprintf("%d passed", s.Passed)),
		colorize("31", fmt.Sprintf("%d failed", s.Failed)),
		colorize("33", fmt.Sprintf("%d warn", s.Warnings)),
		colorize("35", fmt.Sprintf("%d error", s.Errors)),
		colorize("36", fmt.Sprintf("%d info", s.Info)),
	)
	if s.Failed > 0 {
		fmt.Fprintf(w, "Failures by severity: %s %s %s %s\n",
			colorize("31", fmt.Sprintf("crit %d", s.Critical)),
			colorize("31", fmt.Sprintf("high %d", s.High)),
			colorize("33", fmt.Sprintf("med %d", s.Medium)),
			colorize("33", fmt.Sprintf("low %d", s.Low)),
		)
	}
	fmt.Fprintln(w)

	for _, f := range r.Findings {
		fmt.Fprintf(w, "%s [%s] %s\n", statusBadge(f.Status), f.Severity, colorize("1", f.Title))
		fmt.Fprintf(w, "      check:      %s   (%s)\n", f.CheckID, f.Category)
		fmt.Fprintf(w, "      resource:   %s\n", f.Resource)
		fmt.Fprintf(w, "      evidence:   %s\n", f.Evidence)
		if f.Status == finding.StatusFail || f.Status == finding.StatusError {
			fmt.Fprintf(w, "      remediate:  %s\n", f.Remediation)
		}
		fmt.Fprintf(w, "      controls:   %s\n", controlList(f))
		fmt.Fprintf(w, "      limitation: %s\n", colorize("2", f.Limitation))
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, colorize("2", wrap(r.Disclaimer, 100)))
}

func controlList(f finding.Finding) string {
	if len(f.Controls) == 0 {
		return "(none mapped)"
	}
	out := ""
	for i, c := range f.Controls {
		if i > 0 {
			out += ", "
		}
		out += string(c.Framework) + " " + c.ID
	}
	return out
}
