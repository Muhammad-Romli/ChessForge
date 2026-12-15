package pieces

type Piece interface {
	SetUpPiece() // This gonna set all things needed
	Moves() []Coordinate
	IsKing() bool
	CanCastle() bool
}

type Coordinate struct {
	X int
	Y int
}

type Move struct {
	To          Coordinate
	IsCapturing bool
}

func setCoordinate(x, y int) Coordinate {
	return Coordinate{
		X: x,
		Y: y,
	}
}

type King struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
	HasMove  bool
}

type Queen struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
}

func (q Queen) IsKing() bool { return false }

func (q Queen) CanCastle() bool { return false }

type Knight struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
}

func (k Knight) SetUpPiece(position Coordinate, isWhite bool) {
	k.IsAlive = true
	k.IsWhite = isWhite
	k.Location = position
}

func (k Knight) Moves() []Coordinate {
	var coordinates []Coordinate
	knightCoordinate := k.Location

	return coordinates
}

func (k Knight) IsKing() bool { return false }

func (k Knight) CanCastle() bool { return false }
