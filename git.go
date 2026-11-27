package main

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type endpoint struct{ kind, ref, label string }
type fileStat struct{ path, old, status, added, deleted string }
type repository struct{ dir, tool string }

func fuzzyMatch(text, query string) bool {
	q := []rune(strings.ToLower(query))
	if len(q) == 0 {
		return true
	}
	i := 0
	for _, r := range strings.ToLower(text) {
		if r == q[i] {
			i++
			if i == len(q) {
				return true
			}
		}
	}
	return false
}

func (r repository) git(ctx context.Context, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, "git", args...)
	c.Dir = r.dir
	out, err := c.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("git: %s", strings.TrimSpace(string(e.Stderr)))
		}
		return nil, err
	}
	return out, nil
}
func (r repository) validate() error {
	version, err := r.git(context.Background(), "--version")
	if err != nil {
		return fmt.Errorf("Git não encontrado: %w", err)
	}
	var major, minor int
	if _, err := fmt.Sscanf(string(version), "git version %d.%d", &major, &minor); err != nil || major < 2 || (major == 2 && minor < 43) {
		return fmt.Errorf("Git 2.43 ou superior é necessário (encontrado: %s)", strings.TrimSpace(string(version)))
	}
	out, err := r.git(context.Background(), "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		return fmt.Errorf("o caminho não está em um repositório Git com diretório de trabalho")
	}
	return nil
}

