package data

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const duplicateDateDiffAllowrance = 2 * 24 * time.Hour

// Go through a list of sorted transactions and detect duplicates
// If 2 transactions are duplicate, both isDuplicate would be set to true
func IdentifyDuplicates(transactions []*Transaction) {
	if len(transactions) == 0 {
		return
	}
	transactions[0].IsDuplicate = false
	for i := 1; i < len(transactions); i++ {
		transactions[i].IsDuplicate = false
		// Look back with allowrance to search for duplicate
		for j := i - 1; j >= 0 && transactions[i].Date.Sub(transactions[j].Date) <= duplicateDateDiffAllowrance; j-- {
			if isDuplicate(transactions[i], transactions[j]) {
				transactions[i].IsDuplicate = true
				transactions[j].IsDuplicate = true
				break
			}
		}
	}
}

func isDuplicate(t1, t2 *Transaction) bool {
	return t1.Type == t2.Type &&
		t1.Account == t2.Account &&
		math.Abs(t1.Amount-t2.Amount) < 0.0001 && // float comparison
		t1.Category == t2.Category &&
		t1.Description == t2.Description
}

type TransactionType string

const (
	// TODO: support more transaction types
	Income  TransactionType = "Income"
	Expense TransactionType = "Expense"
)

const (
	incomeSymbol = "󱙹"
	expensSymbol = ""
)

func (t *TransactionType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("failed to unmarshal TransactionType: %w", err)
	}

	if s == string(Income) || s == string(Expense) {
		*t = TransactionType(s)
		return nil
	} else {
		return fmt.Errorf("invalid TransactionType: %s", s)
	}
}

type AccountType string

const (
	// TODO: support more account types
	AcctCash        AccountType = "Cash"
	AcctBankAccount AccountType = "Bank Account"
	AcctCreditCard  AccountType = "Credit Card"
	AcctOverall     AccountType = ""
)

const (
	cashSymbol = "󰄔"
	bankSymbol = "󰁰"
	cardSymbol = "󰆛"
)

func (a *AccountType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("failed to unmarshal AccountType: %w", err)
	}

	if s == string(AcctCash) || s == string(AcctBankAccount) || s == string(AcctCreditCard) {
		*a = AccountType(s)
		return nil
	} else {
		return fmt.Errorf("invalid AccountType: %s", s)
	}
}

type Transaction struct {
	Date        time.Time
	Type        TransactionType
	AccountType AccountType
	Account     string
	Category    string
	Amount      float64
	Description string
	IsDuplicate bool
}

type TransactionField string

const (
	FieldDate        TransactionField = "Date"
	FieldType        TransactionField = "Type"
	FieldAccountType TransactionField = "AccountType"
	FieldAccount     TransactionField = "Account"
	FieldCategory    TransactionField = "Category"
	FieldAmount      TransactionField = "Amount"
	FieldDescription TransactionField = "Description"
)

var AllTransactionFields = []TransactionField{
	FieldDate,
	FieldType,
	FieldAccountType,
	FieldAccount,
	FieldCategory,
	FieldAmount,
	FieldDescription,
}

func (t *TransactionField) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("failed to unmarshal TransactionField: %w", err)
	}

	for _, f := range AllTransactionFields {
		if s == string(f) {
			*t = TransactionField(s)
			return nil
		}
	}
	return fmt.Errorf("invalid TransactionField: %s", s)
}

func (t *Transaction) IsValid() bool {
	return !t.Date.IsZero() &&
		t.Type != "" &&
		t.AccountType != "" &&
		t.Account != "" &&
		t.Category != "" &&
		t.Amount > 0 &&
		t.Description != ""
}

func (t *Transaction) Symbol() string {
	switch t.Type {
	case Income:
		return incomeSymbol
	case Expense:
		return expensSymbol
	default:
		return ""
	}
}

func (t *Transaction) AccountSymbol() string {
	switch t.AccountType {
	case AcctCash:
		return cashSymbol
	case AcctBankAccount:
		return bankSymbol
	case AcctCreditCard:
		return cardSymbol
	default:
		return ""
	}
}

func (t *Transaction) FormattedAmount() string {
	return FormatMoney(t.Amount)
}

func (t *Transaction) Matches(kws []string) bool {
	for _, kw := range kws {
		// Requires the transaction to contain ALL keywords
		// So we can return false on any unmatched keyword
		if kw, negative := strings.CutPrefix(kw, negativeKeywordPrefix); negative {
			if t.matchKeyword(kw) {
				return false
			}
		} else if !t.matchKeyword(kw) {
			return false
		}
	}
	return true
}

