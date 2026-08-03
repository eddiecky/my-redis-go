package store

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SetValue stores data for each data type
type SetValue struct {
	String     string
	Hash       map[string]string
	List       []string
	Set        map[string]struct{}
	SortedSet  map[string]float64
	Type       string    // "string", "hash", "list", "set", "zset"
	ExpiresAt  time.Time // zero value = no expiration
}

// Store is the in-memory data store
type Store struct {
	data map[string]SetValue
	mu   sync.RWMutex
}

// New creates a new Store
func New() *Store {
	s := &Store{
		data: make(map[string]SetValue),
	}
	go s.startExpirationRoutine()
	return s
}

func (s *Store) startExpirationRoutine() {
	ticker := time.NewTicker(time.Second)
	for range ticker.C {
		s.mu.Lock()
		for key, val := range s.data {
			if !val.ExpiresAt.IsZero() && time.Now().After(val.ExpiresAt) {
				delete(s.data, key)
			}
		}
		s.mu.Unlock()
	}
}

func (s *Store) isExpired(key string) bool {
	val, ok := s.data[key]
	if !ok {
		return true
	}
	if !val.ExpiresAt.IsZero() && time.Now().After(val.ExpiresAt) {
		delete(s.data, key)
		return true
	}
	return false
}

// ==================== STRING COMMANDS ====================

// SET key value
func (s *Store) Set(key, value string, args ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var expiresAt time.Time
	if len(args) > 0 {
		if strings.ToUpper(args[0]) == "EX" && len(args) > 1 {
			seconds, err := strconv.Atoi(args[1])
			if err != nil {
				return err
			}
			expiresAt = time.Now().Add(time.Duration(seconds) * time.Second)
		} else if strings.ToUpper(args[0]) == "PX" && len(args) > 1 {
			ms, err := strconv.Atoi(args[1])
			if err != nil {
				return err
			}
			expiresAt = time.Now().Add(time.Duration(ms) * time.Millisecond)
		}
	}

	s.data[key] = SetValue{
		String:    value,
		Type:      "string",
		ExpiresAt: expiresAt,
	}
	return nil
}

// GET key
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return "", false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "string" {
		return "", false
	}
	return val.String, true
}

// DEL key [key ...]
func (s *Store) Del(keys ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	count := 0
	for _, key := range keys {
		if _, ok := s.data[key]; ok {
			delete(s.data, key)
			count++
		}
	}
	return count
}

// ==================== HASH COMMANDS ====================

// HSET key field value [field value ...]
func (s *Store) HSet(key string, fields ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.data[key]
	if !ok {
		val = SetValue{
			Hash: make(map[string]string),
			Type: "hash",
		}
	} else if val.Type != "hash" {
		return 0
	}

	count := 0
	for i := 0; i+1 < len(fields); i += 2 {
		field := fields[i]
		value := fields[i+1]
		if _, exists := val.Hash[field]; !exists {
			count++
		}
		val.Hash[field] = value
	}

	s.data[key] = val
	return count
}

// HGET key field
func (s *Store) HGet(key, field string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return "", false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "hash" {
		return "", false
	}

	fieldVal, ok := val.Hash[field]
	return fieldVal, ok
}

// HGETALL key
func (s *Store) HGetAll(key string) (map[string]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return nil, false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "hash" {
		return nil, false
	}

	result := make(map[string]string, len(val.Hash))
	for k, v := range val.Hash {
		result[k] = v
	}
	return result, true
}

// ==================== LIST COMMANDS ====================

// LPUSH key value [value ...]
func (s *Store) LPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.data[key]
	if !ok {
		val = SetValue{
			List: make([]string, 0),
			Type: "list",
		}
	} else if val.Type != "list" {
		return 0
	}

	for _, v := range values {
		val.List = append([]string{v}, val.List...)
	}

	s.data[key] = val
	return len(val.List)
}

// RPUSH key value [value ...]
func (s *Store) RPush(key string, values ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.data[key]
	if !ok {
		val = SetValue{
			List: make([]string, 0),
			Type: "list",
		}
	} else if val.Type != "list" {
		return 0
	}

	val.List = append(val.List, values...)
	s.data[key] = val
	return len(val.List)
}

// LRANGE key start stop
func (s *Store) LRange(key string, start, stop int) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return nil, false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "list" {
		return nil, false
	}

	length := len(val.List)
	if start < 0 {
		start = length + start
	}
	if stop < 0 {
		stop = length + stop
	}
	if start < 0 {
		start = 0
	}
	if stop >= length {
		stop = length - 1
	}
	if start > stop {
		return []string{}, true
	}
	if start >= length {
		return []string{}, true
	}

	return val.List[start : stop+1], true
}

// LPOP key
func (s *Store) LPop(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isExpired(key) {
		return "", false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "list" || len(val.List) == 0 {
		return "", false
	}

	result := val.List[0]
	val.List = val.List[1:]
	if len(val.List) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = val
	}
	return result, true
}

