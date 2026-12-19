package pieces

type Rook struct {
	IsWhite  bool
	Location Position
	IsAlive  bool
}

func NewRook(position Position, isWhite bool) *Rook {
	return &Rook{
		IsAlive:  true,
		IsWhite:  isWhite,
		Location: position,
	}
}

func (r *Rook) Moves() []Position {
	var RookMoves []Position
	straightMove := slideStraight(r.Location)
	RookMoves = append(RookMoves, straightMove...)
	return RookMoves
}

func (r *Rook) IsKing() bool { return false }

func (r *Rook) CanCastle() bool { return false }
