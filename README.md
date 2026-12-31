# Project Admin

A small server-rendered admin site that deploys to AWS: Go and [chi](https://github.com/go-chi/chi) serve
[templ](https://templ.guide) pages styled with [Tailwind](https://tailwindcss.com), with [htmx](https://htmx.org) for
interactions. For now it has one placeholder home page.

## Quick Start

1. [Install mise](https://mise.jdx.dev/getting-started.html)
2. `mise install`
3. `mise dev:up`, then open <http://localhost:9001>

## Common Tasks

| Task            | What it does                                                     |
| --------------- | ---------------------------------------------------------------- |
| `mise dev:up`   | Run the API with hot reload                                      |
| `mise generate` | Regenerate the templ code and stylesheet                         |
| `mise check`    | Generate, format, and lint                                       |
| `mise test`     | Run unit tests, then integration tests against a locally run API |
| `mise bake`     | Build the Docker image                                           |
| `mise tasks`    | List every task                                                  |

## Deploying

The AWS account IDs and state buckets in this repository are placeholders. Before deploying, replace `123456789012` in
`terraform/modules/main/locals.tf`, `.github/workflows/`, and `.config/mise/conf.d/env.toml`, and the bucket names in
`terraform/environments/*/backend.tf`. Pushing a `v*.*.*` tag then builds the image, creates the release, and deploys it
to staging.

## Useful Docs

- [Web UI Conventions](./docs/frontend.md)
- [Code of Conduct](./CODE_OF_CONDUCT.md)
- [Contribution Guide](./CONTRIBUTING.md)
