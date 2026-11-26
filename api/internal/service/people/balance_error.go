package people

import (
	"fmt"

	domainperson "github.com/pl3lee/chipin/api/internal/domain/person"
)

// BalanceNotSettledError explains which friend's balance blocks a removal.
type BalanceNotSettledError struct {
	Detail string
}

func (e *BalanceNotSettledError) Error() string {
	return fmt.Sprintf("balance_not_settled: %s", e.Detail)
}

// Unwrap keeps errors.Is(err, domainperson.ErrBalanceNotSettled) working.
func (e *BalanceNotSettledError) Unwrap() error {
	return domainperson.ErrBalanceNotSettled
}
