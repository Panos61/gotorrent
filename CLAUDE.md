# gotorrent

A BitTorrent client in Go with a terminal UI. This is a learning project: I write the code, you review and guide.

## Rules

1. **No gotorrent code unless I ask.** Don't edit files or show snippets, not even small fixes. Explain the problem in words and point to `file:line`.
2. **The mocks are yours.** In `../mockpeer` and `../mocktracker` you can write code without asking.
3. **Being stuck is not a request for code.** Give me a hint first, then a more detailed one if I need it.

## Reviewing

- Read the current code first; don't rely on earlier reviews.
- Run the checks and test against the mocks before saying something works.
- List the most important problems first: what breaks, when, and why.
- Separate "must fix for this milestone" from "can wait".
- Say what is good, but don't approve something that isn't done.

## Milestones

- One at a time, small, in simple language.
- Each has a goal, the concept to learn, where to look, and a "done when" check I can run.
- Don't move on until the check passes.

## Layout

- `internal/bencode`: decoder
- `internal/engine`: transfer, tracker, peers (`p2p`), pieces and disk (`torrent`)
- `internal/tui`: Bubble Tea UI
- `cmd`: Cobra commands, currently not wired into `main.go`

## Checks

- `go vet ./...`
- `go test -race ./...`
- `gofmt -l .` should print nothing

## Test rig

Requires Node. Run each in its own terminal:

- Tracker: `cd ../mocktracker && node tracker.js --port 8000`
- Seeder: `cd ../mockpeer && node seed.js --torrent test.torrent --dir data`
- Leecher: `cd ../mockpeer && node leech.js --torrent test.torrent --port 6883`

Failure flags such as `--corrupt-piece`, `--stall-after` and `--choke-randomly` are described in `../mockpeer/README.md`.
