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
	flex         int // relative weight for absorbing extra table width (0 = fixed)
	rightAligned bool
	format       func(T) string
	less         func(a, b T) bool // nil means column is not sortable
}

type tableColMeta struct {
	title        string
	width        int
	flex         int
	rightAligned bool
	sortable     bool
}

type tableConfig[T any] struct {
	columns        []columnDef[T]
	buildItems     func([]*data.Transaction) []T
	pinTop         func(T) bool // optional: keeps matching rows pinned at the top regardless of sort
	rowId          func(table.Row) string
	postRender     func(string) string // optional: post-processes rendered table view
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
	minWidth      int
	width         int
	setData       func([]*data.Transaction)
	renderRows    func(sortCol int, sortDir sortDirection) []table.Row
	rowId         func(table.Row) string
	postRender    func(string) string
	sortCol       int
	sortDirection sortDirection
	table         table.Model

	sortNext    key.Binding
	sortPrev    key.Binding
	reverseSort key.Binding
}

func newSortableTableModel[T any](name string, cfg tableConfig[T]) SortableTableModel {
	metas := make([]tableColMeta, len(cfg.columns))
	minWidth := 0
	for i, c := range cfg.columns {
		metas[i] = tableColMeta{
			title:        c.title,
			width:        c.width,
			flex:         c.flex,
			rightAligned: c.rightAligned,
			sortable:     c.less != nil,
		}
		minWidth += c.width + 2
	}

	var items []T
	var hasData bool

	m := SortableTableModel{
		name:          name,
		columns:       metas,
		minWidth:      minWidth,
		width:         minWidth,
		rowId:         cfg.rowId,
		postRender:    cfg.postRender,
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

func (m *SortableTableModel) computeColumnWidths() []int {
	widths := make([]int, len(m.columns))
	totalFlex := 0
	lastFlexIdx := -1
	for i, col := range m.columns {
		widths[i] = col.width
		if col.flex > 0 {
			totalFlex += col.flex
			lastFlexIdx = i
		}
	}

	extra := m.width - m.minWidth
	if extra > 0 && totalFlex > 0 {
		distributed := 0
		for i, col := range m.columns {
			if col.flex > 0 {
				add := extra * col.flex / totalFlex
				widths[i] += add
				distributed += add
			}
		}
		if remainder := extra - distributed; remainder > 0 && lastFlexIdx >= 0 {
			widths[lastFlexIdx] += remainder
		}
	}
	return widths
}

func (m *SortableTableModel) getTableColumns() []table.Column {
	widths := m.computeColumnWidths()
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
			title = fmt.Sprintf("%*s", widths[i], title)
		}
		tableCols[i] = table.Column{Title: title, Width: widths[i]}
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
	view := m.table.View()
	if m.postRender != nil {
		view = m.postRender(view)
	}
	return baseStyle.Render(view)
}

func (m *SortableTableModel) SetDimensions(width, height int) {
	width = max(m.minWidth, width)
	height = max(0, height)
	if width != m.width {
		m.width = width
		m.table.SetColumns(m.getTableColumns())
	}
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
		cursor := m.table.Cursor()
		if len(rows) == 0 || cursor < 0 || cursor >= len(rows) {
			m.table.GotoTop()
		} else {
			m.table.GotoTop()
			m.table.MoveDown(cursor)
		}
	}
}
