# 03 Structs, methods, errors

Three small Python classes. Write each one in Go, **from memory**: the type,
the methods and their signatures. The files start empty, so the tests do not
compile until every name in that part exists. Do the parts in order.

For every method, decide: does it need to change the original value?

## 1. `1-track/track.go`

```python
class Track:
    title: str
    seconds: int

    def minutes(self) -> int:        # 125 seconds -> 2
        return self.seconds // 60

    def is_long(self) -> bool:       # longer than 300 seconds
        return self.seconds > 300
```

Go names: `Track`, `Title`, `Seconds`, `Minutes`, `IsLong`.

## 2. `2-playlist/playlist.go`

```python
class Playlist:
    def __init__(self):
        self.titles = []

    def add(self, title: str) -> None:
        self.titles.append(title)

    def count(self) -> int:
        return len(self.titles)

    def remove_last(self) -> str:    # removes and returns the last title
        if not self.titles:
            raise ValueError("playlist is empty")
        return self.titles.pop()
```

Go names: `Playlist`, `Add`, `Count`, `RemoveLast`. The field is up to you.
No constructor: `var p Playlist` must work.

## 3. `3-tank/tank.go`

```python
class Tank:
    def __init__(self, capacity: int):
        if capacity <= 0:
            raise ValueError("capacity must be positive")
        self.capacity = capacity
        self.level = 0

    def fill(self, amount: int) -> None:   # if it does not fit, nothing changes
        if self.level + amount > self.capacity:
            raise ValueError("tank would overflow")
        self.level += amount

    def current(self) -> int:
        return self.level
```

Go names: `Tank`, `NewTank`, `Fill`, `Current`. `NewTank` returns a pointer
to a `Tank` and an error.

## Tests

`go test ./...` runs all parts, `go test ./1-track` only the first.
