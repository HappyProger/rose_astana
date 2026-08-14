package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
)

// swaggerSpecPath is where `make docs` writes the generated OpenAPI document.
const swaggerSpecPath = "docs/swagger.json"

// mountSwagger serves the generated OpenAPI spec and a viewer for it.
//
// The spec is read from disk rather than imported as a generated Go package.
// That keeps `go build` working on a fresh checkout where the docs have not
// been generated yet — a build must not depend on a code generator having
// been run — and lets the spec be regenerated without recompiling.
func mountSwagger(r chi.Router, deps Deps) {
	if !deps.Config.App.SwaggerEnabled {
		return
	}

	specPath, err := filepath.Abs(swaggerSpecPath)
	if err != nil {
		return
	}

	r.Route("/swagger", func(r chi.Router) {
		r.Get("/doc.json", func(w http.ResponseWriter, r *http.Request) {
			spec, err := os.ReadFile(specPath)
			if err != nil {
				// Not an error worth failing startup over: the API works
				// fine without docs, and the message says how to get them.
				http.Error(w,
					`{"error":{"code":"not_found","message":"API spec has not been generated; run: make docs"}}`,
					http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(spec)
		})

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(swaggerUIPage))
		})
	})
}

// swaggerUIPage is a minimal viewer. The assets come from a CDN because this
// page is a development aid that is disabled in production by default, so
// vendoring several megabytes of UI into the repository would not pay off.
const swaggerUIPage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Gulder.kz API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: "/swagger/doc.json",
        dom_id: "#swagger-ui",
        persistAuthorization: true,
      });
    };
  </script>
</body>
</html>`
