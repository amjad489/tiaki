package report

import (
	"fmt"
	"html/template"
	"io"

	"github.com/amjad489/tiaki/internal/finding"
)

// WriteHTML renders a single self-contained HTML document (inline CSS, no
// external assets) suitable for emailing or attaching to an evidence pack.
func WriteHTML(w io.Writer, r Report) error {
	t, err := template.New("report").Funcs(template.FuncMap{
		"statusClass": func(s finding.Status) string {
			switch s {
			case finding.StatusPass:
				return "pass"
			case finding.StatusFail:
				return "fail"
			case finding.StatusWarn:
				return "warn"
			case finding.StatusError:
				return "error"
			default:
				return "info"
			}
		},
		"controlList": func(f finding.Finding) string {
			out := ""
			for i, c := range f.Controls {
				if i > 0 {
					out += ", "
				}
				out += string(c.Framework) + " " + c.ID
			}
			if out == "" {
				return "(none mapped)"
			}
			return out
		},
	}).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parsing HTML template: %w", err)
	}
	if err := t.Execute(w, r); err != nil {
		return fmt.Errorf("rendering HTML report: %w", err)
	}
	return nil
}

const htmlTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tiaki readiness assessment — {{.AccountID}}</title>
<style>
  :root { color-scheme: light dark;
    --bg:#f7f8fa; --card:#fff; --fg:#1a1d24; --muted:#5b6472; --border:#e2e6ec;
    --pass:#1a7f4b; --fail:#c02626; --warn:#b06a00; --error:#7a3fb0; --info:#0b6ea8; }
  @media (prefers-color-scheme: dark) {
    :root { --bg:#0f1218; --card:#171b22; --fg:#e6e9ef; --muted:#9aa4b2; --border:#262c36;
      --pass:#41c98a; --fail:#ff6b6b; --warn:#e0a54a; --error:#c08ae6; --info:#4fb6e8; } }
  * { box-sizing:border-box; }
  body { margin:0; background:var(--bg); color:var(--fg);
    font:15px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif; }
  .wrap { max-width:1000px; margin:0 auto; padding:32px 20px 64px; }
  header h1 { margin:0 0 4px; font-size:26px; letter-spacing:-.01em; }
  header .sub { color:var(--muted); margin:0 0 18px; }
  .meta { display:flex; flex-wrap:wrap; gap:8px 24px; color:var(--muted); font-size:13px; margin-bottom:20px; }
  .disclaimer { background:var(--card); border:1px solid var(--border); border-left:4px solid var(--warn);
    border-radius:8px; padding:14px 16px; font-size:13px; color:var(--muted); margin-bottom:24px; }
  .cards { display:grid; grid-template-columns:repeat(auto-fit,minmax(120px,1fr)); gap:12px; margin-bottom:28px; }
  .card { background:var(--card); border:1px solid var(--border); border-radius:10px; padding:14px 16px; }
  .card .n { font-size:26px; font-weight:700; }
  .card .l { font-size:12px; color:var(--muted); text-transform:uppercase; letter-spacing:.04em; }
  .finding { background:var(--card); border:1px solid var(--border); border-radius:10px;
    padding:16px 18px; margin-bottom:12px; border-left:4px solid var(--border); overflow-x:auto; }
  .finding.pass { border-left-color:var(--pass); }
  .finding.fail { border-left-color:var(--fail); }
  .finding.warn { border-left-color:var(--warn); }
  .finding.error { border-left-color:var(--error); }
  .finding.info { border-left-color:var(--info); }
  .fhead { display:flex; align-items:center; gap:10px; flex-wrap:wrap; }
  .badge { font-size:11px; font-weight:700; padding:2px 8px; border-radius:999px; text-transform:uppercase; letter-spacing:.03em; }
  .badge.pass{background:color-mix(in srgb,var(--pass) 18%,transparent);color:var(--pass);}
  .badge.fail{background:color-mix(in srgb,var(--fail) 18%,transparent);color:var(--fail);}
  .badge.warn{background:color-mix(in srgb,var(--warn) 18%,transparent);color:var(--warn);}
  .badge.error{background:color-mix(in srgb,var(--error) 18%,transparent);color:var(--error);}
  .badge.info{background:color-mix(in srgb,var(--info) 18%,transparent);color:var(--info);}
  .ftitle { font-weight:650; font-size:16px; }
  .sev { font-size:12px; color:var(--muted); }
  .finding dl { display:grid; grid-template-columns:110px 1fr; gap:4px 14px; margin:12px 0 0; font-size:14px; }
  .finding dt { color:var(--muted); font-size:12px; text-transform:uppercase; letter-spacing:.03em; padding-top:2px; }
  .finding dd { margin:0; }
  .finding code { background:color-mix(in srgb,var(--fg) 8%,transparent); padding:1px 5px; border-radius:4px; font-size:13px; }
  .lim { color:var(--muted); font-style:italic; }
  footer { color:var(--muted); font-size:12px; margin-top:32px; text-align:center; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <h1>Tiaki — AWS Readiness Assessment</h1>
    <p class="sub">Technical readiness for selected NZISM &amp; PSR information-security controls</p>
  </header>
  <div class="meta">
    <span><strong>Account:</strong> {{.AccountID}}</span>
    <span><strong>Region:</strong> {{.Region}}</span>
    <span><strong>Tool:</strong> {{.Tool}} {{.Version}}</span>
    <span><strong>Control catalog:</strong> {{.CatalogVersion}}</span>
    <span><strong>Generated:</strong> {{.GeneratedAt}}</span>
  </div>
  <div class="disclaimer">{{.Disclaimer}}</div>

  <div class="cards">
    <div class="card"><div class="n">{{.Summary.Passed}}</div><div class="l">Passed</div></div>
    <div class="card"><div class="n">{{.Summary.Failed}}</div><div class="l">Failed</div></div>
    <div class="card"><div class="n">{{.Summary.Warnings}}</div><div class="l">Warnings</div></div>
    <div class="card"><div class="n">{{.Summary.Errors}}</div><div class="l">Errors</div></div>
    <div class="card"><div class="n">{{.Summary.Critical}}</div><div class="l">Critical fails</div></div>
    <div class="card"><div class="n">{{.Summary.High}}</div><div class="l">High fails</div></div>
  </div>

  {{range .Findings}}
  <div class="finding {{statusClass .Status}}">
    <div class="fhead">
      <span class="badge {{statusClass .Status}}">{{.Status}}</span>
      <span class="ftitle">{{.Title}}</span>
      <span class="sev">· {{.Severity}} · {{.Category}}</span>
    </div>
    <dl>
      <dt>Check</dt><dd><code>{{.CheckID}}</code></dd>
      <dt>Resource</dt><dd><code>{{.Resource}}</code></dd>
      <dt>Evidence</dt><dd>{{.Evidence}}</dd>
      {{if .Remediation}}<dt>Remediation</dt><dd>{{.Remediation}}</dd>{{end}}
      <dt>Controls</dt><dd>{{controlList .}}</dd>
      <dt>Limitation</dt><dd class="lim">{{.Limitation}}</dd>
      {{if .FalsePositive}}<dt>False positive</dt><dd class="lim">{{.FalsePositive}}</dd>{{end}}
    </dl>
  </div>
  {{end}}

  <footer>
    Generated by Tiaki · Readiness assessment, not compliance certification ·
    Control mappings {{.CatalogVersion}}
  </footer>
</div>
</body>
</html>`
