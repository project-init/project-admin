#!/usr/bin/env sh
# Usage: scripts/generate/web.sh
#
# Regenerates the templ code and stylesheet in frontend: formats the templ files, which fails on a syntax error and so
# leaves the previous output in place, removes the previous templ output, generates Go with the templ tool in go.mod,
# then builds assets/style/main.css with Tailwind from main.css.
set -eu

templates=frontend/templates

# templ fmt pipes embedded CSS and JS through prettier by default; cat leaves them as they are.
go tool templ fmt -prettier-command cat -log-level warn "$templates"
find "$templates" -name '*_templ.go' -delete
go tool templ generate -path "$templates" -log-level warn
tailwindcss --input frontend/main.css --output frontend/assets/style/main.css --minify
