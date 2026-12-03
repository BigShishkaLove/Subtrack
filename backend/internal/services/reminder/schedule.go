package reminder

import "time"

// nextDate возвращает ближайшую дату списания не раньше today. Платёж привязан
// к дню anchor; в коротком месяце он переносится на последний день месяца.
func nextDate(anchor, today time.Time, months int) time.Time {
	if !anchor.Before(today) {
		return anchor
	}
	delta := (today.Year()-anchor.Year())*12 + int(today.Month()-anchor.Month())
	at := func(n int) time.Time {
		first := time.Date(anchor.Year(), anchor.Month()+time.Month(n*months), 1, 0, 0, 0, 0, time.UTC)
		last := first.AddDate(0, 1, -1).Day()
		return first.AddDate(0, 0, min(anchor.Day(), last)-1)
	}
	n := delta / months
	d := at(n)
	if d.Before(today) {
		return at(n + 1)
	}
	return d
}
