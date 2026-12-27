package kernel

// Page is a normalized page request. PageSize is clamped so a client can
// never force an unbounded scan.
type Page struct {
	Number int
	Size   int
}

func NewPage(number, size int) Page {
	if number < 1 {
		number = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	return Page{Number: number, Size: size}
}

func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// PageResult wraps a list query outcome for the transport layer.
type PageResult[T any] struct {
	Items []T
	Total int
	Page  Page
}
