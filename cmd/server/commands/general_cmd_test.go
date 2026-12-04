package commands_test

import (
	"bufio"
	"net"
	"testing"

	"github.com/aymenhta/dice/cmd/server/dice_server"
	"github.com/aymenhta/dice/internal/store"
	"github.com/aymenhta/dice/internal/test_helpers"
	"github.com/aymenhta/dice/internal/utils"
)

func TestPingCmd__ShouldReturnPong(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "ping")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := bufio.NewReader(clientConn).Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectSStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "pong")

	clientConn.Close()
	serverConn.Close()
}

func TestPingCmd__ShouldReturnProvidedMessage(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "ping", "hey!!")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := bufio.NewReader(clientConn).Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectBulkStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "hey!!")

	clientConn.Close()
	serverConn.Close()
}

func TestPingCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "ping", "test", "two")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := bufio.NewReader(clientConn).Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("ping"))

	clientConn.Close()
	serverConn.Close()
}

func TestPEchoCmd__ShouldReturnProvidedMessage(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "ECHO", "hello")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := bufio.NewReader(clientConn).Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectBulkStr(t, utils.BStr(utils.BytesToLower(buff[:n])), "hello")

	clientConn.Close()
	serverConn.Close()
}

func TestEchoCmd__ShouldReturnErrWhenProvidedWithTooManyArgs(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "echo", "test", "two")

	// read response
	var buff []byte = make([]byte, 1024)
	n, err := bufio.NewReader(clientConn).Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("echo"))

	clientConn.Close()
	serverConn.Close()
}

func TestExistsCmd__ShouldReturnCountOfExistingKeys(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	reader := bufio.NewReader(clientConn)
	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "MSET", "name", "aymen", "color", "red")
	n, err := reader.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	test_helpers.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	test_helpers.EncodeCmdTo(t, clientConn, "EXISTS", "name", "nokey", "color")
	// read response
	n, err = reader.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectInt(t, utils.BStr(buff[:n]), 2)

	clientConn.Close()
	serverConn.Close()
}

func TestDelCmd__ShouldReturnCountOfDeletedKeys(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	reader := bufio.NewReader(clientConn)
	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "MSET", "name", "aymen", "color", "red")
	n, err := reader.Read(buff)
	if err != nil {
		t.Fatal(err)
	}
	test_helpers.ExpectSStr(t, utils.BStr(buff[:n]), "OK")

	test_helpers.EncodeCmdTo(t, clientConn, "DEL", "name", "nokey", "color", "otherkey")
	// read response
	n, err = reader.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectInt(t, utils.BStr(buff[:n]), 2)

	clientConn.Close()
	serverConn.Close()
}

func TestDelCmd__ShouldErrorWhenProvidedWithWrongArgs(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	srv := dice_server.DiceServer{Store: store.NewStore()}
	go srv.HandleClient(serverConn)

	var buff []byte = make([]byte, 1024)
	reader := bufio.NewReader(clientConn)
	// send data
	test_helpers.EncodeCmdTo(t, clientConn, "DEL")
	// read response
	n, err := reader.Read(buff)
	if err != nil {
		t.Fatal(err)
	}

	test_helpers.ExpectErr(t, utils.BStr(buff[:n]), utils.ErrWrongArgsNum("del"))

	clientConn.Close()
	serverConn.Close()
}
