package ledger

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
	"uuid"
)

func TestTransfer(t *testing.T) {
	t.Parallel()
	source, seller, fee := AccountID(uuid.New()), AccountID(uuid.New()), AccountID(uuid.New())
	allocation := func(id AccountID, amount Amount) Allocation {
		return Allocation{AccountID: id, Money: Money{Amount: amount, Currency: USD}}
	}
	storageErr := errors.New("storage unavailable")
	for _, tt := range []struct {
		name       string
		mutate     func(*TransferCommand, *fakeAccountRepository)
		storageErr error
		canceled   bool
		wantErr    error
	}{
		{name: "split transfer"},
		{name: "single recipient", mutate: func(c *TransferCommand, _ *fakeAccountRepository) {
			c.Allocations = []Allocation{allocation(seller, 100)}
		}},
		{name: "duplicate recipient", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[1].AccountID = seller }},
		{name: "zero source", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.SourceAccountID = AccountID{} }, wantErr: InvalidAccountError},
		{name: "zero recipient", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].AccountID = AccountID{} }, wantErr: InvalidAccountError},
		{name: "self transfer", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].AccountID = source }, wantErr: SameTransferAccountError},
		{name: "no allocations", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations = nil }, wantErr: InvalidAllocationsError},
		{name: "under allocation", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Money.Amount = 101 }, wantErr: InvalidAllocationsError},
		{name: "over allocation", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Money.Amount = 99 }, wantErr: InvalidAllocationsError},
		{name: "zero total", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Money.Amount = 0 }, wantErr: InvalidTransferAmountError},
		{name: "negative total", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Money.Amount = math.MinInt64 }, wantErr: InvalidTransferAmountError},
		{name: "zero allocation", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].Money.Amount = 0 }, wantErr: InvalidTransferAmountError},
		{name: "negative allocation", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].Money.Amount = -1 }, wantErr: InvalidTransferAmountError},
		{name: "unsupported currency", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Money.Currency = "XYZ" }, wantErr: InvalidCurrencyError},
		{name: "mixed allocation currency", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].Money.Currency = EUR }, wantErr: InvalidCurrencyError},
		{name: "overflow", mutate: func(c *TransferCommand, _ *fakeAccountRepository) { c.Allocations[0].Money.Amount = math.MaxInt64 }, wantErr: AmountOverflowError},
		{name: "maximum total", mutate: func(c *TransferCommand, _ *fakeAccountRepository) {
			c.Money.Amount = math.MaxInt64
			c.Allocations = []Allocation{allocation(seller, math.MaxInt64)}
		}},
		{name: "missing source", mutate: func(_ *TransferCommand, r *fakeAccountRepository) { delete(r.accounts, source) }, wantErr: InvalidAccountError},
		{name: "missing recipient", mutate: func(_ *TransferCommand, r *fakeAccountRepository) { delete(r.accounts, seller) }, wantErr: InvalidAccountError},
		{name: "account currency mismatch", mutate: func(_ *TransferCommand, r *fakeAccountRepository) {
			r.accounts[seller] = Account{AccountID: seller, Currency: EUR}
		}, wantErr: AccountCurrencyMismatchError},
		{name: "read error", mutate: func(_ *TransferCommand, r *fakeAccountRepository) { r.err = storageErr }, wantErr: storageErr},
		{name: "write error", storageErr: storageErr, wantErr: storageErr},
		{name: "canceled", canceled: true, wantErr: context.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			accounts := existingAccounts(source, seller, fee)
			transactions := &fakeTransactionRepository{err: tt.storageErr}
			cmd := TransferCommand{SourceAccountID: source, Money: Money{Amount: 100, Currency: USD}, Allocations: []Allocation{allocation(seller, 97), allocation(fee, 3)}}
			if tt.mutate != nil {
				tt.mutate(&cmd, accounts)
			}
			before := append([]Allocation(nil), cmd.Allocations...)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.canceled {
				cancel()
			}
			err := NewLedger(accounts, transactions).Transfer(ctx, cmd)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(cmd.Allocations, before) {
				t.Fatal("input allocations changed")
			}
			wantWrite := tt.wantErr == nil || tt.storageErr != nil
			if transactions.called != wantWrite {
				t.Fatalf("write called = %v, want %v", transactions.called, wantWrite)
			}
			if tt.wantErr != nil {
				return
			}
			want := []Entry{{AccountID: source, Money: Money{Amount: -cmd.Money.Amount, Currency: cmd.Money.Currency}}}
			for _, a := range cmd.Allocations {
				want = append(want, Entry{AccountID: a.AccountID, Money: a.Money})
			}
			if !reflect.DeepEqual(transactions.transaction.entries, want) {
				t.Fatalf("entries = %v, want %v", transactions.transaction.entries, want)
			}
		})
	}
}
