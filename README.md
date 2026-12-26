# ChessForge

A chess game written in Go, where you will be able to **make your own bot**.

> **Early development.** The basics (board and pieces) are still being built, and the project does not compile yet. Things will change and break, so no promises for now.

## The Idea

Play chess, and also write your own bot to play it. The goal is a flexible design, split into packages, so that parts of the game are easy to change or extend.

## Progress

- [ ] Board: setup, bounds checking, and moving pieces *(in progress)*
- [ ] Piece movement: Pawn, Knight, Bishop, Rook, Queen, King *(in progress)*
- [ ] Check, checkmate, and stalemate
- [ ] Castling, en passant, and promotion
- [ ] Adjustable board size, starting pieces, and other adjustables
- [ ] Custom Pieces (local only or mightnot added)
- [ ] Client and server
- [ ] Bot support

## Project Structure

```
ChessForge/
├── cmd/
│   ├── client/          # Client entry point (empty for now)
│   └── server/          # Server entry point (empty for now)
├── internal/
│   ├── config/          # Configuration
│   └── game/
│       ├── board/       # Board logic
│       └── pieces/      # Pieces and their movement
└── main.go
```

## Getting Started

You need Go 1.27.3 or newer (see `go.mod`).

```bash
git clone https://github.com/Muhammad-Romli/ChessForge.git
cd ChessForge
```

There is nothing to run yet. Run instructions will be added once the basics work.

## Making Your Own Bot

Not available yet. A guide will be added here when the bot interface exists.

## License

Licensed under the Apache License 2.0. See [LICENSE](LICENSE).
