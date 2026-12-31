# C64 JumpRun Maker – Übergabe

Stand: 31.12.2026, Version **0.9** (Figuren-Editor, Blockgrößen; davor 0.8: PNG-Import, Figuren aus zwei Sprites, 0.7: Kurzanleitungen mit bewegten Bildern, 0.6: 19-Punkte-Liste). Repository `IT-DUMMKOPFEN/C64-JumpRun-Maker`, Vorlage `IT-DUMMKOPFEN/C64-TopDownGM` 0.7 (dortiges `docs/HANDOVER.md` beschreibt das Gerüst).

## Entscheidungen des Nutzers
- Steuerung: Hoch = Sprung, Feuer = Schuss (halten + Richtung zielt); wahlweise Feuer = Sprung für Spiele ohne Schießen. 45 Grad nach oben und unten.
- Figurengröße pro Spiel wählbar (1 oder 2 Sprites hoch).
- Feste Storyline. Pro stehender Figur einstellbar, ob sie erschossen werden kann (`Action.Mortal`).
- Gegenstände benutzt man mit Runter im Stehen davor.
- Kein Scrolling, die Räume wechseln.
- Sturz von weit oben: nichts / Energie / Tod, Höhe einstellbar.
- Von einer Leiter fällt man nicht, außer sie ist zu Ende; in der Nähe nimmt er sie von selbst, im Sprung fängt er sie.
- Verfolger sind immer langsamer als der Spieler (`FollowSpeed`), Bosse behalten verlorene Energie.
- Zeichen 0–63 sind immer die Schrift, Grafik ab 64.
- Spielgefühl des Testraums ist abgenommen: Sprung 4 Zeichen, Tempo 1,75, Schwerkraft 48 sind Standard.

## Stufen
1. Testraum (fertig) 2. App, Editoren, Raumwechsel (fertig) 3. Granaten, Gegner mit Schwerkraft/Sichtfeld/Verfolgung, Gegner 2 Sprites hoch oder lang (fertig) 4. benutzbare Gegenstände, Storyline, Figuren, Ladestationen (fertig) 5. Block- und Farbanimationen, Bosse 2×2 (fertig) 6. Vorlagen, Tutorial, Pakete (fertig)

