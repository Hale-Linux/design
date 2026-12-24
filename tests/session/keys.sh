# A scene for tests/session/run.sh of the repository desktop: a person whose Meta+A went to an action of Plasma. Give it
# such a home with -H, a folder with .config/kglobalshortcutsrc that says
#   [plasmashell]
#   next activity=Meta+A,Meta+A,Walk through activities
# It also compares what Plasma registers with tests/testdata/plasma-keys.tsv, if that lies in the home as plasma-keys.tsv.
FLOW=$([[ $FAKE_LANG == tr ]] && echo Akış || echo Activity)
design() { "$(command -v hale-design || echo /usr/libexec/test/hale-design)" "$@"; }
accel() { gdbus call --session -d org.kde.kglobalaccel -o "$1" -m "org.kde.$2" "${@:3}"; }
keys() { accel /kglobalaccel KGlobalAccel.shortcutKeys "['plasmashell', '$1', '', '']"; }

until_ 20 see is "$FLOW" button; sleep 3
echo "note next activity before: $(keys 'next activity')"
hands press Meta A wait 900
see is "$FLOW" heading && echo "note the stream opened without help" || echo "note the stream did not open"
hands press Escape wait 500
design refresh > /logs/refresh.json; cat /logs/refresh.json
check "refresh went well" grep -q '"ok": *true' /logs/refresh.json
echo "note next activity after: $(keys 'next activity')"
check "Plasma has let go of Meta+A" bash -c "! grep -q 268435521 <<< \"$(keys 'next activity')\""
hands press Meta A wait 900
check "Meta+A opens the stream" see is "$FLOW" heading
hands press Escape wait 500
design refresh > /logs/again.json
check "it is done only once" bash -c '! grep -q activit /logs/again.json'
sleep 6
cp ~/.config/kglobalshortcutsrc /logs/; cp ~/.local/state/hale/design/ledger.json /logs/ 2>/dev/null
if [[ -r /old-home/plasma-keys.tsv ]]; then
    # Component, action and default of everything that is registered now, without what belongs to widgets.
    awk -F= '/^\[/ { g = $0; gsub(/^\[|\]$/, "", g); gsub(/\]\[/, "/", g); next } /^_k|^activate widget/ { next }
        { split($0, a, "="); v = substr($0, length(a[1]) + 2); split(v, f, ","); n = split(f[2], k, "\\\\t"); for (i = 1; i <= n; i++) if (k[i] != "" && k[i] != "none") print g "\t" a[1] "\t" k[i] }' ~/.config/kglobalshortcutsrc |
        grep -vxFf /old-home/plasma-keys.tsv > /logs/new-keys.txt
    check "no key of Plasma is missing in the list" test ! -s /logs/new-keys.txt
fi
