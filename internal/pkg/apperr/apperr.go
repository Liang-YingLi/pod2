// Package apperr defines the shared business error catalog and structured error type.
package apperr

import "net/http"

type Spec struct {
	Code       int
	Reason     string
	HTTPStatus int
}

var (
	InvalidParams     = Spec{Code: 50001, Reason: "INVALID_PARAMS", HTTPStatus: http.StatusBadRequest}
	ResourceConflict  = Spec{Code: 50002, Reason: "RESOURCE_CONFLICT", HTTPStatus: http.StatusConflict}
	TaskNotFound      = Spec{Code: 50003, Reason: "TASK_NOT_FOUND", HTTPStatus: http.StatusNotFound}
	TaskStateConflict = Spec{Code: 50004, Reason: "TASK_STATE_CONFLICT", HTTPStatus: http.StatusConflict}
	InternalError     = Spec{Code: 50005, Reason: "INTERNAL_ERROR", HTTPStatus: http.StatusInternalServerError}

	AuthFailed             = Spec{Code: 40101, Reason: "AUTH_FAILED", HTTPStatus: http.StatusUnauthorized}
	Unauthorized           = Spec{Code: 40102, Reason: "UNAUTHORIZED", HTTPStatus: http.StatusUnauthorized}
	Forbidden              = Spec{Code: 40301, Reason: "FORBIDDEN", HTTPStatus: http.StatusForbidden}
	AccountDisabled        = Spec{Code: 40302, Reason: "ACCOUNT_DISABLED", HTTPStatus: http.StatusForbidden}
	AccountLocked          = Spec{Code: 40303, Reason: "ACCOUNT_LOCKED", HTTPStatus: http.StatusForbidden}
	PasswordChangeRequired = Spec{Code: 40304, Reason: "PASSWORD_CHANGE_REQUIRED", HTTPStatus: http.StatusForbidden}
	UserNotFound           = Spec{Code: 40401, Reason: "USER_NOT_FOUND", HTTPStatus: http.StatusNotFound}
	UsernameExists         = Spec{Code: 40901, Reason: "USERNAME_EXISTS", HTTPStatus: http.StatusConflict}
)

type Error struct {
	Code       int
	Reason     string
	HTTPStatus int
	Message    string
	Cause      error
}

func New(spec Spec, message string) *Error {
	return &Error{
		Code:       spec.Code,
		Reason:     spec.Reason,
		HTTPStatus: spec.HTTPStatus,
		Message:    message,
	}
}

func Wrap(spec Spec, message string, cause error) *Error {
	return &Error{
		Code:       spec.Code,
		Reason:     spec.Reason,
		HTTPStatus: spec.HTTPStatus,
		Message:    message,
		Cause:      cause,
	}
}

func Internal(cause error) *Error {
	return Wrap(InternalError, "系统内部错误", cause)
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return e.Reason
}

func (e *Error) Unwrap() error {
	return e.Cause
}
