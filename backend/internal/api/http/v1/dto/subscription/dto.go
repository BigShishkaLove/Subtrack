package subscription

import "subtrack/internal/domain"

type Subscription struct {
	ID       int64   `json:"id"`
	Service  string  `json:"service"`
	Name     string  `json:"name" binding:"required"`
	Category string  `json:"category" binding:"required"`
	Amount   float64 `json:"amount" binding:"required,min=0.01,max=1000000000"`
	Months   int     `json:"months" binding:"required,min=1,max=120"`
	FirstDue string  `json:"firstDue" binding:"required,date_only"`
	Started  string  `json:"started" binding:"required,date_only"`
}

func (s Subscription) ToDomain() domain.Subscription {
	return domain.Subscription{
		ID: s.ID, Service: s.Service, Name: s.Name, Category: s.Category,
		Amount: s.Amount, Months: s.Months, FirstDue: s.FirstDue, Started: s.Started,
	}
}

func NewSubscription(s domain.Subscription) Subscription {
	return Subscription{
		ID: s.ID, Service: s.Service, Name: s.Name, Category: s.Category,
		Amount: s.Amount, Months: s.Months, FirstDue: s.FirstDue, Started: s.Started,
	}
}

func NewSubscriptions(list []domain.Subscription) []Subscription {
	out := make([]Subscription, 0, len(list))
	for _, s := range list {
		out = append(out, NewSubscription(s))
	}
	return out
}
