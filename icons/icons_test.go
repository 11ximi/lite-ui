package icons

import "testing"

func TestBuiltinAndCustomIcons(t *testing.T) {
	for _, name := range []string{"install", "folder", "globe", "trash", "check", "alert", "music", "terminal"} {
		if !Has(name) {
			t.Fatalf("expected builtin icon %q", name)
		}
		svg1 := Get(name)
		svg2 := Get(name)
		if svg1 == nil || svg1 != svg2 {
			t.Fatalf("expected cached non-nil SVG for %q", name)
		}
	}
	if Get("does-not-exist") != nil {
		t.Fatal("expected nil for unknown icon")
	}
	Register("custom-test-dot", `<circle cx="12" cy="12" r="4"/>`)
	if Get("custom-test-dot") == nil {
		t.Fatal("expected registered custom icon to resolve")
	}
	if !IsCore("settings") || IsCore("music") || IsCore("custom-test-dot") {
		t.Fatal("unexpected IsCore classification")
	}
	RegisterAll(map[string]string{
		"custom-batch-a": `<circle cx="12" cy="12" r="3"/>`,
		"custom-batch-b": `<rect x="4" y="4" width="16" height="16" rx="2"/>`,
	})
	if Get("custom-batch-a") == nil || Get("custom-batch-b") == nil {
		t.Fatal("expected batch registered icons to resolve")
	}
}
