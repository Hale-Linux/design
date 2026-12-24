# Hale design

`hale-design` lets a person change how their Hale looks and behaves by talking about it, by showing a
picture of a desktop they like, or by choosing a ready design, and lets them go back at any time. The
assistant sees the picture and writes a few lines of JSON; this program makes them real in Plasma, as the
person and without root. What it promises is chapter 8 of
[CONTRACTS.md](https://github.com/Hale-Linux/core/blob/main/CONTRACTS.md).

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
  "keys": {"field": "Meta", "panel": "Meta+M", "stream": "Meta+A", "calendar": "Meta+C",
           "terminal": "Meta+Return", "close": "Alt+F4",
           "app:org.mozilla.firefox.desktop": "Meta+B"}
}
```

| field | meaning |
|---|---|
| `id` | changes with every change of the design |
| `moods`, `sky`, `fonts`, `radius`, `motion` | the same names, units and spelling (`#RRGGBB` or `#RRGGBBAA`) as in `tokens.json`. What is not here (`type`, `space`, `line`, `ring`, the mood `approval`) never changes |
| `scale` | what the sizes of text are multiplied with, 0.8 to 2 |
| `motion` | all three are 0 when nothing shall move |
| `strip.position` | `bottom` or `top`. With `top` the line is above the words |
| `strip.width` | `full`, or `compact`: only as wide as what stands on it, in the middle |
| `strip.floating` | keeps a distance from the edge of the screen |
| `strip.height` | 40 to 96, pixels |
| `strip.opacity` | 0.35 to 1, of the ground behind the words. The words themselves are always whole |
| `strip.ground` | `true` when the ground behind the words is always drawn, `false` for the way of Hale: only over a window or a foreign picture |
| `strip.clock` | `24h`, `12h`, or `""`: as the language of the person has it |
| `strip.date` | the day stands beside the time |
| `strip.apps` | desktop files, in order; missing when the person did not choose any: then the desktop's own apply |
| `strip.marks` | how the apps are drawn: `color`, with their own icons, or `line`: in one colour |
| `wallpaper` | which kind it is, whether the halo shows, and the plain `color` when there is one. The wallpaper itself has its settings from Plasma |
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
