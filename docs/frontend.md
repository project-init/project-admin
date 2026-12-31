# Web UI Conventions

Pages are HTML rendered on the server:

- Go owns routing, request handling, and application behavior.
- `templ` owns HTML structure and generates checked-in Go components.
- Tailwind owns presentation and generates the checked-in stylesheet.
- htmx adds small, server-driven interactions without a client-side application framework.

## Layout

```text
frontend/
  main.css                 Tailwind entrypoint
  assets/                  Served at /assets/
    style/main.css         Generated stylesheet; do not edit
    vendor/                Checked-in browser dependencies
  templates/
    layout.templ           Shared document shell
    pages/*.templ          Full pages
    **/*_templ.go          Generated output; do not edit
internal/api/
  router.go                Routes and shared middleware
  pages/*.go               HTTP handlers that render pages
```

The API reads `frontend/assets` relative to its working directory, so run it from the repository root. The Docker image
copies that directory alongside the binary.

## Adding a Page

1. Add `frontend/templates/pages/<page>.templ`, rendered inside `templates.Layout`.
2. Add a handler in `internal/api/pages/<page>.go` and its route in `internal/api/router.go`.
3. Run `mise generate` and commit the generated files.
4. Add the route to `internal/api/router_integration_test.go` and run `mise test`.
