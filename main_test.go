package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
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

func TestHeadParentShortcut(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Teste")
	runGit(t, dir, "config", "user.email", "teste@example.com")
	runGit(t, dir, "commit", "--allow-empty", "-qm", "primeiro")
	m := model{repo: repository{dir: dir}}
	m.showGroups()
	for _, e := range m.options {
		if e.ref == "HEAD~1" {
			t.Fatal("HEAD~1 não deve aparecer sem commit anterior")
		}
	}
	runGit(t, dir, "commit", "--allow-empty", "-qm", "segundo")
	m.showGroups()
	found := false
	for _, e := range m.options {
		if e.ref == "HEAD~1" {
			found = true
			if !strings.Contains(e.label, "primeiro") {
				t.Fatalf("label: %s", e.label)
			}
		}
	}
	if !found {
		t.Fatal("atalho HEAD~1 ausente")
	}
}

func TestClearSelections(t *testing.T) {
	m := model{from: endpoint{kind: "tree", ref: "HEAD"}, to: endpoint{kind: "index"}, files: []fileStat{{path: "arquivo"}}, loading: true, request: 1}
	v, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = v.(model)
	if m.from.kind != "" || m.to.kind != "" || len(m.files) != 0 || m.loading || m.request != 2 {
		t.Fatalf("clear: %+v", m)
	}
}
