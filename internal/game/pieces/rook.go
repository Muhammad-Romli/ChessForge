package pieces

type Rook struct {
	color    Color
	Location Position
	IsAlive  bool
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

func (r *Rook) Position() Position {
	return r.Location
}

func (r *Rook) Color() Color {
	return r.color
}
