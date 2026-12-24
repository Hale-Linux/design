# A scene for tests/session/run.sh of the repository desktop: the ready designs that bring widgets, with the real
# hale-session and hale-widgets, by night and by day. See README.md for how to run it; use -f none.
T=/usr/libexec/test
design() { "$(command -v hale-design || echo $T/hale-design)" "$@"; }
printf '<busconfig><type>session</type><listen>unix:path=/tmp/system-bus</listen><auth>EXTERNAL</auth><policy context="default"><allow user="*"/><allow send_type="method_call"/><allow eavesdrop="true"/><allow send_destination="*"/><allow own="*"/></policy></busconfig>' > /tmp/system-bus.conf
dbus-daemon --config-file=/tmp/system-bus.conf --nofork >/logs/system-bus.log 2>&1 &
sleep 0.5
DBUS_SYSTEM_BUS_ADDRESS=unix:path=/tmp/system-bus $T/hale-session >/logs/hale-session.log 2>&1 &
sleep 1
running() { # NAME...: these widgets run and no other
    local file=~/.local/state/hale/widgets.json one
    [[ $(grep -c '"state": "running"' "$file" 2>/dev/null) == "$#" && $(grep -c '"state"' "$file") == "$#" ]] || return 1
    for one in "$@"; do grep -q "\"$one\"" "$file" || return 1; done
}
for folder in /usr/share/hale/designs/*.widgets; do
    name=$(basename "$folder" .widgets); names=$(ls "$folder")
    design load "$name" >>/logs/load.log 2>&1
    /usr/libexec/hale/hale-widgets > >(while read -r l; do echo "$(date +%T) $l"; done >>/logs/widgets.log) 2>&1 & widgets=$!
    # shellcheck disable=SC2086
    check "the widgets of $name run" until_ 15 running $names
    for mood in night day; do
        design apply <<< "{\"look\": \"$mood\"}" >>/logs/load.log 2>&1
        sleep 5; shot "$name-$mood"
    done
    # shellcheck disable=SC2086
    check "and still do" running $names
    cp ~/.local/state/hale/widgets.json "/logs/$name.json"
    echo "$(date +%T) $name is taken away" >>/logs/widgets.log; kill $widgets; wait $widgets
done
