package models

import (
	"errors"
	"time"
)

var (
	ErrToManyRequest = errors.New("To many request")
)

type RateLimitError struct {
	RetryAfter    time.Duration
	HasRetryAfter bool
}

func (*RateLimitError) Error() string {
	return ErrToManyRequest.Error()
}

func (*RateLimitError) Unwrap() error {
	return ErrToManyRequest
}
