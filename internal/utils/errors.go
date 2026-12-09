package utils

import (
	"errors"
	"fmt"
)

var (
	ErrProtoUnbalancedQuotes         = errors.New("Protocol error: unbalanced quotes in request")
	ErrProtoInvalidMultiBulkLength   = errors.New("Protocol error: invalid multibulk length")
	ErrProtoInvalidBulkLength        = errors.New("Protocol error: invalid bulk length")
	ErrProtoExpectedString           = errors.New("Protocol error: expected '$'")
	ErrSyntaxError                   = errors.New("syntax error")
	ErrBadDigest                     = errors.New("digest must be exactly 16 hexadecimal characters")
	ErrNotInt                        = errors.New("value is not an integer or out of range")
	ErrIncrDecrOverflow              = errors.New("increment or decrement would overflow")
	ErrWrongTypeErr                  = errors.New("Operation against a key holding the wrong kind of value")
	ErrNoProtoErr                    = errors.New("unsupported protocol version")
	ErrNoSuchKey                     = errors.New("no such key")
	ErrIndexOutOfRange               = errors.New("index out of range")
	ErrWrongArgsNum                  = func(cmd string) error { return fmt.Errorf("wrong number of arguments for '%s' command", cmd) }
	ErrNewObjectsMustBeCreatedAtRoot = errors.New("new objects must be created at the root")
	ErrNotValidJson                  = errors.New("proivded input is not a valid json")
	ErrDocumentDoesNotExist          = errors.New("document doesn't exist")
)
