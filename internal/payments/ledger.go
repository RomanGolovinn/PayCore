package payments

import (
	"context"

	"github.com/RomanGolovinn/PayCore/internal/ledger"
)

type Transferer interface {
	Transfer(ctx context.Context, cmd ledger.TransferCommand) error
}
