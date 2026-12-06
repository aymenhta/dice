package test_helpers

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/aymenhta/dice/internal/utils"
)

type DiceTestClient struct {
	rd  *bufio.Reader
	wr  io.Writer
	out []byte
}

func NewTestClient(conn io.ReadWriter) *DiceTestClient {
	return &DiceTestClient{
		rd:  bufio.NewReader(conn),
		wr:  conn,
		out: make([]byte, 1024),
	}
}

func (c *DiceTestClient) Do(t *testing.T, args ...string) string {
	t.Helper()
	var in bytes.Buffer
	fmt.Fprintf(&in, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&in, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := in.WriteTo(c.wr); err != nil {
		t.Fatalf("failed to write encoded command: %v", err)
	}
	n, err := c.rd.Read(c.out)
	if err != nil {
		t.Fatalf("failed to read the response: %v", err)
	}
	return utils.BStr(c.out[:n])
}

func (c *DiceTestClient) ExpectSStr(t *testing.T, got string, want string) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '+', "simple string")
	if payload != want {
		t.Fatalf("expected simple string %q, got %q", want, payload)
	}
}

func (c *DiceTestClient) ExpectTTLWithin(t *testing.T, key string, lo, hi int64) {
	t.Helper()
	c.ExpectIntSatisfiesPredicate(t, c.Do(t, "TTL", key), func(x int64) bool {
		return x > lo && x <= hi
	})
}

func (c *DiceTestClient) ExpectOK(t *testing.T, got string) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '+', "simple string")
	if payload != "OK" {
		t.Fatalf("expected simple string %q, got %q", "OK", payload)
	}
}

func (c *DiceTestClient) ExpectErr(t *testing.T, got string, want error) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '-', "error")
	if want == nil {
		t.Fatal("want error must not be nil in ExpectErr")
	}
	if !strings.Contains(payload, want.Error()) {
		t.Fatalf("expected error containing %q, got %q", want.Error(), payload)
	}
}

func (c *DiceTestClient) ExpectErrOneOf(t *testing.T, got string, errs ...error) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '-', "error")
	if len(errs) == 0 {
		t.Fatal("wanted errors range must not be empty in ExpectErrWithin")
	}

	for _, err := range errs {
		if strings.Contains(payload, err.Error()) {
			return
		}
	}

	t.Fatalf("expected error to be on of %+v, but got %q instead.", errs, got)
}

func (c *DiceTestClient) ExpectInt(t *testing.T, got string, want int64) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if n != want {
		t.Fatalf("expected integer %d, got %d", want, n)
	}
}

func (c *DiceTestClient) ExpectIntSatisfiesPredicate(t *testing.T, got string, pred func(x int64) bool) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if !pred(n) {
		t.Fatalf("expected integer %d, but got something else instead", n)
	}
}

func (c *DiceTestClient) ExpectBulkStr(t *testing.T, x string, want string) {
	t.Helper()
	if len(x) < 4 || x[0] != '$' {
		t.Fatalf("expected bulk string reply, got %q", x)
	}

	crlfIdx := strings.Index(x[1:], "\r\n")
	if crlfIdx < 0 {
		t.Fatalf("invalid bulk string: missing length CRLF in %q", x)
	}

	lenStr := x[1 : 1+crlfIdx]
	length, err := strconv.ParseInt(lenStr, 10, 64)
	if err != nil {
		t.Fatalf("invalid bulk string length %q: %v", lenStr, err)
	}
	if length < 0 {
		t.Fatalf("expected non-negative bulk string length, got %d", length)
	}

	dataStart := 1 + crlfIdx + 2
	dataEnd := dataStart + int(length)
	if dataEnd+2 > len(x) {
		t.Fatalf("invalid bulk string: truncated payload for length %d in %q", length, x)
	}
	if x[dataEnd] != '\r' || x[dataEnd+1] != '\n' {
		t.Fatalf("invalid bulk string: missing trailing CRLF after data in %q", x)
	}

	got := x[dataStart:dataEnd]
	if got != want {
		t.Fatalf("expected bulk string %q, got %q", want, got)
	}
}

