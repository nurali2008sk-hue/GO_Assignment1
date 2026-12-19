# Assignment 1 – Library Loans in Go

**Student:** Serikkali Nurali 
**Group:** SE-2517
**Repository:** https://github.com/nurali2008sk-hue/GO_Assignment1.git

## Project Description

This is a simple library management program written in Go. It allows users to add, find, borrow and return books.

The project contains two packages:

- `catalog` – stores books and implements library operations.
- `main` – demonstrates the operations and prints the results.

## How to Run

Go 1.26 or later is required.

Run the program:

`go run .`

Run the tests:

`go test -v ./...`

## Slice and Map

A slice is used to store books in insertion order. A map connects each book ID to its position in the slice and allows fast lookup.

The second value returned by a map lookup indicates whether the key exists. This is important because position 0 is a valid position.

The Books method returns a copy of the slice to protect the original data.

## Defer

The program uses two deferred calls: printing CLOSED and calling printSummary.

Deferred calls execute in reverse order. The arguments are evaluated when defer is registered, but the functions execute when main finishes.

A pointer to the catalog is passed to printSummary, so it reads the final state of the catalog.

## Additional Checks

### Check 1: Double Return

- Initial state: Book 42 (Dune) has already been returned. LoanDays = 0.
- Request: Return(42).
- Expected result: AVAILABLE, LoanDays = 0.
- Actual result: AVAILABLE, LoanDays = 0.
- Status: PASS.

### Check 2: Invalid Period on an Active Loan

- Initial state: Book 7 (Solaris) is borrowed for 14 days.
- Request: Borrow(7, 31).
- Expected result: INVALID_DAYS, LoanDays = 14.
- Actual result: INVALID_DAYS, LoanDays = 14.
- Status: PASS.

## Test Results

All five starter tests and two additional tests passed. The program output matches expected.txt.

## Sources and AI Assistance

- Assignment 1 instructions and provided starter project.
- ChatGPT was used to help write the implementation, understand Go concepts, debug errors and prepare additional tests.

I verified the implementation by running the tests and comparing the program output with expected.txt.