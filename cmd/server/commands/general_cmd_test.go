package commands_test

import (
	"errors"
	"net"
	"testing"

	"github.com/aymenhta/dice/cmd/server/dice_server"
	"github.com/aymenhta/dice/internal/store"
	th "github.com/aymenhta/dice/internal/test_helpers"
	"github.com/aymenhta/dice/internal/utils"
)

func TestPingCmd__ShouldReturnPong(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	th.EncodeCmdTo(t, clientConn, "ping")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectSStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "pong")
}

func TestPingCmd__ShouldReturnProvidedMessage(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	th.EncodeCmdTo(t, clientConn, "ping", "hey!!")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectBulkStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "hey!!")
}

func TestPingCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	th.EncodeCmdTo(t, clientConn, "ping", "test", "two")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("ping"))
}

func TestPEchoCmd__ShouldReturnProvidedMessage(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	th.EncodeCmdTo(t, clientConn, "ECHO", "hello")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectBulkStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "hello")

	// clientConn.Close()
	// serverConn.Close()
}

func TestEchoCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	th.EncodeCmdTo(t, clientConn, "echo", "test", "two")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("echo"))

	// clientConn.Close()
	// serverConn.Close()
}

func TestExistsCmd__ShouldReturnCountOfExistingKeys(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	// send data
	th.EncodeCmdTo(t, clientConn, "MSET", "name", "aymen", "color", "red")
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	th.EncodeCmdTo(t, clientConn, "EXISTS", "name", "nokey", "color")
	// read response
	n, err = clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectInt(t, utils.BStr(buff[:n]), 2)
}

func TestDelCmd__ShouldReturnCountOfDeletedKeys(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	// send data
	th.EncodeCmdTo(t, clientConn, "MSET", "name", "aymen", "color", "red")
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	th.EncodeCmdTo(t, clientConn, "DEL", "name", "nokey", "color", "otherkey")
	// read response
	n, err = clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectInt(t, utils.BStr(buff[:n]), 2)
}

func TestDelCmd__ShouldErrorWhenProvidedWithWrongArgs(t *testing.T) {
	t.Parallel()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	// send data
	th.EncodeCmdTo(t, clientConn, "DEL")
	// read response
	n, err := clientConn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("del"))
}

// ----------------------------------------------------------
// EXPIRE / TTL
// ----------------------------------------------------------

func TestTTLonKeyWithoutExpiry__ShouldReturnMinusOne(t *testing.T) {
	t.Parallel()
	sconn, cconn := net.Pipe()
	defer cconn.Close()
	buff := make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sconn)

	th.EncodeCmdTo(t, cconn, "SET", "k", "v")
	n, err := cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectOK(t, buff[:n])

	th.EncodeCmdTo(t, cconn, "TTL", "k")
	n, err = cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectInt(t, utils.BStr(buff[:n]), -1)
}

func TestTTLOnMissingKey__ShouldReturnMinusTwo(t *testing.T) {
	t.Parallel()
	sconn, cconn := net.Pipe()
	defer cconn.Close()
	buff := make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sconn)

	th.EncodeCmdTo(t, cconn, "TTL", "k")
	n, err := cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectInt(t, utils.BStr(buff[:n]), -2)
}

func TestExpireSetsTtlOnExistingKey(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sconn, cconn := net.Pipe()
	defer cconn.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sconn)

	th.EncodeCmdTo(t, cconn, "SET", "k", "v")
	n, err := cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectOK(t, buff[:n])

	th.EncodeCmdTo(t, cconn, "EXPIRE", "k", "50")
	n, err = cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectInt(t, utils.BStr(buff[:n]), 1)

	th.EncodeCmdTo(t, cconn, "TTL", "k")
	n, err = cconn.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectIntSatisfiesPredicate(t, utils.BStr(buff[:n]), func(x int64) bool { return x > 0 && x <= 50 })
}

func TestExpireOnMissingKey__ReturnsZero(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.EncodeCmdTo(t, cc, "EXPIRE", "nope", "50")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectInt(t, utils.BStr(buff[:n]), 0)
}

