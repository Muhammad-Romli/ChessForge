package pieces

type King struct {
	IsWhite  bool
	Location Coordinate
	IsAlive  bool
	HasMove  bool
}

func (k *King) SetUpPiece(position Coordinate, isWhite bool) {
	k.IsAlive = true
	k.IsWhite = isWhite
	k.Location = position
	k.HasMove = false
}

func (k *King) Moves() []Coordinate {
	var KingMoves []Coordinate
	KingMoves = append(KingMoves, setCoordinate(k.Location.X, k.Location.Y+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X, k.Location.Y+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X+1, k.Location.Y))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X-1, k.Location.Y))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X+1, k.Location.Y+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X+1, k.Location.Y-1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X-1, k.Location.Y+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.X-1, k.Location.Y-1))
	return KingMoves
}

func (k *King) IsKing() bool { return true }

func (k *King) CanCastle() bool { return !k.HasMove }
