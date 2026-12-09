package ledger

import (
	"bufio"
	"cashd/internal/data"
	"fmt"
	"io"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	assets      = "assets"
	liability   = "liability"
	liabilities = "liabilities"
	expense     = "expense"
	expenses    = "expenses"
	income      = "income"
)

var (
	// Regex to match transaction header: YYYY-MM-DD Description
	// TODO: add support for '!' or '*' or '(code)' after date
	// TODO: add support for '| note'
	transactionHeaderRegex = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})\s+(.*)$`)
	// Regex to match account line, e.g.:
	//   expenses:food:dining  $49.99
	//   income:Cash Back  $-47.11
	//   liabilities:BoA 123  -$49.99
	//   assets:BoA Checking  $47.11
	// TODO: add support for commodity other than '$'
	accountLineRegex = regexp.MustCompile(`^\s+([^:]+):(.+?)\s{2,}(?:-\$|\$-?)([\d,]+\.?\d*)$`)
)

// parseJournal reads the ledger/hledger journal output and parses transactions.
func parseJournal(reader io.ReadCloser) ([]*data.Transaction, error) {
	var transactions []*data.Transaction
	scanner := bufio.NewScanner(reader)

	var current data.Transaction
	var numPostings int

	flushCurrent := func() {
		// Currently only handling transactions that involve exactly 2 postings
		// TODO: add support for more than 2 postings
		if numPostings == 2 && current.IsValid() {
			t := current
			transactions = append(transactions, &t)
		}
		current = data.Transaction{}
		numPostings = 0
	}

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			// Skip empty lines and comments
			continue
		}

		if matches := transactionHeaderRegex.FindStringSubmatch(line); len(matches) > 0 {
			flushCurrent()

			dateStr := matches[1]
			description := matches[2]

			parsedDate, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
			if err != nil {
				return nil, fmt.Errorf("failed to parse date %q: %w", dateStr, err)
			}
			current.Date = parsedDate
			current.Description = description
		} else if matches := accountLineRegex.FindStringSubmatch(line); len(matches) > 0 {
			numPostings++
			typeStr := strings.ToLower(strings.TrimSpace(matches[1]))
			accountOrCategory := strings.TrimSpace(matches[2])
			amountStr := strings.ReplaceAll(matches[3], ",", "")

			amount, err := strconv.ParseFloat(amountStr, 64)
			if err != nil {
				return nil, fmt.Errorf("failed to parse amount %q: %w", amountStr, err)
			}
			current.Amount = math.Abs(amount)

			switch typeStr {
			case expense, expenses:
				current.Type = data.Expense
				current.Category = accountOrCategory
			case income:
				current.Type = data.Income
				current.Category = accountOrCategory
			case assets:
				current.Account = accountOrCategory
				if strings.ToLower(current.Account) == "cash" {
					current.AccountType = data.AcctCash
				} else {
					current.AccountType = data.AcctBankAccount
				}
			case liability, liabilities:
				current.Account = accountOrCategory
				current.AccountType = data.AcctCreditCard
			}
		} else {
			log.Printf("skipping line: %s\n", line)
		}
	}
	flushCurrent()

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error parsing hledger journal: %w", err)
	}

	return transactions, nil
}
