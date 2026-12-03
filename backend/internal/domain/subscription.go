package domain

type Subscription struct {
	ID       int64
	Service  string
	Name     string
	Category string
	Amount   float64
	Months   int
	FirstDue string
	Started  string
}

type MonthlyTotals [12]float64
