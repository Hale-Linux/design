# A scene for tests/session/run.sh of the repository desktop: every ready design as a whole desktop, with the real
# hale-session, so that the strip and the sky follow. See README.md for how to run it; use -f none.
# /usr/libexec/test/only can hold the names of some designs, /usr/libexec/test/apply/NAME.json others to try.
T=/usr/libexec/test
design() { "$(command -v hale-design || echo $T/hale-design)" "$@"; }
now() { date +%s%3N; }
kwin() { # a script for the window manager
    echo "$1" > /tmp/k.js
    local id=k$RANDOM$RANDOM number
    number=$(gdbus call --session -d org.kde.KWin -o /Scripting -m org.kde.kwin.Scripting.loadScript /tmp/k.js $id | tr -dc 0-9)
    gdbus call --session -d org.kde.KWin -o /Scripting/Script"$number" -m org.kde.kwin.Script.run >/dev/null; sleep 0.2
    gdbus call --session -d org.kde.KWin -o /Scripting -m org.kde.kwin.Scripting.unloadScript $id >/dev/null
}
# Some distributions deliver settings of their own to new people.
rm -rf ~/.config/plasma-org.kde.plasma.desktop-appletsrc ~/.config/alacritty ~/.config/fish ~/.config/kitty ~/.bashrc
cd ~
# hale-session wants a system bus. There is none in here, so it gets an empty one.
printf '<busconfig><type>session</type><listen>unix:path=/tmp/system-bus</listen><auth>EXTERNAL</auth><policy context="default"><allow user="*"/><allow send_type="method_call"/><allow eavesdrop="true"/><allow send_destination="*"/><allow own="*"/></policy></busconfig>' > /tmp/system-bus.conf
dbus-daemon --config-file=/tmp/system-bus.conf --nofork >/logs/system-bus.log 2>&1 &
sleep 0.5
/usr/libexec/hale/hale-mood 2>>/logs/mood.log
DBUS_SYSTEM_BUS_ADDRESS=unix:path=/tmp/system-bus $T/hale-session >/logs/hale-session.log 2>&1 &
[[ $MOOD == night ]] && plasma-apply-lookandfeel -a org.halelinux.gece.desktop >/logs/look.log 2>&1
D=~/Belgeler/Taşınma
mkdir -p "$D"/{Fotoğraflar,Sözleşmeler,Planlar} ~/{Müzik,Videolar,Masaüstü}
for f in "Aidat dekontu.pdf" "Eşya listesi.ods" "Kira sözleşmesi.pdf" "Yeni daire planı.svg" "Abonelikler.odt" "Nakliye teklifi.pdf"; do echo x > "$D/$f"; done
printf 'def merhaba(ad):\n    """Selam verir."""\n    # Kısa ve öz\n    kere = 3\n    for i in range(kere):\n        print(f"Merhaba {ad}, {i + 1}. kez")\n    return True\n\n\nmerhaba("dünya")\n' > "$D/selam.py"
cat > /tmp/show.fish <<'F'
function fish_greeting; end
function show
    set_color --bold; echo "  Hale 0.2"; set_color normal
    echo
    for l in "  Masaüstü   KDE Plasma" "  Terminal   Alacritty, fish" "  Bellek     3,1 GB / 16 GB" "  Açık       2 saat 14 dakika"; echo $l; end
    echo
    echo -n "  "; for c in red yellow green cyan blue magenta white; set_color -b $c; echo -n "    "; set_color normal; echo -n " "; end; echo; echo
    ls --color=always
end
F
until_ 20 see is "$([[ $FAKE_LANG == tr ]] && echo Akış || echo Activity)" button; sleep 2
apps=
names=(cam fosfor gunbatimi kagit kutup lavanta nane plak)
[[ ! -f $T/only ]] || read -ra names < $T/only
[[ ! -d $T/apply ]] || for f in $T/apply/*.json; do names+=("@$(basename "$f" .json)"); done
for name in "${names[@]}"; do
    t=$(now)
    if [[ $name == @* ]]; then name=${name#@}; design reset >/dev/null; design apply < "$T/apply/$name.json" > "/logs/load-$name.json"; else design load "$name" > "/logs/load-$name.json"; fi
    grep -q '"ok": *true' "/logs/load-$name.json" || { echo "NOT OK $name is refused"; continue; }
    took=$(($(now) - t)); echo "note $name took $took ms"
    # What was open before has to follow at once, too.
    ((took < 2000)) && sleep "$(awk "BEGIN { print (2000 - $took) / 1000 }")"
    shot "$name-live"
    kwin "for (const w of workspace.windowList()) { if (!w.normalWindow) continue; const a = workspace.clientArea(KWin.MaximizeArea, w), g = w.frameGeometry; if (g.y < a.y || g.y + g.height > a.y + a.height) console.error('COVERED $name ' + w.caption); }"
    check "hale-session hands $name on" grep -q "$(sed -n 's/^  "id": "\(.*\)",*$/\1/p' "/logs/load-$name.json")" <(gdbus call --session -d org.halelinux.Session1 -o /org/halelinux/Session1 -m org.freedesktop.DBus.Properties.Get org.halelinux.Session1 Look)
    kill $apps 2>/dev/null; apps=
    kwin 'workspace.windowList().filter(w => w.normalWindow).forEach(w => w.closeWindow())'; sleep 0.7
    alacritty -T Terminal -e fish --no-config -C "for f in /usr/share/fish/vendor_conf.d/hale.fish /usr/share/fish/vendor_functions.d/*hale*.fish /usr/share/fish/vendor_functions.d/fish_prompt.fish; source \$f; end; cd ~/Belgeler/Taşınma; source /tmp/show.fish; show" >/logs/alacritty.log 2>&1 & apps+=" $!"
    dolphin "$D" >/logs/dolphin.log 2>&1 & apps+=" $!"
    kwrite "$D/selam.py" >/logs/kwrite.log 2>&1 & apps+=" $!"
    until_ 12 bash -c "true"; sleep 3.5
    gaps=$(kreadconfig6 --file kwinrc --group Script-hale-gaps --key Gap --default 0)
    kwin "const by = n => workspace.windowList().find(w => w.normalWindow && String(w.resourceClass).toLowerCase().includes(n));
const t = by('alacritty'), f = by('dolphin'), e = by('kwrite'), a = workspace.clientArea(KWin.MaximizeArea, f), g = $gaps;
if (g > 0) {
    const w = Math.round((a.width - 3 * g) / 2), h = Math.round((a.height - 3 * g) / 2);
    t.frameGeometry = { x: a.x + g, y: a.y + g, width: w, height: h };
    e.frameGeometry = { x: a.x + g, y: a.y + 2 * g + h, width: w, height: h };
    f.frameGeometry = { x: a.x + 2 * g + w, y: a.y + g, width: w, height: a.height - 2 * g };
} else {
    t.frameGeometry = { x: a.x + 110, y: a.y + 90, width: 800, height: 450 };
    f.frameGeometry = { x: a.x + 960, y: a.y + 150, width: 860, height: 600 };
    e.frameGeometry = { x: a.x + 190, y: a.y + 500, width: 700, height: 400 };
}
workspace.activeWindow = t;"
    sleep 1.5
    see tree plasmashell > "/logs/tree-$name.txt"
    shot "$name"
    hands press Meta wait 1400
    shot "$name-field"
    hands press Meta wait 500
    echo "ok $name"
done
kill $apps 2>/dev/null
check "the strip covers no window" bash -c '! grep COVERED /logs/kwin.log'
true
