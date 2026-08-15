package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/sshkey"
)

type mode int

const (
	modeList mode = iota
	modeForm
	modeConfirmDelete
	modeShowKey
)

// --- list item ---

type profileItem struct {
	entry     profile.Entry
	resolved  bool
	isDefault bool
}

func (i profileItem) Title() string {
	title := i.entry.ID
	switch {
	case i.resolved:
		title += "  ← resolved here"
	case i.isDefault:
		title += "  (default)"
	}
	return title
}

func (i profileItem) Description() string {
	return fmt.Sprintf("%s <%s>  ·  %s", i.entry.Name, i.entry.Email, i.entry.HostAlias)
}

func (i profileItem) FilterValue() string { return i.entry.ID }

// --- form ---

type formKind int

const (
	formCreate formKind = iota
	formEdit
)

type formModel struct {
	kind   formKind
	editID string
	labels []string
	inputs []textinput.Model
	focus  int
	errMsg string
}

func newForm(kind formKind, editID string, labels []string, values []string) formModel {
	fm := formModel{kind: kind, editID: editID, labels: labels}
	fm.inputs = make([]textinput.Model, len(labels))
	for i, label := range labels {
		ti := textinput.New()
		ti.Placeholder = label
		ti.Prompt = "> "
		ti.CharLimit = 200
		if i < len(values) {
			ti.SetValue(values[i])
		}
		fm.inputs[i] = ti
	}
	fm.inputs[0].Focus()
	return fm
}

func newCreateForm() formModel {
	return newForm(formCreate, "", []string{
		"id (e.g. github_personal)", "name", "email",
		"provider (github/gitlab/other)", "host (e.g. github.com)",
		"host alias (ssh config Host)", "tags (comma-separated)",
	}, nil)
}

func newEditForm(id string, p profile.Profile) formModel {
	return newForm(formEdit, id, []string{"name", "email", "tags (comma-separated)"},
		[]string{p.Name, p.Email, strings.Join(p.Tags, ",")})
}

func (f *formModel) next() {
	f.inputs[f.focus].Blur()
	f.focus = (f.focus + 1) % len(f.inputs)
	f.inputs[f.focus].Focus()
}

func (f *formModel) prev() {
	f.inputs[f.focus].Blur()
	f.focus = (f.focus - 1 + len(f.inputs)) % len(f.inputs)
	f.inputs[f.focus].Focus()
}

func (f formModel) value(i int) string { return strings.TrimSpace(f.inputs[i].Value()) }

func (f formModel) View() string {
	var b strings.Builder
	title := "New profile"
	if f.kind == formEdit {
		title = "Edit " + f.editID
	}
	b.WriteString(styleBold.Render(title) + "\n\n")
	for i, ti := range f.inputs {
		b.WriteString(styleDim.Render(f.labels[i]) + "\n")
		b.WriteString(ti.View() + "\n\n")
	}
	if f.errMsg != "" {
		b.WriteString(styleError.Render("✗ "+f.errMsg) + "\n\n")
	}
	b.WriteString(styleDim.Render("tab/shift+tab: move field · enter on last field: submit · esc: cancel"))
	return b.String()
}

// --- root model ---

type tuiModel struct {
	app       *app
	list      list.Model
	mode      mode
	form      formModel
	confirmID string
	keyText   string
	status    string
	statusErr bool
}

func buildItems(a *app) ([]list.Item, string, bool, error) {
	entries, err := a.store.List()
	if err != nil {
		return nil, "", false, err
	}
	defaultID, hasDefault, err := a.store.GetDefault()
	if err != nil {
		return nil, "", false, err
	}
	var resolvedID string
	if res, err := a.resolver.Resolve(); err == nil {
		resolvedID = res.ID
	}

	items := make([]list.Item, 0, len(entries))
	for _, e := range entries {
		items = append(items, profileItem{
			entry:     e,
			resolved:  e.ID == resolvedID,
			isDefault: hasDefault && e.ID == defaultID,
		})
	}
	return items, defaultID, hasDefault, nil
}

func (m *tuiModel) refresh() {
	items, _, _, err := buildItems(m.app)
	if err != nil {
		m.status, m.statusErr = err.Error(), true
		return
	}
	m.list.SetItems(items)
}

func (m tuiModel) selected() (profileItem, bool) {
	item, ok := m.list.SelectedItem().(profileItem)
	return item, ok
}

func (m tuiModel) Init() tea.Cmd { return nil }

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if wsm, ok := msg.(tea.WindowSizeMsg); ok {
		m.list.SetSize(wsm.Width, wsm.Height-2)
	}

	switch m.mode {
	case modeForm:
		return m.updateForm(msg)
	case modeConfirmDelete:
		return m.updateConfirm(msg)
	case modeShowKey:
		return m.updateShowKey(msg)
	default:
		return m.updateList(msg)
	}
}

