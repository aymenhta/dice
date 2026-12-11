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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsSstr(tc.Do("PING"), "PONG")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsBulk(tc.Do("PING", "hey!!"), "hey!!")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("PING", "ARG1", "ARG2"), utils.ErrWrongArgsNum("ping"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsBulk(tc.Do("ECHO", "hello"), "hello")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("ECHO", "ARG1", "ARG2"), utils.ErrWrongArgsNum("echo"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("MSET", "name", "aymen", "color", "red"))
	tc.IsInt(tc.Do("EXISTS", "name", "nokey", "color"), 2)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("MSET", "name", "aymen", "color", "red"))
	tc.IsInt(tc.Do("DEL", "name", "nokey", "color", "otherkey"), 2)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("DEL"), utils.ErrWrongArgsNum("del"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsInt(tc.Do("TTL", "k"), -1)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("TTL", "k"), -2)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "k", "v"))
	tc.IsInt(tc.Do("EXPIRE", "k", "50"), 1)
	tc.IsTTLWithin("k", 0, 50)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsInt(tc.Do("EXPIRE", "nope", "50"), 0)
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SET", "key", "value"))
	tc.IsInt(tc.Do("HSET", "myhash", "key", "value", "key2", "value2"), 2)
	tc.IsInt(tc.Do("LPUSH", "mylist", "one", "two", "three"), 3)
	tc.IsInt(tc.Do("SADD", "nums", "1", "2", "3"), 3)

	tc.IsSstr(tc.Do("TYPE", "key"), "string")
	tc.IsSstr(tc.Do("TYPE", "myhash"), "hash")
	tc.IsSstr(tc.Do("TYPE", "nums"), "set")
	tc.IsSstr(tc.Do("TYPE", "mylist"), "list")
	tc.IsSstr(tc.Do("TYPE", "nokey"), "none")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsOK(tc.Do("SET", "foo", "db0"))

	tc.IsOK(tc.Do("SELECT", "1"))
	tc.IsNull(tc.Do("GET", "foo"))
	tc.IsOK(tc.Do("SET", "foo", "db1"))
	tc.IsBulk(tc.Do("GET", "foo"), "db1")

	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsBulk(tc.Do("GET", "foo"), "db0")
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsErr(tc.Do("SELECT", "16"), errors.New("DB index is out of range"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsOK(tc.Do("SET", "a", "1"))
	tc.IsOK(tc.Do("SELECT", "1"))
	tc.IsOK(tc.Do("SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	tc.IsOK(tc.Do("FLUSHDB"))

	tc.IsNull(tc.Do("GET", "b"))
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsBulk(tc.Do("GET", "a"), "1") // untouched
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsOK(tc.Do("SET", "a", "1"))
	tc.IsOK(tc.Do("SELECT", "1"))
	tc.IsOK(tc.Do("SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	tc.IsOK(tc.Do("FLUSHALL"))

	tc.IsNull(tc.Do("GET", "b"))
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsNull(tc.Do("GET", "a"))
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

	tc := test_helpers.NewTestClient(t, cc)
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsOK(tc.Do("MSET", "a", "1", "b", "2"))
	tc.IsOK(tc.Do("SELECT", "1"))
	tc.IsOK(tc.Do("SET", "c", "3"))

	tc.IsInt(tc.Do("DBSIZE"), 1)
	tc.IsOK(tc.Do("SELECT", "0"))
	tc.IsInt(tc.Do("DBSIZE"), 2)
}
