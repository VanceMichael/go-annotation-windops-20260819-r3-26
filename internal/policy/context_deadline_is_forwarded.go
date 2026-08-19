package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateContextDeadlineIsForwarded(ctx Context) (Result, error) {
	return evaluateSeededContextDeadlineIsForwarded(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
