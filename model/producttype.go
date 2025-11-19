package model

var (
	productTypes = map[int]struct{ Name string }{1: {Name: "Hotel"}, 2: {Name: "Transfer"}, 3: {Name: "Attraction"}, 4: {Name: "CarRental"}, 5: {Name: "Multi-day Tour"}}
)

func GetProductName(id int) string {

	return productTypes[id].Name
}
