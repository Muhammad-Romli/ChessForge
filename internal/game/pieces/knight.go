package pieces

type Knight struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
}

var knightOffsets = []Coordinate{
	{X: 1, Y: 2}, {X: 2, Y: 1},
	{X: 2, Y: -1}, {X: 1, Y: -2},
	{X: -1, Y: -2}, {X: -2, Y: -1},
	{X: -2, Y: 1}, {X: -1, Y: 2},
}

func (k *Knight) SetUpPiece(position Coordinate, isWhite bool) {
	k.IsAlive = true
	k.IsWhite = isWhite
	k.Location = position
}

func (k *Knight) Moves() []Coordinate {
	var knightMoves []Coordinate
	for _, move := range knightOffsets {
		newX := k.Location.X + move.X
		newY := k.Location.Y + move.Y
		newCoordinate := setCoordinate(newX, newY)
		knightMoves = append(knightMoves, newCoordinate)
	}
	return knightMoves
}

func (k *Knight) IsKing() bool { return false }

func (k *Knight) CanCastle() bool { return false }
