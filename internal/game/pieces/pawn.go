package pieces

type Pawn struct {
	IsWhite          bool
	Location         Position
	IsAlive          bool
	HasMove          bool
	RecentDoubleStep bool
}

func NewPawn(position Position, isWhite bool) *Pawn {
	return &Pawn{
		IsAlive:          true,
		IsWhite:          isWhite,
		Location:         position,
		HasMove:          false,
		RecentDoubleStep: false,
	}
}

func (p *Pawn) Moves(board BoardView) []Position {
	var pawnMoves []Position
	row := p.Location.Row
	column := p.Location.Column
	if board.InBounds(newCoordinate(row, column+1)) {
		pawnMoves = append(pawnMoves, setCoordinate(row, column+1))
	}
	_, validAttackingMove1 := board.PieceAt(setCoordinate(row+1, column+1))
	_, validAttackingMove2 := board.PieceAt(setCoordinate(row-1, column+1))
	if validAttackingMove1 &&  {
		pawnMoves = append(pawnMoves, setCoordinate(row+1, column+1))
	}
	if validAttackingMove2 {
		pawnMoves = append(pawnMoves, setCoordinate(row+1, column+1))
	}

	return pawnMoves
}

func (p *Pawn) enPassant() bool {

}

func (p *Pawn) IsKing() bool { return false }

func (p *Pawn) CanCastle() bool { return false }
