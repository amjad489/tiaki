// Command tiaki is a read-only AWS technical readiness scanner for selected
// NZISM and PSR information-security controls.
//
// It never mutates AWS resources, never stores credentials (it uses the
// standard AWS credential chain), and produces a readiness assessment — not a
// compliance certification.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/amjad489/tiaki/internal/awsx"
	"github.com/amjad489/tiaki/internal/check"
	_ "github.com/amjad489/tiaki/internal/checks" // register all checks
	"github.com/amjad489/tiaki/internal/controls"
	"github.com/amjad489/tiaki/internal/report"
	"github.com/amjad489/tiaki/internal/scanner"
	"github.com/spf13/cobra"
)

// Build metadata, overridable via -ldflags at release time.
var (
	version = "dev"
	commit  = "none"
)

const toolName = "tiaki"

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "tiaki",
		Short: "Read-only AWS readiness scanner for selected NZISM/PSR controls",
		Long: "Tiaki performs an AUTOMATED TECHNICAL READINESS ASSESSMENT of an AWS account against a\n" +
			"selected set of NZISM and PSR information-security controls. It is read-only and stores no\n" +
			"credentials. Its output is a readiness assessment, NOT a compliance certification.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(scanCmd(), controlsCmd(), versionCmd())
	return root
}

func scanCmd() *cobra.Command {
	var (
		profile string
		region  string
		format  string
		output  string
		only    []string
		failOn  string
	)
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan an AWS account and produce a readiness report",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Minute)
			defer cancel()

			p, err := awsx.NewProvider(ctx, awsx.Options{Profile: profile, Region: region})
			if err != nil {
				return err
			}

			rep := scanner.Run(ctx, p, scanner.Options{
				Only:        only,
				GeneratedAt: time.Now().UTC().Format(time.RFC3339),
				Tool:        toolName,
				Version:     version,
			})

			var w io.Writer = os.Stdout
			var out *os.File
			if output != "" {
				out, err = os.Create(output)
				if err != nil {
					return fmt.Errorf("creating output file: %w", err)
				}
				w = out
			}

			switch strings.ToLower(format) {
			case "json":
				err = report.WriteJSON(w, rep)
			case "html":
				err = report.WriteHTML(w, rep)
			case "terminal", "text", "":
				report.WriteTerminal(w, rep)
			default:
				err = fmt.Errorf("unknown format %q (want json, html, or terminal)", format)
			}
			if err != nil {
				return err
			}

			// Close the output file explicitly (a deferred close would be
			// skipped by the os.Exit below) so any flush error is surfaced.
			if out != nil {
				if cerr := out.Close(); cerr != nil {
					return fmt.Errorf("closing output file: %w", cerr)
				}
			}

			os.Exit(exitCode(rep, failOn))
			return nil
		},
	}
	cmd.Flags().StringVar(&profile, "profile", "", "AWS shared-config profile (default: standard credential chain)")
	cmd.Flags().StringVar(&region, "region", "", "AWS region to target (default: from environment/config)")
	cmd.Flags().StringVarP(&format, "format", "f", "terminal", "output format: terminal, json, or html")
	cmd.Flags().StringVarP(&output, "output", "o", "", "write report to a file instead of stdout")
	cmd.Flags().StringSliceVar(&only, "only", nil, "run only these check IDs (comma-separated)")
	cmd.Flags().StringVar(&failOn, "fail-on", "fail", "non-zero exit when: none, error, or fail")
	return cmd
}

// exitCode maps the report and the --fail-on policy to a process exit code.
func exitCode(r report.Report, failOn string) int {
	switch strings.ToLower(failOn) {
	case "none":
		return 0
	case "error":
		if r.Summary.Failed > 0 || r.Summary.Errors > 0 {
			return r.ExitCode()
		}
		return 0
	default: // "fail"
		if r.Summary.Failed > 0 {
			return 2
		}
		return 0
	}
}

func controlsCmd() *cobra.Command {
	var validate bool
	cmd := &cobra.Command{
		Use:   "controls",
		Short: "List the versioned NZISM/PSR control catalog (or validate check mappings)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if validate {
				var problems int
				for _, c := range check.All() {
					if missing := controls.Validate(c.ControlIDs()...); len(missing) > 0 {
						problems++
						fmt.Printf("check %-32s references unknown control(s): %s\n", c.ID(), strings.Join(missing, ", "))
					}
				}
				if problems > 0 {
					return fmt.Errorf("%d check(s) reference unknown controls", problems)
				}
				fmt.Println("OK — every check maps only to controls present in catalog", controls.CatalogVersion)
				return nil
			}
			fmt.Printf("Control catalog %s\n\n", controls.CatalogVersion)
			for _, c := range controls.All() {
				fmt.Printf("%-16s [%s] %s\n                 %s\n                 %s\n\n",
					c.ID, c.Framework, c.Title, c.Section, c.URL)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&validate, "validate", false, "verify every registered check maps only to known controls")
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version, commit, and control-catalog version",
		Run: func(*cobra.Command, []string) {
			fmt.Printf("tiaki %s (commit %s)\ncontrol catalog: %s\n", version, commit, controls.CatalogVersion)
		},
	}
}
