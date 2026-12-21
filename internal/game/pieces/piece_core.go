package pieces

import "github.com/Muhammad-Romli/ChessForge/internal/game/board"

type Piece interface {
	Moves() []Position
	IsKing() bool
	CanCastle() bool
}

type BoardView interface {
	InBounds(p Position) bool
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

func newPosition(x, y int) Position {
	return Position{
		Row:    x,
		Column: y,
	}
}

func slideDiagonal(location Position) []Position {
	var pieceMoves []Position
	for n := range board.BoardSize {
		pieceMoves = append(pieceMoves, newPosition(location.Row-n, location.Column-n))
		pieceMoves = append(pieceMoves, newPosition(location.Row-n, location.Column+n))
		pieceMoves = append(pieceMoves, newPosition(location.Row+n, location.Column-n))
		pieceMoves = append(pieceMoves, newPosition(location.Row+n, location.Column+n))
	}
	return pieceMoves
}

func slideStraight(location Position) []Position {
	var pieceMoves []Position
	for n := range board.BoardSize {
		if n != location.Column {
			pieceMoves = append(pieceMoves, newPosition(location.Row, n))
		}
		if n != location.Row {
			pieceMoves = append(pieceMoves, newPosition(n, location.Column))
		}
	}
	return pieceMoves
}

func deletePiece(board BoardView, piece Piece, pos Position) {
	piece.
}