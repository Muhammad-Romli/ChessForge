package pieces

type Queen struct {
	IsAlive bool
	CommonPiece
}

func NewQueen(position Position, color Color) *Queen {
	return &Queen{
		IsAlive: true,
		CommonPiece: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (q *Queen) PossibleMoves(board BoardView) []Position {
	var queenMoves []Position
	straightMove := slideStraight(q, board)
	diagonalMove := slideDiagonal(q, board)
	queenMoves = append(queenMoves, straightMove...)
	queenMoves = append(queenMoves, diagonalMove...)
	return queenMoves
}