// diffArgs describes the same ordered comparison for git diff and git difftool.
func diffArgs(a, b endpoint) ([]string, error) {
	if a.kind == "" || b.kind == "" {
		return nil, fmt.Errorf("selecione os dois estados")
	}
	if a.kind == b.kind && a.ref == b.ref {
		return nil, fmt.Errorf("selecione estados diferentes")
	}
	if a.kind == "tree" && b.kind == "tree" {
		return []string{a.ref, b.ref}, nil
	}
	if a.kind == "tree" && b.kind == "index" {
		return []string{"--cached", a.ref}, nil
	}
	if a.kind == "index" && b.kind == "tree" {
		return []string{"--cached", "-R", b.ref}, nil
	}
	if a.kind == "tree" && b.kind == "work" {
		return []string{a.ref}, nil
	}
	if a.kind == "work" && b.kind == "tree" {
		return []string{"-R", b.ref}, nil
	}
	if a.kind == "index" && b.kind == "work" {
		return nil, nil
	}
	if a.kind == "work" && b.kind == "index" {
		return []string{"-R"}, nil
	}
	return nil, fmt.Errorf("combinação de estados não suportada")
}
func parseNumstat(data []byte) []fileStat {
	parts := strings.Split(string(data), "\x00")
	var files []fileStat
	for i := 0; i < len(parts); i++ {
		if parts[i] == "" {
			continue
		}
		p := strings.SplitN(parts[i], "\t", 3)
		if len(p) != 3 {
			continue
		}
		f := fileStat{added: p[0], deleted: p[1], path: p[2]}
		if f.path == "" && i+2 < len(parts) {
			f.old = parts[i+1]
			f.path = parts[i+2]
			i += 2
		}
		files = append(files, f)
	}
	return files
}
func parseStatuses(data []byte) map[string]string {
	parts := strings.Split(string(data), "\x00")
	result := map[string]string{}
	for i := 0; i < len(parts); i++ {
		s := parts[i]
		if s == "" || i+1 >= len(parts) {
			continue
		}
		i++
		path := parts[i]
		if (strings.HasPrefix(s, "R") || strings.HasPrefix(s, "C")) && i+1 < len(parts) {
			i++
			path = parts[i]
		}
		result[path] = s
	}
	return result
}
func (r repository) stats(ctx context.Context, a, b endpoint) ([]fileStat, error) {
	args, err := diffArgs(a, b)
	if err != nil {
		return nil, err
	}
	base := append([]string{"diff", "--no-ext-diff"}, args...)
	n, err := r.git(ctx, append(append([]string{}, base...), "--numstat", "-z", "--")...)
	if err != nil {
		return nil, err
	}
	s, err := r.git(ctx, append(append([]string{}, base...), "--name-status", "-z", "--")...)
	if err != nil {
		return nil, err
	}
	statuses := parseStatuses(s)
	files := parseNumstat(n)
	for i := range files {
		files[i].status = statuses[files[i].path]
	}
	return files, nil
}
func (r repository) options(ctx context.Context, group, query string, offset int, countAll bool) ([]endpoint, bool, int, error) {
	const page = 100
	headOutput, _ := r.git(ctx, "rev-parse", "--verify", "HEAD^{commit}")
	head := strings.TrimSpace(string(headOutput))
	var result []endpoint
	seen := 0
	more := false
	add := func(e endpoint) bool {
		if !fuzzyMatch(e.label, query) && !fuzzyMatch(e.ref, query) {
			return true
		}
		if !countAll && seen >= offset && len(result) < page {
			result = append(result, e)
		}
		seen++
		if !countAll && seen > offset+page {
			more = true
			return false
		}
		return true
	}
	if group != "Commits" {
		refs := map[string]string{"Branches": "refs/heads/", "Remotas": "refs/remotes/", "Tags": "refs/tags/"}
		prefix, ok := refs[group]
		if !ok {
			return nil, false, 0, fmt.Errorf("tipo desconhecido: %s", group)
		}
		format := "%(refname)%09%(refname:short)%09%(if)%(*objectname)%(then)%(*objectname)%(else)%(objectname)%(end)%09%(if)%(*objectname)%(then)%(*objectname:short) %(*subject)%(else)%(objectname:short) %(subject)%(end)"
		c := exec.CommandContext(ctx, "git", "for-each-ref", "--format="+format, prefix)
		c.Dir = r.dir
		pipe, err := c.StdoutPipe()
		if err != nil {
			return nil, false, 0, err
		}
		if err = c.Start(); err != nil {
			return nil, false, 0, err
		}
		scan := bufio.NewScanner(pipe)
		stop := false
		for scan.Scan() {
			p := strings.SplitN(scan.Text(), "\t", 4)
			if len(p) != 4 {
				continue
			}
			typ := "Branch"
			if strings.HasPrefix(p[0], "refs/remotes/") {
				typ = "Remota"
			}
			if strings.HasPrefix(p[0], "refs/tags/") {
				typ = "Tag"
			}
			marker := ""
			if head != "" && p[2] == head {
				marker = " [HEAD]"
			}
			if !add(endpoint{"tree", p[0], typ + ": " + p[1] + marker + " (" + strings.TrimSpace(p[3]) + ")"}) {
				stop = true
				break
			}
		}
		if stop {
			_ = c.Process.Kill()
		}
		scanErr := scan.Err()
		waitErr := c.Wait()
		if !stop && scanErr != nil {
			return nil, false, 0, scanErr
		}
		if !stop && waitErr != nil {
			return nil, false, 0, waitErr
		}
		if stop {
			return result, more, seen, nil
		}
		return result, more, seen, nil
	}
	// Stream history from local branches, tags and HEAD without retaining it all.
	logArgs := []string{"log", "--branches", "--tags", "--format=%H%x09%h%x09%as%x09%s"}
	if _, err := r.git(ctx, "rev-parse", "--verify", "HEAD^{commit}"); err == nil {
		logArgs = append(logArgs, "HEAD")
	}
	c := exec.CommandContext(ctx, "git", logArgs...)
	c.Dir = r.dir
	pipe, err := c.StdoutPipe()
	if err != nil {
		return nil, false, 0, err
	}
	if err = c.Start(); err != nil {
		return nil, false, 0, err
	}
	scan := bufio.NewScanner(pipe)
	scan.Buffer(make([]byte, 4096), 1024*1024)
	stop := false
	for scan.Scan() {
		p := strings.SplitN(scan.Text(), "\t", 4)
		if len(p) != 4 {
			continue
		}
		marker := ""
		if head != "" && p[0] == head {
			marker = " [HEAD]"
		}
		e := endpoint{"tree", p[0], "Commit: " + p[1] + marker + " " + p[2] + " " + p[3]}
		if !add(e) {
			stop = true
			break
		}
	}
	if stop {
		_ = c.Process.Kill()
	}
	scanErr := scan.Err()
	waitErr := c.Wait()
	if !stop && scanErr != nil {
		return nil, false, 0, scanErr
	}
	if !stop && waitErr != nil { // An unborn repository has no history.
		if _, e := r.git(ctx, "rev-parse", "--verify", "HEAD^{commit}"); e == nil {
			return nil, false, 0, waitErr
		}
	}
	return result, more, seen, nil
}
func totals(files []fileStat) (int, int) {
	a, d := 0, 0
	for _, f := range files {
		n, _ := strconv.Atoi(f.added)
		a += n
		n, _ = strconv.Atoi(f.deleted)
		d += n
	}
	return a, d
}
