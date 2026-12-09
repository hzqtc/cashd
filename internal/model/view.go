package model

import (
	"cashd/internal/ui"
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

const (
	datePickerHeight = 5
	insightsHeight   = 14
	vSpacing         = 2

	minSummaryWidth  = 30
	maxSummaryWidth  = 44
	minInsightsWidth = 36
	maxInsightsWidth = 64
)

func (m Model) View() string {
	if m.errMsg != "" {
		return fmt.Sprintf("An error occurred: %s\nPress 'ctrl + c' to quit.", m.errMsg)
	}

	if m.loadingScreen.IsLoading() {
		return m.loadingScreen.View()
	}

	var top, body string
	top = lipgloss.JoinHorizontal(lipgloss.Top,
		m.navBar.View(),
		m.datePicker.View(),
	)

	switch m.navBar.ViewMode() {
	case ui.TransactionView:
		body = lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.JoinVertical(lipgloss.Left,
				m.searchInput.View(),
				m.transactionTable.View(),
			),
			m.summary.View(),
		)
	case ui.AccountView:
		body = m.accountView.View()
	case ui.CategoryView:
		body = m.categoryView.View()
	}

	views := []string{top, body}
	if m.help.Visible() {
		views = append(views, m.help.View())
	}

	return lipgloss.JoinVertical(lipgloss.Left, views...)
}

// splitPanelWidths allocates horizontal space between a table (on the left)
// and an info/insights panel (on the right). The panel grows up to maxPanelWidth,
// and any remaining space expands the table beyond minTableWidth.
func splitPanelWidths(totalWidth, minTableWidth, minPanelWidth, maxPanelWidth int) (tableWidth, panelWidth int) {
	available := max(0, totalWidth-4) // 2 border chars each for table and panel
	panelWidth = min(maxPanelWidth, max(minPanelWidth, available-minTableWidth))
	tableWidth = max(minTableWidth, available-panelWidth)
	return tableWidth, panelWidth
}

func (m *Model) updateLayout() {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	m.navBar.SetWidth(ui.NavBarWidth)
	m.datePicker.SetWidth(max(0, m.width-ui.NavBarWidth-4))

	m.help.SetWidth(max(0, m.width-2))
	var bottomHeight int
	if m.help.Visible() {
		bottomHeight = lipgloss.Height(m.help.View())
	} else {
		bottomHeight = 0
	}
	bodyHeight := max(0, m.height-datePickerHeight-bottomHeight-vSpacing)
	// Transaction view components
	txnTableWidth, summaryWidth := splitPanelWidths(m.width, ui.TxnTableWidth, minSummaryWidth, maxSummaryWidth)
	m.searchInput.SetWidth(txnTableWidth)
	searchInputHeight := lipgloss.Height(m.searchInput.View())
	m.transactionTable.SetDimensions(txnTableWidth, max(0, bodyHeight-searchInputHeight))
	m.summary.SetDimensions(summaryWidth, bodyHeight)
	// Account & Category view components
	m.accountView.SetLayout(m.width, bodyHeight)
	m.categoryView.SetLayout(m.width, bodyHeight)
}
