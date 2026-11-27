package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"testing"
)

func TestGroupedSelector(t *testing.T) {
	m := model{}
	v, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = v.(model)
	if cmd != nil || !m.choosing || m.group != "" || len(m.options) < 6 || m.options[0].kind != "index" || m.options[1].kind != "work" {
		t.Fatalf("menu: %+v", m)
	}
	for m.options[m.cursor].kind != "group" {
		v, cmd = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = v.(model)
	}
	v, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = v.(model)
	if cmd == nil || m.group != "Branches" || !m.loading {
		t.Fatalf("group: %+v", m)
	}
	v, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = v.(model)
	if m.group != "" || !m.choosing || len(m.options) < 6 || m.loading {
		t.Fatalf("back: %+v", m)
	}
	v, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = v.(model)
	if m.choosing {
		t.Fatal("esc should close the selector")
	}
}
