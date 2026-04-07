package cmd

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
	"github.com/spf13/cobra"
)

var servePort string

const serveTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Deskribe · {{ .Service }}</title>
  <script src="https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js"></script>
  <style>
    *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #0a0a0a; color: #e5e5e5; }
    .container { max-width: 960px; margin: 0 auto; padding: 2rem; }
    h1 { font-size: 2rem; margin-bottom: .25rem; }
    .meta { color: #737373; font-size: .875rem; margin-bottom: 2rem; }
    .section { margin-bottom: 2rem; background: rgba(23,23,23,.6); border: 1px solid #262626; border-radius: 1rem; overflow: hidden; }
    .section-header { padding: 1.25rem 1.5rem; border-bottom: 1px solid #262626; font-weight: 600; font-size: 1.125rem; }
    .section-body { padding: 1.5rem; }
    table { width: 100%; border-collapse: collapse; font-size: .875rem; }
    th { text-align: left; color: #737373; font-size: .6875rem; text-transform: uppercase; letter-spacing: .1em; padding: .75rem 1rem; border-bottom: 1px solid #262626; }
    td { padding: .75rem 1rem; border-bottom: 1px solid rgba(38,38,38,.5); }
    .method { font-family: monospace; font-weight: 700; font-size: .75rem; padding: .25rem .5rem; border-radius: .25rem; }
    .GET { background: rgba(34,197,94,.1); color: #4ade80; }
    .POST { background: rgba(59,130,246,.1); color: #60a5fa; }
    .PUT { background: rgba(234,179,8,.1); color: #facc15; }
    .DELETE { background: rgba(239,68,68,.1); color: #f87171; }
    .PATCH { background: rgba(168,85,247,.1); color: #c084fc; }
    .path { font-family: monospace; color: #d4d4d4; }
    .mermaid { text-align: center; padding: 1rem; }
    .badge { display: inline-block; font-size: .6875rem; padding: .25rem .75rem; border-radius: 9999px; font-weight: 600; margin-left: .5rem; }
    .badge-blue { background: rgba(59,130,246,.1); color: #60a5fa; border: 1px solid rgba(59,130,246,.2); }
    .badge-emerald { background: rgba(16,185,129,.1); color: #34d399; border: 1px solid rgba(16,185,129,.2); }
  </style>
</head>
<body>
  <div class="container">
    <h1>{{ .Service }}</h1>
    <p class="meta">
      Version: <code>{{ .ShortVersion }}</code>
      <span class="badge badge-blue">{{ .RouteCount }} routes</span>
      <span class="badge badge-emerald">{{ .TableCount }} tables</span>
    </p>

    <div class="section">
      <div class="section-header">API Routes</div>
      <div class="section-body" style="padding:0">
        <table>
          <thead><tr><th>Method</th><th>Path</th></tr></thead>
          <tbody>
            {{ range .Routes }}
            <tr>
              <td><span class="method {{ .Method }}">{{ .Method }}</span></td>
              <td class="path">{{ .Path }}</td>
            </tr>
            {{ end }}
            {{ if not .Routes }}
            <tr><td colspan="2" style="text-align:center;color:#525252;padding:2rem">No routes found</td></tr>
            {{ end }}
          </tbody>
        </table>
      </div>
    </div>

    <div class="section">
      <div class="section-header">Database Schema</div>
      <div class="section-body">
        <div class="mermaid">{{ .MermaidDiagram }}</div>
      </div>
    </div>
  </div>
  <script>mermaid.initialize({ startOnLoad: true, theme: 'dark' });</script>
</body>
</html>`

type serveData struct {
	Service        string
	ShortVersion   string
	RouteCount     int
	TableCount     int
	Routes         []spec.RouteSpec
	MermaidDiagram template.HTML
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve a local documentation portal",
	Long:  `Starts a local documentation server rendering deskribe.json with API routes and Mermaid ER diagrams.`,
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile("deskribe.json")
		if err != nil {
			fmt.Printf("✗ No deskribe.json found. Run 'deskribe generate' first.\n")
			return
		}

		var dSpec spec.DeskribeSpec
		if err := json.Unmarshal(data, &dSpec); err != nil {
			fmt.Printf("✗ Invalid deskribe.json: %v\n", err)
			return
		}

		// Build mermaid ER diagram
		mermaid := "erDiagram\n"
		for _, r := range dSpec.Database.Relations {
			mermaid += fmt.Sprintf("    %s }o--|| %s : \"%s\"\n", r.From, r.To, r.Type)
		}
		for _, t := range dSpec.Database.Tables {
			mermaid += fmt.Sprintf("    %s {\n", t.Name)
			for _, f := range t.Fields {
				mermaid += fmt.Sprintf("        %s %s\n", f.Type, f.Name)
			}
			mermaid += "    }\n"
		}
		if len(dSpec.Database.Tables) == 0 && len(dSpec.Database.Relations) == 0 {
			mermaid = "erDiagram\n    System { string status }"
		}

		shortVer := dSpec.Version
		if len(shortVer) > 7 {
			shortVer = shortVer[:7]
		}

		viewData := serveData{
			Service:        dSpec.Service,
			ShortVersion:   shortVer,
			RouteCount:     len(dSpec.API.Routes),
			TableCount:     len(dSpec.Database.Tables),
			Routes:         dSpec.API.Routes,
			MermaidDiagram: template.HTML(mermaid),
		}

		tmpl, err := template.New("serve").Parse(serveTmpl)
		if err != nil {
			fmt.Printf("✗ Template error: %v\n", err)
			return
		}

		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			tmpl.Execute(w, viewData)
		})

		addr := ":" + servePort
		fmt.Printf("🚀 Deskribe local portal running at http://localhost%s\n", addr)
		fmt.Println("   Press Ctrl+C to stop.")
		if err := http.ListenAndServe(addr, nil); err != nil {
			fmt.Printf("✗ Server error: %v\n", err)
		}
	},
}

func init() {
	serveCmd.Flags().StringVarP(&servePort, "port", "p", "4040", "Port to serve on")
	rootCmd.AddCommand(serveCmd)
}
