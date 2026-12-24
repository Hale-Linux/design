# A scene for tests/session/run.sh of the repository desktop: Plasma wants Meta+A for its activities, which it registers
# only when somebody uses them. The list of activities is not loaded here, so the scene does what it does. It also compares
# what Plasma registers with tests/testdata/plasma-keys.tsv, if that lies in the home (-H) as plasma-keys.tsv.
FLOW=$([[ $FAKE_LANG == tr ]] && echo Akış || echo Activity)
design() { "$(command -v hale-design || echo /usr/libexec/test/hale-design)" "$@"; }
accel() { gdbus call --session -d org.kde.kglobalaccel -o /kglobalaccel -m org.kde.KGlobalAccel."$@"; }
keys() { accel shortcutKeys "['plasmashell', '$1', '', '']"; }
meta_a=268435521
# What Plasma's list of activities does when it is loaded: its key is a default, and it is there now.
activities() {
    local id="['plasmashell', 'next activity', 'Plasma', 'Walk through activities']"
    accel doRegister "$id"
    accel setShortcutKeys "$id" "[([$meta_a, 0, 0, 0],)]" 8
    accel setShortcutKeys "$id" "[([$meta_a, 0, 0, 0],)]" 2
}
opens() {
    hands press Meta A wait 900
    see is "$FLOW" heading || return 1
    hands press Escape wait 500
}

until_ 20 see is "$FLOW" button; sleep 3
echo "note in the settings at first: $(grep '^next activity=' ~/.config/kglobalshortcutsrc)"
activities >/logs/activities.txt
if keys 'next activity' | grep -q $meta_a; then
    # Whoever asks first gets the key; at some logins that is Plasma.
    widget() { script "for (const p of panels()) for (const w of p.widgets()) if (w.type === 'org.halelinux.flow') w.globalShortcut = '$1';" >/dev/null; sleep 0.5; }
    widget ""
    accel setForeignShortcutKeys "['plasmashell', 'next activity', 'Plasma', 'Walk through activities']" "@a(ai) []" >/dev/null
    accel setForeignShortcutKeys "['plasmashell', 'next activity', 'Plasma', 'Walk through activities']" "[([$meta_a, 0, 0, 0],)]" >/dev/null
    widget Meta+A
    sleep 1
    opens && echo "NOT OK the fault could not be made" || echo "note the fault is there: the stream does not open"
fi
design refresh > /logs/refresh.json; cat /logs/refresh.json
check "refresh went well" grep -q '"ok": *true' /logs/refresh.json
activities >>/logs/activities.txt
echo "note next activity after: $(keys 'next activity')"
check "Plasma has let go of Meta+A" bash -c "! grep -q $meta_a <<< \"$(keys 'next activity')\""
check "Meta+A opens the stream" opens
design refresh > /logs/again.json
check "then there is nothing left to do" bash -c '! grep -q activit /logs/again.json'
sleep 6
cp ~/.config/kglobalshortcutsrc /logs/; cp ~/.local/state/hale/design/ledger.json /logs/ 2>/dev/null
if [[ -r /old-home/plasma-keys.tsv ]]; then
    # Component, action and default of everything that is registered now, without what belongs to widgets.
    awk -F= '/^\[/ { g = $0; gsub(/^\[|\]$/, "", g); gsub(/\]\[/, "/", g); next } /^_k|^activate widget/ { next }
        { split($0, a, "="); v = substr($0, length(a[1]) + 2); split(v, f, ","); n = split(f[2], k, "\\\\t"); for (i = 1; i <= n; i++) if (k[i] != "" && k[i] != "none") print g "\t" a[1] "\t" k[i] }' ~/.config/kglobalshortcutsrc |
        grep -vxFf /old-home/plasma-keys.tsv > /logs/new-keys.txt
    check "no key of Plasma is missing in the list" test ! -s /logs/new-keys.txt
fi
