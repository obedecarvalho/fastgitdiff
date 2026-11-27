package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	addedStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	deletedStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	modifiedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	otherChangeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	detailStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	headStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)
)

func endpointLabel(e endpoint) string {
	if e.kind == "" {
		return "(selecione)"
	}
	label := e.label
	if strings.HasPrefix(e.ref, "refs/") || e.ref == "HEAD" || e.ref == "HEAD~1" {
		if i := strings.Index(e.label, " ("); i >= 0 {
			label = e.label[:i] + detailStyle.Render(e.label[i:])
		}
	}
	return strings.Replace(label, "[HEAD]", headStyle.Render("[HEAD]"), 1)
}

func statusStyle(status string) lipgloss.Style {
	if strings.HasPrefix(status, "A") {
		return addedStyle
	}
	if strings.HasPrefix(status, "D") {
		return deletedStyle
	}
	if strings.HasPrefix(status, "M") {
		return modifiedStyle
	}
	return otherChangeStyle
}

type optionsMsg struct {
	id    int
	items []endpoint
	more  bool
	err   error
}
type countMsg struct {
	id, total int
	err       error
}
type statsMsg struct {
	id    int
	files []fileStat
	err   error
}
type toolMsg struct{ err error }
type model struct {
	repo                       repository
	from, to                   endpoint
	focus                      int // 0/1 selectors, 2 files
	choosing, filtering        bool
	query, filter, group       string
	options                    []endpoint
	offset, cursor, fileCursor int
	more, loading              bool
	totalPages                 int
	files                      []fileStat
	message                    string
	width, height              int
	request                    int
	cancel                     context.CancelFunc
}

