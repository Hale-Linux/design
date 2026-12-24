package live

import "testing"

// Plasma 6.8 gives "next activity" Meta+A and says that it has no usual key. Taken at its word, the key would look like
// a choice of the person, and the stream of Hale would never hear it.
func TestTheKeyOfTheMakerIsKnown(t *testing.T) {
	for _, c := range []struct{ component, action, told, want string }{
		{"plasmashell", "next activity", "", "Meta+A"},
		{"plasmashell", "previous activity", "", "Meta+Shift+A"},
		{"plasmashell", "next activity", "Meta+Tab", "Meta+Tab"},
		{"plasmashell", "show dashboard", "", ""},
		{"kwin", "next activity", "", ""},
	} {
		if got := usualOf(c.component, c.action, c.told); got != c.want {
			t.Errorf("%s/%s told as %q: %q, want %q", c.component, c.action, c.told, got, c.want)
		}
	}
}
