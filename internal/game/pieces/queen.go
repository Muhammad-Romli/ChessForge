package pieces

type Queen struct {
	IsWhite  bool
	Location Position
	IsAlive  bool
}

func NewQueen(position Position, isWhite bool) *Queen {
	return &Queen{
		IsAlive:  true,
		IsWhite:  isWhite,
		Location: position,
	}
}

func (q *Queen) Moves() []Position {
	var queenMoves []Position
	straightMove := slideStraight(q.Location)
	diagonalMove := slideDiagonal(q.Location)
	queenMoves = append(queenMoves, straightMove...)
	queenMoves = append(queenMoves, diagonalMove...)
	return queenMoves
}

func (q *Queen) IsKing() bool { return false }

func (q *Queen) CanCastle() bool { return false }
