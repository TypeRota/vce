package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync/atomic"
	"time"
)

type Employee struct {
	Promoter atomic.Int64
}

type Res struct {
	USDT atomic.Int64

	Employees Employee
}

func (r *Res) IssueCard() {
	r.USDT.Add(1)
}

func (r *Res) HireEmployee() error {
	if r.USDT.Load() < 15 {
		return errors.New("USDT: Not Enough")
	}

	r.USDT.Add(-15)

	r.Employees.Promoter.Add(1)

	return nil
}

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

func run(r *Res) {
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

func main() {
	r := Res{}

	run(&r)
}
