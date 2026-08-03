package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// RESP2 types
const (
	SIMPLE_STRING = '+'
	ERROR         = '-'
	INTEGER       = ':'
	BULK_STRING   = '$'
	ARRAY         = '*'
)

// RESP3 types
const (
	RESP3_NULL    = '_'
	RESP3_BOOL    = '#'
	RESP3_DOUBLE  = ','
	RESP3_BIGINT  = '('
	RESP3_BLOBERR = '!'
	RESP3_VERBATIM = '='
	RESP3_MAP     = '%'
	RESP3_SET     = '~'
	RESP3_ATTR    = '|'
	RESP3_PUSH    = '>'
)

// Value represents a parsed RESP value
type Value struct {
	Type       string
	Str        string
	Num        int
	Bulk       string
	Array      []Value
	IsNullBulk bool
}

// Resp handles RESP protocol reading/writing
type Resp struct {
	reader *bufio.Reader
}

// NewResp creates a new RESP protocol handler
func NewResp(rd io.Reader) *Resp {
	return &Resp{
		reader: bufio.NewReader(rd),
	}
}

// readLine reads a line until CRLF
func (r *Resp) readLine() ([]byte, error) {
	line, err := r.reader.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return nil, fmt.Errorf("invalid RESP line ending")
	}
	return line[:len(line)-2], nil // remove CRLF
}

// readInteger reads an integer from the next line
func (r *Resp) readInteger() (int, error) {
	line, err := r.readLine()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(string(line))
}

// Read parses a RESP value from the reader
func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK_STRING:
		return r.readBulk()
	case SIMPLE_STRING:
		return r.readSimple()
	case INTEGER:
		return r.readIntegerValue()
	case ERROR:
		return r.readError()
	case RESP3_NULL:
		return r.readNull()
	case RESP3_BOOL:
		return r.readBoolean()
	default:
		return Value{}, fmt.Errorf("unknown RESP type: %v", string(_type))
	}
}

func (r *Resp) readArray() (Value, error) {
	length, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}

	array := make([]Value, length)
	for i := 0; i < length; i++ {
		val, err := r.Read()
		if err != nil {
			return Value{}, err
		}
		array[i] = val
	}

	return Value{Type: "array", Array: array}, nil
}

func (r *Resp) readBulk() (Value, error) {
	length, err := r.readInteger()
	if err != nil {
		return Value{}, err
	}

	if length == -1 {
		return Value{Type: "bulk", IsNullBulk: true}, nil
	}

	bulk := make([]byte, length+2) // +2 for CRLF
	_, err = io.ReadFull(r.reader, bulk)
	if err != nil {
		return Value{}, err
	}

	// Verify and remove CRLF
	if bulk[length] != '\r' || bulk[length+1] != '\n' {
		return Value{}, fmt.Errorf("invalid bulk string ending")
	}

	return Value{Type: "bulk", Bulk: string(bulk[:length])}, nil
}

func (r *Resp) readSimple() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: "simple-string", Str: string(line)}, nil
}

func (r *Resp) readIntegerValue() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(string(line))
	if err != nil {
		return Value{}, err
	}
	return Value{Type: "integer", Num: n}, nil
}

func (r *Resp) readError() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: "error", Str: string(line)}, nil
}

func (r *Resp) readNull() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	if len(line) != 0 {
		return Value{}, fmt.Errorf("invalid RESP3 null value")
	}
	return Value{Type: "null-bulk"}, nil
}

func (r *Resp) readBoolean() (Value, error) {
	line, err := r.readLine()
	if err != nil {
		return Value{}, err
	}
	if len(line) != 1 {
		return Value{}, fmt.Errorf("invalid RESP3 boolean value")
	}
	return Value{Type: "integer", Num: 1}, nil // map bool to 1 for simplicity
}

// Marshal converts a Value to RESP format bytes
func (v Value) Marshal() []byte {
	switch v.Type {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "null-bulk":
		return []byte("$-1\r\n")
	case "error":
		return v.marshalError()
	case "simple-string":
		return v.marshalSimple()
	case "integer":
		return v.marshalInteger()
	default:
		return []byte{}
	}
}

func (v Value) marshalArray() []byte {
	if v.Type != "array" {
		return []byte{}
	}
	len := len(v.Array)
	var bytes []byte
	bytes = append(bytes, ARRAY)
	bytes = append(bytes, strconv.Itoa(len)...)
	bytes = append(bytes, '\r', '\n')
	for i := 0; i < len; i++ {
		bytes = append(bytes, v.Array[i].Marshal()...)
	}
	return bytes
}

func (v Value) marshalBulk() []byte {
	if v.IsNullBulk {
		return []byte("$-1\r\n")
	}
	var bytes []byte
	bytes = append(bytes, BULK_STRING)
	bytes = append(bytes, strconv.Itoa(len(v.Bulk))...)
	bytes = append(bytes, '\r', '\n')
	bytes = append(bytes, v.Bulk...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalError() []byte {
	var bytes []byte
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.Str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalSimple() []byte {
	var bytes []byte
	bytes = append(bytes, SIMPLE_STRING)
	bytes = append(bytes, v.Str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalInteger() []byte {
	var bytes []byte
	bytes = append(bytes, INTEGER)
	bytes = append(bytes, strconv.Itoa(v.Num)...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}
