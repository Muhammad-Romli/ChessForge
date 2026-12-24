package pieces

type Queen struct {
	color          Color
	Location Position
	IsAlive  bool
}

func NewQueen(position Position, color Color) *Queen {
	return &Queen{
		IsAlive:  true,
		color: color,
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

func (q *Queen) Position() Position {
	return q.Location
}

func (q *Queen) getColor