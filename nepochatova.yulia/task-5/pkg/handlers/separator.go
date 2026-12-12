package handlers

import (
	"context"
	"fmt"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	curr := 0
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator: %w", ctx.Err())
		case val, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator: %w", ctx.Err())
			case outputs[curr] <- val:
				curr = (curr + 1) % len(outputs)
			}
		}
	}
}
