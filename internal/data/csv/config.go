package csv

import (
	"cashd/internal/data"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/pflag"
)

var csvConfigFlag string

func init() {
	pflag.StringVar(&csvConfigFlag, "csv-config", "", "CSV configuration json file path")
}

type config struct {
	Columns             map[string]data.TransactionField `json:"columns"`
	DateFormats         []string                         `json:"date_formats"`
	TxnTypeMappings     map[string]data.TransactionType  `json:"transaction_types"`
	AccountTypeMappings map[string]data.AccountType      `json:"account_types"`
	AccountTypeFromName map[string]data.AccountType      `json:"account_type_from_name"`
}

func getConfig() *config {
	if csvConfigFlag == "" {
		return defaultConfig
	}

	fileContent, err := os.ReadFile(csvConfigFlag)
	if err != nil {
		panic(fmt.Sprintf("Error reading CSV config file: %v", err))
	}

	var c config
	err = json.Unmarshal(fileContent, &c)
	if err != nil {
		panic(fmt.Sprintf("Error unmarshaling CSV config: %v", err))
	}

	if c.Columns == nil {
		c.Columns = defaultConfig.Columns
	}
	if c.DateFormats == nil {
		c.DateFormats = defaultConfig.DateFormats
	}
	if c.TxnTypeMappings == nil {
		c.TxnTypeMappings = defaultConfig.TxnTypeMappings
	}
	if c.AccountTypeMappings == nil {
		c.AccountTypeMappings = defaultConfig.AccountTypeMappings
	}
	if c.AccountTypeFromName == nil {
		c.AccountTypeFromName = defaultConfig.AccountTypeFromName
	}

	return &c
}

var defaultConfig = func() *config {
	c := &config{
		DateFormats: []string{
			time.DateOnly,
			time.DateTime,
		},
		TxnTypeMappings: map[string]data.TransactionType{
			"income":  data.Income,
			"inc.":    data.Income,
			"expense": data.Expense,
			"exp.":    data.Expense,
			"exps.":   data.Expense,
		},
		AccountTypeMappings: map[string]data.AccountType{},
		AccountTypeFromName: map[string]data.AccountType{
			"^cash$":             data.AcctCash,
			"checking$":          data.AcctBankAccount,
			"saving(s)?$":        data.AcctBankAccount,
			"credit(\\s?card)?$": data.AcctCreditCard,
		},
	}

	c.Columns = map[string]data.TransactionField{}
	for _, f := range data.AllTransactionFields {
		c.Columns[string(f)] = f
	}

	return c
}()
