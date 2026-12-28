# GOndon

GOndon is a chess engine written in Go. It supports a subset of the Universal Chess Interface (UCI) protocol. Send a position and a search depth over standard input to get a score, a principal variation, and a best move.

## Build and run

GOndon requires Go 1.26.4 or later and uses only the Go standard library. Run these commands from the repository root.

```sh
go build -o bin/gondon ./cmd/GOndon
./bin/gondon
```

You can also run the engine directly with `go run ./cmd/GOndon`.

## Try a mate in one

The engine waits for input when it starts. Enter these commands one line at a time.

```text
uci
isready
position startpos moves f2f3 e7e5 g2g4
go depth 2
```

The engine prints its identification followed by `uciok`, then answers `isready` with `readyok`. The search produces the following output.

```text
info depth 2 score cp -30000 pv d8h4
bestmove d8h4
```

Black delivers checkmate by moving the queen from d8 to h4. The `pv` field shows the principal variation, the line the engine expects both sides to play. The first move in that line is the `bestmove`.

GOndon reports scores in centipawns from White's perspective. It currently uses `30000` for a White win by checkmate and `-30000` for a Black win by checkmate.

You can load the same position directly using Forsyth–Edwards Notation (FEN).

```text
position fen rnbqkbnr/pppp1ppp/8/4p3/6P1/5P2/PPPPP2P/RNBQKBNR b KQkq g3 0 2
go depth 2
```

## UCI commands

| Command | Behavior |
| --- | --- |
| `uci` | Print the engine name, version, author, and `uciok`. |
| `isready` | Reply with `readyok`. |
| `ucinewgame` | Clear the current position. Send a new `position` command before searching. |
| `position startpos [moves ...]` | Set up the starting position and apply any listed moves. |
| `position fen <FEN> [moves ...]` | Load all six FEN fields and apply any listed moves. |
| `go depth <N>` | Search to a depth of N plies. A bare `go` defaults to 5 plies. |

Use UCI coordinate notation for moves. For example, `e2e4` advances a pawn, `e1g1` castles White kingside, and `a7a8q` promotes a pawn to a queen.

The engine leaves the position unchanged after reporting `bestmove`. Send an updated `position` command before searching the next turn.

### Current limitations

- Use a positive depth and a position with at least one legal move. At depth zero or in a checkmated or stalemated position, the engine can panic while formatting an empty move list.
- The parser accepts time controls such as `wtime`, `btime`, and `movetime`. Only depth currently limits the search.
- The engine does not support `stop` or `quit` yet. Unknown commands and end-of-input cause an error exit. Press Ctrl+C to end an interactive session.

## How the engine works

GOndon stores pieces in 64-bit bitboards. It generates candidate moves and filters out moves that leave the moving side's king in check. The search uses negamax with alpha-beta pruning and move ordering. At the depth limit, quiescence search explores captures, including en passant. Static evaluation combines material, piece placement, and mobility.

## Tests

Run the full suite from the repository root.

```sh
go test ./...
```

To check legal move generation in isolation, run the perft suite.

```sh
go test ./chess/engine/movegen -run '^TestPerft$' -v
```

Perft counts legal move sequences of a given length. From the starting position, the expected counts at depths 1 through 4 are 20, 400, 8,902, and 197,281. The suite also covers Kiwipete, a rook and pawn endgame, and a position with promotions and castling.

To measure coverage across packages, including calls made by integration tests, run the following commands.

```sh
go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

[GitHub Actions](.github/workflows/ci.yml) checks formatting and builds the engine on every push and on pull requests targeting `main`.

## Project layout

| Directory | Purpose |
| --- | --- |
| [cmd/GOndon](cmd/GOndon) | Engine entry point |
| [app](app) and [uci](uci) | Session state, command parsing, and UCI responses |
| [chess/board](chess/board) and [chess/builder](chess/builder) | Board representation and position construction |
| [utils/models/position](utils/models/position) | Move application, side to move, castling rights, en passant, and move counters |
| [chess/engine/movegen](chess/engine/movegen) | Attack masks and legal move generation |
| [chess/engine/search](chess/engine/search) and [chess/engine/eval](chess/engine/eval) | Search and position evaluation |
| [testutils](testutils) | Test positions, board display, and a reference search engine |

## License

[MIT](LICENSE)
