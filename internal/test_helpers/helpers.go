package test_helpers

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"unicode"

	"github.com/aymenhta/dice/internal/utils"
)

func EncodeCmdTo(t *testing.T, w io.Writer, args ...string) {
	t.Helper()

	var buff bytes.Buffer
	buff.WriteByte('*')
	fmt.Fprintf(&buff, "%v", len(args))
	buff.WriteByte('\r')
	buff.WriteByte('\n')
	for _, arg := range args {
		buff.WriteByte('$')
		fmt.Fprintf(&buff, "%v", len(arg))
		buff.WriteByte('\r')
		buff.WriteByte('\n')
		buff.WriteString(arg)
		buff.WriteByte('\r')
		buff.WriteByte('\n')
	}
	if _, err := buff.WriteTo(w); err != nil {
		t.Fatal(err)
	}
}

func ExpectSStr(t *testing.T, x string, want string) {
	t.Helper()
	if x[0] != '+' {
		t.Fatalf("expected a simple string reply, but got '%s'", string(x[0]))
	}
	pos := 1
	for i := 1; i < len(x); i++ {
		if i+1 == len(x)-1 && (x[i] != '\r' || x[i+1] != '\n') {
			t.Fatal("not a valid simple string.")
		}
		if unicode.IsDigit(rune(x[i])) || unicode.IsLetter(rune(x[i])) {
			pos += 1
		}
	}

	if x[1:pos] != want {
		t.Fatalf("expected %q, but instead got %q", want, x[1:pos])
	}
}

func ExpectErr(t *testing.T, x string, want error) {
	t.Helper()
	if x[0] != '-' {
		t.Fatalf("expected an error reply, but got '%s'", string(x[0]))
	}
	pos := 1
	for i := 1; i < len(x); i++ {
		if i+1 == len(x)-1 && (x[i] != '\r' || x[i+1] != '\n') {
			t.Fatal("not a valid error reply.")
		}

		if i+1 < len(x) && x[i] != '\r' && x[i+1] != '\n' {
			pos += 1
		}
	}

	if !strings.Contains(x[1:pos], want.Error()) {
		t.Fatalf("expected %q, but instead got %q", want, x[1:pos])
	}
}

func ExpectBulkStr(t *testing.T, x string, want string) {
	t.Helper()

	if x[0] != '$' {
		t.Fatalf("expected a bulk string reply, but got '%s'", string(x[0]))
	}

	var pos int64 = 1
	for i := 1; i < len(x); i++ {
		if unicode.IsDigit(rune(x[i])) {
			pos++
		}
	}

	if x[pos] != '\r' || x[pos+1] != '\n' {
		t.Fatalf("invalid bulk string %q, %q", x[pos], x[pos+1])
	}

	length, err := utils.ParseInt64(utils.StrB(x[1:pos]))
	if err != nil {
		t.Fatalf("invalid bulk string, couldn't read length, cause: %q", err)
	}

	pos += 2

	data := x[pos : pos+length]

	pos += length
	if x[pos] != '\r' || x[pos+1] != '\n' {
		t.Fatalf("invalid bulk string %q, %q", x[pos], x[pos+1])
	}

	if len(data) != int(length) {
		t.Fatalf("invalid bulk string, couldn't data")
	}

	if data != want {
		t.Fatalf("expected %q, but instead got %q", want, data)
	}
}
