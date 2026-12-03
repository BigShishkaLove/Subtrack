package catalog

type SearchQuery struct {
	Q string `form:"q" binding:"omitempty,max=240"`
}
