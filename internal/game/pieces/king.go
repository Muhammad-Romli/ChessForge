package pieces

type King struct {
	IsWhite  bool
	Location Position
	IsAlive  bool
	HasMove  bool
}

func NewKing(position Position, isWhite bool) *King {
	return &King{
		IsAlive:  true,
		IsWhite:  isWhite,
		Location: position,
		HasMove:  false,
	}
}

func (k *King) Moves() []Position {
	var KingMoves []Position
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row, k.Location.Column+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row, k.Location.Column+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row+1, k.Location.Column))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row-1, k.Location.Column))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row+1, k.Location.Column+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row+1, k.Location.Column-1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row-1, k.Location.Column+1))
	KingMoves = append(KingMoves, setCoordinate(k.Location.Row-1, k.Location.Column-1))
	return KingMoves
}

func (k *King) IsKing() bool { return false }

func (k *King) CanCastle() bool { return !k.HasMove }
