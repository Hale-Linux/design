// Command hale-design changes how Hale looks and behaves for one person, and takes it back. See README.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/Hale-Linux/design/internal/app"
	"github.com/Hale-Linux/design/internal/live"
	"github.com/Hale-Linux/design/internal/plan"
	"github.com/Hale-Linux/design/internal/schema"
)

const usage = `usage: hale-design COMMAND

  schema                      every field of a design, with its limits
  show                        what was chosen, and what came out of it
  apply [--dry-run] < JSON    lay a part over the design
  reset [--dry-run] [FIELD…]  back to the default, whole or in part
  undo [ID]                   back to the state before a change
  history                     the last changes
  list                        designs that can be loaded
  load [--dry-run] NAME       take one of them
  save NAME                   keep the present one
  palette PICTURE             the main colours of a picture
  refresh                     bring everything up to the present defaults (at login)
`

var errUsage = errors.New("usage")

func main() {
	out, err := run(os.Args[1:])
	if errors.Is(err, errUsage) {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(64)
	}
	if err != nil {
		// Whoever called reads JSON, also about what nobody expected.
		fmt.Fprintln(os.Stderr, "hale-design:", err)
		out = app.Answer{Errors: []schema.Problem{{Field: "", Text: err.Error()}}}
	}
	raw, bad := out.([]byte)
	if !bad {
		if raw, err = json.MarshalIndent(out, "", "  "); err != nil {
			fmt.Fprintln(os.Stderr, "hale-design:", err)
			os.Exit(1)
		}
	}
	fmt.Println(string(raw))
	if a, ok := out.(app.Answer); ok && !a.OK {
		os.Exit(1)
	}
}

func run(args []string) (any, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	if os.Geteuid() == 0 {
		return nil, errors.New("a design belongs to a person; do not run this as the administrator")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	world := plan.Find(home, os.Getenv)
	a := app.App{World: world, Desktop: &live.Plasma{Config: world.Config}, Fonts: fonts, Now: time.Now, Step: func(string) {}}
	cmd, rest := args[0], args[1:]
	dry := false
	if at := slices.Index(rest, "--dry-run"); at >= 0 && slices.Contains([]string{"apply", "reset", "load"}, cmd) {
		dry, rest = true, slices.Delete(slices.Clone(rest), at, at+1)
	}
	if slices.ContainsFunc(rest, func(s string) bool { return strings.HasPrefix(s, "-") }) {
		return nil, errUsage
	}
	switch {
	case cmd == "schema" && len(rest) == 0:
		return schema.Describe()
	case cmd == "show" && len(rest) == 0:
		return a.Show()
	case cmd == "apply" && len(rest) == 0:
		return a.Apply(os.Stdin, dry)
	case cmd == "reset":
		return a.Reset(rest, dry)
	case cmd == "undo" && len(rest) <= 1:
		return a.Undo(strings.Join(rest, ""))
	case cmd == "history" && len(rest) == 0:
		return a.History(), nil
	case cmd == "list" && len(rest) == 0:
		return a.List()
	case cmd == "load" && len(rest) == 1:
		return a.Load(rest[0], dry)
	case cmd == "save" && len(rest) == 1:
		return a.Save(rest[0])
	case cmd == "palette" && len(rest) == 1:
		return a.Palette(rest[0])
	case cmd == "refresh" && len(rest) == 0:
		return a.Refresh()
	}
	return nil, errUsage
}

// fonts asks fontconfig for the families that are installed.
func fonts() []string {
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	raw, err := exec.CommandContext(ctx, "fc-list", "--format", "%{family}\n").Output()
	if err != nil {
		return nil
	}
	var out []string
	for f := range strings.FieldsFuncSeq(string(raw), func(r rune) bool { return r == ',' || r == '\n' }) {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out
}
