package game

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func printMain(ctx context.Context, r *Res) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Printf("VCE\n")
			fmt.Printf("USDT: %d; Promoter: %d\n", r.USDT.Load(), r.Employees.Promoter.Load())
			fmt.Println("[c]: Issue a card")
			fmt.Println("[b]: Hire a Promoter")
			fmt.Println("[q]: Exit")
		}
	}
}

func Run(r *Res) {
	ctx, cancel := context.WithCancel(context.Background())
	go printMain(ctx, r)

	inp := bufio.NewScanner(os.Stdin)

	for inp.Scan() {
		switch inp.Text() {
		case "c":
			r.IssueCard()
		case "b":
			if err := r.HireEmployee(); err != nil {
				log.Println(err)
			} else {
				go r.promoterWork(ctx)
			}
		case "q":
			cancel()
			return
		}
	}
	cancel()
}
