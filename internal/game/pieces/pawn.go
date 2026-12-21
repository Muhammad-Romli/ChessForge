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
	if board.InBounds(newCoordinate(row, column+1)) { // I don't know if this necessary, because supposedly the pawn would promote at this point
		pawnMoves = append(pawnMoves, newPosition(row, column+1))
	}

	return pawnMoves
}

func (p *Pawn) enPassant(board BoardView, selfPosition Position, pawnMoves []Position, side string) bool {
	enemyPos := Position{}
	if side == "right" {
		enemyPos = newPosition(selfPosition.Row+1, selfPosition.Column)
	}
	if side == "left" {
		enemyPos = newPosition(selfPosition.Row-1, selfPosition.Column)
	}
	_, validAttackingMove := board.PieceAt(enemyPos)
	if validAttackingMove {
		pawnMoves = append(pawnMoves, validAttackingMove)
	}
	p.HasMove = true
}

func (p *Pawn) enPassant(board BoardView, selfPosition Position, pawnMoves []Position, side string) bool {
	enemyPos := Position{}
	if side == "right" {
		enemyPos = newPosition(selfPosition.Row+1, selfPosition.Column)
	}
	if side == "left" {
		enemyPos = newPosition(selfPosition.Row-1, selfPosition.Column)
	}
	piece, ok := board.PieceAt(enemyPos)
	if !ok { return false }
	pawn, ok := piece.(Pawn)
	if !ok { return false }
	if pawn.RecentDoubleStep {
		if side == "right" {
			pawnMoves = append(pawnMoves+1, selfPosition.Column+1)
		}
		if side == "left" {
			pawnMoves = append(pawnMoves-1, selfPosition.Column+1)
		}
		
		
	}
	return true
}

func ()

func (p *Pawn) IsKing() bool { return false }

func (p *Pawn) CanCastle() bool { return false }
