package commands_test

import (
	"errors"
	"fmt"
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "FOO", "BAR"))
	tc.IsBulk(tc.Do("GET", "FOO"), "BAR")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do("GET", "NOFOO"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "FOO", "BAR"))
	tc.IsOK(tc.Do("SET", "FOO", "BAZ"))
	tc.IsBulk(tc.Do("GET", "FOO"), "BAZ")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EX", "100"))
	tc.IsTTLWithin("k", 0, 100)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "PX", "100000"))
	tc.IsTTLWithin("k", 0, 100)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SET", "onlyonearg"), utils.ErrWrongArgsNum("set"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SET", "k", "v", "BOGUS"), utils.ErrSyntaxError)
}

func TestSetWithOptNX__OnlySetsWhenAbsent(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "first", "NX"))
	tc.IsNull(tc.Do("SET", "k", "second", "NX"))
	tc.IsBulk(tc.Do("GET", "k"), "first")
}

func TestSetWithOptXX__OnlySetsWhenPresent(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do("SET", "k", "v", "XX"))
	tc.IsNull(tc.Do("GET", "k"))

	tc.IsOK(tc.Do("SET", "k", "a"))
	tc.IsOK(tc.Do("SET", "k", "b", "XX"))
	tc.IsBulk(tc.Do("GET", "k"), "b")
}

func TestSetWithNXAndXXTogetherIsASyntaxError(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SET", "k", "v", "NX", "XX"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do("SET", "k", "v", "XX", "NX"), utils.ErrSyntaxError)
}

func TestSetWithGetOptReturnsOldValue(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v1"))
	tc.IsBulk(tc.Do("SET", "k", "v2", "GET"), "v1")
	tc.IsBulk(tc.Do("GET", "k"), "v2")
}

func TestSetWithGetOptOnMissingKeyReturnsNil(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do("SET", "k", "v", "GET"))
	tc.IsBulk(tc.Do("GET", "k"), "v")
}

func TestSetWithNXAndGetOptsOnExistingKeyReturnsOldValueAndDoesNotSet(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "old"))
	tc.IsBulk(tc.Do("SET", "k", "new", "NX", "GET"), "old")
	tc.IsBulk(tc.Do("GET", "k"), "old")
}

func TestPlainSetDiscardsTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EX", "100"))
	tc.IsOK(tc.Do("SET", "k", "v2"))
	tc.IsInt(tc.Do("TTL", "k"), -1)
}

func TestSetWithKEEPTTLOptDiscardsTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EX", "100"))
	tc.IsOK(tc.Do("SET", "k", "v2", "KEEPTTL"))
	tc.IsTTLWithin("k", 0, 100)
}

func TestSetWithKEEPTTLOptOnKeyWithoutTtlLeavesItAsIs(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsOK(tc.Do("SET", "k", "v2", "KEEPTTL"))
	tc.IsInt(tc.Do("TTL", "k"), -1)
}

func TestSetWithEXATinTheFutureSETSTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	exat := fmt.Sprintf("%d", time.Now().Unix()+100)
	tc.IsOK(tc.Do("SET", "k", "v", "EXAT", exat))
	tc.IsTTLWithin("k", 90, 100)
}

func TestSetWithPXATinTheFutureSetsTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	pxat := fmt.Sprintf("%d", time.Now().UnixMilli()+100000)
	tc.IsOK(tc.Do("SET", "k", "v", "PXAT", pxat))
	tc.IsTTLWithin("k", 90, 100)
}

func TestSetWithEXATinThePASTExpiresImmediately(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EXAT", "1"))
	tc.IsNull(tc.Do("GET", "k"))
}

func TestSetOptionsAreCaseInsensetive(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "nx", "ex", "100"))
	tc.IsTTLWithin("k", 0, 100)
}

func TestSetWithConflictingTtlOptionsErrors(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SET", "k", "v", "EX", "10", "PX", "5000"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do("SET", "k", "v", "EX", "10", "KEEPTTL"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do("SET", "k", "v", "KEEPTTL", "EXAT", "9999999999999"), utils.ErrSyntaxError)
	tc.IsNull(tc.Do("GET", "k"))
}

func TestSetWithNonPositiveOrNonNumericExpireErrors(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SET", "k", "v", "EX", "0"), utils.InvalidExpire("set"))
	tc.IsErr(tc.Do("SET", "k", "v", "EX", "-5"), utils.InvalidExpire("set"))
	tc.IsErr(tc.Do("SET", "k", "v", "PX", "abc"), strconv.ErrSyntax)
	tc.IsErr(tc.Do("SET", "k", "v", "EX"), utils.ErrSyntaxError) // missing it's argument
}

func TestSetWithNxOptShouldSucceedOverAnExpiredKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "old")
	tc.IsOK(tc.Do2("SET k new NX"))
	tc.IsBulk(tc.Do2("GET k"), "new")
}

