package payments

import "errors"

var InvalidPaymentIDError = errors.New("payment ID is required")
var InvalidPaymentAccountError = errors.New("payer and recipient accounts must be nonzero and distinct")
var InvalidPaymentAmountError = errors.New("payment amount must be positive")
var InvalidPaymentCurrencyError = errors.New("payment currency is required")
var InvalidPaymentAllocationsError = errors.New("payment requires at least one allocation")
