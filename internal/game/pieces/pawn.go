package pieces

type Pawn struct {
	Color            Color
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
	if board.InBounds(newPosition(row, column+1)) { // I don't know if this necessary, because supposedly the pawn would promote at this point
		pawnMoves = append(pawnMoves, newPosition(row, column+1))
	}
	if !p.HasMove && board.InBounds(newPosition(row, column+2)) {
		pawnMoves = append(pawnMoves, newPosition(row, column+2))
	}
	p.KillMove(board, &pawnMoves, "right")
	p.KillMove(board, &pawnMoves, "left")
	p.enPassant(board, &pawnMoves, "right")
	p.enPassant(board, &pawnMoves, "left")
	return pawnMoves
}

func (p *Pawn) KillMove(board BoardView, pawnMoves *[]Position, side string) bool {
	enemyPos := Position{}
	if side == "right" {
		enemyPos = newPosition(p.Location.Row+1, p.Location.Column+1)
	}
	if side == "left" {
		enemyPos = newPosition(p.Location.Row-1, p.Location.Column+1)
	}
	_, validAttackingMove := board.PieceAt(enemyPos)
	if !validAttackingMove {
		return false
	}
	*pawnMoves = append(*pawnMoves, enemyPos)
	p.HasMove = true
	return true
}

func (p *Pawn) enPassant(board BoardView, pawnMoves *[]Position, side string) bool {
	enemyPos := Position{}
	if side == "right" {
		enemyPos = newPosition(p.Location.Row+1, p.Location.Column)
	}
	if side == "left" {
		enemyPos = newPosition(p.Location.Row-1, p.Location.Column)
	}
	piece, ok := board.PieceAt(enemyPos)
	if !ok {
		return false
	}
	enemyPawn, ok := piece.(*Pawn)
	if !ok {
		return false
	}
	if enemyPawn.RecentDoubleStep {
		enPassantPos := newPosition(enemyPos.Row, enemyPos.Column+1)
		*pawnMoves = append(*pawnMoves, enPassantPos)
	}
	return true
}

func (p *Pawn) Position() Position {
	return p.Location
}

func (p *Pawn) GetColor() Color {
	return p.Color
}
