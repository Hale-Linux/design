#!/bin/bash
# Goes back to an older hale-design and forth again, with the real programs: bash tests/older.sh [COMMIT]
# COMMIT is the version to go back to; without it that of Hale 0.2.
set -euo pipefail
cd "$(dirname "$0")/.."
old=${1:-9d58a62}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/src" "$work/home" "$work/share/hale" "$work/run"
git archive "$old" | tar -x -C "$work/src"
(cd "$work/src" && CGO_ENABLED=0 go build -o "$work/old" ./cmd/hale-design)
CGO_ENABLED=0 go build -o "$work/new" ./cmd/hale-design

# No session: what is meant for the desktop waits, everything else is written.
run() {
    local program=$1; shift
    env -i PATH=/usr/bin:/bin HOME="$work/home" XDG_RUNTIME_DIR="$work/run" XDG_DATA_DIRS="$work/share:/usr/share" "$work/$program" "$@"
}
has() { # NAME PATTERN: design.json as the new program sees it
    run new show | python3 -c '
import json, sys
at = json.load(sys.stdin)["design"]
for part in sys.argv[1].split("."):
    at = at.get(part) if isinstance(at, dict) else None
sys.exit(0 if str(at) == sys.argv[2] else f"{sys.argv[1]} is {at} and not {sys.argv[2]}")' "$1" "$2"
}
widget='{"files": {"main.qml": "import QtQuick\nItem {}", "widget.json": "{}"}, "place": {"x": 40}}'

echo "an older design.json keeps working"
run old apply <<<'{"strip": {"height": 60, "opacity": 0.5}, "windows": {"gaps": 12}, "keys": {"panel": "Meta+Shift+M"}}' >/dev/null
cp "$work/home/.config/hale/design.json" "$work/before.json"
run new refresh >/dev/null
cmp "$work/before.json" "$work/home/.config/hale/design.json"
has strip.height 60; has windows.gaps 12

echo "a login with the older one"
run new widget put saat <<<"$widget" >/dev/null
run new apply <<<'{"windows": {"gaps": 150}}' >/dev/null
run old refresh >/dev/null
has widgets.saat.x 40; has windows.gaps 150

echo "a change with the older one"
run old apply <<<'{"strip": {"height": 70}}' >/dev/null
! grep -q saat "$work/home/.config/hale/design.json" || { echo "the older one knows widgets, take a real older one"; exit 1; }
has widgets.saat.x 40; has windows.gaps 150; has strip.height 70
run new undo >/dev/null
has widgets.saat.x 40; has windows.gaps 150; has strip.height 60

echo "a shape that the older one does not know"
run new apply <<<'{"strip": {"position": "left", "height": 120, "islands": [["clock"], ["field"]]}, "panel": {"width": 30}}' >/dev/null
run old refresh >/dev/null
run old apply <<<'{"windows": {"gaps": 10}}' >/dev/null
has strip.position left; has strip.height 120; has panel.width 30; has windows.gaps 10
run new undo >/dev/null
has windows.gaps 150; has strip.position left; has panel.width 30
run new apply <<<'{"strip": {"position": null, "height": 60, "islands": null}, "panel": null}' >/dev/null
has panel.width None; has strip.position None

echo "a wish of the older one wins"
run old apply <<<'{"windows": {"gaps": 8}}' >/dev/null
has windows.gaps 8; has widgets.saat.x 40

echo "back to the default with the older one, and taken back"
run old reset >/dev/null
has widgets.saat.x None
run new undo >/dev/null
has widgets.saat.x 40; has strip.height 60

echo "nothing but a widget"
run new reset >/dev/null
run new widget put saat <<<"$widget" >/dev/null
run old refresh >/dev/null
has widgets.saat.x 40
test -d "$work/home/.local/share/hale/design/widgets/$(run new show | python3 -c 'import json,sys; print(json.load(sys.stdin)["design"]["widgets"]["saat"]["source"])')"
echo "all of it stays"
