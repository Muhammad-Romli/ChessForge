package pieces

type Queen struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
}

func (q *Queen) SetUpPiece(position Coordinate, isWhite bool) {
	q.IsAlive = true
	q.IsWhite = isWhite
	q.Location = position
}

func (q *Queen) Moves() []Coordinate {
	var queenMoves []Coordinate
	straightMove := slideStraight(q.Location)
	diagonalMove := slideDiagonal(q.Location)
	queenMoves = append(queenMoves, straightMove...)
	queenMoves = append(queenMoves, diagonalMove...)
	return queenMoves
}

func (q *Queen) IsKing() bool { return false }

func (q *Queen) CanCastle() bool { return false }
