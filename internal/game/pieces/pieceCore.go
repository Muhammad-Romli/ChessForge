package pieces

import "github.com/Muhammad-Romli/ChessForge/internal/game/board"

type Piece interface {
	SetUpPiece() // This gonna set all things needed
	Moves() []Coordinate
	IsKing() bool
	CanCastle() bool
}

type Coordinate struct {
	X int
	Y int
}

type Move struct {
	To          Coordinate
	IsCapturing bool
}

func setCoordinate(x, y int) Coordinate {
	return Coordinate{
		X: x,
		Y: y,
	}
}

func slideDiagonal(location Coordinate) []Coordinate {
	var pieceMoves []Coordinate
	for n := range board.BoardSize {
		pieceMoves = append(pieceMoves, setCoordinate(location.X-n, location.Y-n))
		pieceMoves = append(pieceMoves, setCoordinate(location.X-n, location.Y+n))
		pieceMoves = append(pieceMoves, setCoordinate(location.X+n, location.Y-n))
		pieceMoves = append(pieceMoves, setCoordinate(location.X+n, location.Y+n))
	}
	return pieceMoves
}

func slideStraight(location Coordinate) []Coordinate {
	var pieceMoves []Coordinate
	for n := range board.BoardSize {
		if n != location.Y {
			pieceMoves = append(pieceMoves, setCoordinate(location.X, n))
		}
		if n != location.X {
			pieceMoves = append(pieceMoves, setCoordinate(n, location.Y))
		}
	}
	return pieceMoves
}
