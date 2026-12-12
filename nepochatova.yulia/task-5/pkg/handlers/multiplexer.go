package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerWord = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var wg sync.WaitGroup

	readChan := func(in chan string) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case val, ok := <-in:
				if !ok {
					return
				}
				if strings.Contains(val, noMultiplexerWord) {
					continue
				}
				select {
				case <-ctx.Done():
					return
				case output <- val:
				}
			}
		}
	}

	for _, ch := range inputs {
		wg.Add(1)
		go readChan(ch)
	}

	wg.Wait()
	return ctx.Err()
}
