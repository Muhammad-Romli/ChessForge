package pieces

type Rook struct {
	color    Color
	Location Position
	IsAlive  bool
	Common   CommonPiece
}

func NewRook(position Position, color Color) *Rook {
	return &Rook{
		IsAlive:  true,
		color:    color,
		Location: position,
	}
}

func (r *Rook) PossibleMoves(board BoardView) []Position {
	return slideStraight(r, board)
}
