# 02 Syntax bootcamp

Each function below is written in Python. Write it in Go in `bootcamp.go`,
**from memory**: no copying from earlier exercises. The signatures are fixed
by the tests; only replace the `panic("TODO")` bodies.

```python
def count_words(words):          # {"a": 2, "b": 1} for ["a", "b", "a"]
    counts = {}
    for w in words:
        counts[w] = counts.get(w, 0) + 1
    return counts

def evens(nums):                 # [2, 4] for [1, 2, 3, 4]
    return [n for n in nums if n % 2 == 0]

def min_max(nums):               # (1, 9) for [3, 1, 9]; nums is never empty
    return min(nums), max(nums)

def reverse(s):                  # "olleh" for "hello" (ASCII is fine)
    return s[::-1]

def first_long(words, n):        # first word longer than n, or an error
    for w in words:
        if len(w) > n:
            return w
    raise ValueError("no long word")
```

Run `go test ./...` in this folder. Start with whichever one you like.
