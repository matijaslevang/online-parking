package models

import "testing"

func TestCanTransitionTo(t *testing.T) {
	tests := []struct {
		from    string
		to      string
		allowed bool
	}{
		{TransactionCreated, TransactionPending, true},
		{TransactionCreated, TransactionExpired, true},
		{TransactionCreated, TransactionSuccess, false},
		{TransactionPending, TransactionSuccess, true},
		{TransactionPending, TransactionFailed, true},
		{TransactionPending, TransactionExpired, true},
		{TransactionPending, TransactionRefunded, false},
		{TransactionSuccess, TransactionRefundPending, true},
		{TransactionSuccess, TransactionFailed, false},
		{TransactionRefundPending, TransactionRefunded, true},
		{TransactionRefundPending, TransactionSuccess, false},
		{TransactionFailed, TransactionSuccess, false},
		{TransactionExpired, TransactionSuccess, false},
		{TransactionRefunded, TransactionSuccess, false},
	}

	for _, test := range tests {
		transaction := PspTransaction{Status: test.from}
		if got := transaction.CanTransitionTo(test.to); got != test.allowed {
			t.Errorf("%s -> %s: got %t, want %t", test.from, test.to, got, test.allowed)
		}
	}
}