// RPOP key
func (s *Store) RPop(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isExpired(key) {
		return "", false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "list" || len(val.List) == 0 {
		return "", false
	}

	result := val.List[len(val.List)-1]
	val.List = val.List[:len(val.List)-1]
	if len(val.List) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = val
	}
	return result, true
}

// ==================== SET COMMANDS ====================

// SADD key member [member ...]
func (s *Store) SAdd(key string, members ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.data[key]
	if !ok {
		val = SetValue{
			Set:  make(map[string]struct{}),
			Type: "set",
		}
	} else if val.Type != "set" {
		return 0
	}

	count := 0
	for _, member := range members {
		if _, exists := val.Set[member]; !exists {
			val.Set[member] = struct{}{}
			count++
		}
	}

	s.data[key] = val
	return count
}

// SMEMBERS key
func (s *Store) SMembers(key string) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return nil, false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "set" {
		return nil, false
	}

	members := make([]string, 0, len(val.Set))
	for member := range val.Set {
		members = append(members, member)
	}
	return members, true
}

// SREM key member [member ...]
func (s *Store) SRem(key string, members ...string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isExpired(key) {
		return 0
	}

	val, ok := s.data[key]
	if !ok || val.Type != "set" {
		return 0
	}

	count := 0
	for _, member := range members {
		if _, exists := val.Set[member]; exists {
			delete(val.Set, member)
			count++
		}
	}

	if len(val.Set) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = val
	}
	return count
}

// SISMEMBER key member
func (s *Store) SIsMember(key, member string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return 0, false
	}

	val, ok := s.data[key]
	if !ok || val.Type != "set" {
		return 0, false
	}

	if _, exists := val.Set[member]; exists {
		return 1, true
	}
	return 0, true
}

// ==================== PING / INFO / FLUSHDB ====================

// Exists returns how many keys exist
func (s *Store) Exists(keys ...string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, key := range keys {
		if !s.isExpired(key) {
			if _, ok := s.data[key]; ok {
				count++
			}
		}
	}
	return count
}

// Expire sets TTL in seconds on a key
func (s *Store) Expire(key string, seconds int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isExpired(key) {
		return false
	}
	val, ok := s.data[key]
	if !ok {
		return false
	}
	val.ExpiresAt = time.Now().Add(time.Duration(seconds) * time.Second)
	s.data[key] = val
	return true
}

// TTL returns remaining TTL in seconds, -1 if no expiry, -2 if key doesn't exist
func (s *Store) TTL(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isExpired(key) {
		return -2
	}
	val, ok := s.data[key]
	if !ok {
		return -2
	}
	if val.ExpiresAt.IsZero() {
		return -1
	}
	remaining := int(time.Until(val.ExpiresAt).Seconds())
	if remaining < 0 {
		return -2
	}
	return remaining
}

// DBSize returns number of keys
func (s *Store) DBSize() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for key := range s.data {
		if !s.isExpired(key) {
			count++
		}
	}
	return count
}

// Ping returns PONG
func (s *Store) Ping() string {
	return "PONG"
}

// Info returns server info
func (s *Store) Info() string {
	return fmt.Sprintf(
		"# Server\r\n"+
			"redis_version:my-redis-go-1.0\r\n"+
			"# Keyspace\r\n"+
			"db0:keys=%d\r\n",
		len(s.data),
	)
}

// Keys returns all keys matching the glob pattern
func (s *Store) Keys(pattern string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var keys []string
	for key := range s.data {
		if s.isExpired(key) {
			continue
		}
		if matchPattern(key, pattern) {
			keys = append(keys, key)
		}
	}
	return keys
}

// matchPattern performs simple glob matching (supports *, ?, [chars])
func matchPattern(s, pattern string) bool {
	if pattern == "*" {
		return true
	}
	return globMatch([]rune(s), []rune(pattern), 0, 0)
}

func globMatch(s, p []rune, si, pi int) bool {
	for pi < len(p) {
		switch p[pi] {
		case '*':
			pi++
			if pi == len(p) {
				return true
			}
			for si <= len(s) {
				if globMatch(s, p, si, pi) {
					return true
				}
				si++
			}
			return false
		case '?':
			if si >= len(s) {
				return false
			}
			si++
			pi++
		case '[':
			if si >= len(s) {
				return false
			}
			end := pi + 1
			negate := false
			if end < len(p) && p[end] == '!' {
				negate = true
				end++
			}
			matched := false
			for end < len(p) && p[end] != ']' {
				if p[end] == s[si] {
					matched = true
				}
				end++
			}
			if matched == negate {
				return false
			}
			si++
			pi = end + 1
		default:
			if si >= len(s) || s[si] != p[pi] {
				return false
			}
			si++
			pi++
		}
	}
	return si == len(s)
}

// FlushDB removes all keys
func (s *Store) FlushDB() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]SetValue)
}
