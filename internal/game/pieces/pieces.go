package pieces

type Piece interface {
	SetUpPieces() // This gonna set all things needed
	Coordinate()
	Moves() []Coordinate
	IsKing() bool
	CanCastle() bool
	IsAlive() bool
}

type Coordinate struct {
	X int
	Y int
}

func setCoordinate(x, y int) Coordinate {
	return Coordinate{
		X: x,
		Y: y,
	}
}

type Knight struct {
	IsWhite       bool
	IsRightKnight bool
	Moves
}

func (k Knight) Moves() []Coordinate {
	var coordinates []Coordinate
	coordinates = append(coordinates, setCoordinate())
	return coordinates
}
