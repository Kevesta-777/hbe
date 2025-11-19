package main

import "fmt"

func main() {

	{
		product, productPrice := example1_cheapest_hotel(1)
		fmt.Println(product, productPrice)
	}

	{
		product, productPrice := example2_find_hotel_price("Club Sydney Hotel", 1)
		fmt.Println(product, productPrice)
	}
}

type Product struct {
	ProductId   int
	ProductName string
}

type ProductPrice struct {
	ProductId int
	MarketId  int

	Price float32
}

var products = []*Product{
	{1, "Club Sydney Hotel"},
	{2, "New York Hotel Wydham"},
	{3, "Singapore Wydham Hotel "}}

var productPrices = []*ProductPrice{
	{1, 1, 223.40},
	{1, 2, 123.40},
	{2, 1, 423.40},
	{2, 3, 423.40},
	{1, 3, 344.40},
	{3, 2, 467.40},
	{3, 1, 445.40},
	{3, 1, 455.40},
}

func example1_cheapest_hotel(marketId int) (*Product, *ProductPrice) {

	var cheapestProductPrice *ProductPrice

	for i := range productPrices {

		productPrice := productPrices[i]

		if productPrice.MarketId == marketId {

			if cheapestProductPrice == nil || cheapestProductPrice.Price > productPrice.Price {
				cheapestProductPrice = productPrice
			}
		}
	}

	if cheapestProductPrice == nil {
		return nil, nil
	}

	for _, product := range products {

		if product.ProductId == cheapestProductPrice.ProductId {

			return product, cheapestProductPrice
		}
	}

	return nil, nil
}

func example2_find_hotel_price(productName string, marketId int) (*Product, *ProductPrice) {

	var product *Product

	for i := range products {

		if products[i].ProductName == productName {
			product = products[i]
		}
	}

	if product == nil {
		return nil, nil
	}

	var cheapestProductPrice *ProductPrice

	for i := range productPrices {

		productPrice := productPrices[i]

		if productPrice.ProductId == product.ProductId && productPrice.MarketId == marketId {

			if cheapestProductPrice == nil || cheapestProductPrice.Price > productPrice.Price {
				cheapestProductPrice = productPrice
			}
		}
	}

	return product, cheapestProductPrice
}
