package model

import (
	"cashd/internal/data"
	"cashd/internal/date"
	"cashd/internal/ui"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type analyticsView struct {
	table        ui.SortableTableModel
	tableWidth   int
	insights     ui.InsightsModel
	chart        ui.TimeSeriesChartModel
	searchPrefix string

	match      func(t *data.Transaction, selected string) bool
	setInsight func(ins *ui.InsightsModel, txns []*data.Transaction, selected string)
}

func newAccountView() analyticsView {
	return analyticsView{
		table:        ui.NewAccountTableModel(),
		tableWidth:   ui.AccountTableWidth,
		insights:     ui.NewInsightsModel(),
		chart:        ui.NewTimeSeriesChartModel(),
		searchPrefix: "a:",
		match: func(t *data.Transaction, selected string) bool {
			return selected == ui.AccountNameTotal || t.Account == selected
		},
		setInsight: func(ins *ui.InsightsModel, txns []*data.Transaction, selected string) {
			ins.SetTransactionsWithAccount(txns, selected)
		},
	}
}

func newCategoryView() analyticsView {
	return analyticsView{
		table:        ui.NewCategoryTableModel(),
		tableWidth:   ui.CategoryTableWidth,
		insights:     ui.NewInsightsModel(),
		chart:        ui.NewTimeSeriesChartModel(),
		searchPrefix: "c:",
		match: func(t *data.Transaction, selected string) bool {
			return t.Category == selected
		},
		setInsight: func(ins *ui.InsightsModel, txns []*data.Transaction, selected string) {
			ins.SetTransactionsWithCategory(txns, selected)
		},
	}
}

func (v *analyticsView) Update(msg tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd
	v.table, cmd = v.table.Update(msg)
	return cmd
}

func (v *analyticsView) DrillDownQuery() (string, bool) {
	selected := v.table.Selected()
	if selected == "" {
		return "", false
	}
	if selected == ui.AccountNameTotal {
		return "", true
	}
	words := strings.Fields(selected)
	terms := make([]string, len(words))
	for i, w := range words {
		terms[i] = v.searchPrefix + w
	}
	return strings.Join(terms, " "), true
}

func (v *analyticsView) SetTransactions(txns []*data.Transaction) tea.Cmd {
	return v.table.SetTransactions(txns)
}

func (v *analyticsView) OnSelectionChanged(allTxns, viewTxns []*data.Transaction, inc date.Increment, dateRange string) {
	selected := v.table.Selected()
	if selected == "" {
		return
	}

	entries := aggregate(allTxns, inc, func(t *data.Transaction) bool {
		return v.match(t, selected)
	})
	v.chart.SetEntries(getTimeSeriesChartName(inc, selected), entries, inc)
	v.UpdateInsights(viewTxns, dateRange)
}

func (v *analyticsView) UpdateInsights(viewTxns []*data.Transaction, dateRange string) {
	selected := v.table.Selected()
	v.setInsight(&v.insights, viewTxns, selected)
	v.insights.SetName(fmt.Sprintf("%s insights: %s", selected, dateRange))
}

func (v *analyticsView) SetLayout(width, bodyHeight int) {
	tableWidth, insightsWidth := splitPanelWidths(width, v.tableWidth, minInsightsWidth, maxInsightsWidth)
	v.table.SetDimensions(tableWidth, insightsHeight)
	v.insights.SetDimension(insightsWidth, insightsHeight)
	v.chart.SetDimension(max(0, width-4), max(0, bodyHeight-v.insights.Height()-2))
}

func (v analyticsView) View() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top,
			v.table.View(),
			v.insights.View(),
		),
		v.chart.View(),
	)
}
