// Package pagination provides cursor and offset-based pagination utilities.
package pagination

// DefaultLimit is the default number of items per page when none is specified.
const DefaultLimit = 20

// MaxLimit is the maximum number of items per page.
const MaxLimit = 100

// Params holds pagination parameters extracted from a request.
type Params struct {
	Limit  int
	Offset int
}

// Response wraps paginated list results with metadata.
type Response[T any] struct {
	Data    []T  `json:"data"`
	Total   int  `json:"total"`
	HasMore bool `json:"has_more"`
}

// Normalize ensures pagination parameters are within valid bounds.
func (p *Params) Normalize() {
	if p.Limit <= 0 {
		p.Limit = DefaultLimit
	}
	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
}
