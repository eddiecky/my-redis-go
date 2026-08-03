package handler

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"my-redis-go/resp"
	"my-redis-go/store"
)

// Handler processes RESP commands
type Handler struct {
	store    *store.Store
	password string
}

// New creates a new command handler
func New(s *store.Store, password string) *Handler {
	return &Handler{store: s, password: password}
}

// HandleConnection handles a single client connection
func (h *Handler) HandleConnection(conn net.Conn) {
	defer conn.Close()

	reader := resp.NewResp(conn)
	authenticated := h.password == ""

	for {
		value, err := reader.Read()
		if err != nil {
			return // connection closed or error
		}

		if value.Type != "array" {
			continue
		}

		command := strings.ToUpper(value.Array[0].Bulk)
		args := make([]string, 0, len(value.Array)-1)
		for i := 1; i < len(value.Array); i++ {
			args = append(args, value.Array[i].Bulk)
		}

		if !authenticated && command != "AUTH" && command != "HELLO" {
			conn.Write(resp.Value{Type: "error", Str: "NOAUTH Authentication required."}.Marshal())
			continue
		}

		response := h.handleCommand(command, args)
		if command == "AUTH" && response.Type == "simple-string" {
			authenticated = true
		}
		if command == "HELLO" && response.Type != "error" {
			// HELLO with AUTH authenticated the connection
			if !authenticated && len(args) >= 4 && strings.ToUpper(args[1]) == "AUTH" {
				authenticated = true
			}
			// If no password is set, HELLO also means authenticated
			if h.password == "" {
				authenticated = true
			}
		}
		conn.Write(response.Marshal())
	}
}

func (h *Handler) handleCommand(command string, args []string) resp.Value {
	switch command {
	case "HELLO":
		return h.handleHello(args)

	case "PING":
		if len(args) > 0 {
			return resp.Value{Type: "simple-string", Str: "PONG"}
		}
		return resp.Value{Type: "simple-string", Str: h.store.Ping()}

	case "AUTH":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'auth' command"}
		}
		if h.password == "" {
			return resp.Value{Type: "error", Str: "ERR Client sent AUTH, but no password is set"}
		}
		if args[0] == h.password {
			return resp.Value{Type: "simple-string", Str: "OK"}
		}
		return resp.Value{Type: "error", Str: "ERR invalid password"}

	case "SET":
		if len(args) < 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'set' command"}
		}
		err := h.store.Set(args[0], args[1], args[2:]...)
		if err != nil {
			return resp.Value{Type: "error", Str: err.Error()}
		}
		return resp.Value{Type: "simple-string", Str: "OK"}

	case "GET":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'get' command"}
		}
		val, ok := h.store.Get(args[0])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		return resp.Value{Type: "bulk", Bulk: val}

	case "DEL":
		if len(args) < 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'del' command"}
		}
		count := h.store.Del(args...)
		return resp.Value{Type: "integer", Num: count}

	case "KEYS":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'keys' command"}
		}
		keys := h.store.Keys(args[0])
		result := make([]resp.Value, len(keys))
		for i, k := range keys {
			result[i] = resp.Value{Type: "bulk", Bulk: k}
		}
		return resp.Value{Type: "array", Array: result}

	case "HSET":
		if len(args) < 3 || len(args)%2 != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'hset' command"}
		}
		count := h.store.HSet(args[0], args[1:]...)
		return resp.Value{Type: "integer", Num: count}

	case "HGET":
		if len(args) != 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'hget' command"}
		}
		val, ok := h.store.HGet(args[0], args[1])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		return resp.Value{Type: "bulk", Bulk: val}

	case "HGETALL":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'hgetall' command"}
		}
		fields, ok := h.store.HGetAll(args[0])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		var result []resp.Value
		for k, v := range fields {
			result = append(result, resp.Value{Type: "bulk", Bulk: k})
			result = append(result, resp.Value{Type: "bulk", Bulk: v})
		}
		return resp.Value{Type: "array", Array: result}

	case "LPUSH":
		if len(args) < 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'lpush' command"}
		}
		length := h.store.LPush(args[0], args[1:]...)
		return resp.Value{Type: "integer", Num: length}

	case "RPUSH":
		if len(args) < 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'rpush' command"}
		}
		length := h.store.RPush(args[0], args[1:]...)
		return resp.Value{Type: "integer", Num: length}

	case "LRANGE":
		if len(args) != 3 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'lrange' command"}
		}
		start, err := strconv.Atoi(args[1])
		if err != nil {
			return resp.Value{Type: "error", Str: "ERR value is not an integer or out of range"}
		}
		stop, err := strconv.Atoi(args[2])
		if err != nil {
			return resp.Value{Type: "error", Str: "ERR value is not an integer or out of range"}
		}
		items, ok := h.store.LRange(args[0], start, stop)
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		result := make([]resp.Value, len(items))
		for i, item := range items {
			result[i] = resp.Value{Type: "bulk", Bulk: item}
		}
		return resp.Value{Type: "array", Array: result}

	case "LPOP":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'lpop' command"}
		}
		val, ok := h.store.LPop(args[0])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		return resp.Value{Type: "bulk", Bulk: val}

	case "RPOP":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'rpop' command"}
		}
		val, ok := h.store.RPop(args[0])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		return resp.Value{Type: "bulk", Bulk: val}

	case "SADD":
		if len(args) < 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'sadd' command"}
		}
		count := h.store.SAdd(args[0], args[1:]...)
		return resp.Value{Type: "integer", Num: count}

	case "SMEMBERS":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'smembers' command"}
		}
		members, ok := h.store.SMembers(args[0])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		result := make([]resp.Value, len(members))
		for i, member := range members {
			result[i] = resp.Value{Type: "bulk", Bulk: member}
		}
		return resp.Value{Type: "array", Array: result}

	case "SREM":
		if len(args) < 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'srem' command"}
		}
		count := h.store.SRem(args[0], args[1:]...)
		return resp.Value{Type: "integer", Num: count}

	case "SISMEMBER":
		if len(args) != 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'sismember' command"}
		}
		isMember, ok := h.store.SIsMember(args[0], args[1])
		if !ok {
			return resp.Value{Type: "null-bulk"}
		}
		return resp.Value{Type: "integer", Num: isMember}

	case "EXISTS":
		if len(args) < 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'exists' command"}
		}
		count := h.store.Exists(args...)
		return resp.Value{Type: "integer", Num: count}

	case "EXPIRE":
		if len(args) != 2 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'expire' command"}
		}
		seconds, err := strconv.Atoi(args[1])
		if err != nil {
			return resp.Value{Type: "error", Str: "ERR value is not an integer or out of range"}
		}
		if h.store.Expire(args[0], seconds) {
			return resp.Value{Type: "integer", Num: 1}
		}
		return resp.Value{Type: "integer", Num: 0}

	case "TTL":
		if len(args) != 1 {
			return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'ttl' command"}
		}
		return resp.Value{Type: "integer", Num: h.store.TTL(args[0])}

	case "DBSIZE":
		return resp.Value{Type: "integer", Num: h.store.DBSize()}

	case "INFO":
		return resp.Value{Type: "bulk", Bulk: h.store.Info()}

	case "FLUSHDB":
		h.store.FlushDB()
		return resp.Value{Type: "simple-string", Str: "OK"}

	case "COMMAND":
		return resp.Value{Type: "simple-string", Str: "OK"}

	default:
		return resp.Value{Type: "error", Str: fmt.Sprintf("ERR unknown command '%s'", strings.ToLower(command))}
	}
}

