package frnlgo

import "testing"

func TestFrnlGO(t *testing.T) {
	a11y := AccessibilityContract{Role: "button", Label: "Save", Focusable: true, Live: "off"}
	if !a11y.Valid() {
		t.Fatal("AccessibilityContract should be valid")
	}
	f := NewFrontendFacade()
	f.RegisterComponent("SaveBtn", "0.1.0")
	if !f.HasComponent("SaveBtn") {
		t.Fatal("HasComponent failed")
	}
	f.RegisterRoute("/home/", "HomeView")
	if tgt, ok := f.Navigate("/home"); !ok || tgt != "HomeView" {
		t.Fatal("Navigate failed")
	}
	if !f.SetTheme("dark") || f.Token("bg") != "#111111" {
		t.Fatal("ThemeManager failed")
	}
	f.Mount("SaveBtn")
	if len(f.Mounted()) != 1 {
		t.Fatal("Mount failed")
	}
}
