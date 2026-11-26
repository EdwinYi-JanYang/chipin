package group

import (
	"fmt"

	domaingroup "github.com/pl3lee/chipin/api/internal/domain/group"
)

// BalanceNotSettledError explains which member's balance blocks a removal.
type BalanceNotSettledError struct {
	Detail string
}

func (e *BalanceNotSettledError) Error() string {
	return fmt.Sprintf("balance_not_settled: %s", e.Detail)
}

// Unwrap keeps errors.Is(err, domaingroup.ErrBalanceNotSettled) working.
func (e *BalanceNotSettledError) Unwrap() error {
	return domaingroup.ErrBalanceNotSettled
}