func (h *Handler) handleHello(args []string) resp.Value {
	if len(args) < 1 {
		return resp.Value{Type: "error", Str: "ERR wrong number of arguments for 'hello' command"}
	}

	version, err := strconv.Atoi(args[0])
	if err != nil {
		return resp.Value{Type: "error", Str: "ERR Protocol version must be a number"}
	}

	if version != 2 && version != 3 {
		return resp.Value{Type: "error", Str: "ERR unsupported protocol version"}
	}

	// RESP3 authentication via AUTH in HELLO args
	// Format: HELLO <ver> AUTH <username> <password>
	if len(args) >= 4 && strings.ToUpper(args[1]) == "AUTH" {
		if h.password != "" && args[3] != h.password {
			return resp.Value{Type: "error", Str: "WRONGPASS invalid username-password pair or user is disabled."}
		}
	} else if h.password != "" {
		// Password is set but HELLO without AUTH was sent
		return resp.Value{Type: "error", Str: "NOAUTH Authentication required."}
	}

	// This server only implements RESP2 serialization, so we always report proto: 2
	// even when the client requests HELLO 3. The client will stay in RESP2 mode.
	proto := 2

	// Return hello response (flat array of key-value pairs for wide client compatibility)
	keyValues := []resp.Value{
		{Type: "bulk", Bulk: "server"},
		{Type: "bulk", Bulk: "my-redis-go"},
		{Type: "bulk", Bulk: "version"},
		{Type: "bulk", Bulk: "1.0.0"},
		{Type: "bulk", Bulk: "proto"},
		{Type: "integer", Num: proto},
		{Type: "bulk", Bulk: "id"},
		{Type: "integer", Num: 1},
		{Type: "bulk", Bulk: "mode"},
		{Type: "bulk", Bulk: "standalone"},
		{Type: "bulk", Bulk: "role"},
		{Type: "bulk", Bulk: "master"},
		{Type: "bulk", Bulk: "modules"},
		{Type: "array", Array: []resp.Value{}},
	}

	return resp.Value{Type: "array", Array: keyValues}
}
