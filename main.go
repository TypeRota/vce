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

func printMain(r *Res) {
	for {
		fmt.Printf("VCE\n")
		fmt.Printf("USDT: %d; Promoter: %d\n", r.USDT.Load(), r.Employees.Promoter.Load())
		fmt.Println("[c]: Issue a card")
		fmt.Println("[b]: Hire a Promoter")
		fmt.Println("[q]: Exit")

		time.Sleep(time.Second)
	}
}

func run(r *Res) {
	go printMain(r)

	go r.promoterWork(context.Background())

	inp := bufio.NewScanner(os.Stdin)

	for inp.Scan() {
		switch inp.Text() {
		case "c":
			r.IssueCard()
		case "b":
			err := r.HireEmployee()
			if err != nil {
				log.Println(err)
			}
		case "q":
			return
		}
	}

}

func main() {
	r := Res{}

	run(&r)
}
