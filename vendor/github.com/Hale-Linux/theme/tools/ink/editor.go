package ink

import (
	"encoding/json"

	"github.com/Hale-Linux/theme/tools/tokens"
)

type style struct {
	Text       string `json:"text-color"`
	Selected   string `json:"selected-text-color"`
	Background string `json:"background-color,omitempty"`
	Bold       bool   `json:"bold,omitempty"`
	Underline  bool   `json:"underline,omitempty"`
}

// Editor writes a theme for KSyntaxHighlighting (KWrite, Kate, previews). The editor picks the theme
// whose background and selection are those of the colour scheme, so these two must not differ.
func (i Inks) Editor() ([]byte, error) {
	plain := func(c tokens.Color) style { return style{Text: c.Hex(), Selected: i.Text.Hex()} }
	bold := func(c tokens.Color) style { s := plain(c); s.Bold = true; return s }
	on := func(s style, back tokens.Color) style { s.Background = back.Hex(); return s }
	under := func(s style) style { s.Underline = true; return s }

	theme := map[string]any{
		"metadata": map[string]any{"name": i.Name, "revision": 1, "copyright": []string{"Hale"}, "license": "SPDX-License-Identifier: MIT"},
		// Weight and one accent carry the structure; colour is for what is not structure.
		"text-styles": map[string]style{
			"Normal": plain(i.Text), "Keyword": bold(i.Text), "ControlFlow": bold(i.Accent), "Function": plain(i.Accent),
			"Variable": plain(i.Blue), "Operator": plain(i.Quiet), "BuiltIn": plain(i.Cyan), "Extension": bold(i.Cyan),
			"Preprocessor": plain(i.Magenta), "Attribute": plain(i.Blue), "DataType": plain(i.Blue), "Import": plain(i.Magenta),
			"Char": plain(i.Yellow), "SpecialChar": plain(i.Yellow),
			"String": plain(i.Green), "VerbatimString": plain(i.Green), "SpecialString": plain(i.Green),
			"DecVal": plain(i.Yellow), "BaseN": plain(i.Yellow), "Float": plain(i.Yellow), "Constant": bold(i.Yellow),
			"Comment": plain(i.Quiet), "Documentation": plain(i.Quiet), "Annotation": plain(i.Text2), "CommentVar": plain(i.Text2),
			"RegionMarker": on(plain(i.Accent), i.wash(i.Accent, 0.12)), "Information": plain(i.Yellow), "Warning": plain(i.Red),
			"Alert": on(bold(i.Red), i.wash(i.Red, 0.12)), "Error": under(plain(i.Red)), "Others": plain(i.Text2),
		},
		"editor-colors": hexes(map[string]tokens.Color{
			"BackgroundColor": i.Paper, "TextSelection": i.Selection,
			"CurrentLine": i.wash(i.Text, 0.04), "IconBorder": i.Paper, "Separator": i.Paper,
			"LineNumbers": i.wash(i.Quiet, 0.75), "CurrentLineNumber": i.Text2,
			"BracketMatching": i.wash(i.Accent, 0.3), "CodeFolding": i.wash(i.Accent, 0.2),
			"SearchHighlight": i.wash(i.Accent, 0.4), "ReplaceHighlight": i.wash(i.Green, 0.4),
			"IndentationLine": i.wash(i.Text, 0.12), "TabMarker": i.wash(i.Text, 0.2), "WordWrapMarker": i.wash(i.Text, 0.1),
			"ModifiedLines": i.Yellow, "SavedLines": i.Green, "SpellChecking": i.Red,
			"MarkBookmark": i.Accent, "MarkBreakpointActive": i.Red, "MarkBreakpointReached": i.Yellow,
			"MarkBreakpointDisabled": i.Quiet, "MarkExecution": i.Text2, "MarkWarning": i.Yellow, "MarkError": i.Red,
			"TemplateBackground": i.wash(i.Text, 0.06), "TemplatePlaceholder": i.wash(i.Accent, 0.2),
			"TemplateFocusedPlaceholder": i.wash(i.Accent, 0.35), "TemplateReadOnlyPlaceholder": i.wash(i.Red, 0.2),
		}),
	}
	data, err := json.MarshalIndent(theme, "", "    ")
	return append(data, '\n'), err
}

func hexes(in map[string]tokens.Color) map[string]string {
	out := make(map[string]string, len(in))
	for name, c := range in {
		out[name] = c.Hex()
	}
	return out
}
