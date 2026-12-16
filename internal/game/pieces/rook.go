package pieces

type Rook struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
}

func (q *Rook) SetUpPiece(position Coordinate, isWhite bool) {
	q.IsAlive = true
	q.IsWhite = isWhite
	q.Location = position
}

func (q *Rook) Moves() []Coordinate {
	var RookMoves []Coordinate
	straightMove := slideStraight(q.Location)
	RookMoves = append(RookMoves, straightMove...)
	return RookMoves
}

func (q *Rook) IsKing() bool { return false }

func (q *Rook) CanCastle() bool { return false }
