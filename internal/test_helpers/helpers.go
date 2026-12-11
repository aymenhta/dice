package test_helpers

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aymenhta/dice/internal/utils"
)

type DiceTestClient struct {
	t   *testing.T
	rd  *bufio.Reader
	wr  io.Writer
	out []byte
}

func NewTestClient(t *testing.T, conn io.ReadWriter) *DiceTestClient {
	return &DiceTestClient{
		t:   t,
		rd:  bufio.NewReader(conn),
		wr:  conn,
		out: make([]byte, 1024),
	}
}

func (c *DiceTestClient) Do(args ...string) string {
	c.t.Helper()
	var in bytes.Buffer
	fmt.Fprintf(&in, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&in, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := in.WriteTo(c.wr); err != nil {
		c.t.Fatalf("failed to write encoded command: %v", err)
	}
	n, err := c.rd.Read(c.out)
	if err != nil {
		c.t.Fatalf("failed to read the response: %v", err)
	}
	return utils.BStr(c.out[:n])
}

func (c *DiceTestClient) Do2(command string) string {
	c.t.Helper()
	args := strings.Fields(command)
	var in bytes.Buffer
	fmt.Fprintf(&in, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&in, "$%d\r\n%s\r\n", len(arg), arg)
	}

	if _, err := in.WriteTo(c.wr); err != nil {
		c.t.Fatalf("failed to write encoded command: %v", err)
	}
	n, err := c.rd.Read(c.out)
	if err != nil {
		c.t.Fatalf("failed to read the response: %v", err)
	}
	return utils.BStr(c.out[:n])
}

func (c *DiceTestClient) SetThenLetExpire(key, value string) {
	c.t.Helper()
	c.IsOK(c.Do("SET", key, value, "PX", "20"))
	time.Sleep(80 * time.Millisecond)
}

func (c *DiceTestClient) IsSstr(got string, want string) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, '+', "simple string")
	if payload != want {
		c.t.Fatalf("expected simple string %q, got %q", want, payload)
	}
}

func (c *DiceTestClient) IsTTLWithin(key string, lo, hi int64) {
	c.t.Helper()
	c.ExpectIntSatisfiesPredicate(c.Do("TTL", key), func(x int64) bool {
		return x > lo && x <= hi
	})
}

func (c *DiceTestClient) IsOK(got string) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, '+', "simple string")
	if payload != "OK" {
		c.t.Fatalf("expected simple string %q, got %q", "OK", payload)
	}
}

func (c *DiceTestClient) IsErr(got string, want error) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, '-', "error")
	if want == nil {
		c.t.Fatal("want error must not be nil in ExpectErr")
	}
	if !strings.Contains(payload, want.Error()) {
		c.t.Fatalf("expected error containing %q, got %q", want.Error(), payload)
	}
}

func (c *DiceTestClient) IsOneOfErrs(got string, errs ...error) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, '-', "error")
	if len(errs) == 0 {
		c.t.Fatal("wanted errors range must not be empty in ExpectErrWithin")
	}

	for _, err := range errs {
		if strings.Contains(payload, err.Error()) {
			return
		}
	}

	c.t.Fatalf("expected error to be on of %+v, but got %q instead.", errs, got)
}

func (c *DiceTestClient) IsInt(got string, want int64) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		c.t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if n != want {
		c.t.Fatalf("expected integer %d, got %d", want, n)
	}
}

func (c *DiceTestClient) ExpectIntSatisfiesPredicate(got string, pred func(x int64) bool) {
	c.t.Helper()
	payload := c.assertRESPPrefixAndCRLF(got, ':', "integer")

	n, err := strconv.ParseInt(payload, 10, 64)
	if err != nil {
		c.t.Fatalf("failed to parse integer reply %q: %v", payload, err)
	}
	if !pred(n) {
		c.t.Fatalf("expected integer %d, but got something else instead", n)
	}
}

func (c *DiceTestClient) IsBulk(x string, want string) {
	c.t.Helper()
	if len(x) < 4 || x[0] != '$' {
		c.t.Fatalf("expected bulk string reply, got %q", x)
	}

	crlfIdx := strings.Index(x[1:], "\r\n")
	if crlfIdx < 0 {
		c.t.Fatalf("invalid bulk string: missing length CRLF in %q", x)
	}

	lenStr := x[1 : 1+crlfIdx]
	length, err := strconv.ParseInt(lenStr, 10, 64)
	if err != nil {
		c.t.Fatalf("invalid bulk string length %q: %v", lenStr, err)
	}
	if length < 0 {
		c.t.Fatalf("expected non-negative bulk string length, got %d", length)
	}

	dataStart := 1 + crlfIdx + 2
	dataEnd := dataStart + int(length)
	if dataEnd+2 > len(x) {
		c.t.Fatalf("invalid bulk string: truncated payload for length %d in %q", length, x)
	}
	if x[dataEnd] != '\r' || x[dataEnd+1] != '\n' {
		c.t.Fatalf("invalid bulk string: missing trailing CRLF after data in %q", x)
	}

	got := x[dataStart:dataEnd]
	if got != want {
		c.t.Fatalf("expected bulk string %q, got %q", want, got)
	}
}

