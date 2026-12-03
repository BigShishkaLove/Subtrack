package charge

type MonthlyQuery struct {
	Year *int `form:"year" binding:"omitempty,min=1900,max=2200"`
}
