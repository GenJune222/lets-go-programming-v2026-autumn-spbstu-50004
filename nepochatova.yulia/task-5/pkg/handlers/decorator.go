package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	prefix          = "decorated: "
	noDecoratorWord = "no decorator"
)

var ErrCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorator: %w", ctx.Err())
		case val, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(val, noDecoratorWord) {
				return ErrCannotDecorate
			}
			if !strings.HasPrefix(val, prefix) {
				val = prefix + val
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("decorator: %w", ctx.Err())
			case output <- val:
			}
		}
	}
}
