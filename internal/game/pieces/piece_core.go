package pieces

type Piece interface {
	PossibleMoves(BoardView) []Position
	Position() Position
	Color() Color
}

type BoardView interface {
	InBounds(Position) bool
	PieceAt(p Position) (Piece, bool)
	Size() int
}

type Position struct {
	Row    int
	Column int
}

type Move struct {
	To          Position
	IsCapturing bool
}

type directions struct{ row, col int }

var (
	straightDirs = []directions{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	diagonalDirs = []directions{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
)

type Color uint8

const (
	White Color = iota
	Black
)

func (c Color) Opponent() Color {
	if c == White {
		return Black
	}
	return White
}

func NewPosition(x, y int) Position {
	return Position{
		Row:    x,
		Column: y,
	}
}

func slideDiagonal(self Piece, board BoardView) []Position {
	var moves []Position
	for _, d := range diagonalDirs {
		for n := 1; ; n++ {
			pos := self.Position()
			target := NewPosition(pos.Row+(d.row*n), pos.Column+(d.col*n))
			if !board.InBounds(target) {
				break
			}
			piece, occupied := board.PieceAt(target)
			if !occupied {
				moves = append(moves, target)
				continue
			}
			if piece.Color() == self.Color().Opponent() {
				moves = append(moves, target)
				continue
			}
			break
		}
	}
	return moves
}

func slideStraight(self Piece, board BoardView) []Position {
	var moves []Position
	for _, d := range straightDirs {
		for n := 1; ; n++ {
			pos := self.Position()
			target := NewPosition(pos.Row+(d.row*n), pos.Column+(d.col*n))
			if !board.InBounds(target) {
				break
			}
			piece, occupied := board.PieceAt(target)
			if !occupied {
				moves = append(moves, target)
				continue
			}
			if piece.Color() == self.Color().Opponent() {
				moves = append(moves, target)
				continue
			}
			break
		}
	}
	return moves
}
