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
		pawnMoves = append(pawnMoves, newPosition(row, column+1))
	}
	attackingMove1 := newPosition(row+1, column+1)
	attackingMove2 := newPosition(row-1, column+1)
	_, validAttackingMove1 := board.PieceAt(attackingMove1)
	_, validAttackingMove2 := board.PieceAt(attackingMove2)
	if validAttackingMove1 { // We don't need InBounds check because the condition is that there need to be piece there
		pawnMoves = append(pawnMoves, attackingMove1)
	}
	if validAttackingMove2 {
		pawnMoves = append(pawnMoves, attackingMove2)
	}

	return pawnMoves
}

func (p *Pawn) enPassant(board BoardView, selfPosition Position) bool {
	if board.PieceAt(newPosition(selfPosition.Row))
}

func (p *Pawn) IsKing() bool { return false }

func (p *Pawn) CanCastle() bool { return false }
