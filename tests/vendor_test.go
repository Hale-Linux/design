package tests

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The colours of the brand and the makers of the palettes are copies inside vendor/. Go only looks whether the
// list of modules fits, never whether the files are those of today, so an old copy would build a program with
// old colours and nobody would notice. Next to the other repositories the copies can be compared, without the
// network.
func TestCopiesInVendorAreUpToDate(t *testing.T) {
	for _, name := range []string{"brand", "terminal", "theme"} {
		t.Run(name, func(t *testing.T) {
			copies, source := filepath.Join("../vendor/github.com/Hale-Linux", name), filepath.Join("../..", name)
			if _, err := os.Stat(filepath.Join(source, "go.mod")); err != nil {
				t.Skipf("the repository %s is not next to this one, so its copy was not compared", name)
			}
			old := func(path string) { t.Errorf("vendor/ is older than ../%s/%s: run go mod vendor", name, path) }
			err := filepath.WalkDir(copies, func(path string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				inside, err := filepath.Rel(copies, path)
				if err != nil {
					return err
				}
				if e.IsDir() { // a file that is new there is missing here
					all, _ := filepath.Glob(filepath.Join(source, inside, "*.go"))
					here, _ := filepath.Glob(filepath.Join(path, "*.go"))
					for _, file := range all {
						_, err := os.Stat(filepath.Join(path, filepath.Base(file)))
						if len(here) > 0 && err != nil && !strings.HasSuffix(file, "_test.go") {
							old(filepath.Join(inside, filepath.Base(file)))
						}
					}
					return nil
				}
				switch e.Name() {
				case "Makefile", "README.md", ".gitignore": // nothing of them gets into the program
					return nil
				}
				mine, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if theirs, err := os.ReadFile(filepath.Join(source, inside)); err != nil || !bytes.Equal(mine, theirs) {
					old(inside)
				}
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
}
