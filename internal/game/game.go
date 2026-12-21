package game

import (
	"errors"
	"sync/atomic"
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
