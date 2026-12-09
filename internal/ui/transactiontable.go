package ui

import (
	"cashd/internal/data"
	"slices"
	"strings"
	"time"
)

const (
	TxnTableName = "Transaction"
	dupSymbol    = "✓"
)

var txnColumns = []columnDef[*data.Transaction]{
	{
		title:  " ",
		width:  symbolColWidth,
		format: func(t *data.Transaction) string { return t.Symbol() },
	},
	{
		title:  "Date",
		width:  dateColWidth,
		format: func(t *data.Transaction) string { return t.Date.Format(time.DateOnly) },
		less:   func(a, b *data.Transaction) bool { return a.Date.Before(b.Date) },
	},
	{
		title:  "Type",
		width:  typeColWidth,
		format: func(t *data.Transaction) string { return string(t.Type) },
		less:   func(a, b *data.Transaction) bool { return a.Type < b.Type },
	},
	{
		title:  "Account",
		width:  accountColWidth,
		flex:   1,
		format: func(t *data.Transaction) string { return t.Account },
		less:   func(a, b *data.Transaction) bool { return a.Account < b.Account },
	},
	{
		title:  "Category",
		width:  categoryColWidth,
		flex:   1,
		format: func(t *data.Transaction) string { return t.Category },
		less:   func(a, b *data.Transaction) bool { return a.Category < b.Category },
	},
	{
		title:  "Description",
		width:  descColWidth,
		flex:   2,
		format: func(t *data.Transaction) string { return t.Description },
		less:   func(a, b *data.Transaction) bool { return a.Description < b.Description },
	},
	{
		title:        "Amount",
		width:        amountColWidth,
		rightAligned: true,
		format:       func(t *data.Transaction) string { return data.FormatMoney(t.Amount) },
		less:         func(a, b *data.Transaction) bool { return a.Amount < b.Amount },
	},
	{
		title: "Dup",
		width: isDupColWidth,
		format: func(t *data.Transaction) string {
			if t.IsDuplicate {
				return dupSymbol
			}
			return ""
		},
		less: func(a, b *data.Transaction) bool { return !a.IsDuplicate && b.IsDuplicate },
	},
}

var TxnTableWidth = calcTableWidth(txnColumns)

func NewTransactionTableModel() SortableTableModel {
	return newSortableTableModel(TxnTableName, tableConfig[*data.Transaction]{
		columns:        txnColumns,
		buildItems:     slices.Clone[[]*data.Transaction],
		postRender:     styleDuplicateRows,
		defaultSortCol: 1,
		defaultSortDir: sortAsc,
	})
}

func styleDuplicateRows(view string) string {
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		if !strings.Contains(line, "\x1b[") && strings.Contains(line, dupSymbol) {
			lines[i] = duplicateStyle.Render(line)
		}
	}
	return strings.Join(lines, "\n")
}