func (m model) Init() tea.Cmd { return nil }
func (m *model) invalidate() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.request++
	m.loading = false
}
func (m *model) loadOptions() tea.Cmd {
	m.invalidate()
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.loading = true
	m.totalPages = -1
	id := m.request
	r, g, q, o := m.repo, m.group, m.query, m.offset
	return tea.Batch(
		func() tea.Msg {
			items, more, _, err := r.options(ctx, g, q, o, false)
			return optionsMsg{id, items, more, err}
		},
		func() tea.Msg { _, _, count, err := r.options(ctx, g, q, 0, true); return countMsg{id, count, err} },
	)
}
func (m *model) showGroups() {
	m.invalidate()
	m.group, m.query, m.message = "", "", ""
	m.offset, m.cursor = 0, 0
	m.more = false
	m.options = []endpoint{{kind: "index", label: "Staged (índice)"}, {kind: "work", label: "Diretório de trabalho"}}
	if commit, err := m.repo.git(context.Background(), "log", "-1", "--format=%h %s", "HEAD"); err == nil {
		m.options = append(m.options, endpoint{kind: "tree", ref: "HEAD", label: "HEAD (" + strings.TrimSpace(string(commit)) + ")"})
	}
	if commit, err := m.repo.git(context.Background(), "log", "-1", "--format=%h %s", "HEAD~1"); err == nil {
		m.options = append(m.options, endpoint{kind: "tree", ref: "HEAD~1", label: "HEAD~1 (" + strings.TrimSpace(string(commit)) + ")"})
	}
	m.options = append(m.options, endpoint{kind: "group", label: "Branches"}, endpoint{kind: "group", label: "Commits"}, endpoint{kind: "group", label: "Remotas"}, endpoint{kind: "group", label: "Tags"})
}
func (m *model) loadStats() tea.Cmd {
	m.invalidate()
	m.files = nil
	m.fileCursor = 0
	m.message = ""
	if _, err := diffArgs(m.from, m.to); err != nil {
		m.message = err.Error()
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.loading = true
	id := m.request
	r, a, b := m.repo, m.from, m.to
	return func() tea.Msg { f, e := r.stats(ctx, a, b); return statsMsg{id, f, e} }
}
func (m model) visible() []fileStat {
	var f []fileStat
	for _, v := range m.files {
		if fuzzyMatch(v.path, m.filter) || fuzzyMatch(v.old, m.filter) {
			f = append(f, v)
		}
	}
	return f
}
func (m model) open(all bool) (tea.Model, tea.Cmd) {
	if m.loading || len(m.files) == 0 {
		return m, nil
	}
	if m.repo.tool == "" {
		_, diffErr := m.repo.git(context.Background(), "config", "--get", "diff.tool")
		_, mergeErr := m.repo.git(context.Background(), "config", "--get", "merge.tool")
		if diffErr != nil && mergeErr != nil {
			m.message = "Configure diff.tool no Git ou informe --tool"
			return m, nil
		}
	}
	args, err := diffArgs(m.from, m.to)
	if err != nil {
		m.message = err.Error()
		return m, nil
	}
	cmdargs := []string{"difftool", "--no-prompt"}
	if m.repo.tool != "" {
		cmdargs = append(cmdargs, "--tool="+m.repo.tool)
	}
	if all {
		cmdargs = append(cmdargs, "--dir-diff")
	}
	cmdargs = append(cmdargs, args...)
	cmdargs = append(cmdargs, "--")
	if !all {
		f := m.visible()
		if m.fileCursor >= len(f) {
			return m, nil
		}
		if f[m.fileCursor].old != "" {
			cmdargs = append(cmdargs, ":(literal)"+f[m.fileCursor].old)
		}
		cmdargs = append(cmdargs, ":(literal)"+f[m.fileCursor].path)
	}
	c := exec.Command("git", cmdargs...)
	c.Dir = m.repo.dir
	return m, tea.ExecProcess(c, func(err error) tea.Msg { return toolMsg{err} })
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case optionsMsg:
		if msg.id != m.request {
			return m, nil
		}
		m.loading = false
		m.options = msg.items
		m.more = msg.more
		if msg.err != nil {
			m.message = msg.err.Error()
		}
		if m.cursor >= len(m.options) {
			m.cursor = 0
		}
	case countMsg:
		if msg.id != m.request {
			return m, nil
		}
		if msg.err != nil {
			m.message = "Erro ao contar páginas: " + msg.err.Error()
		} else {
			m.totalPages = (msg.total + 99) / 100
		}
	case statsMsg:
		if msg.id != m.request {
			return m, nil
		}
		m.loading = false
		m.files = msg.files
		if msg.err != nil {
			m.message = msg.err.Error()
		} else if len(m.files) == 0 {
			m.message = "Nenhuma diferença encontrada"
		}
	case toolMsg:
		if msg.err != nil {
			m.message = "Falha no difftool: " + msg.err.Error()
		} else {
			m.message = "Difftool encerrado"
		}
	case tea.KeyMsg:
		k := msg.String()
		if k == "ctrl+c" {
			m.invalidate()
			return m, tea.Quit
		}
		if m.choosing {
			switch k {
			case "esc":
				if m.group != "" {
					m.showGroups()
				} else {
					m.invalidate()
					m.choosing = false
				}
				return m, nil
			case "up":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down":
				if m.cursor+1 < len(m.options) {
					m.cursor++
				}
			case "pgdown":
				if m.more {
					m.offset += 100
					m.cursor = 0
					return m, m.loadOptions()
				}
			case "pgup":
				if m.offset > 0 {
					m.offset -= 100
					m.cursor = 0
					return m, m.loadOptions()
				}
			case "enter":
				if !m.loading && m.cursor < len(m.options) {
					if m.options[m.cursor].kind == "group" {
						m.group = m.options[m.cursor].label
						m.cursor = 0
						return m, m.loadOptions()
					}
					if m.focus == 0 {
						m.from = m.options[m.cursor]
					} else {
						m.to = m.options[m.cursor]
					}
					m.choosing = false
					return m, m.loadStats()
				}
			case "backspace":
				if m.group != "" && len([]rune(m.query)) > 0 {
					r := []rune(m.query)
					m.query = string(r[:len(r)-1])
					m.offset = 0
					m.cursor = 0
					return m, m.loadOptions()
				}
			default:
				if m.group != "" && msg.Type == tea.KeyRunes {
					m.query += string(msg.Runes)
					m.offset = 0
					m.cursor = 0
					return m, m.loadOptions()
				}
			}
			return m, nil
		}
		if m.filtering {
			switch k {
			case "esc", "enter":
				m.filtering = false
			case "backspace":
				r := []rune(m.filter)
				if len(r) > 0 {
					m.filter = string(r[:len(r)-1])
				}
				m.fileCursor = 0
			default:
				if msg.Type == tea.KeyRunes {
					m.filter += string(msg.Runes)
					m.fileCursor = 0
				}
			}
			return m, nil
		}
		switch k {
		case "q":
			m.invalidate()
			return m, tea.Quit
		case "tab", "right":
			m.focus = (m.focus + 1) % 3
		case "shift+tab", "left":
			m.focus = (m.focus + 2) % 3
		case "up":
			if m.focus == 2 && m.fileCursor > 0 {
				m.fileCursor--
			}
		case "down":
			if m.focus == 2 && m.fileCursor+1 < len(m.visible()) {
				m.fileCursor++
			}
		case "enter":
			if m.focus < 2 {
				m.choosing = true
				m.showGroups()
				return m, nil
			}
			return m.open(false)
		case "a":
			return m.open(true)
		case "r":
			return m, m.loadStats()
		case "c":
			m.invalidate()
			m.from, m.to = endpoint{}, endpoint{}
			m.files = nil
			m.fileCursor = 0
			m.message = ""
		case "x":
			m.from, m.to = m.to, m.from
			return m, m.loadStats()
		case "/":
			m.filtering = true
			m.focus = 2
		}
	}
	return m, nil
}
func label(e endpoint) string {
	return endpointLabel(e)
}
func (m model) View() string {
	var b strings.Builder
	b.WriteString("fastgitdiff — comparação Git\n\n")
	mark := func(i int) string {
		if m.focus == i {
			return ">"
		}
		return " "
	}
	fmt.Fprintf(&b, "%s De:   %s\n%s Para: %s\n", mark(0), label(m.from), mark(1), label(m.to))
	if m.choosing {
		if m.group == "" {
			b.WriteString("\nEscolha o tipo:\n")
		} else {
			page, total := m.offset/100+1, "?"
			if m.totalPages >= 0 {
				total = fmt.Sprint(m.totalPages)
				if m.totalPages == 0 {
					page = 0
				}
			}
			fmt.Fprintf(&b, "\n%s — Buscar: %s_  (página %d/%s)\n", m.group, m.query, page, total)
		}
		if m.loading {
			b.WriteString("Carregando...\n")
		} else {
			height := m.height - 11
			if height < 3 {
				height = 10
			}
			start := 0
			if m.cursor >= height {
				start = m.cursor - height + 1
			}
			end := start + height
			if end > len(m.options) {
				end = len(m.options)
			}
			for i := start; i < end; i++ {
				p := " "
				if i == m.cursor {
					p = ">"
				}
				suffix := ""
				if m.options[i].kind == "group" {
					suffix = " ›"
				}
				fmt.Fprintf(&b, "%s %s%s\n", p, endpointLabel(m.options[i]), suffix)
			}
			if len(m.options) == 0 {
				b.WriteString("Nenhum resultado\n")
			}
		}
		b.WriteString("\n↑/↓ navegar • PgUp/PgDn páginas • Enter escolher • Esc voltar\n")
		if m.message != "" {
			fmt.Fprintf(&b, "%s\n", m.message)
		}
		return b.String()
	}
	a, d := totals(m.files)
	fmt.Fprintf(&b, "\n%s Arquivos: %d  %s %s (binários sem contagem)\n", mark(2), len(m.files), addedStyle.Render(fmt.Sprintf("+%d", a)), deletedStyle.Render(fmt.Sprintf("-%d", d)))
	fmt.Fprintf(&b, "Filtro: %s", m.filter)
	if m.filtering {
		b.WriteString("_")
	}
	b.WriteString("\n")
	files := m.visible()
	height := m.height - 11
	if height < 3 {
		height = 10
	}
	start := 0
	if m.fileCursor >= height {
		start = m.fileCursor - height + 1
	}
	end := start + height
	if end > len(files) {
		end = len(files)
	}
	for i := start; i < end; i++ {
		f := files[i]
		p := " "
		if m.focus == 2 && i == m.fileCursor {
			p = ">"
		}
		path := f.path
		if f.old != "" {
			path = f.old + " → " + f.path
		}
		added, deleted := "+"+f.added, "-"+f.deleted
		if f.added == "-" {
			added = "binário"
			deleted = ""
		} else {
			added = addedStyle.Render(added)
			deleted = deletedStyle.Render(deleted)
		}
		fmt.Fprintf(&b, "%s %s %s %s %s\n", p, statusStyle(f.status).Render(fmt.Sprintf("%-4s", f.status)), added, deleted, path)
	}
	if m.loading {
		b.WriteString("\nCarregando...\n")
	} else if m.message != "" {
		fmt.Fprintf(&b, "\n%s\n", m.message)
	}
	b.WriteString("\nTab foco • Enter selecionar/abrir • / filtrar • a todos • x inverter • c limpar • r atualizar • q sair\n")
	return b.String()
}

