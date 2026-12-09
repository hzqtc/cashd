package ui

import (
	"cashd/internal/data"
	"fmt"

	"github.com/charmbracelet/bubbles/table"
)

const CategoryTableName = "Category"

type categoryInfo struct {
	catType data.TransactionType
	symbol  string
	name    string
	numTxns int
	amount  float64
}

var categoryColumns = []columnDef[*categoryInfo]{
	{
		title:  " ",
		width:  symbolColWidth,
		format: func(c *categoryInfo) string { return c.symbol },
	},
	{
		title:  "Type",
		width:  typeColWidth,
		format: func(c *categoryInfo) string { return string(c.catType) },
		less:   func(a, b *categoryInfo) bool { return a.catType < b.catType },
	},
	{
		title:  "Category",
		width:  categoryColWidth,
		flex:   1,
		format: func(c *categoryInfo) string { return c.name },
		less:   func(a, b *categoryInfo) bool { return a.name < b.name },
	},
	{
		title:        "Txn #",
		width:        numberColWidth,
		rightAligned: true,
		format:       func(c *categoryInfo) string { return fmt.Sprintf("%d", c.numTxns) },
		less:         func(a, b *categoryInfo) bool { return a.numTxns < b.numTxns },
	},
	{
		title:        "Amount",
		width:        amountColWidth,
		rightAligned: true,
		format:       func(c *categoryInfo) string { return data.FormatMoney(c.amount) },
		less:         func(a, b *categoryInfo) bool { return a.amount < b.amount },
	},
}

var CategoryTableWidth = calcTableWidth(categoryColumns)

func NewCategoryTableModel() SortableTableModel {
	return newSortableTableModel(CategoryTableName, tableConfig[*categoryInfo]{
		columns:        categoryColumns,
		buildItems:     getCategoryInfo,
		rowId:          func(row table.Row) string { return row[2] },
		defaultSortCol: 2,
		defaultSortDir: sortAsc,
	})
}

type categoryKey struct {
	catType data.TransactionType
	name    string
}

// Get category-level stats by aggregating transactions
func getCategoryInfo(transactions []*data.Transaction) []*categoryInfo {
	categoryMap := make(map[categoryKey]*categoryInfo)
	for _, tx := range transactions {
		key := categoryKey{catType: tx.Type, name: tx.Category}
		cat, exist := categoryMap[key]
		if !exist {
			cat = &categoryInfo{
				symbol:  tx.Symbol(),
				catType: tx.Type,
				name:    tx.Category,
			}
			categoryMap[key] = cat
		}
		cat.numTxns++
		cat.amount += tx.Amount
	}

	categories := make([]*categoryInfo, 0, len(categoryMap))
	for _, c := range categoryMap {
		categories = append(categories, c)
	}
	return categories
}
