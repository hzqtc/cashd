package ui

import (
	"cashd/internal/data"
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

type sortDirection int

const (
	sortAsc sortDirection = iota
	sortDesc
)

type columnDef[T any] struct {
	title        string
	width        int
	rightAligned bool
	format       func(T) string
	less         func(a, b T) bool // nil means column is not sortable
}

type tableColMeta struct {
	title        string
	width        int
	rightAligned bool
	sortable     bool
}

type tableConfig[T any] struct {
	columns        []columnDef[T]
	buildItems     func([]*data.Transaction) []T
	pinTop         func(T) bool // optional: keeps matching rows pinned at the top regardless of sort
	rowId          func(table.Row) string
	defaultSortCol int
	defaultSortDir sortDirection
}

func calcTableWidth[T any](cols []columnDef[T]) int {
	total := 0
	for _, c := range cols {
		total += c.width + 2
	}
	return total
}

type TableSelectionChangedMsg struct {
	TableName string
	Selected  string
}

type SortableTableModel struct {
	name          string
	columns       []tableColMeta
	setData       func([]*data.Transaction)
	renderRows    func(sortCol int, sortDir sortDirection) []table.Row
	rowId         func(table.Row) string
	sortCol       int
	sortDirection sortDirection
	table         table.Model

	sortNext    key.Binding
	sortPrev    key.Binding
	reverseSort key.Binding
}

func newSortableTableModel[T any](name string, cfg tableConfig[T]) SortableTableModel {
	metas := make([]tableColMeta, len(cfg.columns))
	for i, c := range cfg.columns {
		metas[i] = tableColMeta{
			title:        c.title,
			width:        c.width,
			rightAligned: c.rightAligned,
			sortable:     c.less != nil,
		}
	}

	var items []T
	var hasData bool

	m := SortableTableModel{
		name:          name,
		columns:       metas,
		rowId:         cfg.rowId,
		sortCol:       cfg.defaultSortCol,
		sortDirection: cfg.defaultSortDir,

		setData: func(transactions []*data.Transaction) {
			items = cfg.buildItems(transactions)
			hasData = true
		},
		renderRows: func(sortCol int, sortDir sortDirection) []table.Row {
			if !hasData {
				return nil
			}
			less := cfg.columns[sortCol].less
			if less != nil {
				sort.SliceStable(items, func(i, j int) bool {
					a, b := items[i], items[j]
					if cfg.pinTop != nil {
						aPin, bPin := cfg.pinTop(a), cfg.pinTop(b)
						if aPin != bPin {
							return aPin
						}
					}
					if sortDir == sortDesc {
						return less(b, a)
					}
					return less(a, b)
				})
			}

			rows := make([]table.Row, len(items))
			for i, item := range items {
				row := make([]string, len(cfg.columns))
				for j, col := range cfg.columns {
					cell := col.format(item)
					if col.rightAligned {
						cell = fmt.Sprintf("%*s", col.width, cell)
					}
					row[j] = cell
				}
				rows[i] = table.Row(row)
			}
			return rows
		},

		sortNext:    key.NewBinding(key.WithKeys("s")),
		sortPrev:    key.NewBinding(key.WithKeys("S")),
		reverseSort: key.NewBinding(key.WithKeys("r")),
	}
	m.table = table.New(
		table.WithColumns(m.getTableColumns()),
		table.WithFocused(true),
		table.WithStyles(getTableStyle()),
	)
	return m
}

func (m *SortableTableModel) getTableColumns() []table.Column {
	tableCols := make([]table.Column, len(m.columns))
	for i, col := range m.columns {
		title := col.title
		if i == m.sortCol {
			if m.sortDirection == sortAsc {
				title = "↑ " + title
			} else {
				title = "↓ " + title
			}
		}
		if col.rightAligned {
			title = fmt.Sprintf("%*s", col.width, title)
		}
		tableCols[i] = table.Column{Title: title, Width: col.width}
	}
	return tableCols
}

func (m SortableTableModel) Update(msg tea.Msg) (SortableTableModel, tea.Cmd) {
	selected := m.Selected()
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.sortNext):
			m.sortNextColumn()
		case key.Matches(msg, m.sortPrev):
			m.sortPrevColumn()
		case key.Matches(msg, m.reverseSort):
			m.reverseSortDir()
		}
	}
	m.table, _ = m.table.Update(msg)
	if m.Selected() != selected {
		cmd = m.sendSelectionChangedMsg()
	}
	return m, cmd
}

func (m *SortableTableModel) Selected() string {
	if row := m.table.SelectedRow(); row != nil && m.rowId != nil {
		return m.rowId(row)
	}
	return ""
}

func (m *SortableTableModel) sendSelectionChangedMsg() tea.Cmd {
	return func() tea.Msg {
		return TableSelectionChangedMsg{
			TableName: m.name,
			Selected:  m.Selected(),
		}
	}
}

func (m *SortableTableModel) sortNextColumn() {
	n := len(m.columns)
	next := (m.sortCol + 1) % n
	for !m.columns[next].sortable {
		next = (next + 1) % n
	}
	m.sortCol = next
	m.updateSorting()
}

func (m *SortableTableModel) sortPrevColumn() {
	n := len(m.columns)
	prev := (m.sortCol - 1 + n) % n
	for !m.columns[prev].sortable {
		prev = (prev - 1 + n) % n
	}
	m.sortCol = prev
	m.updateSorting()
}

func (m *SortableTableModel) reverseSortDir() {
	if m.sortDirection == sortAsc {
		m.sortDirection = sortDesc
	} else {
		m.sortDirection = sortAsc
	}
	m.updateSorting()
}

func (m *SortableTableModel) updateSorting() {
	m.table.SetColumns(m.getTableColumns())
	m.updateRows()
}

func (m SortableTableModel) View() string {
	return baseStyle.Render(m.table.View())
}

func (m *SortableTableModel) SetDimensions(width, height int) {
	m.table.SetWidth(width)
	m.table.SetHeight(height)
}

func (m *SortableTableModel) SetTransactions(transactions []*data.Transaction) tea.Cmd {
	selected := m.Selected()
	m.setData(transactions)
	m.updateRows()
	if m.Selected() != selected {
		return m.sendSelectionChangedMsg()
	}
	return nil
}

func (m *SortableTableModel) updateRows() {
	if rows := m.renderRows(m.sortCol, m.sortDirection); rows != nil {
		m.table.SetRows(rows)
	}
}
