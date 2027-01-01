package pieces

type Pawn struct {
	IsAlive          bool
	HasMove          bool
	RecentDoubleStep bool
	CommonPiece
}

func NewPawn(position Position, color Color) *Pawn {
	return &Pawn{
		IsAlive:          true,
		HasMove:          false,
		RecentDoubleStep: false,
		CommonPiece: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (p *Pawn) direction() int {
	if p.CommonPiece.color == White {
		return 1
	}
	return -1
}

func (p *Pawn) PossibleMoves(board BoardView) []Position {
	var moves []Position
	row, col := p.CommonPiece.position.Row, p.CommonPiece.position.Column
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
			if piece.Color() != p.CommonPiece.color {
				moves = append(moves, target)
			}
			continue
		}

		neighbor, _ := board.PieceAt(NewPosition(row+side, col))
		if enemy, ok := neighbor.(*Pawn); ok && enemy.CommonPiece.color != p.CommonPiece.color && enemy.RecentDoubleStep {
			moves = append(moves, target)
		}
	}

	return moves
}
