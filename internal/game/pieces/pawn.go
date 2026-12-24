package pieces

type Pawn struct {
	color            Color
	Location         Position
	IsAlive          bool
	HasMove          bool
	RecentDoubleStep bool
}

func NewPawn(position Position, color Color) *Pawn {
	return &Pawn{
		IsAlive:          true,
		color:            color,
		Location:         position,
		HasMove:          false,
		RecentDoubleStep: false,
	}
}

func (p *Pawn) PossibleMoves(board BoardView) []Position {
	var pawnMoves []Position
	row := p.Location.Row
	column := p.Location.Column
	if board.InBounds(NewPosition(row, column+1)) { // I don't know if this necessary, because supposedly the pawn would promote at this point
		pawnMoves = append(pawnMoves, NewPosition(row, column+1))
	}
	if !p.HasMove && board.InBounds(NewPosition(row, column+2)) {
		pawnMoves = append(pawnMoves, NewPosition(row, column+2))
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
		enemyPos = NewPosition(p.Location.Row+1, p.Location.Column+1)
	}
	if side == "left" {
		enemyPos = NewPosition(p.Location.Row-1, p.Location.Column+1)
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
		enemyPos = NewPosition(p.Location.Row+1, p.Location.Column)
	}
	if side == "left" {
		enemyPos = NewPosition(p.Location.Row-1, p.Location.Column)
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
		enPassantPos := NewPosition(enemyPos.Row, enemyPos.Column+1)
		*pawnMoves = append(*pawnMoves, enPassantPos)
	}
	return true
}

func (p *Pawn) Position() Position {
	return p.Location
}

func (p *Pawn) Color() Color {
	return p.color
}
