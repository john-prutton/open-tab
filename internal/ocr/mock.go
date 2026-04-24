package ocr

import (
	"github.com/google/uuid"

	"go-test/internal/store"
)

func MockExtract(_ []byte) []*store.Item {
	seeds := []struct {
		name     string
		price    int
		quantity int
	}{
		{"Cheeseburger", 1299, 2},
		{"Truffle Fries", 699, 1},
		{"Caesar Salad", 1049, 1},
		{"IPA Pint", 800, 4},
		{"Chocolate Lava Cake", 899, 2},
	}
	items := make([]*store.Item, 0, len(seeds))
	for _, s := range seeds {
		items = append(items, &store.Item{
			ID:       uuid.NewString(),
			Name:     s.name,
			Price:    s.price,
			Quantity: s.quantity,
			Claims:   map[string]int{},
		})
	}
	return items
}
