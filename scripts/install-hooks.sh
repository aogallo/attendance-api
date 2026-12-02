#!/bin/sh
# Explicit opt-in only. Respect effective configuration, including inherited values.
set -eu
git rev-parse --show-toplevel >/dev/null
if current=$(git config --get core.hooksPath); then
    if [ "$current" != '.githooks' ]; then
        printf '%s\n' 'Refusing to replace existing core.hooksPath; configure hooks manually.' >&2
        exit 1
    fi
fi
if [ ! -x .githooks/pre-commit ]; then
    printf '%s\n' 'Run from repository root with executable .githooks/pre-commit.' >&2
    exit 1
fi
git config --local core.hooksPath .githooks
printf '%s\n' 'Installed local hooks: .githooks'
