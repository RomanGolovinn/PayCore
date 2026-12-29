package payments

import (
	"errors"
	"reflect"
	"testing"

	"github.com/RomanGolovinn/PayCore/internal/ledger"
)

var _ Transferer = (*ledger.Ledger)(nil)

func TestNewPaymentIntent(t *testing.T) {
	id := PaymentID{1}
	payer, recipient := ledger.AccountID{2}, ledger.AccountID{3}
	money := ledger.Money{Amount: 1000, Currency: ledger.USD}

	t.Run("creates intent without executing a transfer", func(t *testing.T) {
		allocations := []ledger.Allocation{{AccountID: recipient, Money: money}}
		got, err := NewPaymentIntent(id, payer, money, allocations)
		if err != nil {
			t.Fatal(err)
		}
		want := PaymentIntent{ID: id, PayerAccountID: payer, Money: money, Allocations: allocations, Status: Created}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("NewPaymentIntent() = %+v, want %+v", got, want)
		}
	})

	t.Run("creates intent with multiple allocations", func(t *testing.T) {
		allocations := []ledger.Allocation{
			{AccountID: recipient, Money: ledger.Money{Amount: 970, Currency: ledger.USD}},
			{AccountID: ledger.AccountID{4}, Money: ledger.Money{Amount: 30, Currency: ledger.USD}},
		}
		got, err := NewPaymentIntent(id, payer, money, allocations)
		if err != nil {
			t.Fatal(err)
		}
		want := PaymentIntent{ID: id, PayerAccountID: payer, Money: money, Allocations: allocations, Status: Created}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("NewPaymentIntent() = %+v, want %+v", got, want)
		}
	})

	t.Run("copies input allocations", func(t *testing.T) {
		want := ledger.Allocation{AccountID: recipient, Money: money}
		allocations := []ledger.Allocation{want}
		got, err := NewPaymentIntent(id, payer, money, allocations)
		if err != nil {
			t.Fatal(err)
		}
		allocations[0] = ledger.Allocation{}
		if len(got.Allocations) != 1 || got.Allocations[0] != want {
			t.Fatalf("payment allocations after changing input = %+v, want [%+v]", got.Allocations, want)
		}
	})

	t.Run("missing allocations", func(t *testing.T) {
		_, err := NewPaymentIntent(id, payer, money, nil)
		if !errors.Is(err, InvalidPaymentAllocationsError) {
			t.Fatalf("NewPaymentIntent() error = %v, want %v", err, InvalidPaymentAllocationsError)
		}
	})

	for _, tt := range []struct {
		name             string
		id               PaymentID
		payer, recipient ledger.AccountID
		money            ledger.Money
		wantErr          error
	}{
		{"missing ID", PaymentID{}, payer, recipient, money, InvalidPaymentIDError},
		{"missing payer", id, ledger.AccountID{}, recipient, money, InvalidPaymentAccountError},
		{"missing recipient", id, payer, ledger.AccountID{}, money, InvalidPaymentAccountError},
		{"same account", id, payer, payer, money, InvalidPaymentAccountError},
		{"zero amount", id, payer, recipient, ledger.Money{Currency: ledger.USD}, InvalidPaymentAmountError},
		{"negative amount", id, payer, recipient, ledger.Money{Amount: -1, Currency: ledger.USD}, InvalidPaymentAmountError},
		{"missing currency", id, payer, recipient, ledger.Money{Amount: 1}, InvalidPaymentCurrencyError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			allocations := []ledger.Allocation{{AccountID: tt.recipient, Money: tt.money}}
			_, err := NewPaymentIntent(tt.id, tt.payer, tt.money, allocations)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPaymentIntent() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
