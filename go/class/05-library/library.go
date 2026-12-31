package library

import (
	"errors"
	"slices"
)

// Recent returns the last n titles, or all of them if there are fewer than n.
func Recent(titles []string, n int) []string {
	if len(titles) < n {
		return titles
	}
	start := len(titles) - n
	return titles[start:]
}

// Lend records that person has borrowed book.
// It returns an error if the book is already lent out.
func Lend(loans map[string]string, book, person string) error {
	if _, ok := loans[book]; ok { // Book is already taken
		return errors.New("this book is already rented out")
	}
	loans[book] = person
	return nil
}

// GiveBack removes the loan of book.
// It returns an error if the book is not lent out.
func GiveBack(loans map[string]string, book string) error {
	if _, ok := loans[book]; !ok {
		return errors.New("this book can not be given back")
	}
	delete(loans, book)
	return nil
}

// LoansPerPerson returns how many books each borrower has.
func LoansPerPerson(loans map[string]string) map[string]int {
	borrowers := make(map[string]int)
	for _, v := range loans {
		borrowers[v]++
	}
	return borrowers
}

// Without returns titles without the one at index i.
// The titles slice itself is not changed. i is always a valid index.
func Without(titles []string, i int) []string {
	return slices.Concat(titles[:i], titles[i+1:])
}
