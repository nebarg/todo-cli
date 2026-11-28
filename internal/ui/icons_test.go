package ui

import "testing"

// TestEveryIconIsDescribed checks the icon table gives every icon a key, a
// description and a glyph in every set, as one it leaves out isn't a compile
// error but an icon with none.
func TestEveryIconIsDescribed(t *testing.T) {
	keys := map[string]Icon{}
	for i := range IconCount {
		if i.String() == "" || i.About() == "" {
			t.Errorf("icon %d has key %q and about %q", int(i), i, i.About())
		}
		if other, ok := keys[i.String()]; ok {
			t.Errorf("icons %d and %d share the key %q", int(other), int(i), i)
		}
		keys[i.String()] = i
	}
	for _, name := range iconSets {
		set, ok := IconSet(name)
		if !ok {
			t.Fatalf("IconSet(%q) found no set", name)
		}
		for i, glyph := range set {
			if glyph == "" {
				t.Errorf("the %s set has no glyph for %s", name, Icon(i))
			}
		}
	}
	if _, ok := IconSet("emoji"); ok {
		t.Error(`IconSet("emoji") found a set`)
	}
}