// ----------------------------------------
// TYPE
// ----------------------------------------

func TestTypeCommand(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	// SETUP
	got := th.SendCmdWithReply(t, cc, buff, "SET", "key", "value")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "HSET", "myhash", "key", "value", "key2", "value2")
	th.ExpectInt(t, got, 2)

	got = th.SendCmdWithReply(t, cc, buff, "LPUSH", "mylist", "one", "two", "three")
	th.ExpectInt(t, got, 3)

	got = th.SendCmdWithReply(t, cc, buff, "SADD", "nums", "1", "2", "3")
	th.ExpectInt(t, got, 3)

	//
	got = th.SendCmdWithReply(t, cc, buff, "TYPE", "key")
	th.ExpectSStr(t, got, "string")
	got = th.SendCmdWithReply(t, cc, buff, "TYPE", "myhash")
	th.ExpectSStr(t, got, "hash")
	got = th.SendCmdWithReply(t, cc, buff, "TYPE", "nums")
	th.ExpectSStr(t, got, "set")
	got = th.SendCmdWithReply(t, cc, buff, "TYPE", "mylist")
	th.ExpectSStr(t, got, "list")
	got = th.SendCmdWithReply(t, cc, buff, "TYPE", "nokey")
	th.ExpectSStr(t, got, "none")
}

// ----------------------------------------------------
// SELECT / FLUSHDB / FLUSHALL / DBSIZE (multi-db isolation)
// ----------------------------------------------------

func TestSelectCmd__ShouldIsolatesKeysBetweenDbs(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SELECT", "0")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "SET", "foo", "db0")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "SELECT", "1")
	th.ExpectOKStr(t, got)
	got = th.SendCmdWithReply(t, cc, buff, "GET", "foo")
	th.ExpectNullBulkStr(t, got)
	got = th.SendCmdWithReply(t, cc, buff, "SET", "foo", "db1")
	th.ExpectOKStr(t, got)
	got = th.SendCmdWithReply(t, cc, buff, "GET", "foo")
	th.ExpectBulkStr(t, got, "db1")

	got = th.SendCmdWithReply(t, cc, buff, "SELECT", "0")
	th.ExpectOKStr(t, got)
	got = th.SendCmdWithReply(t, cc, buff, "GET", "foo")
	th.ExpectBulkStr(t, got, "db0")
}

func TestSelectCmdWithOutOfRange__ShouldErrors(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SELECT", "16")
	th.ExpectErr(t, got, errors.New("DB index is out of range"))
}

func TestFlushDbCmd__ShouldClearCurrentDbOnly(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SET", "a", "1"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "1"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "FLUSHDB"))

	th.ExpectNullBulkStr(t, th.SendCmdWithReply(t, cc, buff, "GET", "b"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectBulkStr(t, th.SendCmdWithReply(t, cc, buff, "GET", "a"), "1") // untouched
}

func TestFlushALLCmd__ShouldClearEveryDb(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SET", "a", "1"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "1"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SET", "b", "2"))

	// db 1 is selected, so it should be the one to be cleared
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "FLUSHALL"))

	th.ExpectNullBulkStr(t, th.SendCmdWithReply(t, cc, buff, "GET", "b"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectNullBulkStr(t, th.SendCmdWithReply(t, cc, buff, "GET", "a"))
}

func TestDBSizeCmd__ShouldCountOnlyCurrentDB(t *testing.T) {
	t.Parallel()
	buff := make([]byte, 1024)

	sc, cc := net.Pipe()
	defer cc.Close()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "MSET", "a", "1", "b", "2"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "1"))
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SET", "c", "3"))

	th.ExpectInt(t, th.SendCmdWithReply(t, cc, buff, "DBSIZE"), 1)
	th.ExpectOKStr(t, th.SendCmdWithReply(t, cc, buff, "SELECT", "0"))
	th.ExpectInt(t, th.SendCmdWithReply(t, cc, buff, "DBSIZE"), 2)
}
