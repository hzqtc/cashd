package data

import (
	"testing"
	"time"
)

func TestIdentifyDuplicates(t *testing.T) {
	now := time.Now()
	t0 := &Transaction{
		Date:        now,
		Type:        Income,
		Account:     "Checking",
		Amount:      100.0,
		Category:    "Salary",
		Description: "T0",
	}
	t1 := &Transaction{
		Date:        now.Add(24 * time.Hour),
		Type:        Income,
		Account:     "Checking",
		Amount:      100.0,
		Category:    "Salary",
		Description: "T0",
	}
	t2 := &Transaction{
		Date:        now.Add(49 * time.Hour), // More than 2 days from T0, but within 2 days from T1
		Type:        Income,
		Account:     "Checking",
		Amount:      100.0,
		Category:    "Salary",
		Description: "T0",
	}
	t3 := &Transaction{
		Date:        now.Add(time.Hour),
		Type:        Expense, // Different type
		Account:     "Checking",
		Amount:      100.0,
		Category:    "Salary",
		Description: "T0",
	}

	txns := []*Transaction{t0, t1, t2, t3}

	IdentifyDuplicates(txns)

	if !t0.IsDuplicate {
		t.Errorf("T0 should be duplicate")
	}
	if !t1.IsDuplicate {
		t.Errorf("T1 should be duplicate")
	}
	if !t2.IsDuplicate {
		t.Errorf("T2 should be duplicate")
	}
	if t3.IsDuplicate {
		t.Errorf("T3 should not be duplicate (different type)")
	}
}
