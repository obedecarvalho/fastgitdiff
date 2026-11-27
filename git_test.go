package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}
func TestComparisons(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Teste")
	runGit(t, dir, "config", "user.email", "teste@example.com")
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "arquivo"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("um\n")
	runGit(t, dir, "add", "arquivo")
	runGit(t, dir, "commit", "-qm", "primeiro")
	write("um\ndois\n")
	runGit(t, dir, "add", "arquivo")
	write("um\ndois\ntres\n")
	if err := os.WriteFile(filepath.Join(dir, "novo"), []byte("novo"), 0600); err != nil {
		t.Fatal(err)
	}
	r := repository{dir: dir}
	head := endpoint{"tree", "HEAD", "HEAD"}
	index := endpoint{kind: "index"}
	work := endpoint{kind: "work"}
	for _, tc := range []struct {
		a, b     endpoint
		add, del string
	}{{head, index, "1", "0"}, {index, head, "0", "1"}, {index, work, "1", "0"}, {work, index, "0", "1"}, {head, work, "2", "0"}, {work, head, "0", "2"}} {
		f, err := r.stats(context.Background(), tc.a, tc.b)
		if err != nil {
			t.Fatal(err)
		}
		if len(f) != 1 || f[0].path != "arquivo" || f[0].status != "M" || f[0].added != tc.add || f[0].deleted != tc.del {
			t.Fatalf("%s -> %s: %+v", tc.a.kind, tc.b.kind, f)
		}
	}
}
func TestUnbornRepository(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	r := repository{dir: dir}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	opts, _, _, err := r.options(context.Background(), "Commits", "", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(opts) != 0 {
		t.Fatalf("options: %+v", opts)
	}
	if _, err := r.stats(context.Background(), endpoint{kind: "index"}, endpoint{kind: "work"}); err != nil {
		t.Fatal(err)
	}
}
func TestRenameParsing(t *testing.T) {
	f := parseNumstat([]byte("1\t2\t\x00antigo\x00novo\x00"))
	s := parseStatuses([]byte("R090\x00antigo\x00novo\x00"))
	if len(f) != 1 || f[0].old != "antigo" || f[0].path != "novo" || s["novo"] != "R090" {
		t.Fatalf("%+v %+v", f, s)
	}
}
func TestSameEndpoint(t *testing.T) {
	if _, err := diffArgs(endpoint{kind: "index"}, endpoint{kind: "index"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestReferencesShowCommit(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Teste")
	runGit(t, dir, "config", "user.email", "teste@example.com")
	runGit(t, dir, "commit", "--allow-empty", "-qm", "assunto do commit")
	runGit(t, dir, "branch", "exemplo")
	runGit(t, dir, "update-ref", "refs/remotes/origin/example", "HEAD")
	runGit(t, dir, "tag", "leve")
	runGit(t, dir, "tag", "-a", "anotada", "-m", "mensagem da tag")
	hash := runGit(t, dir, "rev-parse", "--short", "HEAD")
	r := repository{dir: dir}
	for _, group := range []string{"Branches", "Remotes", "Tags"} {
		options, _, _, err := r.options(context.Background(), group, "", 0, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(options) == 0 {
			t.Fatalf("%s is empty", group)
		}
		for _, option := range options {
			if group == "Remotes" && !strings.HasPrefix(option.label, "Remote: ") {
				t.Fatalf("unexpected remote label: %s", option.label)
			}
			if !strings.Contains(option.label, "("+hash+" assunto do commit)") {
				t.Fatalf("%s: %s", group, option.label)
			}
			if !strings.Contains(option.label, "[HEAD]") {
				t.Fatalf("%s without HEAD: %s", group, option.label)
			}
		}
	}
	commits, _, _, err := r.options(context.Background(), "Commits", "", 0, false)
	if err != nil || len(commits) != 1 || !strings.Contains(commits[0].label, "[HEAD]") {
		t.Fatalf("commits: %+v, %v", commits, err)
	}
	m := model{repo: r}
	m.showGroups()
	if len(m.options) < 3 || !strings.Contains(m.options[2].label, "("+hash+" assunto do commit)") {
		t.Fatalf("HEAD: %+v", m.options)
	}
}

func TestFuzzyMatch(t *testing.T) {
	for _, tc := range []struct {
		text, query string
		want        bool
	}{
		{"feature/login", "flg", true}, {"Correção de Bug", "cçbug", true},
		{"arquivo.go", "gz", false}, {"algo", "", true}, {"", "x", false},
	} {
		if got := fuzzyMatch(tc.text, tc.query); got != tc.want {
			t.Errorf("fuzzyMatch(%q,%q) = %v", tc.text, tc.query, got)
		}
	}
}

func TestOptionPaginationCount(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Teste")
	runGit(t, dir, "config", "user.email", "teste@example.com")
	runGit(t, dir, "commit", "--allow-empty", "-qm", "inicial")
	for i := 0; i < 101; i++ {
		runGit(t, dir, "branch", fmt.Sprintf("teste-%03d", i))
	}
	r := repository{dir: dir}
	items, more, _, err := r.options(context.Background(), "Branches", "teste-", 0, false)
	if err != nil || len(items) != 100 || !more {
		t.Fatalf("page: %d %v %v", len(items), more, err)
	}
	_, _, count, err := r.options(context.Background(), "Branches", "teste-", 0, true)
	if err != nil || count != 101 {
		t.Fatalf("count: %d %v", count, err)
	}
}
