#!/usr/bin/env bash
set -euo pipefail

# Check direct imports, including test packages, against the layer rules in AGENTS.md.
go list -f '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./internal/... |
  awk -v prefix="$(go list -m)/internal/" '
    function layer(path) {
      if (index(path, prefix) != 1) return ""
      path = substr(path, length(prefix) + 1)
      sub(/\/.*/, "", path)
      return path
    }
    {
      from = layer($1)
      for (i = 2; i <= NF; i++) {
        to = layer($i)
        if (!to || from == to) continue
        if (from == "cli" && to == "app") continue
        if (from == "app" && to == "domain") continue
        if (from == "infra" && (to == "app" || to == "domain")) continue
        print $1 " must not import " $i > "/dev/stderr"
        failed = 1
      }
    }
    END { exit failed }
  '
