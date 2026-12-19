package pieces

type Pawn struct {
	IsWhite  bool
	Location Position
	IsAlive  bool
}

func NewPawn(position Position, isWhite bool) *Pawn {
	return &Pawn{
		IsAlive:  true,
		IsWhite:  isWhite,
		Location: position,
	}
}

func (p *Pawn) Moves() []Position {
	var pawnMoves []Position
	pawnMoves = append(pawnMoves, setCoordinate(x, y+1))
	if  {

	}
	return pawnMoves
}

func 

func (p *Pawn) IsKing() bool { return false }

func (p *Pawn) CanCastle() bool { return false }
