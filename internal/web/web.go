package web

import (
	"encoding/json"
	"html/template"
	"net/http"

	"homelab-status/internal/checker"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Homelab status</title>
<style>
  body { font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
         margin: 0; padding: 2rem 1.5rem; background: #11131a; color: #d8dee9; }
  h1 { font-size: 1.1rem; font-weight: 600; margin: 0 0 1.25rem; letter-spacing: .02em; }
  .summary { margin-bottom: 1.25rem; color: #8892a6; font-size: .85rem; }
  table { border-collapse: collapse; width: 100%; max-width: 46rem; }
  th, td { text-align: left; padding: .45rem .6rem; border-bottom: 1px solid #262b36;
           font-size: .85rem; }
  th { color: #8892a6; font-weight: 500; }
  td.name { color: #d8dee9; }
  .up { color: #a3be8c; }
  .down { color: #bf616a; }
  .code { color: #b48ead; }
  .lat { color: #4c566a; text-align: right; }
  a { color: #88c0d0; text-decoration: none; }
  a:hover { text-decoration: underline; }
</style>
</head>
<body>
<h1>Homelab status</h1>
<div class="summary">{{.Up}} up, {{.Down}} down</div>
<table>
<tr><th>service</th><th>state</th><th>code</th><th class="lat">latency</th></tr>
{{range .Results}}
<tr>
  <td class="name">{{.Name}}</td>
  <td class="{{if .OK}}up{{else}}down{{end}}">{{if .OK}}up{{else}}down{{end}}</td>
  <td class="code">{{if .Code}}{{.Code}}{{else}}-{{end}}</td>
  <td class="lat">{{.LatencyMS}}ms</td>
</tr>
{{end}}
</table>
</body>
</html>
`))

type pageData struct {
	Results []checker.Result
	Up      int
	Down    int
}

// Handler serves the HTML dashboard at / and JSON at /status.json.
func Handler(c *checker.Checker, targets []checker.Target, timeoutSeconds int) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/status.json", func(w http.ResponseWriter, r *http.Request) {
		results := c.CheckAll(r.Context(), targets)
		up, down := checker.Summary(results)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"up": up, "down": down, "results": results,
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		results := c.CheckAll(r.Context(), targets)
		up, down := checker.Summary(results)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page.Execute(w, pageData{Results: results, Up: up, Down: down})
	})

	return mux
}