## Code (`internal/game`)
- `project.go` Modell (.c64jump), `hero.go` Spielfigur: `Hero` (Posen, Maße, Bewegung), Posen-Tabellen, Konstanten; `player.go` 6502 des Spielers; `engine.go` übriges Spiel (aus TopDownGM, Scrolling entfernt); `build.go`/`gentables.go` Generator; `demo*.go` Vorlagen-Level mit eigener Grafik (Figuren per Code gezeichnet).
- Zeichen-Eigenschaften: `charmap.Project.Props`, Zelle geht vor (`ActWall/Death/Thru/Ladder/Air`), `Project.CellKinds`.
- Zellen-Flags im C64: 1 Wand, 2 tödlich, 4 verschlossene Tür, 8 trägt (von unten offen), 16 Leiter. `crl/crh`: Zeilen −4 … 27, darüber `rtop`, darunter `rbot` (`flagrows`).
- Spieler: `px` Mitte, `py` Zeile unter den Füßen + 32, `pst` 0 Boden / 1 Luft / 2 Leiter. Objekt 0 = Beine oder ganze Figur, Objekt 15 = Oberkörper; Gegnerschüsse 10–14. Bilder über `ppose`/`gpose`.
- Aktionen lösen über alle Zellen des Körpers aus (`pscan`); Start, Ziel, Story, Speicherpunkt einmal pro Berührung (`atouch`).
- Raumwechsel `sides`/`updown`/`nextroom`; HUD an der Seite: Wechsel 12 Pixel früher, damit das Sprite nicht ins HUD ragt.
- HUD unten: Sprites am Split unter den linken Rand (`evcs`); HUD oben: `hidetop`.
- `enemies.go`: Boden-Gegner `egnd` (KI `AIWalk/AIGuard/AISentry` ab 7; `esee` Sichtprüfung alle 8 Bilder versetzt, `ego` Boden/Kante jedes 2. Bild, `estep` Pixelschritte, `evert` Luft), Granaten `pgren`/`gstep`/`gboom` (Objekttypen 8 und 9 in den Schuss-Plätzen 7–9). Puffer ab $C400 (Bildschirm der Titelbilder, im Spiel frei).
- Aktionsdaten eines Gegners: Byte 4 = Verhalten (Bit 7: Figur erschießbar), Byte 6 = Tempo.
- Zweites Sprite: `tp2` (1 hoch, 2 lang, 3 = 2 × 2), `tf2l/h`; Sprite-Liste bis 24, `vo` Bits 6–7 = welches Sprite. Lange Figuren tauschen beim Spiegeln ihre Hälften (`enemyFrames`).
- Gegenstände (`objects.go`): Aktion Byte 4 = Zeichen danach, Byte 5 = Merker (1 mit Runter, 2 sieht danach anders aus, 4 einmalig, 16/32/64 Energie/Granaten/Munition), Byte 6 = nötiger Story-Punkt. `pscan` merkt sich die Zelle in `usea`/`usep`, `useit` löst sie aus, `usehold` verhindert das Ducken bis zum Loslassen. Hinweis: `hint` zeigt `Hints[story]` (nächster fehlender Punkt) oder `Hint`; `hintc` verhindert Wiederholungen. Code nur bei Bedarf (`!ifdef OBJECTS/HINTS/AMMO`).
- Farbanimation (`coloranim.go`): `charmap.ColAnims`; oberes Nibble von `colt` = Nummer der Animation, `calist` sammelt beim Zeichnen des Raums die Zellen (höchstens 96), `canim`/`capaint` färben sie.
- 2 × 2: `Actor.Second/Third/Fourth`, Tabellen `partn/partrt/partup` (Größe × 4 + Teil), `vo` Bits 6–7 = Teil. `Action.Beaten` → `ostory` → `pendst` → `storypt`.
- HUD-Balken nur bei Änderung (`hlast`, `hfull`).
- Besiegte Gegner: `killed` (Bits), Nummer = `secen` des Raums + Platz in der Liste (`!ifdef GONE`, Option `Project.Respawn`).
- Raumwechsel: `enter` schaltet Bild und Sprites ab, `frame1` schaltet das Bild mit der ersten neuen Sprite-Liste ein (`showr`).
- Test in echtem VICE ohne C64-ROMs: Ersatz-Kernal, der nur wartet, PRG über den Fernmonitor laden (`load`, `r PC=$0810`), Tasten mit xdotool (Joystick Port 2 = Ziffernblock, `-joydev2 1`).
- Vorlagen mit eigenem Aussehen: `themes.go` (`theme`: Zeichen, Farben, Räume; `base` = Figur und Regeln). `TestReach` prüft, dass alles erreichbar ist.
- Rechenzeit: Grundlast etwa 12 000 von 19 656 Takten, jeder große Gegner etwa 1 700.
- Zellfarben (`charmap/cells.go`): `CellColors` (255 = Farbe des Zeichens), im Raum als Läufe (`CELLCOL`). Multicolor: eigene Farbe 0–7, Bit 3 bleibt vom Zeichen.
- Blöcke (`blocks.go`): `TileInfos` (Bilder, Zeiten, Tür); `PlacedTiles` findet sie am ersten Bild auf der Karte. Höchstens 16 pro Raum, je Bild werden höchstens 2 gezeichnet (`blbud`). Tür-Steuerung: Story (`N`…`Until`), Tor, Schloss oder von allein. Speicher ab $B320.
- Boss-Energie: `bhid`/`bhhp` (8 Plätze).
- Dialoge (`dialogbox.go`): Kasten als Läufe (`dlgfr`); passen die Buchstaben in den Kartensatz, liegt er über dem Raum, sonst `DLGSPLIT` (Zeilen mit C64-Satz). Neue `!ifdef`-Namen in `flags` (build.go) eintragen, nicht nur als Konstante.
- Schrift: `SysCharset` = C64-Satz mit den Zeichen 0–63 der Karte (auch invers); `reserveFont` räumt alte Projekte um (Dateiversion 4).
- Multicolor-Vorlagen: `demo_multi.go`.
- Exportierter Quelltext: keine Labels wie `shx`/`shy`, das sind illegale Opcodes (`TestACME`).

