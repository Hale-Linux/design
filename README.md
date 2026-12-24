# Hale design

`hale-design` lets a person change how their Hale looks and behaves by talking about it, by showing a
picture of a desktop they like, or by choosing a ready design, and lets them go back at any time. The
assistant sees the picture and writes a few lines of JSON; this program makes them real in Plasma, as the
person and without root. What it promises is chapter 8 of
[CONTRACTS.md](https://github.com/Hale-Linux/core/blob/main/CONTRACTS.md).

## Commands

Answers are JSON, with words for people in Turkish and English. The exit status is 0 when it was done, 1 when it was
refused, 64 for a command that does not exist.

| command | what it does |
|---|---|
| `schema` | every field with its limits and default, an example, what is protected and what is not possible |
| `show` | the design, and the finished values that came out of it |
| `apply [--dry-run]` | reads at most 16 KB of JSON and lays it over the design. `null` takes a field back |
| `reset [--dry-run] [FIELD…]` | back to the default: everything, or only `strip`, `colors.night`, … |
| `undo [ID]` | back to the state **before** that change; without ID, before the last one. Later changes go back too. That is a change of its own, so it can be undone |
| `history` | the last changes, newest first |
| `list`, `load [--dry-run] NAME`, `save NAME` | the ready designs and those of the person |
| `widget put NAME [--dry-run] [FOLDER]` | adds a widget or gives it other files, from a folder or from JSON, see below |
| `widget show NAME` | its files, its place, whether it runs, and what went wrong in it |
| `widget move NAME [--dry-run]`, `widget remove NAME [--dry-run]` | another place or form, read as JSON; take it away |
| `palette PICTURE` | the main colours of a PNG, JPEG or WebP picture in the home folder, and in `edge` those of its wallpaper from top to bottom, for `colors.*.sky` |
| `refresh` | brings everything up to the defaults of the present Hale, does again what could not be done before, and takes the keys of Hale back from Plasma; the user unit runs it at login |

An answer to a change has `ok`, `id` (for `undo`), `changed`, `text`, and `notes`: what was corrected, what could
not be done just now and is tried again at the next login, and what shows only then. A refusal has `errors`, each with the field and a sentence that says what is possible
instead. After a change `widgets` has the names of all widgets that are there; a widget command also says `new` and `title`. Going back to a state that is already there is no refusal: the answer is `ok` and has no `id`.

## What a design can hold

`hale-design schema` is the full list. A design holds only what the person chose:

- **colours** for night and for day. The ground, the text and an accent are enough, the others are derived. Words that
  could not be read are corrected, and a note says so. `sky` is what moves behind everything, one to three colours
  from top to bottom
- **strip**: edge, width, height, ground, clock, the applications on it
- **windows**: border, room between them, buttons, title line, translucency
- **wallpaper**, **fonts**, **terminal**, **icons**, **pointer**, **motion**, **keys**, and night or day
- **widgets**: small things of the person's own on the desktop, see below

`load` keeps what belongs to the person and not to a design: their widgets, keys, size of text, size of the pointer and the
applications on the strip. Icons that are not installed are left out.

**Limits of the window manager.** KWin rounds the corners of a window with a title line by about 5 pixels, whatever is
asked for; they are square only without title line and border. It has borders of 0, 1, 4, 6, 8, 10 and 12 pixels in one
colour, and does not arrange windows by itself. KWin 6.8 does not blur what is behind the window for commands,
because that program asks for it in an older way. An editor that is already open keeps the colours of its text until it is
opened again; its window follows at once.

**Protected.** A design changes how things look and never takes them away: the ring and the field, the way to the
assistant, the stream, network, sound and battery, the settings, and the way back to the default. The strip is at least
32 pixels thick and as thick as its words need, text between 0.8 and 2, the pointer at least 16 pixels, and `keys.field` and
`keys.panel` are never empty. This holds for `apply`, for `load`, and for a file that was edited by hand. No key resets
the design.

## An update never takes a design away

`~/.config/hale/design.json` holds the choices of the person and nothing else. What `hale-design` wrote into the files of
KDE, and what was there before, is noted in `~/.local/state/hale/design`. From that follows, at each `refresh`:

- a field the person did not choose gets the new default, a chosen one stays
- a value that was changed elsewhere, for instance in the settings of Plasma, is left alone
- `reset` gives back every file as it was, and removes those that were not there

**Going back to the system before an update** loses nothing either. The older `hale-design` does not know the newer fields and
drops them from `design.json` with the next change. So the whole design also lies in `whole.json` beside the notes, where
an older one does not look. When the newer one is back, it puts in again what the older one could not know, also into the changes
that were made meanwhile, so that these can be taken back. What was chosen in between wins, and a reset of everything stays one.
An older one keeps fewer changes (0.2 has 30), so older ones than these cannot be taken back afterwards.

A change is prepared, noted and only then carried out. When the computer stops in the middle, the next command
completes it or takes it back; there is nothing in between.

## Widgets

A widget is a few files in QML, mostly written by the assistant, that `hale-widgets` of the repository `desktop` shows in a confined program
outside of Plasma. That one also has the reference for writing them. `hale-design` checks and keeps the files, and says where
they stand and what they look like.

    hale-design widget put saat <<'END'
    {"files": {"main.qml": "import QtQuick\nText { text: hale.data.time.text; color: hale.look.text }",
               "widget.json": "{\"title\": {\"tr\": \"Saat\", \"en\": \"Clock\"}, \"data\": [\"time\"]}"},
     "place": {"anchor": "top-left", "x": 40, "y": 40, "radius": 24, "opacity": 0.6}}
    END

- **Files**: `main.qml` and `widget.json`, and beside them only .qml, .js, .svg and .png; at most 16, 256 KB of text and 1 MB in all, no folders and
  no links. A file is a text, `{"base64": "…"}`, or `{"keep": true}` for the one that is there. All files are sent each time.
  They are kept under the hash of their content, for as long as a design or a change that can be taken back names it
- **widget.json**: `title` (one text or `tr` and `en`, at most 40 letters), `data` (time, battery, cpu, memory, disk, net, volume), `every` (seconds between
  two looks at it), `seconds` (a clock that shows them), `clicks` (it has something to press), `size` (`width`, `height`, `least`) and `allows`. Nothing else
- **Wishes**: `allows` names what only the person can give: calendar, media, tasks and weather, or one address on the internet
  (`host:api.example.org`), never both. `hale-design` checks them with the rules of haled and passes them on; haled asks the person and
  keeps the answer, and `hale-widgets` holds it. When a widget goes, `hale-design` tells haled, which ends its permission. Neither
  an undo nor a ready design brings one back; a note says so
- **Place and form** are `widgets.NAME` in a design: `anchor`, `x`, `y`, `width`, `height`, `layer` (desktop or above), `hidden`, and
  `radius` or `corners`, `ground` or `gradient`, `opacity`, `border`, `shadow`, `blur`. A colour is `#RRGGBB` or one that follows the design (`accent`, `sheet`, …).
  `apply` changes them too, and `null` takes the widget away. A new one without a place gets free room at the right edge
- At most 12. One may be larger than 900 x 700, on the layer `desktop` only
- Every step is an ordinary change with history and `undo`. `load` leaves the widgets of the person where they are; those
  that came with a ready design go with it, until the person changes their files
- A ready design `NAME.json` brings its widgets in `NAME.widgets/WIDGET/`, and their places in `design.widgets`

## Shapes of the strip and the sheets

**`hale-design` checks, keeps and hands over all of this; the desktop does not draw it yet**, apart from what Plasma does
itself for the strip: edge, thickness, length, place on the edge, floating and hiding. The desktop gets new forms at the
moment, and these fields may still follow them. `look.json` stays version 1: what is missing means the look of Hale.

`strip`, `panel`, `field` and `stream` have the same form as a widget: `radius` or `corners`, `ground` or `gradient`,
`opacity`, `border`, `shadow`, `blur`. KWin has no known way to blur behind a free shape.

- **Strip**: `position` on all four edges, `length` 20 to 100 % with `align`, `margin` 0 to 64, `hiding` (none, auto, dodge) and
  `islands`, lists of the parts clock, panel, field, apps, tray and stream. A part that is missing goes into the last island, and a
  note says so. `height` is its thickness, 32 to 160; it becomes thicker when its words need it, with a note. `length` and `width`
  replace each other, and so do `margin` and `floating`
- **Panel and stream**: `place`, `width` and `height`; **field**: `place` and `width`. In percent of the screen

`length` is a part of the screen of the moment; after a change of the resolution it counts again with the next change of the design.

## Files

| file | content |
|---|---|
| `~/.config/hale/design.json` | the choices |
| `~/.config/hale/look.json` | the finished values for the desktop, see below |
| `~/.config/hale/designs/` | designs that the person saved |
| `/usr/share/hale/designs/` | the ready ones: Lavanta, Plak, Kağıt, Cam, Fosfor, Kutup, Gün batımı, Nane |
| `~/.local/state/hale/look/` | for `hale-mood` of `theme`: terminal and programs of GNOME, for night and day |
| `~/.local/share/color-schemes/hale-line/` | the colour of the line around windows, one file for night and one for day, named after their content because KWin keeps what it has read under a name. `hale-mood` keeps a rule called `hale-line` in KWin that uses it |
| `/usr/share/kwin/scripts/hale-gaps` | the room between windows |

## Build and test

`make build`, `make check`, `make install DESTDIR=… PREFIX=/usr`. The tests need no desktop: Plasma and KWin are played by
a fake, and every change is also killed at each of its steps.

The ready designs are loaded in every order, and each time every file has to be the one of a clean home.
`tests/testdata/plasma-keys.tsv` has all keys of Plasma, to hold those of Hale against them; `tests/session/keys.sh`
says when the list is out of date.

`tests/older.sh` goes back to the real program of 0.2 and forth again.

`tests/session/design.sh` does it on a real Plasma without a screen. The harness is that of the repository `desktop`,
with a folder in which `brand`, `theme`, `terminal` and `design` are installed; the program has to lie at
`usr/libexec/test/hale-design` there too:

    cd ../desktop && bash tests/session/run.sh -b FOLDER ../design/tests/session/design.sh
    cd ../desktop && bash tests/session/run.sh -f none -b FOLDER ../design/tests/session/pictures.sh

The second one takes pictures of every ready design with the real `hale-session`, which has to be in
`FOLDER/usr/libexec/test/` beside `hale-design`.

`tests/session/widgets.sh`, called the same way, does it for those that bring widgets. It needs `qml6` in the system it runs on.

## look.json, for the desktop

`$XDG_CONFIG_HOME/hale/look.json` (`~/.config/hale/look.json`) holds finished values: nobody who reads it has
to derive, correct or complete anything. `hale-session` passes it on as the property `Look`. The file does
not exist while the person has no design, and is replaced in one step when something changes.

```json
{
  "version": 1,
  "id": "20261224-141503-0000",
  "name": "Mavi gece",
  "look": "auto",
  "moods": {
    "night": {"sky": "#1A1C1F", "base": "#1E2024", "sheet": "#212328", "…": "every name of tokens.json"},
    "day": {"sky": "#E3E6E6", "…": "the same names"}
  },
  "sky": {
    "day": {"top": "#D8DFE3", "middle": "#E6E7E5", "bottom": "#F7F1EA", "light": "#FFF9EE", "warm": "#F0D9B4"},
    "night": {"haze": "#24262A", "warmEdge": "#C9A06B", "crest": "#F3E9DA", "coolGlow": "#9AA0A8"}
  },
  "fonts": {"heading": "Schibsted Grotesk", "text": "Inter", "mono": "JetBrains Mono"},
  "scale": 1.0,
  "radius": 5,
  "motion": {"quick": 120, "normal": 220, "slow": 420},
  "strip": {
    "position": "bottom", "width": "full", "floating": false, "height": 56, "opacity": 1.0, "ground": false,
    "clock": "24h", "date": false, "apps": ["org.mozilla.firefox.desktop"], "marks": "color"
  },
  "wallpaper": {"kind": "sky", "halo": true},
  "widgets": [{
    "id": "saat", "hash": "…", "path": "/home/…/.local/share/hale/design/widgets/…", "title": {"tr": "Saat", "en": "Clock"},
    "anchor": "top-right", "x": 24, "y": 24, "width": 280, "height": 160, "layer": "desktop", "hidden": false,
    "form": {
      "corners": [5, 5, 5, 5], "ground": {"night": "#212328", "day": "#FFFFFF"}, "gradient": null, "opacity": 1,
      "border": {"width": 1, "color": {"night": "#ECE9E31A", "day": "#2A272329"}}, "shadow": null, "blur": false,
      "ink": {"night": {"text": "#ECE9E3", "text2": "#CFCBC3", "text3": "#ABA79F", "accent": "#C6A06A"}, "day": {"…": "the same names"}},
      "outline": {"night": false, "day": false}
    }
  }],
  "keys": {"field": "Meta", "panel": "Meta+M", "stream": "Meta+A", "calendar": "Meta+C",
           "terminal": "Meta+Return", "close": "Alt+F4",
           "app:org.mozilla.firefox.desktop": "Meta+B"}
}
```

| field | meaning |
|---|---|
| `id` | changes with every change of the design |
| `moods`, `sky`, `fonts`, `radius`, `motion` | the same names, units and spelling (`#RRGGBB` or `#RRGGBBAA`) as in `tokens.json`. What is not here (`type`, `space`, `line`, `ring`, the mood `approval`) never changes |
| `sky.night`, `sky.day` | a design with colours of its own also has `top`, `middle` and `bottom` for the night; all three or none. Only the one at the edge of the strip gives way to its words, and not even that when the strip has a ground. `moods.*.sky` is what the words stand on, that edge or the ground; there text, text2 and text3 have a contrast of 4.5 |
| `scale` | what the sizes of text are multiplied with, 0.8 to 2 |
| `motion` | all three are 0 when nothing shall move |
| `strip.position` | `bottom`, `top`, `left` or `right`. With `top` the line is above the words |
| `strip.width` | `full`, or `compact`: only as wide as what stands on it, in the middle |
| `strip.floating` | keeps a distance from the edge of the screen |
| `strip.height` | 32 to 160, pixels: how thick it is, already large enough for the words |
| `strip.length`, `strip.align`, `strip.margin`, `strip.hiding`, `strip.islands` | only when chosen; every part is in one of the islands |
| `strip.form` | like the form of a widget; only when something about it was chosen |
| `strip.opacity` | 0 to 1, of the ground behind the words. The words themselves are always whole |
| `strip.ground` | `true` when the ground behind the words is always drawn: with `strip.opacity`, and with a picture or a plain colour as wallpaper. `false` for the way of Hale: only over a window or a foreign picture |
| `strip.clock` | `24h`, `12h`, or `""`: as the language of the person has it |
| `strip.date` | the day stands beside the time |
| `strip.apps` | desktop files, in order; missing when the person did not choose any: then the desktop's own apply |
| `strip.marks` | how the apps are drawn: `color`, with their own icons, or `line`: in one colour |
| `wallpaper` | which kind it is, whether the halo shows, and the plain `color` when there is one. The wallpaper itself has its settings from Plasma |
| `widgets` | missing when there are none; sorted by name. `x` and `y` count from the anchor into the screen, from the middle to the right and down |
| `panel`, `field`, `stream` | only when chosen: `place`, `width` and `height` in percent of the screen, `least` (width and height in pixels, with the size of text in it), `form` |
| `form.density` | for `night` and `day`: how much of the ground the words need right behind them to be readable over anything |
| `widgets.allows` | what the widget wishes for, not what it was allowed: that is what haled says |
| `form.corners` | top left, top right, bottom right, bottom left. The reader limits each to half of the shorter side |
| `form.gradient` | `angle` (180 from top to bottom, 90 from left to right) and `colors` for `night` and `day`; `ground` is then its first colour |
| `form.shadow` | `size`, `x`, `y`, `color` for night and day, `opacity` |
| `form.ink` | colours of words that can be read on this ground |
| `form.outline` | no colour can be read on everything that may lie behind, so the words need a line around them |
| `keys` | for showing them. The strings are those of Qt (`Meta+Shift+B`). The field and the panel always have one |

**Who sets what.** `hale-design` moves the panel itself through Plasma's scripting (edge, height, length,
floating) and sets the wallpaper. The desktop draws what is inside, and reads the rest from here. A field
that a reader does not know is no error, and neither is one that is missing: the value of the tokens applies.

**Keys.** `hale-design` registers them; the desktop only has to exist under these names: the widgets
`org.halelinux.field`, `org.halelinux.panel`, `org.halelinux.flow` and `org.halelinux.clock` in the strip.
Their shortcut is the property `globalShortcut` of Plasma's scripting; the Meta key alone belongs to Plasma's
"activate application launcher". A part that is not a widget can register an action called `hale-panel`,
`hale-field`, `hale-stream` or `hale-calendar` with KGlobalAccel in any component; that one is taken first.

**The wallpaper plugin** `org.halelinux.wallpaper` is given these settings, as far as its `main.xml` knows
them: `Kind` (`sky`, `picture`, `color`), `Picture` (a path, or the folder of a wallpaper with a day and a
night version), `Color` (`#RRGGBB`) and `ShowState` (the halo shows what the assistant is doing). When it
does not know `Kind`, a picture or a colour is shown with Plasma's own plugins, without the halo.

## Licence

GPL-3.0-or-later, see `LICENSE`.
