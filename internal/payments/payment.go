package payments

import (
	"uuid"

	"github.com/RomanGolovinn/PayCore/internal/ledger"
)

type PaymentID uuid.UUID

type PaymentStatus string

const (
	Created    PaymentStatus = "CREATED"
	Processing PaymentStatus = "PROCESSING"
	Succeeded  PaymentStatus = "SUCCEEDED"
	Failed     PaymentStatus = "FAILED"
)

type PaymentIntent struct {
	ID             PaymentID
	PayerAccountID ledger.AccountID
	Money          ledger.Money
	Allocations    []ledger.Allocation
	Status         PaymentStatus
}

func NewPaymentIntent(id PaymentID, payer ledger.AccountID, money ledger.Money, allocations []ledger.Allocation) (PaymentIntent, error) {
	if id == (PaymentID{}) {
		return PaymentIntent{}, InvalidPaymentIDError
	}
	if payer == (ledger.AccountID{}) {
		return PaymentIntent{}, InvalidPaymentAccountError
	}
	if money.Amount <= 0 {
		return PaymentIntent{}, InvalidPaymentAmountError
	}
	if money.Currency == "" {
		return PaymentIntent{}, InvalidPaymentCurrencyError
	}
	if len(allocations) == 0 {
		return PaymentIntent{}, InvalidPaymentAllocationsError
	}
	for _, allocation := range allocations {
		if allocation.AccountID == (ledger.AccountID{}) || allocation.AccountID == payer {
			return PaymentIntent{}, InvalidPaymentAccountError
		}
	}

	return PaymentIntent{
		ID:             id,
		PayerAccountID: payer,
		Money:          money,
		Allocations:    append([]ledger.Allocation(nil), allocations...),
		Status:         Created,
	}, nil
}
