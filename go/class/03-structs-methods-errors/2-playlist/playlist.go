package playlist

import "errors"

type Playlist struct {
	Titles []string
}

func (p *Playlist) Add(title string) {
	p.Titles = append(p.Titles, title)
}

func (p *Playlist) Count() int {
	return len(p.Titles)
}

func (p *Playlist) RemoveLast() (string, error) {
	if p.Count() < 1 {
		return "", errors.New("playlist is empty")
	}
	lastElement := p.Titles[len(p.Titles)-1]
	p.Titles = p.Titles[:len(p.Titles)-1]
	return lastElement, nil
}