func (m tuiModel) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "n":
			m.mode = modeForm
			m.form = newCreateForm()
			m.status = ""
			return m, nil
		case "e":
			if item, ok := m.selected(); ok {
				m.mode = modeForm
				m.form = newEditForm(item.entry.ID, item.entry.Profile)
				m.status = ""
			}
			return m, nil
		case "d":
			if item, ok := m.selected(); ok {
				m.mode = modeConfirmDelete
				m.confirmID = item.entry.ID
				m.status = ""
			}
			return m, nil
		case "g":
			if item, ok := m.selected(); ok {
				if _, err := m.app.resolver.UseGlobal(item.entry.ID); err != nil {
					m.status, m.statusErr = err.Error(), true
				} else {
					m.status, m.statusErr = "global default set: "+item.entry.ID, false
					m.refresh()
				}
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m tuiModel) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmd tea.Cmd
		m.form.inputs[m.form.focus], cmd = m.form.inputs[m.form.focus].Update(msg)
		return m, cmd
	}

	switch key.String() {
	case "esc":
		m.mode = modeList
		return m, nil
	case "tab", "down":
		m.form.next()
		return m, nil
	case "shift+tab", "up":
		m.form.prev()
		return m, nil
	case "enter":
		if m.form.focus < len(m.form.inputs)-1 {
			m.form.next()
			return m, nil
		}
		return m.submitForm()
	}

	var cmd tea.Cmd
	m.form.inputs[m.form.focus], cmd = m.form.inputs[m.form.focus].Update(msg)
	return m, cmd
}

func (m tuiModel) submitForm() (tea.Model, tea.Cmd) {
	if m.form.kind == formCreate {
		return m.submitCreate()
	}
	return m.submitEdit()
}

func (m tuiModel) submitCreate() (tea.Model, tea.Cmd) {
	f := m.form
	id := f.value(0)
	if err := profile.ValidateID(id); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	host := f.value(4)
	if host == "" {
		host = defaultHost(f.value(3))
	}
	hostAlias := f.value(5)
	if hostAlias == "" {
		hostAlias = strings.ReplaceAll(id, "_", "-")
	}
	var tags []string
	if raw := f.value(6); raw != "" {
		for _, t := range strings.Split(raw, ",") {
			tags = append(tags, strings.TrimSpace(t))
		}
	}

	p := profile.Profile{
		Name: f.value(1), Email: f.value(2), Provider: f.value(3),
		Host: host, HostAlias: hostAlias, Tags: tags,
	}

	if err := m.app.store.Create(id, p); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	pubKey, err := sshkey.Generate(id, p.Email, "")
	if err != nil {
		_ = m.app.store.Delete(id)
		m.form.errMsg = err.Error()
		return m, nil
	}

	entries, err := m.app.store.List()
	if err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}
	if err := sshkey.SyncConfig(entries); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	m.keyText = fmt.Sprintf("Profile %q created.\n\nPublic key (add it to %s):\n\n%s", id, p.Provider, pubKey)
	m.mode = modeShowKey
	return m, nil
}

func (m tuiModel) submitEdit() (tea.Model, tea.Cmd) {
	f := m.form
	p, err := m.app.store.Get(f.editID)
	if err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}
	p.Name = f.value(0)
	p.Email = f.value(1)
	var tags []string
	if raw := f.value(2); raw != "" {
		for _, t := range strings.Split(raw, ",") {
			tags = append(tags, strings.TrimSpace(t))
		}
	}
	p.Tags = tags

	if err := m.app.store.Update(f.editID, p); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	m.mode = modeList
	m.status, m.statusErr = "profile "+f.editID+" updated", false
	m.refresh()
	return m, nil
}

func (m tuiModel) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "y":
		id := m.confirmID
		if defaultID, has, _ := m.app.store.GetDefault(); has && defaultID == id {
			m.status, m.statusErr = fmt.Sprintf("%q is the global default; set another default first", id), true
			m.mode = modeList
			return m, nil
		}
		if err := m.app.store.Delete(id); err != nil {
			m.status, m.statusErr = err.Error(), true
		} else {
			_ = sshkey.RemoveKey(id)
			_ = keychain.DeletePassphrase(id)
			if entries, err := m.app.store.List(); err == nil {
				_ = sshkey.SyncConfig(entries)
			}
			m.status, m.statusErr = "profile "+id+" deleted", false
			m.refresh()
		}
		m.mode = modeList
		return m, nil
	default:
		m.mode = modeList
		return m, nil
	}
}

func (m tuiModel) updateShowKey(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.KeyMsg); ok {
		m.mode = modeList
		m.status, m.statusErr = "profile created", false
		m.refresh()
	}
	return m, nil
}

func (m tuiModel) View() string {
	switch m.mode {
	case modeForm:
		return m.form.View()
	case modeConfirmDelete:
		return fmt.Sprintf("Delete profile %q and its SSH key? [y/N]", m.confirmID)
	case modeShowKey:
		return m.keyText + "\n\n" + styleDim.Render("press any key to continue")
	default:
		view := m.list.View()
		view += "\n" + styleDim.Render("n: new · e: edit · d: delete · g: set default · q: quit")
		if m.status != "" {
			style := styleSuccess
			if m.statusErr {
				style = styleError
			}
			view += "\n" + style.Render(m.status)
		}
		return view
	}
}

func runTUI() error {
	a, err := newApp()
	if err != nil {
		return err
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("10")).
		BorderLeftForeground(lipgloss.Color("10"))

	l := list.New(nil, delegate, 0, 0)
	l.Title = "gident — profiles"
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("15")).Background(lipgloss.Color("4")).Bold(true)
	l.SetShowHelp(false)

	m := tuiModel{app: a, list: l}
	m.refresh()

	program := tea.NewProgram(m, tea.WithAltScreen())
	_, err = program.Run()
	return err
}
