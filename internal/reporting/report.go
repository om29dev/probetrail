package reporting

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/om29dev/probetrail/pkg/api"
)

// Format renders a LifecycleTrace and DiagnosisReport in json, md, html, or dot format.
func Format(trace api.LifecycleTrace, report api.DiagnosisReport, format string) (string, error) {
	switch strings.ToLower(format) {
	case "json":
		b, err := json.MarshalIndent(struct {
			Trace  api.LifecycleTrace  `json:"trace"`
			Report api.DiagnosisReport `json:"report"`
		}{Trace: trace, Report: report}, "", "  ")
		return string(b), err
	case "md", "markdown":
		return renderMarkdown(trace, report), nil
	case "html":
		return renderHTML(trace, report), nil
	case "dot":
		return renderDOT(trace), nil
	default:
		return "", fmt.Errorf("unsupported report format %q (supported: json, md, html, dot)", format)
	}
}

func renderMarkdown(trace api.LifecycleTrace, report api.DiagnosisReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ProbeTrail Diagnostic Report: %s\n\n", trace.Device.ID)
	fmt.Fprintf(&b, "**Observed Problem:** %s\n\n", report.ObservedProblem)
	b.WriteString("## Lifecycle Stages\n\n")
	for _, n := range trace.Nodes {
		fmt.Fprintf(&b, "- **%s**: `%s`\n", n.Stage, n.Status)
	}
	if len(report.Evidence) > 0 {
		b.WriteString("\n## Evidence\n\n")
		for _, ev := range report.Evidence {
			fmt.Fprintf(&b, "- `[%s]` (%s): %s\n", ev.Confidence, ev.Stage, ev.Description)
		}
	}
	return b.String()
}

func renderHTML(trace api.LifecycleTrace, report api.DiagnosisReport) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>ProbeTrail Report</title></head><body>\n")
	fmt.Fprintf(&b, "<h1>ProbeTrail Report: %s</h1>\n", html.EscapeString(trace.Device.ID))
	fmt.Fprintf(&b, "<p><strong>Observed Problem:</strong> %s</p>\n", html.EscapeString(report.ObservedProblem))
	b.WriteString("<ul>\n")
	for _, n := range trace.Nodes {
		fmt.Fprintf(&b, "<li><strong>%s</strong>: %s</li>\n", html.EscapeString(string(n.Stage)), html.EscapeString(string(n.Status)))
	}
	b.WriteString("</ul></body></html>\n")
	return b.String()
}

func renderDOT(trace api.LifecycleTrace) string {
	var b strings.Builder
	b.WriteString("digraph lifecycle {\n  rankdir=TB;\n")
	for i, n := range trace.Nodes {
		fmt.Fprintf(&b, "  %s [label=\"%s (%s)\"];\n", n.Stage, n.Stage, n.Status)
		if i > 0 {
			fmt.Fprintf(&b, "  %s -> %s;\n", trace.Nodes[i-1].Stage, n.Stage)
		}
	}
	b.WriteString("}\n")
	return b.String()
}
