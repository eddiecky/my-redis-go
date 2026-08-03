package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"

	"my-redis-go/resp"
)

func main() {
	var (
		host     = flag.String("h", "127.0.0.1", "Server hostname")
		port     = flag.String("p", "6379", "Server port")
		password = flag.String("a", "", "Password to use when connecting")
		raw      = flag.Bool("raw", false, "Use raw output format")
	)
	flag.Parse()

	addr := net.JoinHostPort(*host, *port)
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not connect to Redis at %s: %v\n", addr, err)
		os.Exit(1)
	}
	defer conn.Close()

	// Authenticate if password provided
	if *password != "" {
		if err := sendCommand(conn, "AUTH", *password); err != nil {
			fmt.Fprintf(os.Stderr, "AUTH failed: %v\n", err)
			os.Exit(1)
		}
		value, err := readResponse(conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "AUTH response error: %v\n", err)
			os.Exit(1)
		}
		if value.Type == "error" {
			fmt.Println(value.Str)
			os.Exit(1)
		}
	}

	args := flag.Args()
	if len(args) > 0 {
		// Single command mode (e.g., redis-cli GET foo)
		if err := sendCommand(conn, args...); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		value, err := readResponse(conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		printValue(value, *raw)
		return
	}

	// Interactive mode
	fmt.Printf("%s:%s> ", *host, *port)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			fmt.Printf("%s:%s> ", *host, *port)
			continue
		}
		if line == "exit" || line == "quit" {
			break
		}

		parts := parseLine(line)
		if len(parts) == 0 {
			fmt.Printf("%s:%s> ", *host, *port)
			continue
		}

		if err := sendCommand(conn, parts...); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Printf("%s:%s> ", *host, *port)
			continue
		}
		value, err := readResponse(conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Printf("%s:%s> ", *host, *port)
			continue
		}
		printValue(value, *raw)
		fmt.Printf("%s:%s> ", *host, *port)
	}
}

func sendCommand(conn net.Conn, parts ...string) error {
	args := make([]resp.Value, len(parts))
	for i, p := range parts {
		args[i] = resp.Value{Type: "bulk", Bulk: p}
	}
	cmd := resp.Value{Type: "array", Array: args}
	_, err := conn.Write(cmd.Marshal())
	return err
}

func readResponse(conn net.Conn) (resp.Value, error) {
	reader := resp.NewResp(conn)
	return reader.Read()
}

func printValue(v resp.Value, raw bool) {
	switch v.Type {
	case "simple-string":
		if raw {
			fmt.Println(v.Str)
		} else {
			fmt.Println(v.Str)
		}
	case "error":
		fmt.Printf("(error) %s\n", v.Str)
	case "integer":
		fmt.Printf("(integer) %d\n", v.Num)
	case "bulk":
		if v.IsNullBulk {
			fmt.Println("(nil)")
		} else {
			if raw {
				fmt.Println(v.Bulk)
			} else {
				fmt.Printf("\"%s\"\n", v.Bulk)
			}
		}
	case "null-bulk":
		fmt.Println("(nil)")
	case "array":
		for i, item := range v.Array {
			if raw {
				fmt.Printf("%d) ", i+1)
			} else {
				fmt.Printf("%d) ", i+1)
			}
			printArrayItem(item)
		}
	default:
		fmt.Println(v)
	}
}

func printArrayItem(v resp.Value) {
	switch v.Type {
	case "bulk":
		fmt.Println(v.Bulk)
	case "integer":
		fmt.Printf("(integer) %d\n", v.Num)
	case "simple-string":
		fmt.Println(v.Str)
	case "error":
		fmt.Printf("(error) %s\n", v.Str)
	default:
		fmt.Println(v)
	}
}

func parseLine(line string) []string {
	var parts []string
	var current strings.Builder
	inQuote := false

	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			if inQuote {
				parts = append(parts, current.String())
				current.Reset()
				inQuote = false
			} else {
				if current.Len() > 0 {
					parts = append(parts, current.String())
					current.Reset()
				}
				inQuote = true
			}
			continue
		}
		if !inQuote && (c == ' ' || c == '\t') {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteByte(c)
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}
