package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	book, exists := f.Lookup(id)

	if !exists {
		return fmt.Sprintf("%d MISSING", id)

	}

	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}

	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available := 0
	OnLoan := 0

	for _, book := range books {
		if book.LoanDays == 0 {
			available++
		} else {
			OnLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", len(books), available, OnLoan)
}

func main() {
	var c catalog.Catalog

	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	fmt.Println("ADD", 42, c.Add(42, "Dune"))
	fmt.Println("ADD", 7, c.Add(7, "Solaris"))
	fmt.Println("ADD", 42, c.Add(42, "Other"))
	fmt.Println("ADD", 0, c.Add(0, "Dune"))

	requests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}

	for _, request := range requests {
		fmt.Println("BORROW", request.id, request.days,
			c.Borrow(request.id, request.days))
	}

	fmt.Println("RETURN", 42, c.Return(42))

	for _, book := range c.Books() {
		fmt.Println(describe(&c, book.ID))
	}

	fmt.Println(describe(&c, 99))
}