## Oberfläche (`internal/app`)
`heropanel.go` (Posen, Bewegung), `gameCharProps` (Eigenschaften), `templates.go`. Softscrolling ist entfernt. Tutorial: `tutorial.go` (Fenster, aus TopDownGM), `tutsteps.go` (Schritte), Level in `game/tutorial.go` (`TutorialStart` → `Tutorial`); „Zeig es mir“ kopiert aus dem fertigen Level. Neue Texte in `i18n/en.txt` und `de.txt` ab Nummer 3400; `T()` übersetzt auch Vorlagen mit %d. Neue Dateien: `mapblocks.go` (Farben, Blöcke), `doorpanel.go`, `petarea.go` (PETSCII-Bereich, Dialog-Panel), `sprtest.go`, `speedpanel.go`.

## Befehle
`go test ./internal/...` (`SHOTS=<ordner>` schreibt Bilder), `DIST=/tmp/x tools/build-jumprun.sh`, `python3 tools/genicon.py`, `python3 tools/i18ncheck.py internal/app/i18n/de.txt`.

## Arbeitsweise
Deutsch; nie ohne ausdrückliches OK pushen oder ein Release machen. Pakete für Windows 11, macOS Silicon, macOS Intel und Linux.

## Figuren-Editor, Blockgrößen, Sprite-Export (ab 0.9)

- `internal/app/figeditor.go`: Dialog (F10). `build` macht aus der Figur Reihen und Plätze, `put` belegt und rückt weiter. `backer` (dialogs.go): Dialoge, die zu einem anderen zurückführen.
- Blöcke: `TileInfo.W/H` (0 = `Project.TileW/H`, so lesen sich alte Dateien). Immer `TileSize(k)` nehmen; `TileW/H` ist nur noch die Größe neuer Blöcke. Im Spiel stehen die Größen in `bdw`/`bdh`. CharPad-Export: `oneSize`.
- Sprites: `Project.needs()` (gentables.go) entscheidet, was ins Programm kommt; `UsedSprites()` für die Anzeige.
- `ocy` = 0 heißt: Der Gegner ist gerade erst da, `esee` wartet, bis die Mitten berechnet sind.

## PNG-Import und Figuren aus zwei Sprites (ab 0.8)

- `internal/sheet`: liest Bilder pixelgenau, erkennt das Raster (`Detect`), lässt gespiegelte und gleiche Bilder weg (`Figures`), wandelt in Sprites (`Convert`) und Zeichen (`Chars`). Testbilder des Nutzers in `testdata/`.
- Dialoge: `internal/app/pngsheet.go` (Sprites), `pngchars.go` (Zeichen, Stempel, Blöcke). Reihenfolge der 21 Reihen: `internal/game/sheet.go` (`SheetHero`, `SheetEnemy`).
- `c64.Sprite.Pair` (1 = das nächste darunter, 2 = rechts) und `OffX`: zwei aufeinanderfolgende Sprites sind ein Bild. Im Spiel Schalter `PAIRS` (`hero.go`, `player.go`): Spiegeln zur Laufzeit in freie Sprite-Plätze mit Doppelpuffer.
- Eine Datei fasst 512 Sprites (`sprMax`), ins Programm kommen nur benutzte (158, mit Paaren 154).

## Kurzanleitungen (ab 0.7)

- `internal/app/howtos.go`: Inhalte (Texte EN/DE, Editor, offene Bereiche, Film-Skript, Prüfung des Ergebnisses). Neue Anleitung = neuer Eintrag; `sections` verknüpft sie mit dem Film-Symbol der Bereiche, `help` mit der Hilfeseite.
- `internal/app/film.go`: Filme sind keine Dateien. Eine unsichtbare zweite App (`ghost`) wird per Skript bedient (`tap`, `cell`, `drag`, `typed`, `play` …), das Spiel läuft im eingebauten Emulator. `play("R60 G14 D8 F4 .30")`: Joystick mit Bildzahl, `G14` = laufe zu Spalte 14.
- `internal/app/howto.go`: Fenster, Suche, „Zeig mir, wo“, Beispiel öffnen. `internal/game/howto.go`: Beispielraum.
- `howto_test.go` spielt alle Filme in beiden Sprachen und prüft die Ergebnisse. Bildbögen: `SHOTS=/tmp/s HOW=door go test ./internal/app -run TestHowtoShots`.
- TopDownGM hat das noch nicht (soll später folgen).
