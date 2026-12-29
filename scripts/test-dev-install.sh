#!/bin/sh
set -eu

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOPATH="$(go env GOPATH)" GOCACHE="$(go env GOCACHE)"
export HOME="$tmp/test home" GOPROXY=off GOTOOLCHAIN=local
mkdir -p "$HOME/.local/bin"
bin="$HOME/.local/bin"
dev="$bin/skelefoo-dev"
printf official > "$bin/skelefoo"

# Exercise the working sources, including pending edits, without using the real bin/.
for tree in first second; do
    mkdir "$tmp/$tree"
    cp -R cmd docs internal scripts go.mod go.sum Makefile "$tmp/$tree/"
done
cd "$tmp/first"
mkdir -p "$tmp/actual/child"
ln -s "$tmp/actual/child" "$tmp/link"
if HOME="$tmp/link/.." make install; then exit 1; fi
test ! -e "$tmp/.local"
test ! -e "$tmp/actual/.local"
export GOENV="$tmp/goenv"
printf 'GOFLAGS=-n\n' > "$GOENV"
make build
test "$(./bin/skelefoo-dev version)" = dev
make install
test "$("$dev" version)" = dev
make install
cp "$dev" "$tmp/before"
printf 'invalid Go\n' > cmd/skelefoo/broken.go
if make install; then exit 1; fi
cmp "$dev" "$tmp/before"

cd "$tmp/second"
printf 'package main\nfunc init() { println("second checkout") }\n' > cmd/skelefoo/second.go
make install
cd "$tmp"
rm -rf first
mv second moved
test "$("$dev" version 2>origin)" = dev
test "$(cat origin)" = 'second checkout'
for mode in --check --dry-run; do
    "$dev" update "$mode" --format json >result
    grep -q 'not_comparable' result
done

cd moved
status=0
HOME=relative-home make install 2>"$tmp/error" || status=$?
test "$status" -eq 2
test "$(head -n 1 "$tmp/error")" = 'install requires an absolute HOME'
test ! -e relative-home

reject() {
    if make install 2>"$tmp/error"; then exit 1; fi
    grep -q 'refusing to replace' "$tmp/error"
}
rm "$dev"
ln -s skelefoo "$dev"
reject
test -L "$dev"
rm "$dev"
cp "$tmp/before" "$dev"
ln "$dev" "$tmp/alias"
reject
test "$dev" -ef "$tmp/alias"
rm "$dev"
cp "$bin/skelefoo" "$dev"
chmod +x "$dev"
reject
cmp "$bin/skelefoo" "$dev"
test "$(cat "$bin/skelefoo")" = official
mv "$bin" "$tmp/original"
mkdir "$tmp/foreign"
ln -s "$tmp/foreign" "$bin"
if make install 2>"$tmp/error"; then exit 1; fi
grep -q 'refusing' "$tmp/error"
test ! -e "$tmp/foreign/skelefoo-dev"