func (c *DiceTestClient) ExpectNullBulkStr(t *testing.T, got string) {
	t.Helper()
	if got != "$-1\r\n" {
		t.Fatalf("expected null bulk string %q, got %q", "$-1\r\n", got)
	}
}

func (c *DiceTestClient) ExpectNullArray(t *testing.T, got string) {
	t.Helper()
	if got != "*-1\r\n" {
		t.Fatalf("expected null array %q, got %q", "*-1\r\n", got)
	}
}

func (c *DiceTestClient) ExpectNull(t *testing.T, got string) {
	t.Helper()
	if got != "*-1\r\n" && got != "$-1\r\n" {
		t.Fatalf("expected null array %q or a null bulk string %q, but got %q instead", "*-1\r\n", "$-1\r\n", got)
	}
}

// ExpectArray validates a RESP array header (*<count>\r\n), splits out <count>
// framed RESP elements, and invokes assertElem on each element in order.
//
// Example:
//
//	func TestRESPArrayAndNullBulk(t *testing.T) {
//			raw := "*3\r\n$3\r\nfoo\r\n$-1\r\n:42\r\n"
//			ExpectArray(t, raw, 3, func(t *testing.T, idx int, elem string) {
//				switch idx {
//				case 0:
//					ExpectBulkStr(t, elem, "foo")
//				case 1:
//					ExpectNullBulkStr(t, elem)
//				case 2:
//					ExpectInt(t, elem, 42)
//				}
//			})
//		}
func (c *DiceTestClient) ExpectArray(t *testing.T, got string, wantCount int, assertElem func(t *testing.T, idx int, elem string)) {
	t.Helper()
	if len(got) < 4 || got[0] != '*' {
		t.Fatalf("expected array reply, got %q", got)
	}

	crlfIdx := strings.Index(got[1:], "\r\n")
	if crlfIdx < 0 {
		t.Fatalf("invalid array header: missing CRLF in %q", got)
	}

	countStr := got[1 : 1+crlfIdx]
	count, err := strconv.Atoi(countStr)
	if err != nil {
		t.Fatalf("invalid array element count %q: %v", countStr, err)
	}
	if count < 0 {
		t.Fatalf("expected non-negative array count, got %d; use ExpectNullArray for *-1\\r\\n", count)
	}
	if count != wantCount {
		t.Fatalf("expected array length %d, got %d in %q", wantCount, count, got)
	}

	offset := 1 + crlfIdx + 2
	for i := 0; i < count; i++ {
		elem, nextOffset, err := consumeRESPElement(got, offset)
		if err != nil {
			t.Fatalf("invalid array element %d in %q: %v", i, got, err)
		}
		if assertElem != nil {
			assertElem(t, i, elem)
		}
		offset = nextOffset
	}

	if offset != len(got) {
		t.Fatalf("unexpected trailing bytes after %d array elements: %q", count, got[offset:])
	}
}

func consumeRESPElement(buf string, start int) (string, int, error) {
	if start >= len(buf) {
		return "", start, fmt.Errorf("unexpected end of buffer at offset %d", start)
	}

	switch buf[start] {
	case '+', '-', ':':
		relCRLF := strings.Index(buf[start+1:], "\r\n")
		if relCRLF < 0 {
			return "", start, fmt.Errorf("missing CRLF for simple/error/integer element at offset %d", start)
		}
		end := start + 1 + relCRLF + 2
		return buf[start:end], end, nil

	case '$':
		relCRLF := strings.Index(buf[start+1:], "\r\n")
		if relCRLF < 0 {
			return "", start, fmt.Errorf("missing bulk string length CRLF at offset %d", start)
		}
		lenStr := buf[start+1 : start+1+relCRLF]
		length, err := strconv.Atoi(lenStr)
		if err != nil {
			return "", start, fmt.Errorf("invalid bulk string length %q: %w", lenStr, err)
		}
		headerEnd := start + 1 + relCRLF + 2
		if length == -1 {
			return buf[start:headerEnd], headerEnd, nil
		}
		if length < 0 {
			return "", start, fmt.Errorf("invalid negative bulk string length %d", length)
		}
		dataEnd := headerEnd + length
		if dataEnd+2 > len(buf) {
			return "", start, fmt.Errorf("truncated bulk string data at offset %d", start)
		}
		if buf[dataEnd] != '\r' || buf[dataEnd+1] != '\n' {
			return "", start, fmt.Errorf("missing trailing CRLF after bulk string data at offset %d", start)
		}
		return buf[start : dataEnd+2], dataEnd + 2, nil

	case '*':
		relCRLF := strings.Index(buf[start+1:], "\r\n")
		if relCRLF < 0 {
			return "", start, fmt.Errorf("missing array length CRLF at offset %d", start)
		}
		countStr := buf[start+1 : start+1+relCRLF]
		count, err := strconv.Atoi(countStr)
		if err != nil {
			return "", start, fmt.Errorf("invalid nested array count %q: %w", countStr, err)
		}
		cur := start + 1 + relCRLF + 2
		if count == -1 {
			return buf[start:cur], cur, nil
		}
		if count < 0 {
			return "", start, fmt.Errorf("invalid negative array count %d", count)
		}
		for i := 0; i < count; i++ {
			_, nextCur, err := consumeRESPElement(buf, cur)
			if err != nil {
				return "", start, err
			}
			cur = nextCur
		}
		return buf[start:cur], cur, nil

	default:
		return "", start, fmt.Errorf("unknown RESP type prefix %q at offset %d", buf[start], start)
	}
}

