package adapter

const (
	Indices = "indices"
	Count   = "count"
)

type IndicesResult struct {
	Indices    []int
	TotalCount int
}
