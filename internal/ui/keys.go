package ui

import "charm.land/bubbles/v2/key"

// KeyMap holds every key binding in the app, as listed in DESIGN.md.
// Child screens read their bindings from here so keys live in one place.
type KeyMap struct {
	// Movement in the register and lists.
	Left, Down, Up, Right key.Binding
	SwitchPane            key.Binding
	Top, Bottom           key.Binding
	HalfDown, HalfUp      key.Binding
	Filter                key.Binding

	// Register actions.
	Edit, Add, Cleared, Flag, Approve, Delete key.Binding
	Select, Split, Outstanding, Reconcile     key.Binding

	// Inline editing.
	EditSave, EditDiscard, EditNext key.Binding

	// Anywhere.
	Undo, UndoAll, Refresh         key.Binding
	Transactions, Plan, SwitchPlan key.Binding
	Help, Quit                     key.Binding

	// Prompts.
	Yes, No key.Binding
}

// DefaultKeyMap returns the bindings from DESIGN.md.
func DefaultKeyMap() KeyMap {
	b := func(keys []string, help, desc string) key.Binding {
		return key.NewBinding(key.WithKeys(keys...), key.WithHelp(help, desc))
	}
	return KeyMap{
		Left:         b([]string{"h"}, "h", "left / prev month"),
		Down:         b([]string{"j"}, "j", "down"),
		Up:           b([]string{"k"}, "k", "up"),
		Right:        b([]string{"l"}, "l", "right / next month"),
		SwitchPane:   b([]string{"tab"}, "tab", "accounts / register"),
		Top:          b([]string{"g"}, "g", "top"),
		Bottom:       b([]string{"G"}, "G", "bottom"),
		HalfDown:     b([]string{"ctrl+d"}, "ctrl-d", "half page down"),
		HalfUp:       b([]string{"ctrl+u"}, "ctrl-u", "half page up"),
		Filter:       b([]string{"/"}, "/", "filter"),
		Edit:         b([]string{"i", "enter"}, "i enter", "edit cell / expand split"),
		Add:          b([]string{"a"}, "a", "add transaction"),
		Cleared:      b([]string{"c"}, "c", "toggle cleared"),
		Flag:         b([]string{"f"}, "f", "set flag"),
		Approve:      b([]string{"A"}, "A", "approve"),
		Delete:       b([]string{"d"}, "d", "delete"),
		Select:       b([]string{"v"}, "v", "multi-select"),
		Split:        b([]string{"s"}, "s", "split"),
		Outstanding:  b([]string{"o"}, "o", "outstanding only"),
		Reconcile:    b([]string{"E"}, "E", "reconcile"),
		EditSave:     b([]string{"enter"}, "enter", "save"),
		EditDiscard:  b([]string{"esc"}, "esc", "discard"),
		EditNext:     b([]string{"tab"}, "tab", "save, next cell"),
		Undo:         b([]string{"u"}, "u", "undo"),
		UndoAll:      b([]string{"U"}, "U", "undo all"),
		Refresh:      b([]string{"r"}, "r", "push, then pull"),
		Transactions: b([]string{"1"}, "1", "transactions"),
		Plan:         b([]string{"2"}, "2", "plan"),
		SwitchPlan:   b([]string{"P"}, "P", "switch plan"),
		Help:         b([]string{"?"}, "?", "help"),
		Quit:         b([]string{"Q"}, "Q", "quit"),
		Yes:          b([]string{"y"}, "y", "yes"),
		No:           b([]string{"n", "esc"}, "n", "no"),
	}
}

// ShortHelp implements help.KeyMap.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Transactions, k.Plan, k.Refresh, k.Help, k.Quit}
}

// FullHelp implements help.KeyMap: one column per group.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Left, k.Down, k.Up, k.Right, k.SwitchPane, k.Top, k.Bottom, k.HalfDown, k.HalfUp, k.Filter},
		{k.Edit, k.Add, k.Cleared, k.Flag, k.Approve, k.Delete, k.Select, k.Split, k.Outstanding, k.Reconcile},
		{k.EditSave, k.EditDiscard, k.EditNext},
		{k.Undo, k.UndoAll, k.Refresh, k.Transactions, k.Plan, k.SwitchPlan, k.Help, k.Quit},
	}
}
