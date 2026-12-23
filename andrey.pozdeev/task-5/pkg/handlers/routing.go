package handlers

import (
	"context"
	"strings"
	"sync"
)

const (
	skipMultiplexSubstr = "no multiplexer"
	initialIndex        = 0
)

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return nil
	}

	nextIdx := initialIndex

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-input:
			if !ok {
				return nil
			}

			outCh := outputs[nextIdx%len(outputs)]
			nextIdx++

			select {
			case <-ctx.Done():
				return nil
			case outCh <- msg:
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var waitGroup sync.WaitGroup

	for _, inCh := range inputs {
		waitGroup.Add(1)

		go func(src chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case msg, ok := <-src:
					if !ok {
						return
					}

					if strings.Contains(msg, skipMultiplexSubstr) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- msg:
					}
				}
			}
		}(inCh)
	}

	waitGroup.Wait()

	return nil
}
