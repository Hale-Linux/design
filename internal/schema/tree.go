// Package schema says what a design may hold: the fields, their limits and what is refused.
//
// A design is kept flat inside the program, one entry for every single choice ("strip.height"), so that laying a
// part over it, taking a field back and finding out what changed are operations on a map.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Flat is a design with one entry for every choice. The values are string, float64, bool or []any of strings.
type Flat map[string]any

// Clone returns a copy that can be changed.
func (f Flat) Clone() Flat {
	if f == nil {
		return Flat{}
	}
	return maps.Clone(f)
}

// Below returns the paths that are p or lie below it, sorted.
func (f Flat) Below(p string) []string {
	var out []string
	for k := range f {
		if k == p || strings.HasPrefix(k, p+".") {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// Text, Number, Yes and List read a value and return the default when it is not there.
func (f Flat) Text(p, or string) string {
	if v, ok := f[p].(string); ok {
		return v
	}
	return or
}

func (f Flat) Number(p string, or float64) float64 {
	if v, ok := f[p].(float64); ok {
		return v
	}
	return or
}

func (f Flat) Yes(p string, or bool) bool {
	if v, ok := f[p].(bool); ok {
		return v
	}
	return or
}

func (f Flat) List(p string) []string {
	l, _ := f[p].([]any)
	var out []string
	for _, v := range l {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// MaxInput is the size of the largest design that is read.
const MaxInput = 64 << 10

// Read takes a JSON object apart. An empty object inside a design has no effect.
func Read(r io.Reader) (Flat, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxInput+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxInput {
		return nil, errors.New("a design is never larger than 64 KiB")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	var tree map[string]any
	if err := d.Decode(&tree); err != nil {
		return nil, fmt.Errorf("this is not a JSON object: %w", err)
	}
	if d.More() {
		return nil, errors.New("there is something after the JSON object")
	}
	if tree == nil {
		return nil, errors.New("this is not a JSON object but null; to take everything back use reset")
	}
	flat := Flat{}
	flatten(flat, "", tree)
	return flat, nil
}

func flatten(out Flat, at string, tree map[string]any) {
	for k, v := range tree {
		p := k
		if at != "" {
			p = at + "." + k
		}
		if below, ok := v.(map[string]any); ok {
			flatten(out, p, below)
			continue
		}
		out[p] = v
	}
}

// Tree is the opposite of Read.
func (f Flat) Tree() map[string]any {
	tree := map[string]any{}
	for p, v := range f {
		at := tree
		parts := strings.Split(p, ".")
		if rest, ok := strings.CutPrefix(p, "keys."); ok { // names of applications have dots
			parts = []string{"keys", rest}
		}
		for _, part := range parts[:len(parts)-1] {
			next, ok := at[part].(map[string]any)
			if !ok {
				next = map[string]any{}
				at[part] = next
			}
			at = next
		}
		at[parts[len(parts)-1]] = v
	}
	return tree
}

// Lay puts a part over a design: what the part names replaces the choice, null takes it back.
func (f Flat) Lay(part Flat) Flat {
	out := f.Clone()
	for p, v := range part {
		if v == nil {
			for _, k := range out.Below(p) {
				delete(out, k)
			}
		}
	}
	for p, v := range part {
		if v != nil {
			out[p] = v
		}
	}
	return out
}

// Changed lists the paths in which two designs differ, sorted.
func Changed(a, b Flat) []string {
	var out []string
	for p, v := range a {
		if w, ok := b[p]; !ok || !reflect.DeepEqual(v, w) {
			out = append(out, p)
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}
