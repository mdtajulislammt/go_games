package game

type GameStore struct {
	Level    string
	MaxNum   int
	Attempts int
	Secret   int
	Win      bool
}

var Store GameStore
