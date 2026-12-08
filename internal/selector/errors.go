package selector

import "errors"

// Sentinel errors returned by [Selector]. They mirror the JsonUtilCode values
// produced by the valkey-json C++ Selector. Use [errors.Is] to test for them
// and [IsSyntaxError] to distinguish errors that abort an entire evaluation
// from ones that merely end a single search branch.
var (
	// ErrInvalidPath indicates a path that is not valid RFC 9535 syntax. It
	// wraps the underlying parser error. This is a syntax error.
	ErrInvalidPath = errors.New("selector: invalid JSON path")

	// ErrPathNotExist indicates that the path does not exist. It is returned
	// when a write needs to create an intermediate member (a new key may only
	// be created when it is the last child in the path).
	ErrPathNotExist = errors.New("selector: JSON path does not exist")

	// ErrCannotInsertIntoNonObject indicates that a member name was applied
	// to a non-object value in a write (insert/update/delete) mode.
	ErrCannotInsertIntoNonObject = errors.New("selector: cannot insert member into non-object value")

	// ErrInvalidUseOfWildcard indicates that a wildcard was applied to a
	// scalar value. Inside a fan-out it only ends that branch.
	ErrInvalidUseOfWildcard = errors.New("selector: invalid use of wildcard")

	// ErrIndexOutOfBounds indicates an array index outside the array. Writes
	// never grow an array; use JSON.ARRINSERT/ARRAPPEND semantics for that.
	ErrIndexOutOfBounds = errors.New("selector: index out of array boundaries")

	// ErrNotArray indicates that a slice was applied to a non-array value.
	ErrNotArray = errors.New("selector: JSON element is not an array")
)

// IsSyntaxError reports whether err is a syntax error. A syntax error aborts
// the whole evaluation; any other error only ends the search branch that hit
// it, which mirrors Selector::isSyntaxError in valkey-json.
func IsSyntaxError(err error) bool {
	return errors.Is(err, ErrInvalidPath)
}