func TestSetWithXxOptShouldFailOverAnExpiredKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "old")
	tc.IsNull(tc.Do2("SET k new XX"))
	tc.IsNull(tc.Do2("GET k"))
}

func TestSetWithGetOptOverAnExpiredKeyReurnsNull(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "old")
	tc.IsNull(tc.Do2("SET k new GET"))
	tc.IsBulk(tc.Do2("GET k"), "new")
}

func TestSetWithKEEPTTlOptDoesNotResurrectTheTTLofAnExpiredKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "old")
	tc.IsOK(tc.Do2("SET k new KEEPTTL"))
	tc.IsBulk(tc.Do2("GET k"), "new")
	tc.IsInt(tc.Do2("TTL k"), -1)
}

// -------------------------------------------------
// INCR / DECR / INCRBY / DECRBY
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("INCR", "counter"), 1)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("DECR", "counter"), -1)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "counter", "5"))
	tc.IsInt(tc.Do("INCR", "counter"), 6)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "counter", "5"))
	tc.IsInt(tc.Do("DECR", "counter"), 4)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "abcd"))
	tc.IsOneOfErrs(tc.Do("INCR", "k"), strconv.ErrSyntax, strconv.ErrRange)
	tc.IsOneOfErrs(tc.Do("DECR", "k"), strconv.ErrSyntax, strconv.ErrRange)
}

func TestIncrAndDecrPreservesExistingTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "5", "EX", "100"))
	tc.IsInt(tc.Do("INCR", "k"), 6)
	tc.IsTTLWithin("k", 0, 100)

	tc.IsOK(tc.Do("SET", "k2", "5", "EX", "100"))
	tc.IsInt(tc.Do("DECR", "k2"), 4)
	tc.IsTTLWithin("k2", 0, 100)
}

func TestIncrAndDecrRejectsNonCanonicalIntegers(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	for _, v := range []string{"+5", "007", " 5", "5 ", "-0", ""} {
		tc.IsOK(tc.Do("SET", "k", v))
		tc.IsErr(tc.Do("INCR", "k"), strconv.ErrSyntax)
		tc.IsErr(tc.Do("DECR", "k"), strconv.ErrSyntax)
	}
}

func TestIncrByAddsArbitraryAmounts(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("INCRBY", "c", "5"), 5)
	tc.IsInt(tc.Do("INCRBY", "c", "10"), 15)
	tc.IsInt(tc.Do("INCRBY", "c", "-20"), -5)
}

func TestDecrBySubstractsArbitraryAmounts(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("DECRBY", "c", "5"), -5)
	tc.IsInt(tc.Do("DECRBY", "c", "10"), -15)
	tc.IsInt(tc.Do("DECRBY", "c", "-20"), 5)
}

func TestIncrByAndDecrByErrorsWhenProvidedWithNonIntegerArg(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("INCRBY", "c", "abc"), strconv.ErrSyntax)
	tc.IsErr(tc.Do("INCRBY", "c", "1.5"), strconv.ErrSyntax)
	tc.IsErr(tc.Do("DECRBY", "c", "abc"), strconv.ErrSyntax)
	tc.IsErr(tc.Do("DECRBY", "c", "1.5"), strconv.ErrSyntax)
	tc.IsNull(tc.Do("GET", "c"))
}

func TestIncrOverflowErrorsAndLeavesValueUnchaged(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "c", "9223372036854775807")) // MAXINT64
	tc.IsErr(tc.Do("INCR", "c"), utils.ErrIncrDecrOverflow)
	tc.IsErr(tc.Do("INCRBY", "c", "1"), utils.ErrIncrDecrOverflow)
	tc.IsBulk(tc.Do("GET", "c"), "9223372036854775807")
}

func TestDecrByWithMinInt64Errors(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("DECRBY", "c", "-9223372036854775808"), utils.ErrIncrDecrOverflow)
}

func TestIncrAndDecrOnExpiredKeyShouldStartFromZero(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "41")
	tc.IsInt(tc.Do2("INCR k"), 1)
	tc.IsInt(tc.Do2("TTL k"), -1)

	tc.SetThenLetExpire("k2", "41")
	tc.IsInt(tc.Do2("DECR k2"), -1)
	tc.IsInt(tc.Do2("TTL k"), -1)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("APPEND", "k", "hello"), 5)
	tc.IsBulk(tc.Do("GET", "k"), "hello")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello"))
	tc.IsInt(tc.Do("APPEND", "k", " world"), 11)
	tc.IsBulk(tc.Do("GET", "k"), "hello world")
}

func TestAppendOnExpiredKeyShouldStartAFreshValue(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("key", "old")
	tc.IsInt(tc.Do2("APPEND k new"), 3)
	tc.IsBulk(tc.Do2("GET k"), "new")
}

func TestAppendPreservesExistingTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello", "EX", "100"))
	tc.IsInt(tc.Do("APPEND", "k", " world"), 11)
	tc.IsTTLWithin("k", 0, 100)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello"))
	tc.IsInt(tc.Do("STRLEN", "k"), 5)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("STRLEN", "nokey"), 0)
}

// ------------------------------------------------------
// MSET / MGET
// ------------------------------------------------------

func TestMSetThenMGet(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("MSET", "a", "1", "b", "2"))
	tc.IsArray(tc.Do("MGET", "a", "b", "missing"), 3, func(idx int, elem string) {
		switch idx {
		case 0:
			tc.IsBulk(elem, "1")
		case 1:
			tc.IsBulk(elem, "2")
		case 2:
			tc.IsNull(elem)
		}
	})
}

func TestMGetOfOnlyMissingKeysReturnsAllNil(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsArray(tc.Do("MGET", "x", "y"), 2, func(idx int, elem string) {
		switch idx {
		case 0:
			tc.IsNull(elem)
		case 1:
			tc.IsNull(elem)
		}
	})
}

func TestMSetWithOddArgsCountErrorsAndWritesNothing(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("MSET", "a", "1", "b"), utils.ErrWrongArgsNum("mset"))
	tc.IsNull(tc.Do("GET", "a"))
}

func TestMSetDiscardsExistingTtlJustLikePlainSet(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "a", "1", "EX", "100"))
	tc.IsOK(tc.Do("MSET", "a", "2"))
	tc.IsInt(tc.Do("TTL", "a"), -1)
}

func TestMSetAndMGetArityError(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("MSET"), utils.ErrWrongArgsNum("mset"))
	tc.IsErr(tc.Do("MGET"), utils.ErrWrongArgsNum("mget"))
}

// -------------------------------------
// GETRANGE / SETRANGE
// -------------------------------------

func TestGetRange(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "This is a string"))
	tc.IsBulk(tc.Do("GETRANGE", "k", "0", "3"), "This")
	tc.IsBulk(tc.Do("GETRANGE", "k", "-3", "-1"), "ing")
	tc.IsBulk(tc.Do("GETRANGE", "k", "0", "-1"), "This is a string")
	tc.IsBulk(tc.Do("GETRANGE", "k", "10", "100"), "string")
}

func TestGetRangeOnMissingKeyReturnsEmptyString(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsBulk(tc.Do("GETRANGE", "missing", "0", "-1"), "")
}

func TestGetRangeWithInvertedOrOutOfRangeBoundsReturnsEmptyString(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello"))
	tc.IsBulk(tc.Do("GETRANGE", "k", "3", "1"), "")
	tc.IsBulk(tc.Do("GETRANGE", "k", "-1", "-5"), "")
	tc.IsBulk(tc.Do("GETRANGE", "k", "50", "60"), "")
}

func TestGetRangeWithNonIntegerBoundsErrors(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello"))
	tc.IsErr(tc.Do("GETRANGE", "k", "1", "abc"), strconv.ErrSyntax)
}

func TestSetRangeOverwritesInPlace(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "a", "Hello World"))
	tc.IsInt(tc.Do("SETRANGE", "a", "6", "Mundo"), 11)
	tc.IsBulk(tc.Do("GET", "a"), "Hello Mundo")
}

func TestSetRangePadsWithZero(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("SETRANGE", "k", "3", "ab"), 5)
	tc.IsBulk(tc.Do("GET", "k"), "\x00\x00\x00ab")
}

func TestSetRangeBeyondTheEndExtendsTheValue(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "ab"))
	tc.IsInt(tc.Do("SETRANGE", "k", "4", "cd"), 6)
	tc.IsBulk(tc.Do("GET", "k"), "ab\x00\x00cd")
}

func TestSetRangeEmptyValueOnMissingKeyDoesNotCreateIt(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("SETRANGE", "k", "5", ""), 0)
	tc.IsInt(tc.Do("EXISTS", "k"), 0)
}

func TestSetRangeWithEmptyValueReportsCurrentLength(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello"))
	tc.IsInt(tc.Do("SETRANGE", "k", "2", ""), 5)
	tc.IsBulk(tc.Do("GET", "k"), "hello")
}

func TestSetRangeNegativeOffsetErrors(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SETRANGE", "k", "-1", "x"), errors.New("offset is out of range"))
}

// 536870912 = 512 MiB. offset + len("x") exceeds it, so this must be
// rejected up front rather than attempting a half-gigabyte allocation.
func TestSetRangePastThe512MibLimitErrorsWithoutAllocating(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SETRANGE", "k", "536870912", "x"), utils.ErrProtoInvalidBulkLength)
	tc.IsInt(tc.Do("EXISTS", "k"), 0)
	tc.IsSstr(tc.Do("PING"), "PONG")
}

func TestSetRangePreservesExisitingTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "hello", "EX", "100"))
	tc.IsInt(tc.Do("SETRANGE", "k", "0", "J"), 5)
	tc.IsBulk(tc.Do("GET", "k"), "Jello")
	tc.IsTTLWithin("k", 0, 100)
}

func TestSetRangeStartsFreshValueOnExpiredKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("k", "old-value")
	tc.IsInt(tc.Do2("SETRANGE k 1 x"), 2)
	tc.IsBulk(tc.Do2("GET k"), "\x00x")
}

// ---------------------------------------------------------------------
// GETDEL / GETEX
// ---------------------------------------------------------------------

func TestGetDelReturnsTheValueAndDeletesTheKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsBulk(tc.Do("GETDEL", "k"), "v")
	tc.IsNull(tc.Do("GET", "k"))
	tc.IsInt(tc.Do("EXISTS", "k"), 0)
}

func TestGetDelOnMissingKeyReturnsNull(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do("GETDEL", "missing"))
}

func TestGetExWithoutOptionsBehavesTheSameAsPlainGetThatKeepsTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EX", "100"))
	tc.IsBulk(tc.Do("GETEX", "k"), "v")
	tc.IsTTLWithin("k", 0, 100)
}

func TestGetEXWithEXSetsATTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsBulk(tc.Do("GETEX", "k", "EX", "100"), "v")
	tc.IsTTLWithin("k", 90, 100)
}

func TestGetExWithPXSetsTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsBulk(tc.Do("GETEX", "k", "PX", "100000"), "v")
	tc.IsTTLWithin("k", 90, 100)
}

func TestGetexWithPersistOptShouldClearTTL(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v", "EX", "100"))
	tc.IsBulk(tc.Do("GETEX", "k", "PERSIST"), "v")
	tc.IsInt(tc.Do2("TTL k"), -1)
}

func TestGetexOnMissingKeyReturnsNil(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do2("GETEX missing EX 10"))
	tc.IsInt(tc.Do2("EXISTS missing"), 0)
}

func TestGetexWithConflictingOrInvalidOptionsShouldError(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsErr(tc.Do2("GETEX k EX 10 PERSIST"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do2("GETEX k EX 10 PX 5000"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do2("GETEX k BOGUS"), utils.ErrSyntaxError)
	tc.IsErr(tc.Do2("GETEX k EX 0"), utils.InvalidExpire("getex"))
	tc.IsInt(tc.Do2("TTL k"), -1) // Nothing was changed
}

func TestGetexExatInThePastShouldReturnTheValueThenTheKeyIsGone(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsBulk(tc.Do2("GETEX k EXAT 1"), "v")
	tc.IsNull(tc.Do2("GET k"))
}

func TestGetdelAndGetexShouldBothReturnNullOnExpiredKey(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.SetThenLetExpire("a", "old")
	tc.IsNull(tc.Do2("GETDEL a"))

	tc.SetThenLetExpire("b", "old")
	tc.IsNull(tc.Do2("GETEX a PERSIST"))
	tc.IsInt(tc.Do2("EXISTS a"), 0)
}

// ------------------------------------------------
// DIGETS
// ------------------------------------------------

func TestDigestShouldMatchTheRedisDocumentedExample(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "key1", "Hello world"))
	tc.IsBulk(tc.Do2("DIGEST key1"), "b6acb9d84a38ff74")
}

func TestDigestOfEmptytring(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "key1", ""))
	tc.IsBulk(tc.Do2("DIGEST key1"), "2d06800538d394c2")
}

func TestDigestOfMissingOrExpiredKeyShouldBeNil(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsNull(tc.Do2("DIGEST nope"))
	tc.SetThenLetExpire("gone", "v")
	tc.IsNull(tc.Do2("DIGEST gone"))
}

func TestEqualValuesShareDigestWhileDiffValuesDoNot(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do2("MSET a same b same c different"))
	aDigest := tc.IsBulkReturning(tc.Do2("DIGEST a"))
	bDigest := tc.IsBulkReturning(tc.Do2("DIGEST b"))
	cDigest := tc.IsBulkReturning(tc.Do2("DIGEST c"))

	if aDigest != bDigest {
		t.Fatalf("digest of a %q, should've been equal to digest of b %q", aDigest, bDigest)
	}

	if aDigest != cDigest || bDigest != cDigest {
		t.Fatalf("digest of c %q, should've been different then digest of a %q and b %q", cDigest, aDigest, bDigest)
	}
}

func TestDigestArityError(t *testing.T) {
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("DIGEST"), utils.ErrWrongArgsNum("digest"))
	tc.IsErr(tc.Do("DIGEST", "a", "b"), utils.ErrWrongArgsNum("digest"))
}
