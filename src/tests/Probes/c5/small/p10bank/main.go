package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"text/tabwriter"
	"time"
)

type Money int64

const (
	Cent   Money = 1
	Dollar       = 100 * Cent
	Rate         = 4.5 / 100
	Fee          = Dollar * 5 / 2
	Grace        = 36 * time.Hour / 2
)

func (m Money) String() string {
	sign := ""
	if m < 0 {
		sign, m = "-", -m
	}
	return fmt.Sprintf("%s$%s.%02d", sign, commas(int64(m/Dollar)), m%Dollar)
}
func commas(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

type Account interface {
	Deposit(Money) error
	Withdraw(Money) error
	Balance() Money
	fmt.Stringer
}
type account struct {
	id    string
	bal   Money
	log   []txn
	limit struct {
		daily Money
		used  map[time.Weekday]Money
	}
}
type txn struct {
	amt  Money
	at   time.Time
	memo string
}
type Checking struct {
	account
	overdraft Money
}
type Savings struct {
	*account
	rate float64
}

var (
	ErrNegative = errors.New("negative amount")
	ErrLimit    = errors.New("limit")
)

type InsufficientErr struct {
	Need, Have Money
	Err        error
}

func (e *InsufficientErr) Error() string { return fmt.Sprint("need ", e.Need, " have ", e.Have) }
func (e *InsufficientErr) Unwrap() error { return e.Err }

var clock = func() func() time.Time {
	t := time.Date(2024, 1, 31, 9, 0, 0, 0, time.UTC)
	return func() time.Time { t = t.Add(Grace); return t }
}()

func (a *account) Deposit(m Money) error {
	if m < 0 {
		return ErrNegative
	}
	a.bal += m
	a.log = append(a.log, txn{amt: m, at: clock()})
	return nil
}
func (a *account) Withdraw(m Money) error {
	now := clock()
	if a.limit.used == nil {
		a.limit.used = map[time.Weekday]Money{}
	}
	if a.limit.used[now.Weekday()]+m > a.limit.daily && a.limit.daily > 0 {
		return fmt.Errorf("%s: %w %v", a.id, ErrLimit, a.limit.daily)
	}
	if a.bal < m {
		return &InsufficientErr{m, a.bal, io.ErrShortBuffer}
	}
	a.limit.used[now.Weekday()] += m
	a.bal -= m
	a.log = append(a.log, txn{-m, now, "w"})
	return nil
}
func (a *account) Balance() Money { return a.bal }
func (a *account) String() string { return a.id + " " + a.bal.String() }
func (c *Checking) Withdraw(m Money) error {
	c.bal += c.overdraft
	defer func() { c.bal -= c.overdraft }()
	return c.account.Withdraw(m)
}
func (s Savings) Accrue(days int) Money {
	i := Money(math.Round(float64(s.bal) * s.rate * float64(days) / 365))
	s.bal += i
	s.log[len(s.log)-1].memo += fmt.Sprintf("+%v", i)
	return i
}
func transfer(from, to Account, m Money) (err error) {
	if err = from.Withdraw(m); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, from.Deposit(m))
		}
	}()
	return to.Deposit(m)
}
func loan(principal Money, annual float64, months int) (pay Money, total Money) {
	r := annual / 12
	p := float64(principal) * r / (1 - math.Pow(1+r, -float64(months)))
	pay = Money(math.Ceil(p))
	return pay, pay * Money(months)
}

func main() {
	c := &Checking{account: account{id: "chk", bal: 150 * Dollar}, overdraft: 50 * Dollar}
	s := Savings{&account{id: "sav"}, Rate}
	c.limit.daily = 500 * Dollar
	accts := []Account{c, s, &s}
	fmt.Println(transfer(c, s, 180*Dollar), c, s)
	for _, m := range []Money{100 * Dollar, 450 * Dollar, -5} {
		err := transfer(accts[0], accts[1], m)
		var ie *InsufficientErr
		fmt.Println(m, err, errors.Is(err, ErrLimit), errors.As(err, &ie), errors.Is(err, io.ErrShortBuffer), errors.Is(err, ErrNegative))
		if ie != nil {
			fmt.Println("short by", ie.Need-ie.Have)
		}
	}
	fmt.Println(s.Accrue(30), s.Accrue(365), s.Balance(), Fee, Grace, Rate, -Fee*3, 12345678*Cent)
	fmt.Printf("%v %d %s %8v|%-8s|%T\n", s.bal, s.bal, s.bal, Cent, Dollar, Fee)
	fmt.Println(len(c.log), s.log[0].memo, s.log[0].at.Format(time.Stamp), c.limit.used)
	for _, l := range c.log {
		fmt.Printf("%+v\n", l)
	}
	pay, total := loan(200_000*Dollar, 0.065, 360)
	fmt.Println(pay, total, total-200_000*Dollar)
	tw := tabwriter.NewWriter(os.Stdout, 4, 0, 1, '.', 0)
	bal := 1000 * Dollar
	for m := time.January; m <= time.March; m++ {
		int_ := Money(float64(bal) * Rate / 12)
		bal += int_
		fmt.Fprintf(tw, "%v\t%v\t%v\t\n", m, int_, bal)
	}
	tw.Flush()
	split := func(m Money, n int) (out []Money) {
		for i := range n {
			s := m / Money(n)
			if i < int(m%Money(n)) {
				s++
			}
			out = append(out, s)
		}
		return
	}
	fmt.Println(split(Dollar, 3), split(-7, 2))
	due := time.Date(2024, time.January, 31, 0, 0, 0, 0, time.UTC)
	for i := range 3 {
		fmt.Print(due.AddDate(0, i, 0).Format("Jan 2 2006"), "; ")
	}
	days := int(time.Date(2024, 12, 25, 0, 0, 0, 0, time.UTC).Sub(due).Hours() / 24)
	fmt.Println(days, days/7, days%7, time.Duration(days)*24*time.Hour)
	fmt.Println(strings.Repeat("-", int(Fee/Dollar)*4), 0.1*float64(Dollar), Money(0.29*100), math.Round(1.005*100)/100)
}