func (t *Transaction) matchKeyword(kw string) bool {
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixDate); hasPrefix {
		return t.matchesDate(trimmed)
	}
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixType); hasPrefix {
		return t.matchesType(trimmed)
	}
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixAccount); hasPrefix {
		return t.matchesAccount(trimmed)
	}
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixCategory); hasPrefix {
		return t.matchesCategory(trimmed)
	}
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixAmount); hasPrefix {
		return t.matchesAmount(trimmed)
	}
	if trimmed, hasPrefix := strings.CutPrefix(kw, kwPrefixDesc); hasPrefix {
		return t.matchesDescription(trimmed)
	}
	// Check all fields for unprefix keywords
	return t.matchesDate(kw) ||
		t.matchesType(kw) ||
		t.matchesAccount(kw) ||
		t.matchesCategory(kw) ||
		t.matchesAmount(kw) ||
		t.matchesDescription(kw)
}

const (
	negativeKeywordPrefix = "-"

	kwPrefixDate     = "d:"
	kwPrefixType     = "t:"
	kwPrefixAccount  = "a:"
	kwPrefixCategory = "c:"
	kwPrefixAmount   = "m:"
	kwPrefixDesc     = "p:"
)

type matchOp string

const (
	noneOp  matchOp = ""
	larger  matchOp = ">"
	smaller matchOp = "<"
)

var (
	dateFormats = []string{"2006-01-02", "2006-01", "2006"}
	// Matches optional < or >, then date in one of the formats anove
	dateRegexp = regexp.MustCompile(`^([<>])?(\d{4}(?:-\d{2}(?:-\d{2})?)?)$`)
	// Matches optional < or >, then a float number
	amountRegexp = regexp.MustCompile(`^([<>])?([0-9]*\.?[0-9]+)$`)
)

func (t *Transaction) matchesDate(kw string) bool {
	op, dateStr := parseDateKeyword(kw)
	if op == noneOp {
		// No operator, just string matching
		if dateStr != "" {
			return strings.Contains(t.Date.Format(dateFormats[0]), dateStr)
		}
		return false
	}

	// Date comparison using the operator
	d, format, ok := parseDate(dateStr)
	if !ok {
		return false
	}
	switch op {
	case larger:
		switch format {
		case "2006":
			return !t.Date.Before(d.AddDate(1, 0, 0))
		case "2006-01":
			return !t.Date.Before(d.AddDate(0, 1, 0))
		default:
			return !t.Date.Before(d.AddDate(0, 0, 1))
		}
	case smaller:
		return t.Date.Before(d)
	default:
		panic(fmt.Sprintf("unexpected search keyword operator: %s", op))
	}
}

func parseDateKeyword(kw string) (matchOp, string) {
	matches := dateRegexp.FindStringSubmatch(kw)
	if matches == nil {
		return noneOp, ""
	}
	return matchOp(matches[1]), matches[2]
}

func parseDate(dateStr string) (time.Time, string, bool) {
	for _, f := range dateFormats {
		if d, err := time.ParseInLocation(f, dateStr, time.Local); err == nil {
			return d, f, true
		}
	}
	return time.Time{}, "", false
}

func (t *Transaction) matchesType(kw string) bool {
	return strings.Contains(strings.ToLower(string(t.Type)), kw)
}

func (t *Transaction) matchesAccount(kw string) bool {
	return strings.Contains(strings.ToLower(t.Account), kw)
}

func (t *Transaction) matchesCategory(kw string) bool {
	return strings.Contains(strings.ToLower(t.Category), kw)
}

func (t *Transaction) matchesAmount(kw string) bool {
	op, num := parseAmountKeyword(kw)
	if op == noneOp {
		// No operator, just string matching
		if num != "" {
			return strings.Contains(fmt.Sprintf("%.2f", t.Amount), num)
		} else {
			return false
		}
	} else {
		// Value comparison using the operator
		// Ignoring the error since format is ensured by regexp match
		targetAmount, _ := strconv.ParseFloat(num, 64)
		switch op {
		case larger:
			return t.Amount > targetAmount
		case smaller:
			return t.Amount < targetAmount
		default:
			panic(fmt.Sprintf("unexpected search keyword operator: %s", op))
		}
	}
}

func parseAmountKeyword(kw string) (matchOp, string) {
	matches := amountRegexp.FindStringSubmatch(kw)
	if matches == nil {
		return noneOp, "" // no match at all
	} else {
		return matchOp(matches[1]), matches[2]
	}
}

func (t *Transaction) matchesDescription(kw string) bool {
	return strings.Contains(strings.ToLower(t.Description), kw)
}
