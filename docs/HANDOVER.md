# C64 JumpRun Maker – Übergabe

Stand: 27.12.2026, Stufe 1 (Testraum). Vorlage: `IT-DUMMKOPFEN/C64-TopDownGM`.

## Entscheidungen des Nutzers
- Steuerung: Hoch = Sprung, Feuer = Schuss (halten + Richtung zielt); wahlweise Feuer = Sprung für Spiele ohne Schießen.
- 45 Grad nach oben und nach unten.
- Figurengröße pro Spiel wählbar (1 oder 2 Sprites hoch).
- Feste Storyline.
- Pro stehender Figur einstellbar, ob sie erschossen werden kann.
- Kein Scrolling, die Räume wechseln.
- Sturz von weit oben: Option nichts / Energieabzug / Tod (Höhe einstellbar, gezählt vom höchsten Punkt).
- Von einer Leiter fällt man nicht, außer sie ist zu Ende. In der Nähe (8 Pixel) nimmt er sie von selbst, im Sprung fängt er sie (Füße oder Hände). Über eine Leiter, die durch eine Plattform geht, läuft er hinweg.

## Stufen
1. Testraum (fertig) 2. App mit Editoren und Raumwechsel 3. Schießen, Granaten, Gegner 4. Storyline, Figuren, Ladestationen, Leben 5. Animationen, Bosse 6. Vorlagen, Tutorial, Hilfe, Pakete (Windows 11, macOS Silicon + Intel, Linux)

## Code
- `internal/jump`: `engine.go` (6502), `build.go` (Werte in `Params`, Tabellen, PRG/ACME), `rooms.go` (Räume, Zeichen, Eigenschaften), `art.go` (Figuren per Code), `jump_test.go` (gespielte Tests, Rundgang durch alle Räume).
- `internal/c64emu`: neu gegenüber TopDownGM: F-Tasten (`Keys`), Sprite-Priorität `$D01B`.
- Zustände: `st` 0 Boden, 1 Luft, 2 Leiter; `py` = Zeile unter den Füßen + 64; Zellen-Flags 1 fest, 2 durchspringbar, 4 Leiter, 8 tödlich.
- Raumwechsel nach oben, wenn mehr als die halbe Figur draußen ist (mit Mindestschwung), nach unten 8 Zeilen später. Plattformen unter einem Loch ab der 3. Zeile.
- Noch ohne Sprite-Multiplexer: Der aus TopDownGM kommt mit den Gegnern in Stufe 3.

- Leiter: `lcol`/`lcx` Spalte und Mitte, `lock` 1/2 = kein Fangen gleich nach dem Sprung davor/davon, `catch`, `coff` (seitlich herunter, wenn daneben Boden ist). Runter gehalten = im Sprung nicht festhalten.
- Sturz: `fallh` Pixel, `landed`, Werte `Params.Fall`/`Damage`.
- Anzeige: Interrupt in Zeile 210 schiebt alle Sprites unter den linken Rand (`irqhud`), Zeile 251 setzt sie neu. Die erste Zeile der Anzeige muss ganz gefüllt sein. Beim Multiplexer (Stufe 3) beibehalten.

## Arbeitsweise
Deutsch; nie ohne ausdrückliches OK pushen oder ein Release machen.
