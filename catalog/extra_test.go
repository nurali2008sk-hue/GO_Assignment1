package catalog_test

import (
	"example.com/assignment1/catalog"
	"testing"
)

func TestDoubleReturn(t *testing.T) {
	var c catalog.Catalog

	c.Add(42, "Dune")
	c.Borrow(42, 14)
	c.Return(42)

	result := c.Return(42)
	book, _ := c.Lookup(42)

	if result != "AVAILABLE" || book.LoanDays != 0 {
		t.Fatal("Double return failed")
	}

	t.Log(result, book)
}

func TestInvalidPeriodOnLoan(t *testing.T) {
	var c catalog.Catalog

	c.Add(7, "Solaris")
	c.Borrow(7, 14)

	result := c.Borrow(7, 31)
	book, _ := c.Lookup(7)

	if result != "INVALID_DAYS" || book.LoanDays != 14 {
		t.Fatal("Invalid loan period check failed")
	}

	t.Log(result, book)
}