//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//

func EncodeCmdTo(t *testing.T, w io.Writer, args ...string) {
	t.Helper()
	if w == nil {
		t.Fatal("writer must not be nil")
	}

	var buff bytes.Buffer
	fmt.Fprintf(&buff, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&buff, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := buff.WriteTo(w); err != nil {
		t.Fatalf("failed to write encoded command: %v", err)
	}
}

func SendCmdWithReply(t *testing.T, rw io.ReadWriter, out []byte, args ...string) string {
	t.Helper()
	if rw == nil {
		t.Fatal("writer must not be nil")
	}

	var buff bytes.Buffer
	fmt.Fprintf(&buff, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&buff, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := buff.WriteTo(rw); err != nil {
		t.Fatalf("failed to write encoded command: %v", err)
	}

	n, err := rw.Read(out)
	if err != nil {
		t.Fatalf("failed to read the response: %v", err)
	}

	return utils.BStr(out[:n])
}

func assertRESPPrefixAndCRLF(t *testing.T, got string, prefix byte, kind string) string {
	t.Helper()
	if len(got) < 3 {
		t.Fatalf("expected %s reply, got too-short payload %q", kind, got)
	}
	if got[0] != prefix {
		t.Fatalf("expected %s reply (prefix %q), got %q", kind, prefix, got)
	}
	if got[len(got)-2] != '\r' || got[len(got)-1] != '\n' {
		t.Fatalf("invalid %s reply: missing trailing CRLF in %q", kind, got)
	}
	return got[1 : len(got)-2]
}

func ExpectSStr(t *testing.T, got string, want string) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '+', "simple string")
	if payload != want {
		t.Fatalf("expected simple string %q, got %q", want, payload)
	}
}

func ExpectOK(t *testing.T, got []byte) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, utils.BStr(got), '+', "simple string")
	if payload != "OK" {
		t.Fatalf("expected simple string %q, got %q", "OK", payload)
	}
}

func ExpectOKStr(t *testing.T, got string) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '+', "simple string")
	if payload != "OK" {
		t.Fatalf("expected simple string %q, got %q", "OK", payload)
	}
}

func ExpectErr(t *testing.T, got string, want error) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '-', "error")
	if want == nil {
		t.Fatal("want error must not be nil in ExpectErr")
	}
	if !strings.Contains(payload, want.Error()) {
		t.Fatalf("expected error containing %q, got %q", want.Error(), payload)
	}
}

func ExpectErrOneOf(t *testing.T, got string, errs ...error) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, '-', "error")
	if len(errs) == 0 {
		t.Fatal("wanted errors range must not be empty in ExpectErrWithin")
	}

	for _, err := range errs {
		if strings.Contains(payload, err.Error()) {
			return
		}
	}

	t.Fatalf("expected error to be on of %+v, but got %q instead.", errs, got)
}

