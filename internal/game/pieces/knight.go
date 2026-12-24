package pieces

type Knight struct {
	Color    Color
	Location Position
	IsAlive  bool
}

var knightOffsets = []Position{
	{Row: 1, Column: 2}, {Row: 2, Column: 1},
	{Row: 2, Column: -1}, {Row: 1, Column: -2},
	{Row: -1, Column: -2}, {Row: -2, Column: -1},
	{Row: -2, Column: 1}, {Row: -1, Column: 2},
}

func (k *Knight) SetUpPiece(position Position, isWhite bool) {
	k.IsAlive = true
	k.IsWhite = isWhite
	k.Location = position
}

func (k *Knight) Moves(board BoardView) []Position {
	var knightMoves []Position
	for _, move := range knightOffsets {
		newX := k.Location.Row + move.Row
		newY := k.Location.Column + move.Column
		newCoordinate := newPosition(newX, newY)
		if !board.InBounds(newCoordinate) {
			continue
		}
		knightMoves = append(knightMoves, newCoordinate)
	}
	return knightMoves
}

func (k *Knight) Position() Position {
	return k.Location
}

func (k *Knight) GetColor() Color {
	return k.Color
}
