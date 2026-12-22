// Package delivery drains outstanding operations independently of browser traffic.
package delivery

import (
	"context"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"log"
	"time"
)

func Run(ctx context.Context, operator string, e rounds.Engine) {
	for ctx.Err() == nil {
		sent, err := e.Recover(ctx, operator)
		closed, other := e.Expire(ctx, operator)
		if err != nil || other != nil {
			log.Print("delivery poll failed")
		} else if sent || closed {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(300 * time.Millisecond):
		}
	}
}
