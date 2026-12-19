package apperror

import "net/http"

// ForbiddenError merepresentasikan error 403 dengan payload terstruktur (misal FEATURE_LOCKED / PLAN_LIMIT_REACHED).
type ForbiddenError struct {
	Msg  string
	Data interface{}
}

func (e ForbiddenError) Error() string {
	return e.Msg
}

func (e ForbiddenError) StatusCode() int {
	return http.StatusForbidden
}

func (e ForbiddenError) ResponseMessage() string {
	return e.Msg
}

func (e ForbiddenError) ErrorData() interface{} {
	if e.Data != nil {
		return e.Data
	}
	return e.Msg
}
