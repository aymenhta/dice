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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "FOO", "BAR"))
	tc.IsBulk(t, tc.Do(t, "GET", "FOO"), "BAR")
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
	tc.IsNull(t, tc.Do(t, "GET", "NOFOO"))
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
	tc.IsOK(t, tc.Do(t, "SET", "FOO", "BAR"))
	tc.IsOK(t, tc.Do(t, "SET", "FOO", "BAZ"))
	tc.IsBulk(t, tc.Do(t, "GET", "FOO"), "BAZ")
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
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.IsTTLWithin(t, "k", 0, 100)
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
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "PX", "100000"))
	tc.IsTTLWithin(t, "k", 0, 100)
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
	tc.IsErr(t, tc.Do(t, "SET", "onlyonearg"), utils.ErrWrongArgsNum("set"))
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
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "BOGUS"), utils.ErrSyntaxError)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "first", "NX"))
	tc.IsNull(t, tc.Do(t, "SET", "k", "second", "NX"))
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "first")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsNull(t, tc.Do(t, "SET", "k", "v", "XX"))
	tc.IsNull(t, tc.Do(t, "GET", "k"))

	tc.IsOK(t, tc.Do(t, "SET", "k", "a"))
	tc.IsOK(t, tc.Do(t, "SET", "k", "b", "XX"))
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "b")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "NX", "XX"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "XX", "NX"), utils.ErrSyntaxError)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v1"))
	tc.IsBulk(t, tc.Do(t, "SET", "k", "v2", "GET"), "v1")
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "v2")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsNull(t, tc.Do(t, "SET", "k", "v", "GET"))
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "v")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "old"))
	tc.IsBulk(t, tc.Do(t, "SET", "k", "new", "NX", "GET"), "old")
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "old")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.IsOK(t, tc.Do(t, "SET", "k", "v2"))
	tc.IsInt(t, tc.Do(t, "TTL", "k"), -1)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.IsOK(t, tc.Do(t, "SET", "k", "v2", "KEEPTTL"))
	tc.IsTTLWithin(t, "k", 0, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsOK(t, tc.Do(t, "SET", "k", "v2", "KEEPTTL"))
	tc.IsInt(t, tc.Do(t, "TTL", "k"), -1)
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

	tc := test_helpers.NewTestClient(cc)
	exat := fmt.Sprintf("%d", time.Now().Unix()+100)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EXAT", exat))
	tc.IsTTLWithin(t, "k", 90, 100)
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

	tc := test_helpers.NewTestClient(cc)
	pxat := fmt.Sprintf("%d", time.Now().UnixMilli()+100000)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "PXAT", pxat))
	tc.IsTTLWithin(t, "k", 90, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EXAT", "1"))
	tc.IsNull(t, tc.Do(t, "GET", "k"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "nx", "ex", "100"))
	tc.IsTTLWithin(t, "k", 0, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "EX", "10", "PX", "5000"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "EX", "10", "KEEPTTL"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "KEEPTTL", "EXAT", "9999999999999"), utils.ErrSyntaxError)
	tc.IsNull(t, tc.Do(t, "GET", "k"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "EX", "0"), utils.InvalidExpire("set"))
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "EX", "-5"), utils.InvalidExpire("set"))
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "PX", "abc"), strconv.ErrSyntax)
	tc.IsErr(t, tc.Do(t, "SET", "k", "v", "EX"), utils.ErrSyntaxError) // missing it's argument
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "old")
	tc.IsOK(t, tc.Do2(t, "SET k new NX"))
	tc.IsBulk(t, tc.Do2(t, "GET k"), "new")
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "old")
	tc.IsNull(t, tc.Do2(t, "SET k new XX"))
	tc.IsNull(t, tc.Do2(t, "GET k"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "old")
	tc.IsNull(t, tc.Do2(t, "SET k new GET"))
	tc.IsBulk(t, tc.Do2(t, "GET k"), "new")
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "old")
	tc.IsOK(t, tc.Do2(t, "SET k new KEEPTTL"))
	tc.IsBulk(t, tc.Do2(t, "GET k"), "new")
	tc.IsInt(t, tc.Do2(t, "TTL k"), -1)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsInt(t, tc.Do(t, "INCR", "counter"), 1)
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
	tc.IsInt(t, tc.Do(t, "DECR", "counter"), -1)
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
	tc.IsOK(t, tc.Do(t, "SET", "counter", "5"))
	tc.IsInt(t, tc.Do(t, "INCR", "counter"), 6)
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
	tc.IsOK(t, tc.Do(t, "SET", "counter", "5"))
	tc.IsInt(t, tc.Do(t, "DECR", "counter"), 4)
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
	tc.IsOK(t, tc.Do(t, "SET", "k", "abcd"))
	tc.IsOneOfErrs(t, tc.Do(t, "INCR", "k"), strconv.ErrSyntax, strconv.ErrRange)
	tc.IsOneOfErrs(t, tc.Do(t, "DECR", "k"), strconv.ErrSyntax, strconv.ErrRange)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "5", "EX", "100"))
	tc.IsInt(t, tc.Do(t, "INCR", "k"), 6)
	tc.IsTTLWithin(t, "k", 0, 100)

	tc.IsOK(t, tc.Do(t, "SET", "k2", "5", "EX", "100"))
	tc.IsInt(t, tc.Do(t, "DECR", "k2"), 4)
	tc.IsTTLWithin(t, "k2", 0, 100)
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

	tc := test_helpers.NewTestClient(cc)
	for _, v := range []string{"+5", "007", " 5", "5 ", "-0", ""} {
		tc.IsOK(t, tc.Do(t, "SET", "k", v))
		tc.IsErr(t, tc.Do(t, "INCR", "k"), strconv.ErrSyntax)
		tc.IsErr(t, tc.Do(t, "DECR", "k"), strconv.ErrSyntax)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsInt(t, tc.Do(t, "INCRBY", "c", "5"), 5)
	tc.IsInt(t, tc.Do(t, "INCRBY", "c", "10"), 15)
	tc.IsInt(t, tc.Do(t, "INCRBY", "c", "-20"), -5)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsInt(t, tc.Do(t, "DECRBY", "c", "5"), -5)
	tc.IsInt(t, tc.Do(t, "DECRBY", "c", "10"), -15)
	tc.IsInt(t, tc.Do(t, "DECRBY", "c", "-20"), 5)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "INCRBY", "c", "abc"), strconv.ErrSyntax)
	tc.IsErr(t, tc.Do(t, "INCRBY", "c", "1.5"), strconv.ErrSyntax)
	tc.IsErr(t, tc.Do(t, "DECRBY", "c", "abc"), strconv.ErrSyntax)
	tc.IsErr(t, tc.Do(t, "DECRBY", "c", "1.5"), strconv.ErrSyntax)
	tc.IsNull(t, tc.Do(t, "GET", "c"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "c", "9223372036854775807")) // MAXINT64
	tc.IsErr(t, tc.Do(t, "INCR", "c"), utils.ErrIncrDecrOverflow)
	tc.IsErr(t, tc.Do(t, "INCRBY", "c", "1"), utils.ErrIncrDecrOverflow)
	tc.IsBulk(t, tc.Do(t, "GET", "c"), "9223372036854775807")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "DECRBY", "c", "-9223372036854775808"), utils.ErrIncrDecrOverflow)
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "41")
	tc.IsInt(t, tc.Do2(t, "INCR k"), 1)
	tc.IsInt(t, tc.Do2(t, "TTL k"), -1)

	tc.SetThenLetExpire(t, "k2", "41")
	tc.IsInt(t, tc.Do2(t, "DECR k2"), -1)
	tc.IsInt(t, tc.Do2(t, "TTL k"), -1)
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
	tc.IsInt(t, tc.Do(t, "APPEND", "k", "hello"), 5)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "hello")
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
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello"))
	tc.IsInt(t, tc.Do(t, "APPEND", "k", " world"), 11)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "hello world")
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "key", "old")
	tc.IsInt(t, tc.Do2(t, "APPEND k new"), 3)
	tc.IsBulk(t, tc.Do2(t, "GET k"), "new")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello", "EX", "100"))
	tc.IsInt(t, tc.Do(t, "APPEND", "k", " world"), 11)
	tc.IsTTLWithin(t, "k", 0, 100)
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
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello"))
	tc.IsInt(t, tc.Do(t, "STRLEN", "k"), 5)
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
	tc.IsInt(t, tc.Do(t, "STRLEN", "nokey"), 0)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "MSET", "a", "1", "b", "2"))
	tc.IsArray(t, tc.Do(t, "MGET", "a", "b", "missing"), 3, func(t *testing.T, idx int, elem string) {
		switch idx {
		case 0:
			tc.IsBulk(t, elem, "1")
		case 1:
			tc.IsBulk(t, elem, "2")
		case 2:
			tc.IsNull(t, elem)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsArray(t, tc.Do(t, "MGET", "x", "y"), 2, func(t *testing.T, idx int, elem string) {
		switch idx {
		case 0:
			tc.IsNull(t, elem)
		case 1:
			tc.IsNull(t, elem)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "MSET", "a", "1", "b"), utils.ErrWrongArgsNum("mset"))
	tc.IsNull(t, tc.Do(t, "GET", "a"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "a", "1", "EX", "100"))
	tc.IsOK(t, tc.Do(t, "MSET", "a", "2"))
	tc.IsInt(t, tc.Do(t, "TTL", "a"), -1)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "MSET"), utils.ErrWrongArgsNum("mset"))
	tc.IsErr(t, tc.Do(t, "MGET"), utils.ErrWrongArgsNum("mget"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "This is a string"))
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "0", "3"), "This")
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "-3", "-1"), "ing")
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "0", "-1"), "This is a string")
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "10", "100"), "string")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "missing", "0", "-1"), "")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello"))
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "3", "1"), "")
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "-1", "-5"), "")
	tc.IsBulk(t, tc.Do(t, "GETRANGE", "k", "50", "60"), "")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello"))
	tc.IsErr(t, tc.Do(t, "GETRANGE", "k", "1", "abc"), strconv.ErrSyntax)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "a", "Hello World"))
	tc.IsInt(t, tc.Do(t, "SETRANGE", "a", "6", "Mundo"), 11)
	tc.IsBulk(t, tc.Do(t, "GET", "a"), "Hello Mundo")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsInt(t, tc.Do(t, "SETRANGE", "k", "3", "ab"), 5)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "\x00\x00\x00ab")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "ab"))
	tc.IsInt(t, tc.Do(t, "SETRANGE", "k", "4", "cd"), 6)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "ab\x00\x00cd")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsInt(t, tc.Do(t, "SETRANGE", "k", "5", ""), 0)
	tc.IsInt(t, tc.Do(t, "EXISTS", "k"), 0)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello"))
	tc.IsInt(t, tc.Do(t, "SETRANGE", "k", "2", ""), 5)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "hello")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "SETRANGE", "k", "-1", "x"), errors.New("offset is out of range"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsErr(t, tc.Do(t, "SETRANGE", "k", "536870912", "x"), utils.ErrProtoInvalidBulkLength)
	tc.IsInt(t, tc.Do(t, "EXISTS", "k"), 0)
	tc.IsSstr(t, tc.Do(t, "PING"), "PONG")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "hello", "EX", "100"))
	tc.IsInt(t, tc.Do(t, "SETRANGE", "k", "0", "J"), 5)
	tc.IsBulk(t, tc.Do(t, "GET", "k"), "Jello")
	tc.IsTTLWithin(t, "k", 0, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "k", "old-value")
	tc.IsInt(t, tc.Do2(t, "SETRANGE k 1 x"), 2)
	tc.IsBulk(t, tc.Do2(t, "GET k"), "\x00x")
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsBulk(t, tc.Do(t, "GETDEL", "k"), "v")
	tc.IsNull(t, tc.Do(t, "GET", "k"))
	tc.IsInt(t, tc.Do(t, "EXISTS", "k"), 0)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsNull(t, tc.Do(t, "GETDEL", "missing"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.IsBulk(t, tc.Do(t, "GETEX", "k"), "v")
	tc.IsTTLWithin(t, "k", 0, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsBulk(t, tc.Do(t, "GETEX", "k", "EX", "100"), "v")
	tc.IsTTLWithin(t, "k", 90, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsBulk(t, tc.Do(t, "GETEX", "k", "PX", "100000"), "v")
	tc.IsTTLWithin(t, "k", 90, 100)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v", "EX", "100"))
	tc.IsBulk(t, tc.Do(t, "GETEX", "k", "PERSIST"), "v")
	tc.IsInt(t, tc.Do2(t, "TTL k"), -1)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsNull(t, tc.Do2(t, "GETEX missing EX 10"))
	tc.IsInt(t, tc.Do2(t, "EXISTS missing"), 0)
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsErr(t, tc.Do2(t, "GETEX k EX 10 PERSIST"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do2(t, "GETEX k EX 10 PX 5000"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do2(t, "GETEX k BOGUS"), utils.ErrSyntaxError)
	tc.IsErr(t, tc.Do2(t, "GETEX k EX 0"), utils.InvalidExpire("getex"))
	tc.IsInt(t, tc.Do2(t, "TTL k"), -1) // Nothing was changed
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

	tc := test_helpers.NewTestClient(cc)
	tc.IsOK(t, tc.Do(t, "SET", "k", "v"))
	tc.IsBulk(t, tc.Do2(t, "GETEX k EXAT 1"), "v")
	tc.IsNull(t, tc.Do2(t, "GET k"))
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

	tc := test_helpers.NewTestClient(cc)
	tc.SetThenLetExpire(t, "a", "old")
	tc.IsNull(t, tc.Do2(t, "GETDEL a"))

	tc.SetThenLetExpire(t, "b", "old")
	tc.IsNull(t, tc.Do2(t, "GETEX a PERSIST"))
	tc.IsInt(t, tc.Do2(t, "EXISTS a"), 0)
}
