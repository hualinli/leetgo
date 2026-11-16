#!/bin/sh
set -eu

mkdir -p "$GOCACHE"
# Seed each disposable compile cache from the immutable image snapshot.
cp -R /usr/local/share/leetgo-go-cache/. "$GOCACHE/"
exec /usr/local/go/bin/go build -p 2 -o main main.go
