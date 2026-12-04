package commands_test

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/aymenhta/dice/cmd/server/dice_server"
	"github.com/aymenhta/dice/internal/store"
	"github.com/aymenhta/dice/internal/test_helpers"
	"github.com/aymenhta/dice/internal/utils"
)

func TestPingCmd__ShouldReturnPong(t *testing.T) {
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
	tc.ExpectSStr(t, tc.Do(t, "PING"), "PONG")
}

func TestPingCmd__ShouldReturnProvidedMessage(t *testing.T) {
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
	tc.ExpectBulkStr(t, tc.Do(t, "PING", "hey!!"), "hey!!")
}

func TestPingCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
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
	tc.ExpectErr(t, tc.Do(t, "PING", "ARG1", "ARG2"), utils.ErrWrongArgsNum("ping"))
}

func TestPEchoCmd__ShouldReturnProvidedMessage(t *testing.T) {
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
	tc.ExpectBulkStr(t, tc.Do(t, "ECHO", "hello"), "hello")
}

func TestEchoCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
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
	tc.ExpectErr(t, tc.Do(t, "ECHO", "ARG1", "ARG2"), utils.ErrWrongArgsNum("echo"))
}

func TestExistsCmd__ShouldReturnCountOfExistingKeys(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "MSET", "name", "aymen", "color", "red"))
	tc.ExpectInt(t, tc.Do(t, "EXISTS", "name", "nokey", "color"), 2)
}

func TestDelCmd__ShouldReturnCountOfDeletedKeys(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "MSET", "name", "aymen", "color", "red"))
	tc.ExpectInt(t, tc.Do(t, "DEL", "name", "nokey", "color", "otherkey"), 2)
}

func TestDelCmd__ShouldErrorWhenProvidedWithWrongArgs(t *testing.T) {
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
	tc.ExpectErr(t, tc.Do(t, "DEL"), utils.ErrWrongArgsNum("del"))
}

// ----------------------------------------------------------
// EXPIRE / TTL
// ----------------------------------------------------------

func TestTTLonKeyWithoutExpiry__ShouldReturnMinusOne(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "v"))
	tc.ExpectInt(t, tc.Do(t, "TTL", "k"), -1)
}

func TestTTLOnMissingKey__ShouldReturnMinusTwo(t *testing.T) {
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
	tc.ExpectInt(t, tc.Do(t, "TTL", "k"), -2)
}

func TestExpireSetsTtlOnExistingKey(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SET", "k", "v"))
	tc.ExpectInt(t, tc.Do(t, "EXPIRE", "k", "50"), 1)
	tc.ExpectIntSatisfiesPredicate(t, tc.Do(t, "TTL", "k"), func(x int64) bool { return x > 0 && x <= 50 })
}

func TestExpireOnMissingKey__ReturnsZero(t *testing.T) {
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
	tc.ExpectInt(t, tc.Do(t, "EXPIRE", "nope", "50"), 0)
}

// ----------------------------------------
// TYPE
// ----------------------------------------

func TestTypeCommand(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SET", "key", "value"))
	tc.ExpectInt(t, tc.Do(t, "HSET", "myhash", "key", "value", "key2", "value2"), 2)
	tc.ExpectInt(t, tc.Do(t, "LPUSH", "mylist", "one", "two", "three"), 3)
	tc.ExpectInt(t, tc.Do(t, "SADD", "nums", "1", "2", "3"), 3)

	tc.ExpectSStr(t, tc.Do(t, "TYPE", "key"), "string")
	tc.ExpectSStr(t, tc.Do(t, "TYPE", "myhash"), "hash")
	tc.ExpectSStr(t, tc.Do(t, "TYPE", "nums"), "set")
	tc.ExpectSStr(t, tc.Do(t, "TYPE", "mylist"), "list")
	tc.ExpectSStr(t, tc.Do(t, "TYPE", "nokey"), "none")
}

// ----------------------------------------------------
// SELECT / FLUSHDB / FLUSHALL / DBSIZE (multi-db isolation)
// ----------------------------------------------------

func TestSelectCmd__ShouldIsolatesKeysBetweenDbs(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "foo", "db0"))

	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "1"))
	tc.ExpectNullBulkStr(t, tc.Do(t, "GET", "foo"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "foo", "db1"))
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "foo"), "db1")

	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "foo"), "db0")
}

func TestSelectCmdWithOutOfRange__ShouldErrors(t *testing.T) {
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
	tc.ExpectErr(t, tc.Do(t, "SELECT", "16"), errors.New("DB index is out of range"))
}

func TestFlushDbCmd__ShouldClearCurrentDbOnly(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "a", "1"))
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "1"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	tc.ExpectOKStr(t, tc.Do(t, "FLUSHDB"))

	tc.ExpectNullBulkStr(t, tc.Do(t, "GET", "b"))
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectBulkStr(t, tc.Do(t, "GET", "a"), "1") // untouched
}

func TestFlushALLCmd__ShouldClearEveryDb(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "a", "1"))
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "1"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	tc.ExpectOKStr(t, tc.Do(t, "FLUSHALL"))

	tc.ExpectNullBulkStr(t, tc.Do(t, "GET", "b"))
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectNullBulkStr(t, tc.Do(t, "GET", "a"))
}

func TestDBSizeCmd__ShouldCountOnlyCurrentDB(t *testing.T) {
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
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectOKStr(t, tc.Do(t, "MSET", "a", "1", "b", "2"))
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "1"))
	tc.ExpectOKStr(t, tc.Do(t, "SET", "c", "3"))

	tc.ExpectInt(t, tc.Do(t, "DBSIZE"), 1)
	tc.ExpectOKStr(t, tc.Do(t, "SELECT", "0"))
	tc.ExpectInt(t, tc.Do(t, "DBSIZE"), 2)
}
