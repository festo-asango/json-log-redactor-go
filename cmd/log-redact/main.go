package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var sensitive = map[string]bool{"password": true, "passwd": true, "token": true, "access_token": true, "authorization": true, "email": true, "secret": true}

func redact(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, value := range x {
			key := strings.ToLower(strings.ReplaceAll(k, "-", "_"))
			if sensitive[key] {
				out[k] = "[REDACTED]"
			} else {
				out[k] = redact(value)
			}
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, value := range x {
			out[i] = redact(value)
		}
		return out
	default:
		return v
	}
}

func redactLine(line []byte) ([]byte, error) {
	var value any
	if err := json.Unmarshal(line, &value); err != nil {
		return nil, err
	}
	return json.Marshal(redact(value))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()
	for scanner.Scan() {
		clean, err := redactLine(scanner.Bytes())
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid JSON log record: %v\n", err)
			os.Exit(2)
		}
		fmt.Fprintln(writer, string(clean))
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