func ExpectInt(t *testing.T, got string, want int64) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if n != want {
		t.Fatalf("expected integer %d, got %d", want, n)
	}
}

func ExpectIntSatisfiesPredicate(t *testing.T, got string, pred func(x int64) bool) {
	t.Helper()
	payload := assertRESPPrefixAndCRLF(t, got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if !pred(n) {
		t.Fatalf("expected integer %d, but got something else instead", n)
	}
}

func ExpectBulkStr(t *testing.T, x string, want string) {
	t.Helper()
	if len(x) < 4 || x[0] != '$' {
		t.Fatalf("expected bulk string reply, got %q", x)
	}

	crlfIdx := strings.Index(x[1:], "\r\n")
	if crlfIdx < 0 {
		t.Fatalf("invalid bulk string: missing length CRLF in %q", x)
	}

	lenStr := x[1 : 1+crlfIdx]
	length, err := strconv.ParseInt(lenStr, 10, 64)
	if err != nil {
		t.Fatalf("invalid bulk string length %q: %v", lenStr, err)
	}
	if length < 0 {
		t.Fatalf("expected non-negative bulk string length, got %d", length)
	}

	dataStart := 1 + crlfIdx + 2
	dataEnd := dataStart + int(length)
	if dataEnd+2 > len(x) {
		t.Fatalf("invalid bulk string: truncated payload for length %d in %q", length, x)
	}
	if x[dataEnd] != '\r' || x[dataEnd+1] != '\n' {
		t.Fatalf("invalid bulk string: missing trailing CRLF after data in %q", x)
	}

	got := x[dataStart:dataEnd]
	if got != want {
		t.Fatalf("expected bulk string %q, got %q", want, got)
	}
}

func ExpectNullBulkStr(t *testing.T, got string) {
	t.Helper()
	if got != "$-1\r\n" {
		t.Fatalf("expected null bulk string %q, got %q", "$-1\r\n", got)
	}
}

func ExpectNullArray(t *testing.T, got string) {
	t.Helper()
	if got != "*-1\r\n" {
		t.Fatalf("expected null array %q, got %q", "*-1\r\n", got)
	}
}

// ExpectArray validates a RESP array header (*<count>\r\n), splits out <count>
// framed RESP elements, and invokes assertElem on each element in order.
//
// Example:
//
//	func TestRESPArrayAndNullBulk(t *testing.T) {
//			raw := "*3\r\n$3\r\nfoo\r\n$-1\r\n:42\r\n"
//			ExpectArray(t, raw, 3, func(t *testing.T, idx int, elem string) {
//				switch idx {
//				case 0:
//					ExpectBulkStr(t, elem, "foo")
//				case 1:
//					ExpectNullBulkStr(t, elem)
//				case 2:
//					ExpectInt(t, elem, 42)
//				}
//			})
//		}
func ExpectArray(t *testing.T, got string, wantCount int, assertElem func(t *testing.T, idx int, elem string)) {
	t.Helper()
	if len(got) < 4 || got[0] != '*' {
		t.Fatalf("expected array reply, got %q", got)
	}

	crlfIdx := strings.Index(got[1:], "\r\n")
	if crlfIdx < 0 {
		t.Fatalf("invalid array header: missing CRLF in %q", got)
	}

	countStr := got[1 : 1+crlfIdx]
	count, err := strconv.Atoi(countStr)
	if err != nil {
		t.Fatalf("invalid array element count %q: %v", countStr, err)
	}
	if count < 0 {
		t.Fatalf("expected non-negative array count, got %d; use ExpectNullArray for *-1\\r\\n", count)
	}
	if count != wantCount {
		t.Fatalf("expected array length %d, got %d in %q", wantCount, count, got)
	}

	offset := 1 + crlfIdx + 2
	for i := 0; i < count; i++ {
		elem, nextOffset, err := consumeRESPElement(got, offset)
		if err != nil {
			t.Fatalf("invalid array element %d in %q: %v", i, got, err)
		}
		if assertElem != nil {
			assertElem(t, i, elem)
		}
		offset = nextOffset
	}

	if offset != len(got) {
		t.Fatalf("unexpected trailing bytes after %d array elements: %q", count, got[offset:])
	}
}
