package track

type Track struct {
	Title   string
	Seconds int
}

func (t Track) Minutes() int {
	return t.Seconds / 60
}

func (t Track) IsLong() bool {
	return t.Seconds > 300
}
