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

func (q *Rook) Moves() []Position {
	var RookMoves []Position
	straightMove := slideStraight(q.Location)
	RookMoves = append(RookMoves, straightMove...)
	return RookMoves
}

func (q *Rook) IsKing() bool { return false }

func (q *Rook) CanCastle() bool { return false }
