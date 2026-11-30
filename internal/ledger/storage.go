package ledger

import "context"

type AccountRepository interface {
	AddAccount(account *Account) error
	FindByID(ctx context.Context, accountID AccountID) (Account, error)
}

type TransactionRepository interface {
	AddTransaction(transaction *Transaction) (TransactionID, error)
	AddEntry(entry *Entry) error
}
