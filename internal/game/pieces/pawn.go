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

func (p *Pawn) direction() int {
	if p.color == White {
		return 1
	}
	return -1
}

func (p *Pawn) PossibleMoves(board BoardView) []Position {
	var moves []Position
	row, col := p.Location.Row, p.Location.Column
	dir := p.direction()

	isEmpty := func(pos Position) bool {
		if !board.InBounds(pos) {
			return false
		}
		_, occupied := board.PieceAt(pos)
		return !occupied
	}

	// Forward moves
	if one := NewPosition(row, col+dir); isEmpty(one) {
		moves = append(moves, one)
		if two := NewPosition(row, col+2*dir); !p.HasMove && isEmpty(two) {
			moves = append(moves, two)
		}
	}

	// Captures and en passant
	for _, side := range []int{-1, 1} {
		target := NewPosition(row+side, col+dir)
		if !board.InBounds(target) {
			continue
		}

		if piece, occupied := board.PieceAt(target); occupied {
			if piece.Color() != p.color {
				moves = append(moves, target)
			}
			continue
		}

		neighbor, _ := board.PieceAt(NewPosition(row+side, col))
		if enemy, ok := neighbor.(*Pawn); ok && enemy.color != p.color && enemy.RecentDoubleStep {
			moves = append(moves, target)
		}
	}

	return moves
}

func (p *Pawn) Position() Position {
	return p.Location
}

func (p *Pawn) Color() Color {
	return p.color
}
