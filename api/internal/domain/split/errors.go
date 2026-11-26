package split

import "errors"

var (
	ErrNoParticipants         = errors.New("no participants")
	ErrDuplicateParticipant   = errors.New("duplicate participant")
	ErrInvalidMethod          = errors.New("invalid split method")
	ErrInvalidTotal           = errors.New("total")
	ErrInvalidValue           = errors.New("split value")
	ErrPercentValue           = errors.New("split percent")
	ErrPercentTotal           = errors.New("split percents")
	ErrShareWeight            = errors.New("share weight")
	ErrExactTotal             = errors.New("exact amounts")
	ErrAdjustmentsExceedTotal = errors.New("adjustments exceed the total")
	ErrNegativeShare          = errors.New("negative share")
	ErrInvalidExtras          = errors.New("extras")
	ErrItemNoPeople           = errors.New("item")
	ErrInvalidItemAmount      = errors.New("item amount")
	ErrItemTotal              = errors.New("items and extras")
	ErrNoPayers               = errors.New("no payers")
	ErrDuplicatePayer         = errors.New("duplicate payer")
	ErrInvalidPayerAmount     = errors.New("payer amount")
	ErrPayerTotal             = errors.New("payers")
	ErrNoWeights              = errors.New("no weights")
	ErrInvalidWeight          = errors.New("weight")
	ErrNegativeWeight         = errors.New("negative weight")
	ErrZeroWeights            = errors.New("weights")
)
