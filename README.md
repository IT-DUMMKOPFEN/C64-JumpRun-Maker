# C64 JumpRun Maker

A jump and run maker for the Commodore 64 (in development, based on C64 TopDown GM).

**Stage 1: the test room.** Four rooms (2 × 2) to try the movement: run, jump, climb, duck, crawl, aim, shoot, change rooms.

    go run ./cmd/testraum dist      # writes dist/testraum.prg and dist/testraum.asm (ACME)
    go test ./internal/...          # SHOTS=<folder> saves pictures of the tests

Joystick in port 2. F1 controls (up jumps, fire shoots / fire jumps), F3 figure (2 / 1 sprites), F5 jump height, F7 speed, RETURN falling from high up (nothing / energy / deadly), DEL from how many characters on.