func (c *DiceTestClient) IsBulkReturning(x string) string {
	c.t.Helper()
	if len(x) < 4 || x[0] != '$' {
		c.t.Fatalf("expected bulk string reply, got %q", x)
	}

	crlfIdx := strings.Index(x[1:], "\r\n")
	if crlfIdx < 0 {
		c.t.Fatalf("invalid bulk string: missing length CRLF in %q", x)
	}

	lenStr := x[1 : 1+crlfIdx]
	length, err := strconv.ParseInt(lenStr, 10, 64)
	if err != nil {
		c.t.Fatalf("invalid bulk string length %q: %v", lenStr, err)
	}
	if length < 0 {
		c.t.Fatalf("expected non-negative bulk string length, got %d", length)
	}

	dataStart := 1 + crlfIdx + 2
	dataEnd := dataStart + int(length)
	if dataEnd+2 > len(x) {
		c.t.Fatalf("invalid bulk string: truncated payload for length %d in %q", length, x)
	}
	if x[dataEnd] != '\r' || x[dataEnd+1] != '\n' {
		c.t.Fatalf("invalid bulk string: missing trailing CRLF after data in %q", x)
	}

	return x[dataStart:dataEnd]
}

func (c *DiceTestClient) IsNullBulkStr(got string) {
	c.t.Helper()
	if got != "$-1\r\n" {
		c.t.Fatalf("expected null bulk string %q, got %q", "$-1\r\n", got)
	}
}

func (c *DiceTestClient) IsNullArray(got string) {
	c.t.Helper()
	if got != "*-1\r\n" {
		c.t.Fatalf("expected null array %q, got %q", "*-1\r\n", got)
	}
}

func (c *DiceTestClient) IsNull(got string) {
	c.t.Helper()
	if got != "*-1\r\n" && got != "$-1\r\n" {
		c.t.Fatalf("expected null array %q or a null bulk string %q, but got %q instead", "*-1\r\n", "$-1\r\n", got)
	}
}

// IsArray validates a RESP array header (*<count>\r\n), splits out <count>
// framed RESP elements, and invokes assertElem on each element in order.
//
// Example:
//
//	func TestRESPArrayAndNullBulk(t *testing.T) {
//			raw := "*3\r\n$3\r\nfoo\r\n$-1\r\n:42\r\n"
//			IsArray(raw, 3, func(idx int, elem string) {
//				switch idx {
//				case 0:
//					ExpectBulkStr(elem, "foo")
//				case 1:
//					ExpectNullBulkStr(elem)
//				case 2:
//					ExpectInt(elem, 42)
//				}
//			})
//		}
func (c *DiceTestClient) IsArray(got string, wantCount int, assertElem func(idx int, elem string)) {
	c.t.Helper()
	if len(got) < 4 || got[0] != '*' {
		c.t.Fatalf("expected array reply, got %q", got)
	}

	crlfIdx := strings.Index(got[1:], "\r\n")
	if crlfIdx < 0 {
		c.t.Fatalf("invalid array header: missing CRLF in %q", got)
	}

	countStr := got[1 : 1+crlfIdx]
	count, err := strconv.Atoi(countStr)
	if err != nil {
		c.t.Fatalf("invalid array element count %q: %v", countStr, err)
	}
	if count < 0 {
		c.t.Fatalf("expected non-negative array count, got %d; use ExpectNullArray for *-1\\r\\n", count)
	}
	if count != wantCount {
		c.t.Fatalf("expected array length %d, got %d in %q", wantCount, count, got)
	}

	offset := 1 + crlfIdx + 2
	for i := 0; i < count; i++ {
		elem, nextOffset, err := consumeRESPElement(got, offset)
		if err != nil {
			c.t.Fatalf("invalid array element %d in %q: %v", i, got, err)
		}
		if assertElem != nil {
			assertElem(i, elem)
		}
		offset = nextOffset
	}

	if offset != len(got) {
		c.t.Fatalf("unexpected trailing bytes after %d array elements: %q", count, got[offset:])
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

func (c *DiceTestClient) assertRESPPrefixAndCRLF(got string, prefix byte, kind string) string {
	c.t.Helper()
	if len(got) < 3 {
		c.t.Fatalf("expected %s reply, got too-short payload %q", kind, got)
	}
	if got[0] != prefix {
		c.t.Fatalf("expected %s reply (prefix %q), got %q", kind, prefix, got)
	}
	if got[len(got)-2] != '\r' || got[len(got)-1] != '\n' {
		c.t.Fatalf("invalid %s reply: missing trailing CRLF in %q", kind, got)
	}
	return got[1 : len(got)-2]
}
