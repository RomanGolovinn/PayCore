package ledger

import (
	"context"
)

type Allocation struct {
	AccountID AccountID
	Money     Money
}

type TransferCommand struct {
	SourceAccountID AccountID
	Money           Money
	Allocations     []Allocation
}

func (l *Ledger) Transfer(ctx context.Context, cmd TransferCommand) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if cmd.SourceAccountID == (AccountID{}) {
		return InvalidAccountError
	}
	if cmd.Money.Amount <= 0 {
		return InvalidTransferAmountError
	}
	if !isSupportedCurrency(cmd.Money.Currency) {
		return InvalidCurrencyError
	}
	if len(cmd.Allocations) == 0 {
		return InvalidAllocationsError
	}

	entries := make([]Entry, 0, len(cmd.Allocations)+1)
	entries = append(entries, Entry{
		AccountID: cmd.SourceAccountID,
		Money:     Money{Amount: -cmd.Money.Amount, Currency: cmd.Money.Currency},
	})
	var total Amount
	for _, allocation := range cmd.Allocations {
		if allocation.AccountID == (AccountID{}) {
			return InvalidAccountError
		}
		if allocation.AccountID == cmd.SourceAccountID {
			return SameTransferAccountError
		}
		if allocation.Money.Amount <= 0 {
			return InvalidTransferAmountError
		}
		if allocation.Money.Currency != cmd.Money.Currency {
			return InvalidCurrencyError
		}
		var err error
		total, err = addAmount(total, allocation.Money.Amount)
		if err != nil {
			return err
		}
		entries = append(entries, Entry{AccountID: allocation.AccountID, Money: allocation.Money})
	}
	if total != cmd.Money.Amount {
		return InvalidAllocationsError
	}

	return l.post(ctx, entries)
}
