package dice_server

import (
	"log"
	"net"
	"sync/atomic"

	"github.com/aymenhta/dice/cmd/server/commands"
	"github.com/aymenhta/dice/internal/dsa"
	"github.com/aymenhta/dice/internal/resp"
	"github.com/aymenhta/dice/internal/store"
)

type DiceServer struct {
	Address  string
	clientID atomic.Uint64
	Store    *store.Store
}

func NewDiceServer(address string) *DiceServer {
	return &DiceServer{
		Address: address,
		Store:   store.NewStore(),
	}
}

func (srv *DiceServer) ListenAndServe() error {
	l, err := net.Listen("tcp", srv.Address)
	if err != nil {
		return err
	}
	defer l.Close()

	log.Println("Server started listening on:", srv.Address)

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go srv.HandleClient(conn)
	}
}

func (srv *DiceServer) HandleClient(conn net.Conn) {
	defer conn.Close()

	manager := commands.NewManager(conn, srv.clientID.Add(1))
	defer manager.Close()
	log.Printf("new client has arrived %q\n", conn.RemoteAddr().String())

	if err := manager.SetOptions(resp.RespReadWriterOpts{
		MaxMultiBulkLength: dsa.Some(512 * 1024 * 1024), // 512 Mib
		MaxBulkLength:      dsa.Some(65 * 1024 * 1024),
		MaxBufferSize:      dsa.Some(4096),
		RESP2Compat:        dsa.Some(true),
	}); err != nil {
		manager.CloseWithError(err)
	}

	for {
		args, err := manager.Next()
		if err != nil {
			manager.CloseWithError(err)
			log.Printf("closed connection from %s, during read: %v\n", conn.RemoteAddr(), err)
			return
		}

		if err := manager.Dispatch(srv.Store, args); err != nil {
			manager.CloseWithError(err)
			log.Printf("closed connection from %s during write: %v\n", conn.RemoteAddr(), err)
			return
		}
	}
}
