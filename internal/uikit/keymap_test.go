package uikit

import (
	"strconv"
	"testing"
)

func TestKeymapFirstPriorityWinsAndReportsConflicts(t *testing.T) {
	shared := Chord{Key: "a", Ctrl: true}
	m, err := NewKeymap([]KeyBinding{
		{Action: "first", Chord: shared},
		{Action: "second", Chord: shared},
		{Action: "other", Chord: Chord{Key: "b", Alt: true}},
	})
	if err != nil {
		t.Fatalf("NewKeymap: %v", err)
	}
	if action, ok := m.Resolve(Chord{Key: "A", Ctrl: true}); !ok || action != "first" {
		t.Fatalf("Resolve = %q, %v; want first, true", action, ok)
	}
	conflicts := m.Conflicts()
	if len(conflicts) != 1 {
		t.Fatalf("len(Conflicts) = %d, want 1", len(conflicts))
	}
	if len(conflicts[0].Actions) != 2 || conflicts[0].Actions[0] != "first" || conflicts[0].Actions[1] != "second" {
		t.Fatalf("conflict actions = %v, want [first second]", conflicts[0].Actions)
	}
	if err := m.Set("second", Chord{}); err != nil {
		t.Fatalf("clear second: %v", err)
	}
	if conflicts := m.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("conflicts after clearing = %v, want none", conflicts)
	}
	if _, ok := m.Chord("second"); ok {
		t.Fatal("cleared action still has a chord")
	}
}

func TestKeymapRebindKeepsPriority(t *testing.T) {
	m, err := NewKeymap([]KeyBinding{
		{Action: "first", Chord: Chord{Key: "a", Ctrl: true}},
		{Action: "second", Chord: Chord{Key: "b", Ctrl: true}},
	})
	if err != nil {
		t.Fatalf("NewKeymap: %v", err)
	}
	if err := m.Set("first", Chord{Key: "b", Ctrl: true}); err != nil {
		t.Fatalf("rebind first: %v", err)
	}
	if action, ok := m.Resolve(Chord{Key: "b", Ctrl: true}); !ok || action != "first" {
		t.Fatalf("Resolve after rebind = %q, %v; want first, true", action, ok)
	}
}

func TestKeymapCapIsEnforced(t *testing.T) {
	bindings := make([]KeyBinding, KeymapCap+1)
	for i := range bindings {
		bindings[i] = KeyBinding{Action: strconv.Itoa(i), Chord: Chord{Key: "a", Ctrl: true}}
	}
	if _, err := NewKeymap(bindings); err != ErrKeymapFull {
		t.Fatalf("NewKeymap over cap error = %v, want ErrKeymapFull", err)
	}
}
