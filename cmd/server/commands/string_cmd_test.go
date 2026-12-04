package commands_test

import (
	"net"
	"strconv"
	"testing"

	"github.com/aymenhta/dice/cmd/server/dice_server"
	"github.com/aymenhta/dice/internal/store"
	th "github.com/aymenhta/dice/internal/test_helpers"
	"github.com/aymenhta/dice/internal/utils"
)

// -------------------------------------------------
// SET / GET
// -------------------------------------------------

func TestSetThenGetRoundTrip(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	// SET command
	th.EncodeCmdTo(t, cc, "SET", "FOO", "BAR")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// GET command
	th.EncodeCmdTo(t, cc, "GET", "FOO")
	n, err = cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectBulkStr(t, utils.BStr(buff[:n]), "BAR")
}

func TestGetMissingKey__ReturnsNil(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.EncodeCmdTo(t, cc, "GET", "NOFOO")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectNullBulkStr(t, utils.BStr(buff[:n]))
}

func TestSetOverwritesExistingValue(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	// SET command
	th.EncodeCmdTo(t, cc, "SET", "FOO", "BAR")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	th.EncodeCmdTo(t, cc, "SET", "FOO", "BAZ")
	n, err = cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// GET command
	th.EncodeCmdTo(t, cc, "GET", "FOO")
	n, err = cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectBulkStr(t, utils.BStr(buff[:n]), "BAZ")
}

func TestSetWithEX__SetsTTL(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.EncodeCmdTo(t, cc, "SET", "k", "v", "EX", "100")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// check ttl
	th.EncodeCmdTo(t, cc, "TTL", "k")
	n, err = cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectIntSatisfiesPredicate(t, utils.BStr(buff[:n]), func(x int64) bool { return x > 0 && x <= 100 })
}

func TestSetWithPX__SetsTTL(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.EncodeCmdTo(t, cc, "SET", "k", "v", "PX", "100000")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// check ttl
	th.EncodeCmdTo(t, cc, "TTL", "k")
	n, err = cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectIntSatisfiesPredicate(t, utils.BStr(buff[:n]), func(x int64) bool { return x > 0 && x <= 100 })
}

func TestSetWithMissingArgs__ReturnsAnError(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	th.EncodeCmdTo(t, cc, "SET", "onlyonearg")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("set"))
}

func TestSetWithInvalidOptions__ReturnsAnError(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "k", "v", "BOGUS")
	th.ExpectErr(t, got, utils.ErrSyntaxError)
}

// -------------------------------------------------
// INCR / DECR
// -------------------------------------------------

func TestIncrCmdWithMissingKey__StartsAtOne(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "INCR", "counter")
	th.ExpectInt(t, got, 1)
}

func TestDecrCmdWithMissingKey__StartsAtMinusOne(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "DECR", "counter")
	th.ExpectInt(t, got, -1)
}

func TestIncrCmdIncrementsExistingInteger(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "counter", "5")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "INCR", "counter")
	th.ExpectInt(t, got, 6)
}

func TestDecrCmdDecrementsExistingInteger(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "counter", "5")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "DECR", "counter")
	th.ExpectInt(t, got, 4)
}

func TestIncrDecrCmdsWithNonIntegerValues__ReturnsError(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "k", "abcd")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "INCR", "k")
	th.ExpectErrOneOf(t, got, strconv.ErrSyntax, strconv.ErrRange)

	got = th.SendCmdWithReply(t, cc, buff, "DECR", "k")
	th.ExpectErrOneOf(t, got, strconv.ErrSyntax, strconv.ErrRange)
}

// -------------------------------------------------
// APPEND / STRLEN / TYPE
// -------------------------------------------------

func TestAppendCmdToMissingKey__CreatesIt(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "APPEND", "k", "hello")
	th.ExpectInt(t, got, 5)

	got = th.SendCmdWithReply(t, cc, buff, "GET", "k")
	th.ExpectBulkStr(t, got, "hello")
}

func TestAppendCmdToExistingKey__ExpandItsValue(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "k", "hello")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "APPEND", "k", " world")
	th.ExpectInt(t, got, 11)

	got = th.SendCmdWithReply(t, cc, buff, "GET", "k")
	th.ExpectBulkStr(t, got, "hello world")
}

func TestStrlenCmdToExistingKey__ReturnsItsValueLength(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "SET", "k", "hello")
	th.ExpectOKStr(t, got)

	got = th.SendCmdWithReply(t, cc, buff, "STRLEN", "k")
	th.ExpectInt(t, got, 5)
}

func TestStrlenCmdToMissingKey__ReturnsZero(t *testing.T) {
	t.Parallel()
	sc, cc := net.Pipe()
	defer cc.Close()
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(sc)

	got := th.SendCmdWithReply(t, cc, buff, "STRLEN", "nokey")
	th.ExpectInt(t, got, 0)
}
