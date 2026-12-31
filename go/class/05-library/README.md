# 05 Library

Practises slices and maps. Write the five functions in `library.go`.
The tests fix the signatures, so only replace the `panic("TODO")` bodies.

The data looks like this:

```
titles (slice, oldest first):    "Dune"   "Emma"   "Ulysses"
                                  index 0  index 1  index 2

loans (map, book -> borrower):   "Dune" -> "Ana"
                                 "Emma" -> "Ben"
```

A book that is not in `loans` is on the shelf. An empty borrower name (`""`)
means nobody wrote the name down: the book is still lent out.

1. `Recent`: the last n titles. All of them if there are fewer than n.
2. `Lend`: record a loan, or return an error if the book is already lent out.
3. `GiveBack`: remove a loan, or return an error if the book is not lent out.
4. `LoansPerPerson`: how many books each borrower has.
5. `Without`: the titles without the one at index i. The caller's slice must
   stay as it was.

Run `go test ./...` in this folder, or one function at a time with
`go test -run Recent`.
