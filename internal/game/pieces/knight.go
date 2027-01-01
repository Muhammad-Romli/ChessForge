package pieces

type Knight struct {
	color    Color
	Location Position
	Common   CommonPiece
}

var knightOffsets = []Position{
	{Row: 1, Column: 2}, {Row: 2, Column: 1},
	{Row: 2, Column: -1}, {Row: 1, Column: -2},
	{Row: -1, Column: -2}, {Row: -2, Column: -1},
	{Row: -2, Column: 1}, {Row: -1, Column: 2},
}

func NewKnight(position Position, color Color) *Knight {
	return &Knight{
		color:    color,
		Location: position,
		Common: CommonPiece{
			position: position,
			color:    color,
		},
	}
}

func (k *Knight) PossibleMoves(board BoardView) []Position {
	var knightMoves []Position
	for _, move := range knightOffsets {
		newX := k.Location.Row + move.Row
		newY := k.Location.Column + move.Column
		newCoordinate := NewPosition(newX, newY)
		if !board.InBounds(newCoordinate) {
			continue
		}
		target, occupied := board.PieceAt(newCoordinate)
		if occupied && target.Color() == k.color {
			continue
		}
		knightMoves = append(knightMoves, newCoordinate)
	}
	return knightMoves
}
