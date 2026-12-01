#!/usr/bin/env bash

# Fails when gofmt would rewrite a Go file the gate is responsible for.
#
# `gofmt -l` only prints the files it would change and always exits 0, so a
# gate that merely runs it passes unformatted code. The file set is what Git
# tracks plus new files that are not ignored: local scratch under ignored
# directories such as .tmp/ is never part of a commit and must not fail the
# gate, while a new file that has not been added yet still has to be clean.

set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

files=()
while IFS= read -r -d '' file; do
  # A tracked file deleted in the work tree is still listed by --cached.
  if [[ -f "$file" ]]; then
    files+=("$file")
  fi
done < <(git ls-files -z --cached --others --exclude-standard -- '*.go')

if (( ${#files[@]} == 0 )); then
  printf 'gofmt: no Go files\n'
  exit 0
fi

unformatted="$(gofmt -l -- "${files[@]}")"
if [[ -n "$unformatted" ]]; then
  printf 'gofmt: run gofmt -w on these files:\n%s\n' "$unformatted" >&2
  exit 1
fi
printf 'gofmt: clean (%d files)\n' "${#files[@]}"
