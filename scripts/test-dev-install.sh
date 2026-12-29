#!/bin/sh
set -eu

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOPROXY=off GOTOOLCHAIN=local
cache=$(go env GOMODCACHE)
buildcache=$(go env GOCACHE)
unset GOMODCACHE GOFLAGS
export HOME="$tmp/test home" GOPATH="$tmp/empty" GOCACHE="$buildcache"
export GOENV="$tmp/goenv"
printf 'GOMODCACHE=%s\nGOFLAGS=-n\n' "$cache" > "$GOENV"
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
# Launch the helper independently of Make, even with a persisted dry run.
GOFLAGS=-mod=readonly go build -o "$tmp/helper" ./scripts/dev.go
ln -s "$tmp/missing" "$tmp/dangling"
if HOME="$tmp/dangling/.." "$tmp/helper" install 2>"$tmp/error"; then exit 1; fi
grep -q 'resolve HOME' "$tmp/error"
test ! -e "$tmp/.local"
HOME="$tmp/link/.." "$tmp/helper" install
test ! -e "$tmp/.local"
test "$("$tmp/actual/.local/bin/skelefoo-dev" version)" = dev
HOME="$tmp/link/.." make install
test ! -e "$tmp/.local"
test "$("$tmp/actual/.local/bin/skelefoo-dev" version)" = dev
# A saved cross target must not change the platform of the helper itself.
case "$(go env GOHOSTOS)" in
    linux) cross=darwin ;;
    *) cross=linux ;;
esac
printf 'GOOS=%s\n' "$cross" >> "$GOENV"
mkdir "$HOME/child"
HOME="$HOME/child/.." make build
test "$(./bin/skelefoo-dev version)" = dev
HOME="$HOME/child/.." make install
test "$("$dev" version)" = dev
make install
cp "$dev" "$tmp/before"
printf 'invalid Go\n' > cmd/skelefoo/broken.go
if make install; then exit 1; fi
cmp "$dev" "$tmp/before"

# Go can succeed without producing a usable development command.
mv cmd/skelefoo "$tmp/original-cli"
mkdir cmd/skelefoo
reject_build() {
    printf '%s\n' "$1" > cmd/skelefoo/main.go
    if make install 2>"$tmp/error"; then exit 1; fi
    grep -Fq "$2" "$tmp/error"
    cmp "$dev" "$tmp/before"
    test "$("$dev" version)" = dev
}
reject_build 'package library' 'did not produce a recognized development executable'
reject_build 'package main; import "os"; func main() { os.Exit(7) }' 'version check failed'
reject_build 'package main; import "fmt"; func main() { fmt.Println("release") }' 'did not report version dev'
reject_build 'package main; import "time"; func main() { time.Sleep(time.Minute) }' 'version check timed out'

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
