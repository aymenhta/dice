package commands_test

import (
	"net"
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

	th.EncodeCmdTo(t, cc, "SET", "k", "v", "BOGUS")
	n, err := cc.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrSyntaxError)
}
