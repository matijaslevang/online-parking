package api

import "testing"

func TestParseAmountMinor(t *testing.T) {
	valid := map[string]int64{"12.50": 1250, "12.5": 1250, "12": 1200, "0.01": 1, "1000000.99": 100000099}
	for amount, expected := range valid {
		actual, ok := parseAmountMinor(amount)
		if !ok || actual != expected {
			t.Errorf("parseAmountMinor(%q) = %d, %v, expected %d", amount, actual, ok, expected)
		}
	}

	invalid := []string{"", "0", "0.00", "-1", "1.234", "1,50", "abc", ".5", "1."}
	for _, amount := range invalid {
		if _, ok := parseAmountMinor(amount); ok {
			t.Errorf("parseAmountMinor(%q) accepted an invalid amount", amount)
		}
	}
}

func TestNewPaymentID(t *testing.T) {
	first, err := newPaymentID()
	if err != nil {
		t.Fatal(err)
	}
	second, _ := newPaymentID()
	if len(first) != 20 || first == second {
		t.Errorf("unexpected payment ids %q and %q", first, second)
	}
}
