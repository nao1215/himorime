package main

import (
	"fmt"
	"os"
)

// publishMetrics copies a producer fixture, optionally switching to a second
// fixture after the first run. Refusing stale output verifies runner deletion.
func publishMetrics(args []string) error {
	if err := need(args, 2, "metrics INPUT OUTPUT [STATE NEXT_INPUT]"); err != nil {
		return err
	}
	if _, err := os.Lstat(args[1]); err == nil {
		return fmt.Errorf("stale metrics file: %s", args[1])
	} else if !os.IsNotExist(err) {
		return err
	}
	input := args[0]
	if len(args) == 4 {
		if _, err := os.Stat(args[2]); err == nil {
			input = args[3]
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.WriteFile(args[2], []byte("used"), 0o600); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], data, 0o600)
}
