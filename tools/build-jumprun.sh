#!/bin/sh
# Builds C64 JumpRun Maker for Windows 11, macOS (Apple silicon and Intel) and Linux into dist/.
#   DIST=/tmp/x tools/build-jumprun.sh
set -eu
cd "$(dirname "$0")/.."
DIST=${DIST:-dist}
WORK="$DIST/.tdwork"
VNUM=$(sed -n 's/^const AppVersion *= *"\([^"]*\)".*/\1/p' internal/app/app.go)
APP="C64 JumpRun Maker"
echo "$APP $VNUM"
rm -rf "$WORK"
mkdir -p "$WORK" "$DIST"
export CGO_ENABLED=0
LD="-s -w"

echo "- Windows 11 (x86-64)"
mkdir -p "$WORK/win"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui $LD" -o "$WORK/win/C64JumpRun.exe" ./cmd/c64jumprun
rm -f "$DIST/C64JumpRun-Windows.zip"
(cd "$WORK/win" && zip -qr "../../C64JumpRun-Windows.zip" .)

for arch in x86_64:amd64 arm64:arm64; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- Linux ($name)"
	pkg="$WORK/c64jumprun-linux-$name"
	mkdir -p "$pkg"
	GOOS=linux GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$pkg/c64jumprun" ./cmd/c64jumprun
	cp packaging/jumprun/README.txt packaging/jumprun/c64jumprun.desktop packaging/jumprun/install.sh "$pkg/"
	cp res/c64jumprun.png "$pkg/c64jumprun.png"
	chmod 755 "$pkg/c64jumprun" "$pkg/install.sh"
	tar -C "$WORK" -czf "$DIST/c64jumprun-linux-$name.tar.gz" "c64jumprun-linux-$name"
done

macs="Silicon:arm64 Intel:amd64"
for arch in $macs; do
	name=${arch%%:*}
	goarch=${arch##*:}
	echo "- macOS ($name)"
	GOOS=darwin GOARCH=$goarch go build -trimpath -ldflags "$LD" -o "$WORK/C64JumpRun_$goarch" ./cmd/c64jumprun
	python3 tools/macbundle.py "$WORK/C64JumpRun_$goarch" res/c64jumprun.png "$WORK/mac-$name" "$VNUM" "$APP" C64JumpRun org.itdummkopfen.c64jumprun >/dev/null
	cpu="Apple silicon / M chips"
	[ "$name" = Intel ] && cpu="Intel"
	sed -e "s|{APP}|$APP|g" "packaging/macos/How to open.txt" | sed -e "s|{CPU}|$cpu|" -e "s|{OTHER}||" >"$WORK/mac-$name/How to open.txt"
	rm -f "$DIST/C64JumpRun-macOS-$name.zip"
	(cd "$WORK/mac-$name" && zip -qry "../../C64JumpRun-macOS-$name.zip" .)
done
rm -rf "$WORK"
ls -l "$DIST"/C64JumpRun* "$DIST"/c64jumprun*
