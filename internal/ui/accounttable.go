package ui

import (
	"cashd/internal/data"

	"github.com/charmbracelet/bubbles/table"
)

const (
	AccountNameTotal = "All Accounts"
	AccountTableName = "Account"
)

type accountInfo struct {
	accountType data.AccountType
	symbol      string
	name        string
	income      float64
	expense     float64
}

var accountColumns = []columnDef[*accountInfo]{
	{
		title:  " ",
		width:  symbolColWidth,
		format: func(a *accountInfo) string { return a.symbol },
	},
	{
		title:  "Type",
		width:  accountTypeColWidth,
		format: func(a *accountInfo) string { return string(a.accountType) },
		less:   func(a, b *accountInfo) bool { return a.accountType < b.accountType },
	},
	{
		title:  "Account",
		width:  accountColWidth,
		flex:   1,
		format: func(a *accountInfo) string { return a.name },
		less:   func(a, b *accountInfo) bool { return a.name < b.name },
	},
	{
		title:        "Income",
		width:        amountColWidth,
		rightAligned: true,
		format:       func(a *accountInfo) string { return data.FormatMoney(a.income) },
		less:         func(a, b *accountInfo) bool { return a.income < b.income },
	},
	{
		title:        "Expense",
		width:        amountColWidth,
		rightAligned: true,
		format:       func(a *accountInfo) string { return data.FormatMoney(a.expense) },
		less:         func(a, b *accountInfo) bool { return a.expense < b.expense },
	},
}

var AccountTableWidth = calcTableWidth(accountColumns)

func NewAccountTableModel() SortableTableModel {
	return newSortableTableModel(AccountTableName, tableConfig[*accountInfo]{
		columns:        accountColumns,
		buildItems:     getAccountInfo,
		pinTop:         func(a *accountInfo) bool { return a.name == AccountNameTotal },
		rowId:          func(row table.Row) string { return row[2] },
		defaultSortCol: 2,
		defaultSortDir: sortAsc,
	})
}

// Get account-level stats by aggregating transactions
func getAccountInfo(transactions []*data.Transaction) []*accountInfo {
	var totalIncome, totalExpense float64
	accountMap := make(map[string]*accountInfo)
	for _, tx := range transactions {
		account, exist := accountMap[tx.Account]
		if !exist {
			account = &accountInfo{
				symbol:      tx.AccountSymbol(),
				accountType: tx.AccountType,
				name:        tx.Account,
			}
			accountMap[tx.Account] = account
		}
		if tx.Type == data.Income {
			account.income += tx.Amount
			totalIncome += tx.Amount
		} else {
			account.expense += tx.Amount
			totalExpense += tx.Amount
		}
	}

	accounts := []*accountInfo{
		// Add a pseudo account for "Overall" income and expense
		{
			symbol:      "",
			accountType: data.AcctOverall,
			name:        AccountNameTotal,
			income:      totalIncome,
			expense:     totalExpense,
		},
	}
	for _, a := range accountMap {
		accounts = append(accounts, a)
	}
	return accounts
}
