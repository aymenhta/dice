package commands

import (
	"fmt"
	"io"

	"github.com/aymenhta/dice/internal/dsa"
	"github.com/aymenhta/dice/internal/resp"
	"github.com/aymenhta/dice/internal/store"
	"github.com/aymenhta/dice/internal/utils"
)

type RespCommandManager struct {
	resp.RespReadWriter
	currentDB  int
	clientName dsa.Option[string]
	clientID   uint64
}

func NewManager(rw io.ReadWriter, clientID uint64) *RespCommandManager {
	return &RespCommandManager{
		RespReadWriter: *resp.NewRespReadWriter(rw),
		currentDB:      0,
		clientName:     dsa.None[string](),
		clientID:       clientID,
	}
}

func (mc *RespCommandManager) Dispatch(store *store.Store, args [][]byte) error {
	cmd := utils.BStr(utils.BytesToLower(args[0]))
	args = args[1:]

	db := store.DB[mc.currentDB]

	switch cmd {
	// string commands
	case "set":
		return mc.cmdSet(db, args)
	case "get":
		return mc.cmdGet(db, args)
	case "del":
		return mc.cmdDel(db, args)
	case "incr":
		return mc.cmdIncr(db, args)
	case "decr":
		return mc.cmdDecr(db, args)
	case "incrby":
		return mc.cmdIncrBy(db, args)
	case "decrby":
		return mc.cmdDecrBy(db, args)
	case "mget":
		return mc.cmdMGet(db, args)
	case "mset":
		return mc.cmdMSet(db, args)
	case "getdel":
		return mc.cmdGetDel(db, args)
	case "delex":
		return mc.cmdDelEx(db, args)
	case "getex":
		return mc.cmdGetEx(db, args)
	case "strlen":
		return mc.cmdStrLen(db, args)
	case "append":
		return mc.cmdAppend(db, args)
	case "digest":
		return mc.cmdDigest(db, args)
	case "getrange":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdGetRange(db, args)
	case "setrange":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSetRange(db, args)
	case "msetex":
		if len(args) < 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdMSetEx(db, args)
	case "msetnx":
		if len(args)%2 != 0 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdMSetNx(db, args)
	case "setnx":
		if len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSetNx(db, args)

	// hash commands
	case "hset":
		return mc.cmdHSet(db, args)
	case "hget":
		return mc.cmdHGet(db, args)
	case "hgetall":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHGetAll(db, args)
	case "hdel":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHDel(db, args)
	case "hexists":
		if len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHExists(db, args)
	case "hlen":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHLen(db, args)
	case "hmget":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHMGet(db, args)
	case "hkeys":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHKeysOrVals(db, args, true)
	case "hvals":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHKeysOrVals(db, args, false)
	case "hincrby":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHIncrBy(db, args)
	case "hexpire":
		if len(args) < 5 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdHExpire(db, args)

	// list commands
	case "lpush":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLPush(db, args)
	case "rpush":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdRPush(db, args)
	case "lpushx":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLPushx(db, args)
	case "rpushx":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdRPushx(db, args)
	case "lpop":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLPop(db, args)
	case "rpop":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdRPop(db, args)
	case "lrange":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLRange(db, args)
	case "llen":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLLen(db, args)
	case "lindex":
		if len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLIndex(db, args)
	case "lrem":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLRem(db, args)
	case "lset":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLSet(db, args)
	case "lmove":
		if len(args) != 4 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLMove(db, args)
	case "ltrim":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdLTrim(db, args)

	// set commands
	case "sadd":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSAdd(db, args)
	case "smembers":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSMembers(db, args)
	case "sismember":
		if len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSIsMember(db, args)
	case "scard":
		if len(args) != 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSCard(db, args)
	case "sinter":
		if len(args) < 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSInter(db, args)
	case "sinterstore":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSInterStore(db, args)
	case "sintercard":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSInterCard(db, args)
	case "sunion":
		if len(args) < 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSUnion(db, args)
	case "sunionstore":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSUnionStore(db, args)
	case "srem":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSRem(db, args)
	case "sdiff":
		if len(args) < 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSDiff(db, args)
	case "sdiffstore":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSDiffStore(db, args)
	case "srandmember":
		if len(args) != 1 && len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSRandMember(db, args)
	case "spop":
		if len(args) != 1 && len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSPop(db, args)
	case "smove":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSMove(db, args)
	case "smismember":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdSMIsMember(db, args)

	// json commands
	case "json.set":
		if len(args) != 3 && len(args) != 4 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Set(db, args)
	case "json.get":
		if len(args) < 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Get(db, args)
	case "json.del":
		if len(args) < 1 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Del(db, args)
	case "json.strlen":
		if len(args) != 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Strlen(db, args)
	case "json.type":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Type(db, args)
	case "json.toggle":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_Toggle(db, args)
	case "json.strappend":
		if len(args) != 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJSON_StrAppend(db, args)
	case "json.arrlen":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ArrLen(db, args)
	case "json.arrappend":
		if len(args) < 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ArrAppend(db, args)
	case "json.arrinsert":
		if len(args) < 4 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ArrInsert(db, args)
	case "json.arrpop":
		if len(args) < 1 || len(args) > 3 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ArrPop(db, args)
	case "json.arrtrim":
		if len(args) != 4 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ArrTrim(db, args)
	case "json.objkeys":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ObjKeys(db, args)
	case "json.objlen":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_ObjLen(db, args)
	case "json.clear":
		if len(args) < 1 || len(args) > 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_Clear(db, args)
	case "json.mget":
		if len(args) < 2 {
			return mc.WriteWrongArgsNumError(cmd)
		}
		return mc.cmdJson_MGet(db, args)

	// general commands
	case "ping":
		return mc.cmdPing(args)
	case "echo":
		return mc.cmdEcho(args)
	case "hello":
		return mc.cmdHello(args)
	case "exists":
		return mc.cmdExists(db, args)
	case "ttl":
		return mc.cmdTtl(db, args)
	case "expire":
		return mc.cmdExpire(db, args)
	case "type":
		return mc.cmdType(db, args)
	case "dbsize":
		return mc.cmdDbSize(db)
	case "flushdb":
		return mc.cmdFlushDb(db)
	case "flushall":
		return mc.cmdFlushAll(store)
	case "select":
		return mc.cmdSelect(db, args)
	case "command":
		return mc.cmdCommand()
	case "quit":
		return mc.cmdQuit()
	default:
		return mc.WriteError(fmt.Errorf("unkown command '%s'", cmd))
	}
}
