package clierror

import stderrors "errors"

type Kind string

const (
	APIError          Kind = "api_error"
	AuthError         Kind = "auth_error"
	ValidationError   Kind = "validation_error"
	CapabilityError   Kind = "capability_error"
	ConnectivityError Kind = "connectivity_error"
	TimeoutError      Kind = "timeout_error"
	InternalError     Kind = "internal_error"
)

const (
	ExitSuccess      = 0
	ExitAPI          = 1
	ExitAuth         = 2
	ExitValidation   = 3
	ExitCapability   = 4
	ExitConnectivity = 5
	ExitTimeout      = 6
	ExitInternal     = 7
)

type Error struct {
	Code    int            `json:"code" yaml:"code"`
	Reason  Kind           `json:"reason" yaml:"reason"`
	Message string         `json:"message" yaml:"message"`
	Hint    string         `json:"hint,omitempty" yaml:"hint,omitempty"`
	Meta    map[string]any `json:"meta,omitempty" yaml:"meta,omitempty"`
	Err     error          `json:"-" yaml:"-"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func New(code int, reason Kind, message, hint string, meta map[string]any) *Error {
	return &Error{
		Code:    code,
		Reason:  reason,
		Message: message,
		Hint:    hint,
		Meta:    meta,
	}
}

func Wrap(err error, code int, reason Kind, message, hint string, meta map[string]any) *Error {
	return &Error{
		Code:    code,
		Reason:  reason,
		Message: message,
		Hint:    hint,
		Meta:    meta,
		Err:     err,
	}
}

func NewAPI(message, hint string) *Error {
	return New(ExitAPI, APIError, message, hint, nil)
}

func NewAuth(message, hint string) *Error {
	return New(ExitAuth, AuthError, message, hint, nil)
}

func NewValidation(message, hint string) *Error {
	return New(ExitValidation, ValidationError, message, hint, nil)
}

func NewCapability(message, hint string) *Error {
	return New(ExitCapability, CapabilityError, message, hint, nil)
}

func NewConnectivity(message, hint string) *Error {
	return New(ExitConnectivity, ConnectivityError, message, hint, nil)
}

func NewTimeout(message, hint string) *Error {
	return New(ExitTimeout, TimeoutError, message, hint, nil)
}

func NewInternal(message string, err error) *Error {
	return Wrap(err, ExitInternal, InternalError, message, "rerun with --log-level debug for more context", nil)
}

func As(err error) *Error {
	if err == nil {
		return nil
	}

	var target *Error
	if stderrors.As(err, &target) {
		return target
	}

	return &Error{
		Code:    ExitInternal,
		Reason:  InternalError,
		Message: err.Error(),
		Err:     err,
	}
}

func ExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}

	return As(err).Code
}

type Envelope struct {
	Error Payload `json:"error" yaml:"error"`
}

type Payload struct {
	Code    int            `json:"code" yaml:"code"`
	Reason  Kind           `json:"reason" yaml:"reason"`
	Message string         `json:"message" yaml:"message"`
	Hint    string         `json:"hint,omitempty" yaml:"hint,omitempty"`
	Meta    map[string]any `json:"meta,omitempty" yaml:"meta,omitempty"`
}

func EnvelopeFor(err error) Envelope {
	cliErr := As(err)
	if cliErr == nil {
		cliErr = &Error{Code: ExitSuccess, Reason: InternalError}
	}

	return Envelope{
		Error: Payload{
			Code:    cliErr.Code,
			Reason:  cliErr.Reason,
			Message: cliErr.Message,
			Hint:    cliErr.Hint,
			Meta:    cliErr.Meta,
		},
	}
}
