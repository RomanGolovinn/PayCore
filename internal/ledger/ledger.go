package ledger

import (
	"context"
	"fmt"
	"math"
)

type Ledger struct {
	AccountRepository     AccountRepository
	TransactionRepository TransactionRepository
}

func NewLedger(accountRepository AccountRepository, transactionRepository TransactionRepository) *Ledger {
	return &Ledger{AccountRepository: accountRepository, TransactionRepository: transactionRepository}
}

func (l *Ledger) post(ctx context.Context, entries []Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(entries) < 2 {
		return InvalidPostingsCountError
	}

	var totalSum Amount
	var currency Currency
	for _, entry := range entries {
		account, err := l.AccountRepository.FindByID(ctx, entry.AccountID)
		if err != nil {
			return fmt.Errorf("load account: %w", err)
		}

		if entry.Money.Amount == 0 {
			return InvalidEntryAmountError
		}

		currency, err = l.currencyCheck(currency, entry.Money.Currency)
		if err != nil {
			return err
		}
		if account.Currency != entry.Money.Currency {
			return AccountCurrencyMismatchError
		}
		totalSum, err = addAmount(totalSum, entry.Money.Amount)
		if err != nil {
			return err
		}
	}
	if totalSum != 0 {
		return InvalidTransactionAmountError
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	transaction := Transaction{entries: entries}
	_, err := l.TransactionRepository.AddTransaction(&transaction)
	if err != nil {
		return fmt.Errorf("add transaction: %w", err)
	}

	return nil
}

func (l *Ledger) currencyCheck(transactionCurrency, entryCurrency Currency) (Currency, error) {
	if !isSupportedCurrency(entryCurrency) {
		return "", InvalidCurrencyError
	}
	if transactionCurrency == "" {
		return entryCurrency, nil
	}
	if entryCurrency != transactionCurrency {
		return "", InvalidCurrencyError
	}
	return transactionCurrency, nil
}

func isSupportedCurrency(currency Currency) bool {
	switch currency {
	case USD, EUR, GBP, JPY, RUB:
		return true
	default:
		return false
	}
}

func addAmount(left, right Amount) (Amount, error) {
	if right > 0 && left > Amount(math.MaxInt64)-right {
		return 0, AmountOverflowError
	}
	if right < 0 && left < Amount(math.MinInt64)-right {
		return 0, AmountOverflowError
	}

	return left + right, nil
}
