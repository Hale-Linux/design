# A scene for tests/session/run.sh of the repository desktop: a design on a running Plasma, and the way back.
# See README.md for how to run it. The picture of the person comes from the pictures of this computer.
state() {
    script 'const p = panels()[0]; print([p.location, Math.round(p.height), p.lengthMode, p.floating, desktops()[0].wallpaperPlugin].join(" "))' | tr -d "(')," | sed 's/\\n//'
}
key() { # COMPONENT ACTION: its keys as numbers
    gdbus call --session -d org.kde.kglobalaccel -o /kglobalaccel -m org.kde.KGlobalAccel.shortcutKeys "['$1', '$2', '', '']"
}
wm() { gdbus call --session -d org.kde.KWin -o /KWin -m org.kde.KWin.supportInformation; }
# run.sh lays share, lib and libexec of a tree over this computer, but not bin.
design() { "$(command -v hale-design || echo /usr/libexec/test/hale-design)" "$@"; }
# KDE writes gtk.css itself, sometimes with a newline at the end and sometimes without.
files() { sed -i '$a\' ~/.config/gtk-4.0/gtk.css; (cd ~ && find .config .local/share/{color-schemes,plasma,icons} .local/state/hale -type f -size +0 2>/dev/null | grep -vE 'session|spectaclerc|konsolerc|kwriterc|katevirc|dconf/|gtk-[34].0/assets|plasmashellrc|kactivity|\.lock$|ksycoca|appletsrc|kglobalshortcutsrc|recently|bookmarks|kwinoutput|pending' | sort | xargs -d '\n' sha256sum); }

# Some distributions deliver settings for KDE's own shell to new people, which Hale does not.
rm -f ~/.config/plasma-org.kde.plasma.desktop-appletsrc
/usr/libexec/hale/hale-mood 2>>/logs/mood.log
sleep 3
# KDE writes many files when the look changes for the first time, so that is done before anything is compared.
plasma-apply-lookandfeel -a org.halelinux.gunduz.desktop >/logs/day.log 2>&1; sleep 2
plasma-apply-lookandfeel -a org.halelinux.gece.desktop >>/logs/day.log 2>&1; sleep 3
/usr/libexec/hale/hale-mood 2>>/logs/mood.log # a unit does this in a real session
shot before
echo "note strip before: $(state)"
state > /tmp/state-before
key kwin "Window Close" > /tmp/close-before
files > /tmp/files-before; cp -r ~/.config/gtk-4.0 /tmp/gtk-before; cp -r ~/.config/gtk-3.0 /tmp/gtk3-before
grep -n . ~/.config/kdeglobals | head -30 > /logs/kdeglobals-before.txt

check "the page for wallpapers finds those of Hale" test "$(readlink ~/.config/plasma-org.kde.plasma.desktop-appletsrc)" = plasma-org.halelinux.desktop-appletsrc

kcmshell6 kcm_wallpaper >/logs/kcm.log 2>&1 &
kcm=$!
sleep 5
shot wallpaper-page
kill $kcm

cat > /tmp/one.json <<'E'
{"name": "Deneme", "look": "night",
 "colors": {"night": {"ground": "#1C1230", "text": "#F3E6FF", "accent": "#FF7E93", "ring": "#FFB37A", "frame": "#FF7E93"}},
 "wallpaper": {"kind": "color", "color": "#3A1C4A"},
 "strip": {"position": "top", "height": 48, "floating": true, "width": "compact"},
 "windows": {"radius": 0, "border": 6, "gaps": 16, "buttons": "left"},
 "fonts": {"scale": 1.2}, "cursor": {"size": 32},
 "keys": {"terminal": "Meta+T", "close": "Meta+Q", "stream": "Meta+Shift+A"},
 "terminal": {"opacity": 0.9, "padding": 24, "prompt": "plain"}, "motion": "fast"}
E
konsole --version >/dev/null 2>&1
kwrite >/dev/null 2>&1 &
sleep 3
design apply < /tmp/one.json > /logs/apply.json 2> /logs/apply.err
check "a design is applied" grep -q '"ok": *true' /logs/apply.json
sleep 4
shot design
printf '# One\nprint("two") # three\n' > /tmp/a.py
kwrite /tmp/a.py >/dev/null 2>&1 &
editor=$!
alacritty -e sleep 60 >/logs/alacritty.log 2>&1 &
terminal=$!
sleep 4
shot new-windows
kill $editor $terminal 2>/dev/null
echo "note strip now: $(state)"
# Without a sky that knows colours, KDE's own wallpaper shows them.
check "the strip is at the top, 48 high, as long as it must be and floating" grep -qxE "top 48 fit true org.(halelinux.wallpaper|kde.color)" <(state)
state > /tmp/state-design
check "Meta+Q closes windows" grep -q "$((0x10000000 + 0x51))" <(key kwin "Window Close")
wm > /logs/kwin-design.txt
check "the window manager knows the thicker border" grep -q 'borderSize: 4' /logs/kwin-design.txt # Large
check "and its colour" test "$(kreadconfig6 --file kwinrulesrc --group hale-line --key decocolor | sed "s/-[0-9a-f]*$//")" = hale-line/gece
check "the script for room between windows runs" grep -q true <(gdbus call --session -d org.kde.KWin -o /Scripting -m org.kde.kwin.Scripting.isScriptLoaded hale-gaps)
check "the terminal reads the design" grep -q /look/gece.toml ~/.local/state/hale/alacritty.toml
check "the colours are those of the design" grep -qi 'BackgroundNormal=28,18,48' ~/.config/kdeglobals

# Day and night keep working, with the colours of the person.
plasma-apply-lookandfeel -a org.halelinux.gunduz.desktop >/logs/day.log 2>&1; sleep 3
/usr/libexec/hale/hale-mood 2>>/logs/mood.log; sleep 1
shot day
check "the line around windows follows the day" test "$(kreadconfig6 --file kwinrulesrc --group hale-line --key decocolor | sed "s/-[0-9a-f]*$//")" = hale-line/gunduz
check "day has its colours" test "$(kreadconfig6 --group General --key ColorScheme)" = HaleGunduz
plasma-apply-lookandfeel -a org.halelinux.gece.desktop >>/logs/day.log 2>&1; sleep 3
check "and night still those of the person" grep -qi 'BackgroundNormal=28,18,48' ~/.config/kdeglobals

# A new version of Hale: nothing of the person may go.
design refresh > /logs/refresh.json 2>&1
check "refresh keeps it" test "$(state)" = "$(cat /tmp/state-design)"

for name in lavanta plak kagit cam fosfor kutup gunbatimi nane; do
    design load $name > /logs/load-$name.json 2>&1
    if grep -q '"ok": *true' /logs/load-$name.json; then echo "ok $name"
    elif grep -q 'the font .* is not installed' /logs/load-$name.json; then echo "note $name needs a font that is not on this computer"; continue
    else echo "NOT OK $name"; fi
    sleep 4
    shot "$name"
done

design reset > /logs/reset.json 2>&1
sleep 4
shot after
echo "note strip after: $(state)"
check "the strip is as before" test "$(state)" = "$(cat /tmp/state-before)"
check "the key that closes windows too" test "$(key kwin "Window Close")" = "$(cat /tmp/close-before)"
check "the colour of the line around windows is gone" test -z "$(kreadconfig6 --file kwinrulesrc --group General --key rules)"
/usr/libexec/hale/hale-mood # as above
# KDE writes the settings for GTK by itself, now and then more than a second later.
same() { files > /tmp/files-after; diff -q <(grep -vE 'state/hale/(design|look)|config/hale/' /tmp/files-before) <(grep -vE 'state/hale/(design|look)|config/hale/' /tmp/files-after) >/dev/null; }
for _ in 1 2 3 4 5 6 7 8; do same && break; sleep 1; done
 diff -r /tmp/gtk-before ~/.config/gtk-4.0 > /logs/gtk.diff; diff -r /tmp/gtk3-before ~/.config/gtk-3.0 >> /logs/gtk.diff
grep -vE 'state/hale/(design|look)|config/hale/' /tmp/files-after | diff <(grep -vE 'state/hale/(design|look)|config/hale/' /tmp/files-before) - > /logs/files.diff
check "and every file" test ! -s /logs/files.diff
cp ~/.config/kdeglobals ~/.config/kwinrc ~/.config/kglobalshortcutsrc /logs/ 2>/dev/null
kill %+ 2>/dev/null
true
