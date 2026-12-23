package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	prefixText      = "decorated: "
	forbiddenSubstr = "no decorator"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(msg, forbiddenSubstr) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(msg, prefixText) {
				msg = prefixText + msg
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- msg:
			}
		}
	}
}
