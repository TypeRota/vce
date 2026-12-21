package game

import (
	"context"
	"time"
)

func (r *Res) promoterWork(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.IssueCard()
		}
	}
}