var version = "dev"

func main() {
	tool := flag.String("tool", "", "nome da ferramenta configurada no Git")
	showVersion := flag.Bool("version", false, "mostrar versão")
	flag.CommandLine.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "fastgitdiff %s\nUso: fastgitdiff [--tool nome] [caminho]\n\nOpções:\n  --tool nome  nome da ferramenta configurada no Git\n  --version    mostrar versão\n  --help, -h   mostrar ajuda\n", version)
	}
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--" || !strings.HasPrefix(arg, "-") || arg == "-" {
			break
		}
		if arg == "-help" || arg == "--h" || arg == "-tool" || strings.HasPrefix(arg, "-tool=") {
			fmt.Fprintf(os.Stderr, "Opção desconhecida: %s\n", arg)
			flag.CommandLine.Usage()
			os.Exit(2)
		}
		if arg == "--tool" {
			i++
		}
	}
	flag.Parse()
	if *showVersion {
		fmt.Printf("fastgitdiff %s\n", version)
		return
	}
	if flag.NArg() > 1 {
		flag.CommandLine.Usage()
		os.Exit(2)
	}
	dir := "."
	if flag.NArg() == 1 {
		dir = flag.Arg(0)
	}
	r := repository{dir: dir, tool: *tool}
	if err := r.validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(model{repo: r}, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
