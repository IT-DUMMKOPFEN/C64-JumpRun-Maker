# C64 JumpRun Maker

A jump and run maker for the Commodore 64: rooms seen from the side, platforms, ladders, a figure of one or two sprites that runs, jumps, climbs, ducks, crawls and shoots. It writes a C64 program (.prg) and its ACME source (.asm). For Windows 11, macOS (Apple silicon and Intel) and Linux; interface and help in German and English. First test version, based on C64 TopDown GM.

    go run ./cmd/c64jumprun          # start
    go test ./internal/...           # tests (SHOTS=<folder> saves pictures)
    DIST=dist tools/build-jumprun.sh # packages for all systems

Pure Go without cgo; all dependencies are in `third_party`. Technical notes: `docs/HANDOVER.md`.
