package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/MrBentastic/gident/internal/gitcli"
	"github.com/MrBentastic/gident/internal/i18n"
	"github.com/MrBentastic/gident/internal/keychain"
	"github.com/MrBentastic/gident/internal/profile"
	"github.com/MrBentastic/gident/internal/settings"
	"github.com/MrBentastic/gident/internal/sshkey"
)

type mode int

const (
	modeList mode = iota
	modeForm
	modeConfirmDelete
	modeShowKey
	modeConfirmReapply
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
		title += i18n.T(i18n.TUIResolvedSuffix)
	case i.isDefault:
		title += i18n.T(i18n.TUIDefaultSuffix)
	}
	return title
}

func (i profileItem) Description() string {
	description := fmt.Sprintf("%s <%s>  ·  %s", i.entry.Name, i.entry.Email, i.entry.HostAlias)
	if i.entry.Sign {
		description += "  ·  " + i18n.T(i18n.TUISigned)
	}
	return description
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
		i18n.T(i18n.TUIFieldID), i18n.T(i18n.TUIFieldName), i18n.T(i18n.TUIFieldEmail),
		i18n.T(i18n.TUIFieldProvider), i18n.T(i18n.TUIFieldHost),
		i18n.T(i18n.TUIFieldHostAlias), i18n.T(i18n.TUIFieldTags),
	}, nil)
}

func newEditForm(id string, p profile.Profile) formModel {
	return newForm(formEdit, id, []string{i18n.T(i18n.TUIFieldName), i18n.T(i18n.TUIFieldEmail), i18n.T(i18n.TUIFieldTags)},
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
	title := i18n.T(i18n.TUIFormNewTitle)
	if f.kind == formEdit {
		title = i18n.T(i18n.TUIFormEditTitle, f.editID)
	}
	b.WriteString(styleBold.Render(title) + "\n\n")
	for i, ti := range f.inputs {
		b.WriteString(styleDim.Render(f.labels[i]) + "\n")
		b.WriteString(ti.View() + "\n\n")
	}
	if f.errMsg != "" {
		b.WriteString(styleError.Render("✗ "+f.errMsg) + "\n\n")
	}
	b.WriteString(styleDim.Render(i18n.T(i18n.TUIFormFooter)))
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
	outdated  []*gitcli.Client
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
	case modeConfirmReapply:
		return m.updateReapply(msg)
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
					m.status, m.statusErr = i18n.T(i18n.TUIStatusDefaultSet, item.entry.ID), false
					m.refresh()
				}
			}
			return m, nil
		case "s":
			if item, ok := m.selected(); ok {
				m.toggleSigning(item.entry)
			}
			return m, nil
		case "l":
			newLang := i18n.Current().Other()
			i18n.SetLang(newLang)
			_ = settings.SetLang(newLang)
			m.list.Title = i18n.T(i18n.TUITitle)
			m.status = ""
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *tuiModel) toggleSigning(e profile.Entry) {
	e.Sign = !e.Sign
	if err := m.app.store.Update(e.ID, e.Profile); err != nil {
		m.status, m.statusErr = err.Error(), true
		return
	}
	key := i18n.TUIStatusSignOff
	if e.Sign {
		key = i18n.TUIStatusSignOn
	}
	m.status, m.statusErr = i18n.T(key, e.ID), false
	m.refresh()
	m.offerReapply(e.ID)
}

func (m *tuiModel) offerReapply(id string) {
	outdated, err := m.app.outdatedRepos(id)
	if err != nil {
		m.status, m.statusErr = err.Error(), true
		return
	}
	if len(outdated) > 0 {
		m.mode, m.confirmID, m.outdated = modeConfirmReapply, id, outdated
	}
}

func (m tuiModel) updateReapply(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if key.String() == "y" || key.String() == "o" {
		if err := m.app.reapply(m.confirmID, m.outdated); err != nil {
			m.status, m.statusErr = err.Error(), true
		} else {
			m.status, m.statusErr = i18n.T(i18n.TUIStatusReapplied, m.confirmID), false
		}
	}
	m.mode = modeList
	return m, nil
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

	if err := m.app.syncFiles(); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	m.keyText = i18n.T(i18n.TUIShowKeyCreated, id, p.Provider, pubKey)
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

	if err := m.app.syncFiles(); err != nil {
		m.form.errMsg = err.Error()
		return m, nil
	}

	m.mode = modeList
	m.status, m.statusErr = i18n.T(i18n.TUIStatusUpdated, f.editID), false
	m.refresh()
	m.offerReapply(f.editID)
	return m, nil
}

func (m tuiModel) updateConfirm(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "y", "o":
		id := m.confirmID
		if defaultID, has, _ := m.app.store.GetDefault(); has && defaultID == id {
			m.status, m.statusErr = i18n.T(i18n.TUIStatusProtected, id), true
			m.mode = modeList
			return m, nil
		}
		if err := m.app.store.Delete(id); err != nil {
			m.status, m.statusErr = err.Error(), true
		} else {
			_ = sshkey.RemoveKey(id)
			_ = keychain.DeletePassphrase(id)
			if err := m.app.syncFiles(); err != nil {
				m.status, m.statusErr = err.Error(), true
			} else {
				m.status, m.statusErr = i18n.T(i18n.TUIStatusDeleted, id), false
			}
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
		m.status, m.statusErr = i18n.T(i18n.TUIStatusCreated), false
		m.refresh()
	}
	return m, nil
}

func (m tuiModel) View() string {
	switch m.mode {
	case modeForm:
		return m.form.View()
	case modeConfirmDelete:
		return i18n.T(i18n.TUIConfirmDelete, m.confirmID)
	case modeConfirmReapply:
		paths := make([]string, len(m.outdated))
		for i, git := range m.outdated {
			paths[i] = "  " + git.Dir
		}
		return i18n.T(i18n.TUIConfirmReapply, m.confirmID, strings.Join(paths, "\n"))
	case modeShowKey:
		return m.keyText + "\n\n" + styleDim.Render(i18n.T(i18n.TUIShowKeyContinue))
	default:
		view := m.list.View()
		view += "\n" + styleDim.Render(i18n.T(i18n.TUIHelpLine))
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
	l.Title = i18n.T(i18n.TUITitle)
	l.Styles.Title = l.Styles.Title.Foreground(lipgloss.Color("15")).Background(lipgloss.Color("4")).Bold(true)
	l.SetShowHelp(false)

	m := tuiModel{app: a, list: l}
	m.refresh()

	program := tea.NewProgram(m, tea.WithAltScreen())
	_, err = program.Run()
	return err
}
