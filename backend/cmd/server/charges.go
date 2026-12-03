package main

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

// Historical scheduled charges survive tariff changes and subscription removal.
func charges(c *gin.Context) {
	year, err := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(time.Now().UTC().Year())))
	if err != nil || year < 1900 || year > 2200 {
		fail(c, 400, "Некорректный год")
		return
	}
	tx, err := db.BeginTx(c, nil)
	if err != nil {
		internal(c, err)
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c, "SELECT record_charges(s) FROM subscriptions s WHERE user_id=$1", uid(c)); err != nil {
		internal(c, err)
		return
	}
	rows, err := tx.QueryContext(c, `WITH future AS (
 SELECT (s.first_due + make_interval(months => n*s.months))::date AS due,s.amount FROM subscriptions s,
 LATERAL generate_series(greatest(0,(($2-extract(year from s.first_due)::int)*12-extract(month from s.first_due)::int)/s.months),greatest(0,(($2-extract(year from s.first_due)::int)*12+12)/s.months)) n
 WHERE s.user_id=$1
 ), year_charges AS (
 SELECT due,amount FROM charges WHERE user_id=$1 UNION ALL SELECT due,amount FROM future WHERE due>current_date
 ) SELECT extract(month from due)::int,sum(amount)::float8 FROM year_charges WHERE due>=make_date($2,1,1) AND due<make_date($2+1,1,1) GROUP BY 1`, uid(c), year)
	if err != nil {
		internal(c, err)
		return
	}
	var totals [12]float64
	for rows.Next() {
		var month int
		var sum float64
		if err = rows.Scan(&month, &sum); err != nil {
			rows.Close()
			internal(c, err)
			return
		}
		totals[month-1] = sum
	}
	err = rows.Err()
	rows.Close()
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(200, totals)
}
