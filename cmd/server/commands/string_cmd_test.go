package commands_test

import (
	"bufio"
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
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// SET command
	th.EncodeCmdTo(t, clientConn, "SET", "FOO", "BAR")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// GET command
	th.EncodeCmdTo(t, clientConn, "GET", "FOO")
	n, err = rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectBulkStr(t, utils.BStr(buff[:n]), "BAR")

	clientConn.Close()
	serverConn.Close()
}

func TestGetMissingKey__ReturnsNil(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	th.EncodeCmdTo(t, clientConn, "GET", "NOFOO")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectNullBulkStr(t, utils.BStr(buff[:n]))

	clientConn.Close()
	serverConn.Close()
}

func TestSetOverwritesExistingValue(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// SET command
	th.EncodeCmdTo(t, clientConn, "SET", "FOO", "BAR")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	th.EncodeCmdTo(t, clientConn, "SET", "FOO", "BAZ")
	n, err = rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// GET command
	th.EncodeCmdTo(t, clientConn, "GET", "FOO")
	n, err = rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectBulkStr(t, utils.BStr(buff[:n]), "BAZ")

	clientConn.Close()
	serverConn.Close()
}

func TestSetWithEX__SetsTTL(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	th.EncodeCmdTo(t, clientConn, "SET", "k", "v", "EX", "100")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// check ttl
	th.EncodeCmdTo(t, clientConn, "TTL", "k")
	n, err = rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectIntSatisfiesPredicate(t, utils.BStr(buff[:n]), func(x int64) bool { return x > 0 && x <= 100 })

	clientConn.Close()
	serverConn.Close()
}

func TestSetWithPX__SetsTTL(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	th.EncodeCmdTo(t, clientConn, "SET", "k", "v", "PX", "100000")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	// check ttl
	th.EncodeCmdTo(t, clientConn, "TTL", "k")
	n, err = rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectIntSatisfiesPredicate(t, utils.BStr(buff[:n]), func(x int64) bool { return x > 0 && x <= 100 })

	clientConn.Close()
	serverConn.Close()
}

func TestSetWithMissingArgs__ReturnsAnError(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	th.EncodeCmdTo(t, clientConn, "SET", "onlyonearg")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("set"))

	clientConn.Close()
	serverConn.Close()
}

func TestSetWithInvalidOptions__ReturnsAnError(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	rd := bufio.NewReader(clientConn)
	var buff []byte = make([]byte, 1024)

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	th.EncodeCmdTo(t, clientConn, "SET", "k", "v", "BOGUS")
	n, err := rd.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	th.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrSyntaxError)

	clientConn.Close()
	serverConn.Close()
}
