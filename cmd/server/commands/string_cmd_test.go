package commands_test

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/aymenhta/dice/cmd/server/dice_server"
	"github.com/aymenhta/dice/internal/store"
	"github.com/aymenhta/dice/internal/test_helpers"
	"github.com/aymenhta/dice/internal/utils"
)

// -------------------------------------------------
// SET / GET
// -------------------------------------------------

func TestSetThenGetRoundTrip(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "FOO", "BAR"))
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "FOO"), "BAR")
}

func TestGetMissingKey__ReturnsNil(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectNullBulkStr(t, tc.Do(t, "GET", "NOFOO"))
}

func TestSetOverwritesExistingValue(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "FOO", "BAR"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "FOO", "BAZ"))
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "FOO"), "BAZ")
}

func TestSetWithEX__SetsTTL(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.ExpectIntSatisfiesPredicate(t, tc.Do(t, "TTL", "k"), func(x int64) bool { return x > 0 && x <= 100 })
}

func TestSetWithPX__SetsTTL(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "v", "PX", "100000"))
	tc.ExpectIntSatisfiesPredicate(t, tc.Do(t, "TTL", "k"), func(x int64) bool { return x > 0 && x <= 100 })
}

func TestSetWithMissingArgs__ReturnsAnError(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectErr(t, tc.Do(t, "SET", "onlyonearg"), utils.ErrWrongArgsNum("set"))
}

func TestSetWithInvalidOptions__ReturnsAnError(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectErr(t, tc.Do(t, "SET", "k", "v", "BOGUS"), utils.ErrSyntaxError)
}

// -------------------------------------------------
// INCR / DECR
// -------------------------------------------------

func TestIncrCmdWithMissingKey__StartsAtOne(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectInt(t, tc.Do(t, "INCR", "counter"), 1)
}

func TestDecrCmdWithMissingKey__StartsAtMinusOne(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectInt(t, tc.Do(t, "DECR", "counter"), -1)
}

func TestIncrCmdIncrementsExistingInteger(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "counter", "5"))
	tc.ExpectInt(t, tc.Do(t, "INCR", "counter"), 6)
}

func TestDecrCmdDecrementsExistingInteger(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "counter", "5"))
	tc.ExpectInt(t, tc.Do(t, "DECR", "counter"), 4)
}

func TestIncrDecrCmdsWithNonIntegerValues__ReturnsError(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "abcd"))
	tc.ExpectErrOneOf(t, tc.Do(t, "INCR", "k"), strconv.ErrSyntax, strconv.ErrRange)
	tc.ExpectErrOneOf(t, tc.Do(t, "DECR", "k"), strconv.ErrSyntax, strconv.ErrRange)
}

// -------------------------------------------------
// APPEND / STRLEN / TYPE
// -------------------------------------------------

func TestAppendCmdToMissingKey__CreatesIt(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectInt(t, tc.Do(t, "APPEND", "k", "hello"), 5)
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "k"), "hello")
}

func TestAppendCmdToExistingKey__ExpandItsValue(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "hello"))
	tc.ExpectInt(t, tc.Do(t, "APPEND", "k", " world"), 11)
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "k"), "hello world")
}

func TestStrlenCmdToExistingKey__ReturnsItsValueLength(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "hello"))
	tc.ExpectInt(t, tc.Do(t, "STRLEN", "k"), 5)
}

func TestStrlenCmdToMissingKey__ReturnsZero(t *testing.T) {
	done := make(chan struct{})
	srv := dice_server.DiceServer{Store: store.NewStore()}

	sc, cc := net.Pipe()
	go func() {
		defer close(done)
		srv.HandleClient(sc)
	}()

	t.Cleanup(func() {
		cc.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("server handler did not terminate")
		}
	})

	tc := test_helpers.NewTestClient(cc)
	tc.ExpectInt(t, tc.Do(t, "STRLEN", "nokey"), 0)
}
