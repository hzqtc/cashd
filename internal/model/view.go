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

func (m *Model) updateLayout() {
	m.navBar.SetWidth(ui.NavBarWidth)
	m.datePicker.SetWidth(m.width - ui.NavBarWidth - 4)

	m.help.SetWidth(m.width - 2)
	var bottomHeight int
	if m.help.Visible() {
		bottomHeight = lipgloss.Height(m.help.View())
	} else {
		bottomHeight = 0
	}
	bodyHeight := m.height - datePickerHeight - bottomHeight - vSpacing
	// Transaction view components
	m.searchInput.SetWidth(ui.TxnTableWidth)
	searchInputHeight := lipgloss.Height(m.searchInput.View())
	m.transactionTable.SetDimensions(ui.TxnTableWidth, bodyHeight-searchInputHeight)
	m.summary.SetDimensions(max(30, m.width-ui.TxnTableWidth-4), bodyHeight)
	// Account & Category view components
	m.accountView.SetLayout(m.width, bodyHeight)
	m.categoryView.SetLayout(m.width, bodyHeight)
}
