package ledger

import "errors"

var InvalidCurrencyError = errors.New("invalid currency")
var AccountCurrencyMismatchError = errors.New("posting currency does not match account currency")
var InvalidEntryAmountError = errors.New("invalid entry amount")
var InvalidTransactionAmountError = errors.New("invalid transaction amount")
var InvalidAccountError = errors.New("invalid account")
var InvalidPostingsCountError = errors.New("transaction must contain at least two postings")
var AmountOverflowError = errors.New("amount overflow")

var InvalidTransferAmountError = errors.New("transfer amounts must be positive")
var InvalidAllocationsError = errors.New("allocations must be nonempty and sum to the transfer amount")
var SameTransferAccountError = errors.New("transfer source cannot be a recipient")
