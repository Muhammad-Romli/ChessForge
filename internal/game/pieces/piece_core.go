package pieces

type Piece interface {
	Moves(BoardView) []Position
	Position() Position
	GetColor() Color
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

func newPosition(x, y int) Position {
	return Position{
		Row:    x,
		Column: y,
	}
}

var (
	straightDirs = []directions{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	diagonalDirs = []directions{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
)

func slideDiagonal(self Piece, board BoardView) []Position {
	var pieceMoves []Position
	for _, d := range diagonalDirs {
		for n := 1 ; ; n++ {
			pos := self.Position()
			target := newPosition(pos.Row + (d.row*n), pos.Column + (d.col*n))
			if !board.InBounds(target) { break; }
			if board.InBounds(){
				pieceMoves = append(pieceMoves, )
			}
		}
	}
	return pieceMoves
}

func slideStraight(self Piece, board BoardView) []Position {
	var pieceMoves []Position
	for _, d := range straightDirs {
		for _, n := range board.Size() {
			if {
				pieceMoves = append(pieceMoves, )
			}
		}
	}
	return pieceMoves
}
