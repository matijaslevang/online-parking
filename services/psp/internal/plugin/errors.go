package plugin

import "errors"

// ErrUnsupportedCurrency is returned by a plugin that cannot process the transaction currency.
var ErrUnsupportedCurrency = errors.New("currency is not supported by this payment method")

// ErrBankMerchantIDMissing is returned by bank plugins when the client has no bank merchant id set.
var ErrBankMerchantIDMissing = errors.New("client has no bank merchant id")
