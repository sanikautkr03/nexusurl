package errors

import (
	"errors"
	"fmt"
)

type Code string

type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	TraceID string `json:"trace_id,omitempty"`
	Err     error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(code Code, message string, err error) error {
	return &Error{Code: code, Message: message, Err: err}
}

func Wrap(code Code, message string, err error) error {
	if err == nil {
		return New(code, message, nil)
	}
	return &Error{Code: code, Message: message, Err: err}
}

func Is(err error, code Code) bool {
	var target *Error
	if errors.As(err, &target) {
		return target.Code == code
	}
	return false
}

var (
	ValidationError    = Code("VALIDATION_ERROR")
	AuthenticationError = Code("AUTHENTICATION_ERROR")
	AuthorizationError  = Code("AUTHORIZATION_ERROR")
	DatabaseError       = Code("DATABASE_ERROR")
	RedisError          = Code("REDIS_ERROR")
	KafkaError          = Code("KAFKA_ERROR")
	InternalError       = Code("INTERNAL_ERROR")
)
