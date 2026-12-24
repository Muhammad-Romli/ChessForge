package pieces

type Piece interface {
	Moves(BoardView) []Position
	GetColor() bool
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

func slideDiagonal(location Position, board BoardView) []Position {
	var pieceMoves []Position
	for _, d := range straightDirs {
		for _, n := range diagonalDirs {

		}
	}
	return pieceMoves
}

func slideStraight(self Piece, location Position, board BoardView) []Position {
	var pieceMoves []Position
	for _, d := range straightDirs {
		for _, n := range diagonalDirs {

		}
	}
	return pieceMoves
}
