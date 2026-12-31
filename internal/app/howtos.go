package app

import (
	"sync"

	"c64jumprun/internal/c64"
	"c64jumprun/internal/game"
)

// --- The short guides ---------------------------------------------------------------------------------
//
// Every step: a text in both languages, the editor and the open sections, and the film as a script.
// howto_test.go plays them all and checks the result of every step.

var howOnce sync.Once
var howAll []howto

func howtos() []howto {
	howOnce.Do(func() { howAll = makeHowtos() })
	return howAll
}

// chr: a character in the character set of the map editor.
func chr(c int) fop { return at("mp_charset", c%16, c/16, 16, 16) }

// sprite: a sprite in the picker of the figures.
func sprite(n int) fop { return fop{kind: fTo, id: "ge_sprpick", grid: [4]int{n, 0, -1, 0}} }

// kindBtn: an action in the list on the left.
func kindBtn(k int) string { return "ge_k" + itoa(k) }

// allKind: the cells have an action of this kind.
func allKind(p *game.Project, kind int, cells ...[2]int) bool {
	for _, c := range cells {
		if a := p.ActionAt(c[0], c[1]); a == nil || a.Kind != kind {
			return false
		}
	}
	return true
}

func act(p *game.Project, cells [][2]int, a game.Action) {
	for _, c := range cells {
		a.X, a.Y = c[0], c[1]
		p.SetAction(a)
	}
}

var one = func(x, y int) [][2]int { return [][2]int{{x, y}} }

func de2(de bool, en, g string) string {
	if de {
		return g
	}
	return en
}

// howAct: the sections of an action: the list and its settings.
var howAct = []string{"ge.Act", "ge.Props"}

func makeHowtos() []howto {
	room := func(objects ...string) func(bool) *game.Project {
		return func(de bool) *game.Project { return game.Howto(de, objects...) }
	}
	return []howto{
		// ---- first steps -------------------------------------------------------------------------
		{id: "new", cat: 0, help: "start", title: tx("Start a new game", "Ein neues Spiel beginnen"),
			sub:  tx("Graphics mode, place of the HUD, number of rooms, template", "Grafikmodus, Platz des HUDs, Zahl der Räume, Vorlage"),
			base: room(),
			steps: []howStep{
				{text: tx("File → New game asks for four things. Hires or multicolour and the place of the HUD stay fixed for this game. The number of rooms can be changed later. A template gives you a finished small game to take apart; “Empty” begins with nothing.",
					"Datei → Neues Spiel fragt vier Dinge ab. Hires oder Multicolor und der Platz des HUDs bleiben für dieses Spiel fest. Die Zahl der Räume kannst du später ändern. Eine Vorlage gibt dir ein fertiges kleines Spiel zum Auseinandernehmen, „Leer“ beginnt mit nichts."),
					ops: script(to("menu_File"), click1(), wait(700), do(func(g *App) { g.menuOpen = -1; g.modal = &newGameDialog{} }), wait(500),
						tap("ng_m1"), wait(300), tap("ng_hp1"), wait(300), tapN("ng_rx+", 1), wait(300), tap("ng_tpl"+itoa(tplAction)), wait(700), tap("ng_ok"), wait(500), wide()),
					check: func(p *game.Project) bool { return p.Map.Multi && p.Map.W == 120 && len(p.Actions) > 5 }},
				{text: tx("F5 plays the game at once, exactly as it will run on the C64: cursor keys are the joystick, Ctrl or Enter is fire, space throws a grenade. Esc brings you back to the editor.",
					"F5 spielt das Spiel sofort, genau so, wie es auf dem C64 laufen wird: Die Pfeiltasten sind der Joystick, Strg oder Enter ist Feuer, die Leertaste wirft eine Granate. Esc bringt dich zurück in den Editor."),
					ops: script(wait(300), show("F5", "F5"), play("R40 RU25 R40 F10 .10 S5 .40 R30"))},
			}},
		{id: "test", cat: 0, help: "test", sections: []string{"ge.Build"}, title: tx("Test your game", "Dein Spiel testen"),
			sub:  tx("The whole game, a single room, without damage", "Das ganze Spiel, ein einzelner Raum, ohne Schaden"),
			base: room("plat", "goal", "spike"),
			steps: []howStep{
				{text: tx("Press F5 or the button “Test the game” as often as you like: after every change you see at once how it plays. The game runs in a built-in C64.",
					"Drücke F5 oder den Knopf „Spiel testen“, so oft du willst: Nach jeder Änderung siehst du sofort, wie es sich spielt. Das Spiel läuft in einem eingebauten C64."),
					open: []string{"ge.Build"},
					ops:  script(to("ge_test"), wait(500), show("F5", "F5"), play("R25 RU30 R50 .10"))},
				{text: tx("You need not walk through the whole game to try the last room: point at a room on the map and press Shift+F5 – the test begins there. In the menu you also find “Test without damage” and “Show walls and deadly cells in the test”.",
					"Um den letzten Raum zu probieren, musst du nicht durch das ganze Spiel laufen: Zeige auf der Karte auf einen Raum und drücke Umschalt+F5 – der Test beginnt dort. Im Menü findest du auch „Test ohne Schaden“ und „Wände und tödliche Zellen im Test zeigen“."),
					begin: func(g *App) { g.ge.sx = 320 },
					ops: script(cell(50, 12), wait(600), show("Shift + F5", "Umschalt + F5"), do(func(g *App) {
						act(g.ge.p, one(43, 17), game.Action{Kind: game.ActStart, N: 1})
						g.ge.p.SetAction(game.Action{X: 4, Y: 17})
					}), play("R40 RU25 R30 .10"))},
			}},
		// ---- rooms --------------------------------------------------------------------------------
		{id: "paint", cat: 1, help: "mapeditor", sections: []string{"mp.Set", "ge.Game"}, title: tx("Paint the map", "Die Karte malen"),
			sub:  tx("Characters, rectangle, eraser – in the map editor (F9)", "Zeichen, Rechteck, Radierer – im Map-Editor (F9)"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("F9 opens the map editor. Choose a character in the character set and paint with the mouse button held. The right button erases.",
						"F9 öffnet den Map-Editor. Wähle im Zeichensatz ein Zeichen und male mit gedrückter Maustaste. Die rechte Taste radiert."),
					ops:   script(chr(game.ChrPlat), click1(), wait(200), drag(box(12, 14, 17, 14)...), wait(400), rdrag(box(16, 14, 17, 14)...), wait(400)),
					check: func(p *game.Project) bool { return p.Map.At(12, 14) == game.ChrPlat && p.Map.At(17, 14) == 32 }},
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("For big areas take the rectangle (key 4): drag it from corner to corner, it is filled with the character. “Fill” (key 5) fills a connected area, the pick tool (key 6, or Alt+click with every tool) takes a character from the map.",
						"Für große Flächen nimm das Rechteck (Taste 4): von Ecke zu Ecke aufziehen, es wird mit dem Zeichen gefüllt. „Füllen“ (Taste 5) füllt eine zusammenhängende Fläche, die Pipette (Taste 6, oder Alt+Klick mit jedem Werkzeug) nimmt ein Zeichen von der Karte."),
					ops: script(tap("mp_t"+itoa(mapRect)), chr(game.ChrBrick), click1(), drag([2]int{25, 14}, [2]int{26, 15}, [2]int{28, 16}, [2]int{30, 17}), wait(400),
						chr(game.ChrGrass), click1(), drag([2]int{25, 14}, [2]int{27, 14}, [2]int{30, 14}), wait(400)),
					check: func(p *game.Project) bool {
						return p.Map.At(27, 16) == game.ChrBrick && p.Map.At(27, 14) == game.ChrGrass
					}},
				{edit: edMap,
					text: tx("“Back to the game editor” (top right, or Esc) takes the map into the game. Then F5: the new ground carries at once, because its characters have the property “wall” or “platform”. How a character gets one: the next guide.",
						"„Zurück zum Game Editor“ (oben rechts oder Esc) übernimmt die Karte ins Spiel. Dann F5: Der neue Boden trägt sofort, denn seine Zeichen haben die Eigenschaft „Wand“ oder „Plattform“. Wie ein Zeichen die bekommt: nächste Anleitung."),
					ops: script(tap("edclose"), wait(300), wide(), show("F5", "F5"), play("G9 RU34 .10 G22 RU34 R10 .30"))},
			}},
		{id: "walls", cat: 1, help: "chars", sections: []string{"ge.CharProps"}, title: tx("Walls, platforms, ladders", "Wände, Plattformen, Leitern"),
			sub: tx("Say what a character is – solid, open from below, deadly", "Bestimmen, was ein Zeichen ist – fest, von unten offen, tödlich"),
			base: func(de bool) *game.Project {
				p := game.Howto(de, "ladder", "spike")
				for _, c := range []uint16{game.ChrPlat, game.ChrPlat + 1, game.ChrLadder, game.ChrLadder + 1, game.ChrSpike} {
					p.Map.SetProp(c, 0)
				}
				return p
			},
			steps: []howStep{
				{open: []string{"ge.CharProps"},
					text: tx("A picture alone does nothing yet: the player falls through it. Every character has a property, and it counts wherever the character is on the map. Switch on “Paint properties” (P), choose “Platform” and drag over the platform once.",
						"Ein Bild allein bewirkt noch nichts: Die Figur fällt hindurch. Jedes Zeichen hat eine Eigenschaft, und sie gilt überall, wo das Zeichen auf der Karte liegt. Schalte „Eigenschaften malen“ (P) ein, wähle „Plattform“ und fahre einmal über die Plattform."),
					ops:   script(tap("ge_propbr"), tap("ge_prop2"), wait(200), drag(box(24, 11, 29, 11)...), wait(500)),
					check: func(p *game.Project) bool { return p.Map.Prop(game.ChrPlat) == 2 && p.Map.Prop(game.ChrPlat+1) == 2 }},
				{open: []string{"ge.CharProps"},
					text: tx("The same for the ladder and the spikes: choose the property, drag over the characters. The marks on the map show what is what (key W hides them). The right button takes a property away.",
						"Dasselbe für die Leiter und die Stacheln: Eigenschaft wählen, über die Zeichen fahren. Die Markierungen auf der Karte zeigen, was was ist (Taste W blendet sie aus). Die rechte Taste nimmt eine Eigenschaft weg."),
					begin: func(g *App) { g.ge.tool = geProp },
					ops:   script(tap("ge_prop3"), drag(box(20, 13, 21, 14)...), wait(300), tap("ge_prop4"), drag(box(16, 18, 18, 18)...), wait(500)),
					check: func(p *game.Project) bool { return p.Map.Prop(game.ChrLadder) == 3 && p.Map.Prop(game.ChrSpike) == 4 }},
				{text: tx("In the game: walls block from all sides, a platform is open from below, a ladder is climbed with up and down, deadly cells cost a life. For a single cell that should be different from its character there are the actions Wall, Platform, Ladder, Death and Air.",
					"Im Spiel: Wände halten von allen Seiten auf, eine Plattform ist von unten offen, auf einer Leiter klettert man mit Hoch und Runter, tödliche Zellen kosten ein Leben. Soll eine einzelne Zelle anders sein als ihr Zeichen, gibt es die Aktionen Wand, Plattform, Leiter, Tod und Luft."),
					ops: script(wide(), show("F5", "F5"), play("R35 RU36 R12 .6 U70 R30 .20"))},
			}},
		{id: "color", cat: 1, help: "mapeditor", sections: []string{"mp.Pen"}, title: tx("Give single cells another colour", "Einzelnen Zellen eine andere Farbe geben"),
			sub:  tx("The colour brush in the map editor", "Der Farbpinsel im Map-Editor"),
			base: room("plat"),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Pen"},
					text: tx("The same bricks, light here and dark there: in the map editor (F9) choose a colour under “Colour on the map” and take the colour brush (C). It changes only the colour, not the character. The right button brings the normal colour back, Shift+click colours the whole connected area.",
						"Dieselben Steine, hier hell, dort dunkel: Im Map-Editor (F9) wählst du unter „Farbe auf der Karte“ eine Farbe und nimmst den Farbpinsel (C). Er ändert nur die Farbe, nicht das Zeichen. Die rechte Taste holt die normale Farbe zurück, Umschalt+Klick färbt die ganze zusammenhängende Fläche."),
					ops: script(tap("mp_pcol7"), tap("mp_pcbrush"), drag(box(16, 9, 20, 9)...), wait(300), tap("mp_pcol3"), drag(box(17, 8, 19, 8)...), wait(300), rdrag(box(16, 9, 17, 9)...), wait(500)),
					check: func(p *game.Project) bool {
						return p.Map.CellColor(18, 9) == 7 && p.Map.CellColor(18, 8) == 3 && p.Map.CellColor(16, 9) != 7
					}},
				{edit: edMap, open: []string{"mp.Char"},
					text: tx("If a character should have another colour everywhere, change it on the left under “Character”: this counts for all its cells at once. In a multicolour game a cell can have the colours 0–7.",
						"Soll ein Zeichen überall eine andere Farbe haben, ändere sie links unter „Zeichen“: Das gilt für alle seine Zellen auf einmal. In einem Multicolor-Spiel kann eine Zelle die Farben 0–7 haben."),
					begin: func(g *App) { g.mp.setChar(game.ChrGrass) },
					ops:   script(tap("mp_ccol87"), wait(700), tap("mp_ccol85"), wait(500))},
			}},
		{id: "blocks", cat: 1, help: "mapeditor", sections: []string{"mp.Blocks"}, title: tx("Make blocks and stamp them", "Blöcke machen und stempeln"),
			sub:  tx("Several characters as one object: trees, houses, computers", "Mehrere Zeichen als ein Objekt: Bäume, Häuser, Computer"),
			base: room("computer"),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Blocks"},
					text: tx("An object of several characters is painted once and then kept as a block. In the map editor (F9) drag a frame around the object with the selection (key 7) and click “From selection”. The block gets the size of the frame; every block can have another size (up to 16 × 16).",
						"Ein Objekt aus mehreren Zeichen malst du einmal und behältst es als Block. Im Map-Editor (F9) ziehst du mit der Auswahl (Taste 7) einen Rahmen um das Objekt und klickst auf „Aus Auswahl“. Der Block wird so groß wie der Rahmen, und jeder Block darf eine andere Größe haben (bis 16 × 16)."),
					ops: script(tap("mp_t"+itoa(mapSelect)), drag([2]int{13, 16}, [2]int{14, 16}, [2]int{14, 17}), wait(300),
						tap("mp_bsel"), wait(600)),
					check: func(p *game.Project) bool { return len(p.Map.Tiles) == 1 && p.Map.Tiles[0][0] == game.ChrComp }},
				{edit: edMap, open: []string{"mp.Blocks"},
					text: tx("Now stamp it: click the block, take the block tool (key 2) and click on the map. With “Blocks on the block raster” they snap to a grid; without it you place them freely.",
						"Jetzt stempeln: Klicke den Block an, nimm das Block-Werkzeug (Taste 2) und klicke auf die Karte. Mit „Blöcke am Blockraster einrasten“ sitzen sie in einem Raster, ohne den Haken setzt du sie frei."),
					begin: func(g *App) { g.mp.snap = false },
					ops:   script(tap("mp_blk0"), tap("mp_t"+itoa(mapBlock)), tapCell(20, 16), wait(200), tapCell(24, 16), wait(200), tapCell(28, 16), wait(500)),
					check: func(p *game.Project) bool {
						return p.Map.At(20, 16) == game.ChrComp && p.Map.At(28, 16) == game.ChrComp
					}},
				{edit: edMap, open: []string{"mp.BlockEd"},
					text: tx("In the block editor below you give the block a name, exchange single characters (choose one in the set, click into the block) and give it several pictures. How a block moves: “Steam, fire, blinking lights”.",
						"Im Block-Editor darunter gibst du dem Block einen Namen, tauschst einzelne Zeichen (im Zeichensatz wählen, in den Block klicken) und gibst ihm mehrere Bilder. Wie sich ein Block bewegt: „Dampf, Feuer, blinkende Lichter“."),
					ops:   script(tap("mp_bname"), typed("COMPUTER", "COMPUTER"), wait(700)),
					check: func(p *game.Project) bool { return p.Map.TileName(0) == "COMPUTER" }},
			}},
		{id: "pngchars", cat: 1, help: "mapeditor", sections: []string{"mp.Set"}, title: tx("Import characters from PNG pictures", "Zeichen aus PNG-Bildern importieren"),
			sub:  tx("Walls, ladders, machines as 8 × 8 pixels", "Wände, Leitern, Maschinen als 8 × 8 Pixel"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("In the map editor (F9), below the character set, click “From pictures (PNG)”. The picture is cut into 8 × 8 pixels; on the right you see how it looks as characters. Only free characters are used, equal ones once. Several pictures can be added at once.",
						"Klicke im Map-Editor (F9) unter dem Zeichensatz auf „Aus Bildern (PNG)“. Das Bild wird in 8 × 8 Pixel zerschnitten, rechts daneben siehst du, wie es als Zeichen aussieht. Nur freie Zeichen werden benutzt, gleiche nur einmal. Du kannst mehrere Bilder auf einmal dazunehmen."),
					ops: script(to("mp_png"), wait(500), do(func(g *App) { g.openTiles(g.howTiles()) }), wide(), wait(2200), tap("tl_ok"), wait(500),
						tapCell(12, 14), wait(200)),
					check: func(p *game.Project) bool { return len(p.Map.Tiles) == 1 && p.Map.At(12, 14) >= 64 }},
				{edit: edMap, open: []string{"mp.Blocks"},
					text: tx("After the import the picture hangs on the mouse: every click stamps it. It is kept as a block too, for later. Pictures of an animation side by side in one file become one moving block.",
						"Nach dem Import hängt das Bild an der Maus: Jeder Klick stempelt es. Es bleibt auch als Block erhalten, für später. Bilder einer Animation nebeneinander in einer Datei werden ein bewegter Block."),
					begin: func(g *App) { g.mp.snap = false },
					ops:   script(tap("mp_blk0"), tap("mp_t"+itoa(mapBlock)), tapCell(20, 14), wait(200), tapCell(24, 12), wait(700)),
					check: func(p *game.Project) bool { return p.Map.At(24, 12) >= 64 }},
			}},
		{id: "anim", cat: 1, help: "mapeditor", sections: []string{"mp.BlockEd"}, title: tx("Steam, fire, blinking lights", "Dampf, Feuer, blinkende Lichter"),
			sub:  tx("Characters and blocks with several pictures or colours", "Zeichen und Blöcke mit mehreren Bildern oder Farben"),
			base: room("steam", "goal"),
			steps: []howStep{
				{open: []string{"ge.CharProps"},
					text: tx("Draw the pictures of the movement as characters one after the other in the set. Then choose the first one and set “Animation” to the number of pictures: every cell with this character moves, on the map and in the game. Below is how long each picture shows.",
						"Zeichne die Bilder der Bewegung als Zeichen hintereinander in den Zeichensatz. Wähle dann das erste und stell „Animation“ auf die Zahl der Bilder: Jede Zelle mit diesem Zeichen bewegt sich, auf der Karte und im Spiel. Darunter steht, wie lange jedes Bild zu sehen ist."),
					begin: func(g *App) { g.ge.tool = geSelect },
					ops:   script(tapCell(12, 17), tapN("ge_anf+", 2), wait(300), tapCell(12, 16), tapN("ge_anf+", 2), wait(1800)),
					check: func(p *game.Project) bool {
						return p.Map.AnimOf(game.ChrSteam) != nil && p.Map.AnimOf(game.ChrSteam+3) != nil
					}},
				{open: []string{"ge.CharProps"},
					text: tx("A blinking light needs no further pictures: set “Colours” to 2 or more, click a place and choose its colour. Here the arrow at the exit blinks.",
						"Ein blinkendes Licht braucht keine weiteren Bilder: Stell „Farben“ auf 2 oder mehr, klicke einen Platz an und wähle seine Farbe. Hier blinkt der Pfeil am Ausgang."),
					begin: func(g *App) { g.ge.tool = geSelect },
					ops:   script(tapCell(33, 17), tapN("ge_acn+", 1), tap("ge_acc1"), tap("ge_acp1"), wait(300), cell(33, 17), wait(1800)),
					check: func(p *game.Project) bool { return p.Map.ColAnimOf(game.ChrGoal) != nil }},
				{text: tx("In the game both go on by themselves. Up to 16 characters can have pictures and 15 can change colours. Whole blocks can move too: in the map editor give a block 2 to 8 pictures, each with its own time.",
					"Im Spiel läuft beides von selbst. Bis zu 16 Zeichen können Bilder haben und 15 ihre Farben wechseln. Auch ganze Blöcke können sich bewegen: Gib im Map-Editor einem Block 2 bis 8 Bilder, jedes mit eigener Dauer."),
					ops: script(show("F5", "F5"), play("R60 .60 R70 .60"))},
			}},
		{id: "rooms", cat: 1, help: "rooms", sections: []string{"mp.Rooms"}, title: tx("More rooms", "Mehr Räume"),
			sub:  tx("Make the map larger, go from room to room", "Die Karte vergrößern, von Raum zu Raum gehen"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Rooms"},
					text: tx("The map consists of rooms, each as large as the play field; yellow lines show them. In the map editor (F9) you set under “Rooms” how many there are across and down. New rooms come at the right and at the bottom.",
						"Die Karte besteht aus Räumen, jeder so groß wie das Spielfeld; gelbe Linien zeigen sie. Im Map-Editor (F9) stellst du unter „Räume“ ein, wie viele es waagerecht und senkrecht sind. Neue Räume kommen rechts und unten dazu."),
					begin: func(g *App) { g.mp.zoom = 1 },
					ops:   script(wide(), tapN("mp_rx+", 1), wait(500), tapN("mp_ry+", 1), wait(300), wide(), wait(400)),
					check: func(p *game.Project) bool { return p.Map.W == 120 && p.Map.H == 40 }},
				{text: tx("Walking out of the picture leads into the neighbouring room, when no wall is in the way. Falling through a hole or climbing a ladder does the same up and down. F4 shows all rooms as an overview: copy, exchange, test from there.",
					"Wer aus dem Bild läuft, kommt in den Nachbarraum, wenn keine Mauer im Weg ist. Durch ein Loch fallen oder eine Leiter hochklettern geht genauso nach unten und oben. F4 zeigt alle Räume als Übersicht: kopieren, tauschen, von dort testen."),
					ops: script(show("F4", "F4"), do(func(g *App) { g.openRooms() }), wideFor(2600), do(func(g *App) { g.modal = nil }), show("F5", "F5"),
						do(func(g *App) {
							act(g.ge.p, one(32, 17), game.Action{Kind: game.ActStart, N: 1})
							g.ge.p.SetAction(game.Action{X: 4, Y: 17})
						}), play("R90 .20"))},
			}},
		// ---- doors and objects ----------------------------------------------------------------------
		{id: "door", cat: 2, help: "story", title: tx("How do doors work?", "Wie funktionieren Türen?"),
			sub:  tx("A door that a computer, a dialog or a defeated boss opens", "Eine Tür, die ein Computer, ein Dialog oder ein besiegter Boss öffnet"),
			base: room("door", "computer"),
			steps: []howStep{
				{open: howAct,
					text: tx("First what opens the door. Here it is the computer: choose the action “Story point”, number 1, tick “Use with down” and paint it over the picture of the computer. A story point is something that has happened – the game remembers it.",
						"Zuerst das, was die Tür öffnet. Hier ist es der Computer: Wähle die Aktion „Story-Punkt“, Nummer 1, setze den Haken „Benutzen mit Runter“ und male sie über das Bild des Computers. Ein Story-Punkt ist etwas, das passiert ist – das Spiel merkt es sich."),
					ops: script(tap(kindBtn(game.ActStory)), tap("ge_use"), wait(200), drag(box(13, 16, 14, 17)...), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActStory, game.HowtoComputer...) && p.ActionAt(13, 17).N == 1 && p.ActionAt(13, 17).Use
					}},
				{open: howAct,
					text: tx("Now the door: action “Door”, “Opens” from story point 1. Paint it over all cells of the door. Until then these cells are a wall; afterwards the way is free.",
						"Jetzt die Tür: Aktion „Tür“, „Öffnet“ ab Story-Punkt 1. Male sie über alle Zellen der Tür. Bis dahin sind diese Zellen eine Mauer, danach ist der Weg frei."),
					ops: script(tap(kindBtn(game.ActDoor)), to("ge_dopen"), wait(700), drag(game.HowtoDoor...), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActDoor, game.HowtoDoor...) && p.ActionAt(24, 15).N == 1
					}},
				{text: tx("Test it with F5: the door stops the player. He uses the computer with down – and the door is open.",
					"Teste es mit F5: Die Tür hält die Figur auf. Sie benutzt den Computer mit Runter – und die Tür ist offen."),
					ops: script(show("F5", "F5"), play("R110 .20 G14 .15 D8 .60 R100 .10"))},
				{open: howAct,
					text: tx("“Closes again” shuts a door behind the player: with “Opens” from the start and “Closes again” from story point 2 it is open until point 2 is reached. Below you also find doors with keys, switches and doors with their own pictures as guides of their own.",
						"„Schließt wieder“ macht eine Tür hinter der Figur zu: Mit „Öffnet“ von Anfang an und „Schließt wieder“ ab Story-Punkt 2 ist sie offen, bis Punkt 2 erreicht ist. Türen mit Schlüssel, mit Schalter und mit eigenen Bildern haben ihre eigenen Anleitungen."),
					begin: func(g *App) { g.ge.kind = game.ActDoor; g.ge.tpl.Kind = game.ActDoor },
					ops:   script(tapN("ge_dopen-", 1), wait(400), tapN("ge_dclose+", 2), wait(900))},
			}},
		{id: "doorpics", cat: 2, help: "story", title: tx("A door with its own pictures", "Eine Tür mit eigenen Bildern"),
			sub: tx("It slides open instead of simply vanishing", "Sie fährt auf, statt einfach zu verschwinden"),
			base: func(de bool) *game.Project {
				p := game.Howto(de, "door", "computer")
				act(p, game.HowtoComputer, game.Action{Kind: game.ActStory, N: 1, Use: true})
				for _, c := range game.HowtoDoor {
					p.Map.Set(c[0], c[1], 32)
				}
				p.Map.SetTileSize(1, 4)
				return p
			},
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Blocks", "mp.BlockEd", "mp.Set"},
					text: tx("Make a block of the size of the door (here 1 × 4) in the map editor (F9): “New block”, choose the character of the closed door and paint it into the block.",
						"Mache im Map-Editor (F9) einen Block in der Größe der Tür (hier 1 × 4): „Neuer Block“, das Zeichen der geschlossenen Tür wählen und in den Block malen."),
					ops:   script(tap("mp_bnew"), chr(game.ChrDoor), click1(), at("mp_bedit", 0, 0, 1, 4), click1(), at("mp_bedit", 0, 1, 1, 4), click1(), at("mp_bedit", 0, 2, 1, 4), click1(), at("mp_bedit", 0, 3, 1, 4), click1(), wait(400)),
					check: func(p *game.Project) bool { return len(p.Map.Tiles) == 1 && p.Map.Tiles[0][3] == game.ChrDoor }},
				{edit: edMap, open: []string{"mp.BlockEd", "mp.Set"},
					text: tx("Give it more pictures, here 3. Each new one begins as a copy. Picture 1 stays the closed door, the last one becomes the open door (empty), the ones between are the movement. Then tick “This block is a door”.",
						"Gib ihm mehr Bilder, hier 3. Jedes neue beginnt als Kopie. Bild 1 bleibt die geschlossene Tür, das letzte wird die offene Tür (leer), die dazwischen sind die Bewegung. Dann der Haken bei „Dieser Block ist eine Tür“."),
					ops: script(tapN("mp_bph+", 2), tap("mp_bp1"), chr(game.ChrDoorMove+1), click1(), slideGrid("mp_bedit", 1, 4),
						tap("mp_bp2"), slideGridR("mp_bedit", 1, 4), wait(300), tap("mp_bdoor"), wait(900)),
					check: func(p *game.Project) bool {
						t := p.Map
						return t.Info(0).Door && t.Phases(0) == 3 && t.Phase(0, 1).Cells[2] == game.ChrDoorMove+1 && t.Phase(0, 2).Cells[2] == 32
					}},
				{edit: edMap, open: []string{"mp.Blocks"},
					text:  tx("Stamp the block where the door belongs (key 2).", "Stemple den Block dorthin, wo die Tür hingehört (Taste 2)."),
					begin: func(g *App) { g.mp.snap = false },
					ops:   script(tap("mp_blk0"), tap("mp_t"+itoa(mapBlock)), tapCell(24, 14), wait(700)),
					check: func(p *game.Project) bool { return p.Map.At(24, 16) == game.ChrDoor }},
				{open: howAct,
					text: tx("Back in the game editor: the action “Door” on it as always – one click fills the whole block. The same works with “Gate” and “Locked door”. Without any action such a door opens and closes by itself again and again.",
						"Zurück im Game Editor: die Aktion „Tür“ darauf wie immer – ein Klick füllt den ganzen Block. Das Gleiche geht mit „Tor“ und „Verschlossene Tür“. Ganz ohne Aktion geht so eine Tür immer wieder von selbst auf und zu."),
					ops:   script(tap(kindBtn(game.ActDoor)), tapCell(24, 15), wait(700), show("F5", "F5"), play("G14 .10 D8 .50 G20 .30 R70")),
					check: func(p *game.Project) bool { return allKind(p, game.ActDoor, game.HowtoDoor...) }},
			}},
		{id: "key", cat: 2, help: "keyitems", title: tx("Key and locked door", "Schlüssel und verschlossene Tür"),
			sub:  tx("Red, blue and yellow keys", "Rote, blaue und gelbe Schlüssel"),
			base: room("door", "key"),
			steps: []howStep{
				{open: howAct,
					text: tx("Choose the action “Key”, then its colour, and click on the picture of the key on the map.",
						"Wähle die Aktion „Schlüssel“, dann seine Farbe, und klicke auf der Karte auf das Bild des Schlüssels."),
					ops: script(tap(kindBtn(game.ActKey)), tap("ge_key1"), tapCell(10, 17), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActKey, [2]int{10, 17}) && p.ActionAt(10, 17).N == 1
					}},
				{open: howAct,
					text: tx("The door gets the action “Locked door” with the same colour, on all its cells.",
						"Die Tür bekommt die Aktion „Verschlossene Tür“ mit derselben Farbe, auf allen ihren Zellen."),
					ops:   script(tap(kindBtn(game.ActLock)), tap("ge_key1"), drag(game.HowtoDoor...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActLock, game.HowtoDoor...) }},
				{text: tx("In the game: collect the key, walk against the door – it opens and the key is used up. Each door needs a key of its own.",
					"Im Spiel: Schlüssel einsammeln, gegen die Tür laufen – sie geht auf, und der Schlüssel ist verbraucht. Jede Tür braucht einen eigenen Schlüssel."),
					ops: script(show("F5", "F5"), play("R140 .20"))},
			}},
		{id: "switch", cat: 2, help: "keyitems", title: tx("Switch and gate", "Schalter und Tor"),
			sub:  tx("A switch opens gates, also in other rooms", "Ein Schalter öffnet Tore, auch in anderen Räumen"),
			base: room("door", "switch"),
			steps: []howStep{
				{open: howAct,
					text: tx("Action “Switch” with a number on the picture of the switch. By itself it works by touching; with “Use with down” the player must operate it.",
						"Aktion „Schalter“ mit einer Nummer auf das Bild des Schalters. Er wirkt beim Berühren; mit „Benutzen mit Runter“ muss die Figur ihn bedienen."),
					ops: script(tap(kindBtn(game.ActSwitch)), tap("ge_use"), tapCell(13, 17), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActSwitch, [2]int{13, 17}) && p.ActionAt(13, 17).Use
					}},
				{open: howAct,
					text: tx("Action “Gate” with the same number on all cells of the door. One switch can open many gates, in any room.",
						"Aktion „Tor“ mit derselben Nummer auf alle Zellen der Tür. Ein Schalter kann viele Tore öffnen, in jedem Raum."),
					ops:   script(tap(kindBtn(game.ActGate)), drag(game.HowtoDoor...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActGate, game.HowtoDoor...) }},
				{text: tx("In the game: stand at the switch, down, and the gate is open.", "Im Spiel: an den Schalter stellen, Runter, und das Tor ist offen."),
					ops: script(show("F5", "F5"), play("G13 .10 D8 .30 R90 .10"))},
			}},
		{id: "items", cat: 2, help: "pickups", sections: []string{"ge.Pick"}, title: tx("Things to collect", "Dinge zum Einsammeln"),
			sub:  tx("Energy, lives, grenades, ammunition", "Energie, Leben, Granaten, Munition"),
			base: room("bolt", "heart"),
			steps: []howStep{
				{open: howAct,
					text: tx("A picture on the map, an action over it: “Extra energy” on the flash, “Extra life” on the heart. “Grenades” and “Ammunition” work the same way.",
						"Ein Bild auf der Karte, eine Aktion darüber: „Extra-Energie“ auf den Blitz, „Extra-Leben“ auf das Herz. „Granaten“ und „Munition“ gehen genauso."),
					ops: script(tap(kindBtn(game.ActEnergy)), tapCell(11, 17), tap(kindBtn(game.ActLife)), tapCell(15, 17), wait(400)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActEnergy, [2]int{11, 17}) && allKind(p, game.ActLife, [2]int{15, 17})
					}},
				{open: []string{"ge.Pick"},
					text: tx("What remains of a collected thing is set under “Pickups and doors”: usually the empty character, but it can also be an empty plate or an open chest. The number of points of energy is under “Game”.",
						"Was von einem eingesammelten Ding übrig bleibt, steht unter „Pickups und Türen“: meist das leere Zeichen, es kann aber auch ein leerer Teller oder eine offene Truhe sein. Wie viel Energie es gibt, steht unter „Spiel“."),
					ops: script(tap("ge_pick0"), wait(400), to("ge_pickchars"), wait(900), show("F5", "F5"), play("R90 .20"))},
			}},
		{id: "use", cat: 2, help: "objects", title: tx("Use objects", "Gegenstände benutzen"),
			sub:  tx("Computer, recharge station – and what must happen first", "Computer, Ladestation – und was vorher passiert sein muss"),
			base: room("computer", "bolt", "goal"),
			steps: []howStep{
				{open: []string{"ge.Act", "ge.Props", "ge.CharProps"},
					text: tx("With “Use with down” an object waits until the player stands in front of it and presses down. “Looks different afterwards” exchanges its picture: choose the new character on the left first, then “Take the character above”. Here the screen lights up.",
						"Mit „Benutzen mit Runter“ wartet ein Gegenstand, bis die Figur davorsteht und Runter drückt. „Sieht danach anders aus“ tauscht sein Bild: erst links das neue Zeichen wählen, dann „Zeichen von oben nehmen“. Hier geht der Bildschirm an."),
					begin: func(g *App) { g.collapsed["ge.CharProps"] = true; g.ge.propChar = game.ChrComp + 4 },
					ops: script(tap(kindBtn(game.ActStory)), tap("ge_use"), tap("ge_change"), wait(400), tapCell(13, 16), do(func(g *App) { g.ge.propChar = game.ChrComp + 5 }), tap("ge_after"),
						tapCell(14, 16), wait(200), tap("ge_change"), drag([2]int{13, 17}, [2]int{14, 17}), wait(500)),
					check: func(p *game.Project) bool {
						a, b := p.ActionAt(13, 16), p.ActionAt(14, 16)
						return allKind(p, game.ActStory, game.HowtoComputer...) && a.Use && a.Change && a.After == game.ChrComp+4 && b.After == game.ChrComp+5 && !p.ActionAt(13, 17).Change
					}},
				{open: howAct,
					text: tx("“Works from” makes a fixed order: this exit works only from story point 1, so the computer comes first. Whoever tries it earlier gets a hint.",
						"„Funktioniert ab“ schafft eine feste Reihenfolge: Dieser Ausgang wirkt erst ab Story-Punkt 1, also kommt zuerst der Computer. Wer es früher versucht, bekommt einen Hinweis."),
					begin: func(g *App) { g.ge.tpl.Use, g.ge.tpl.Change = false, false },
					ops:   script(tap(kindBtn(game.ActGoal)), tapN("ge_need+", 1), tapCell(33, 17), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActGoal, [2]int{33, 17}) && p.ActionAt(33, 17).Need == 1
					}},
				{open: []string{"ge.Story"},
					text: tx("You type the hint under “Story and dialogs”: every story point has one that comes while it is still missing.",
						"Den Hinweis tippst du unter „Story und Dialoge“ ein: Jeder Story-Punkt hat einen, der kommt, solange er noch fehlt."),
					ops: script(tap("ge_hint"), typed("FIRST SWITCH ON THE COMPUTER!", "SCHALTE ZUERST DEN COMPUTER EIN!"), wait(500),
						show("F5", "F5"), play("R152 .110 F4 .20 G14 .10 D8 .40 G35 .60")),
					check: func(p *game.Project) bool { return p.Hints[0] != "" }},
			}},
		{id: "station", cat: 2, help: "objects", title: tx("A recharge station", "Eine Ladestation"),
			sub:  tx("Fills up energy, grenades or ammunition", "Füllt Energie, Granaten oder Munition auf"),
			base: room("station"),
			steps: []howStep{
				{open: howAct,
					text: tx("Action “Recharge station”: tick what it fills up and paint it over all cells of the picture. With “Works only once” it is empty afterwards.",
						"Aktion „Ladestation“: Haken an, was sie auffüllt, und über alle Zellen des Bildes malen. Mit „Funktioniert nur einmal“ ist sie danach leer."),
					ops: script(tap(kindBtn(game.ActStation)), to("ge_fill0"), wait(300), tap("ge_fill1"), wait(300), drag(box(13, 16, 14, 17)...), wait(700)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActStation, game.HowtoComputer...) && p.ActionAt(13, 17).Fill&game.FillGrenades != 0
					}},
			}},
		// ---- story ----------------------------------------------------------------------------------
		{id: "dialog", cat: 3, help: "story", sections: []string{"ge.Story"}, title: tx("Text boxes: a dialog", "Textboxen: einen Dialog anlegen"),
			sub:  tx("Place a story point and write its text", "Einen Story-Punkt setzen und seinen Text schreiben"),
			base: room("flag"),
			steps: []howStep{
				{open: howAct,
					text: tx("A text box belongs to a story point. Choose the action “Story point”, number 1, and paint it where the text should appear: when the player touches the cell. With “Use with down” he must press down there.",
						"Eine Textbox gehört zu einem Story-Punkt. Wähle die Aktion „Story-Punkt“, Nummer 1, und male sie dorthin, wo der Text kommen soll: wenn die Figur die Zelle berührt. Mit „Benutzen mit Runter“ muss sie dort Runter drücken."),
					ops:   script(tap(kindBtn(game.ActStory)), drag([2]int{14, 16}, [2]int{14, 17}), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActStory, [2]int{14, 16}, [2]int{14, 17}) }},
				{open: []string{"ge.Story"},
					text: tx("On the right under “Story and dialogs” choose the same number and type the text. Long texts are split into pages by themselves; “//” begins a new page where you want it. The C64 shows capital letters.",
						"Rechts unter „Story und Dialoge“ wählst du dieselbe Nummer und tippst den Text. Lange Texte werden von selbst auf Seiten verteilt; „//“ beginnt eine neue Seite, wo du es willst. Der C64 zeigt Großbuchstaben."),
					ops:   script(to("ge_storyn"), wait(400), tap("ge_story"), typed("HELLO! IT IS DARK IN HERE. // I MUST FIND THE EXIT.", "HALLO! HIER IST ES DUNKEL. // ICH MUSS DEN AUSGANG FINDEN."), wait(700)),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
				{text: tx("In the game the box appears at this place, once. Fire shows the next page and closes it. The next text gets story point 2, and so on: the points follow each other, so your story keeps its order.",
					"Im Spiel erscheint die Box an dieser Stelle, einmal. Feuer zeigt die nächste Seite und schließt sie. Der nächste Text bekommt Story-Punkt 2 und so weiter: Die Punkte folgen aufeinander, so behält deine Geschichte ihre Reihenfolge."),
					ops: script(show("F5", "F5"), play("R42 .150 F4 .130 F4 .20 R50"))},
			}},
		{id: "dlgbox", cat: 3, help: "story", sections: []string{"ge.Dialog"}, title: tx("Design the text boxes", "Die Textboxen gestalten"),
			sub: tx("Place, size, frame, colours", "Position, Größe, Rahmen, Farben"),
			base: func(de bool) *game.Project {
				p := game.Howto(de, "flag")
				act(p, [][2]int{{14, 16}, {14, 17}}, game.Action{Kind: game.ActStory, N: 1})
				p.Story[0] = de2(de, "HELLO! IT IS DARK IN HERE.", "HALLO! HIER IST ES DUNKEL.")
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Dialog"},
					text: tx("Under “Dialogs: place and frame” you decide how all text boxes look. First the place: in the middle, above, below, in a corner or free. Then width and height. The small picture shows it at once.",
						"Unter „Dialoge: Position und Rahmen“ bestimmst du, wie alle Textboxen aussehen. Zuerst die Position: in der Mitte, oben, unten, in einer Ecke oder frei. Dann Breite und Höhe. Das kleine Bild zeigt es sofort."),
					ops:   script(tap("ge_dlgp1"), wait(500), tap("ge_dlgp2"), wait(500), tapN("ge_dlgw-", 6), wait(700), to("ge_dlgprev"), wait(800)),
					check: func(p *game.Project) bool { return p.Dialog.Pos == 2 }},
				{open: []string{"ge.Dialog"},
					text: tx("Then the frame: eight kinds, with the colours of frame and text. “Show it large on the screen” puts the box over the screen view.",
						"Dann der Rahmen: acht Arten, dazu die Farben von Rahmen und Text. „Groß auf dem Bildschirm zeigen“ legt die Box über die Bildschirm-Ansicht."),
					ops:   script(tap("ge_dlgf3"), wait(500), tap("ge_dlgf1"), wait(400), tap("ge_dlgfc7"), wait(400), tap("ge_dlgtc1"), wait(400), tap("ge_dlgshow"), wait(300), wide(), wait(500)),
					check: func(p *game.Project) bool { return p.Dialog.Frame == 1 }},
				{edit: edDlg,
					text: tx("You can also paint the frame yourself: “Paint the frame in the PETSCII editor” opens the box. Choose a character and a colour and draw. Only the box can be painted; the text area inside stays free for the text.",
						"Du kannst den Rahmen auch selbst malen: „Rahmen im PETSCII-Editor malen“ öffnet die Box. Wähle ein Zeichen und eine Farbe und zeichne. Nur die Box lässt sich bemalen, das Textfeld darin bleibt für den Text frei."),
					ops:   script(at("pt_chars", 1, 5, 16, 16), click1(), tap("pt_col7"), dlgRow(false), dlgRow(true), wait(600), tap("edclose"), wait(500), show("F5", "F5"), play("R42 .130 F4 .30")),
					check: func(p *game.Project) bool { return p.Dialog.Frame == game.FrameOwn }},
			}},
		{id: "question", cat: 3, help: "story", title: tx("Ask a question: YES or NO", "Eine Frage stellen: YES oder NO"),
			sub: tx("The player decides whether the story goes on", "Der Spieler entscheidet, ob die Geschichte weitergeht"),
			base: func(de bool) *game.Project {
				p := game.Howto(de, "door", "flag")
				act(p, [][2]int{{14, 16}, {14, 17}}, game.Action{Kind: game.ActStory, N: 1})
				act(p, game.HowtoDoor, game.Action{Kind: game.ActDoor, N: 1})
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Story"},
					text: tx("Begin the last page of a dialog with a question mark. The game then offers YES and NO. Here the door behind it opens from story point 1.",
						"Beginne die letzte Seite eines Dialogs mit einem Fragezeichen. Das Spiel bietet dann YES und NO an. Hier öffnet sich dahinter die Tür ab Story-Punkt 1."),
					ops:   script(tap("ge_story"), typed("THE DOOR IS LOCKED. // ?SHALL I OPEN IT", "DIE TUER IST ZU. // ?SOLL ICH SIE OEFFNEN"), wait(700)),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
				{text: tx("Joystick left and right choose, fire answers. Only YES counts the story point as reached and opens the door. After NO the player can come back and answer again.",
					"Joystick links und rechts wählen, Feuer antwortet. Nur YES zählt den Story-Punkt als erreicht und öffnet die Tür. Nach NO kann die Figur wiederkommen und neu antworten."),
					ops: script(show("F5", "F5"), play("R42 .90 F4 .100 R4 .30 L4 .30 F4 .20 R90"))},
			}},
		{id: "talk", cat: 3, help: "enemies", title: tx("Someone to talk to", "Jemand zum Reden"),
			sub:  tx("A figure that stands there and tells the player something", "Eine Figur, die dasteht und dem Spieler etwas erzählt"),
			base: room("flag"),
			steps: []howStep{
				{open: howAct,
					text: tx("A figure with a dialog is an “enemy” that does nothing: choose the type with its pictures and the behaviour “Stands there (dialog)”, then the story point. Without “Can be shot” nothing happens to it.",
						"Eine Figur mit Dialog ist ein „Gegner“, der nichts tut: Wähle den Typ mit seinen Bildern und das Verhalten „Steht nur da (Dialog)“, dann den Story-Punkt. Ohne „Kann erschossen werden“ passiert ihr nichts."),
					ops: script(tap(kindBtn(game.ActEnemy)), tapN("ge_p_Enemy type+", 2), tap("ge_ai"+itoa(game.AIStory)), to("ge_p_Story point"), wait(400), tapCell(17, 17), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActEnemy, [2]int{17, 17}) && p.ActionAt(17, 17).AI == game.AIStory
					}},
				{open: []string{"ge.Story"},
					text:  tx("Its text is the dialog of this story point. Touching the figure brings it.", "Ihr Text ist der Dialog dieses Story-Punkts. Wer die Figur berührt, bekommt ihn."),
					ops:   script(tap("ge_story"), typed("GOOD THAT YOU ARE HERE! TAKE CARE.", "GUT, DASS DU DA BIST! PASS AUF DICH AUF."), wait(500), show("F5", "F5"), play("R60 .130 F4 .30")),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
			}},
		// ---- figures ------------------------------------------------------------------------------------
		{id: "hero", cat: 4, help: "sprites", sections: []string{"ge.Figures"}, title: tx("Give the player his pictures", "Der Spielfigur ihre Bilder geben"),
			sub: tx("Poses, one or two sprites high", "Posen, ein oder zwei Sprites hoch"),
			base: func(de bool) *game.Project {
				p := game.Howto(de)
				p.Hero.Poses[game.PoseRun] = nil
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Figures"},
					text: tx("Under “Player, enemies, shots” every pose has places for its pictures. Click a sprite, then the place – or the other way round. Here running gets its pictures. Draw him looking to the right only: the game mirrors them for the left.",
						"Unter „Spieler, Gegner, Schüsse“ hat jede Pose Plätze für ihre Bilder. Klicke ein Sprite an, dann den Platz – oder umgekehrt. Hier bekommt das Laufen seine Bilder. Zeichne die Figur nur nach rechts: Das Spiel spiegelt sie für links."),
					begin: func(g *App) { g.ge.figure = 0 },
					ops: script(sprite(1), click1(), tap("ge_ps1_0"), sprite(2), click1(), tap("ge_ps1_1"), sprite(3), click1(), tap("ge_ps1_2"),
						do(func(g *App) { g.ge.p.Hero.Poses[game.PoseRun] = []int{1, 2, 3, 4, 5, 6} }), wait(900)),
					check: func(p *game.Project) bool { return len(p.Hero.Poses[game.PoseRun]) == 6 }},
				{open: []string{"ge.Figures"},
					text: tx("“Legs + upper body” separates legs and upper body: so he can run and aim at the same time. Then the poses “Upper body …” are added. Empty places are no fault, the game takes the nearest pose. Right click empties a place.",
						"„Beine + Oberkörper“ trennt Beine und Oberkörper: So kann die Figur laufen und gleichzeitig zielen. Dann kommen die Posen „Oberkörper …“ dazu. Leere Plätze sind kein Fehler, das Spiel nimmt die nächste Pose. Rechtsklick leert einen Platz."),
					begin: func(g *App) { g.ge.figure = 0 },
					ops:   script(to("ge_tall1"), wait(600), to("ge_ps16_0"), wait(900), show("F5", "F5"), play("R60 RF30 RUF30 UF20 L40"))},
			}},
		{id: "figures", cat: 4, help: "figures", title: tx("Give figures their sprites", "Figuren ihre Sprites geben"),
			sub:  tx("The figure editor: all movements in one window", "Der Figuren-Editor: alle Bewegungen in einem Fenster"),
			base: room(),
			steps: []howStep{
				{open: []string{"ge.Figures"},
					text: tx("Open “Tools → Figure editor” (F10). On the left you choose the figure: the player, an enemy, a shot. In the middle every movement has a row with its pictures, on the right are all sprites. Below on the left the movement chosen runs.",
						"Öffne „Werkzeuge → Figuren-Editor“ (F10). Links wählst du die Figur: Spieler, Gegner, Schuss. In der Mitte hat jede Bewegung eine Reihe mit ihren Bildern, rechts sind alle Sprites. Unten links läuft die gewählte Bewegung."),
					ops: script(to("ge_figed"), wait(400), do(func(g *App) { g.ge.figure = 0; g.openFigures() }), wide(), wait(1800), tap("fg_f1"), wait(700), tap("modalx"), wait(300))},
				{text: tx("Click a place, then the sprites on the right one after the other: the next place follows by itself. You can also drag a sprite onto a place. Right click empties it. If “Left” stays empty, the game mirrors the pictures for “Right”.",
					"Klicke auf einen Platz und dann rechts nacheinander auf die Sprites: Der nächste Platz folgt von selbst. Du kannst ein Sprite auch auf einen Platz ziehen. Rechtsklick leert ihn. Bleibt „Links“ leer, spiegelt das Spiel die Bilder von „Rechts“."),
					begin: func(g *App) {
						g.ge.figure = 2
						g.ge.p.Enemies[1].Size = game.SizeOne
						g.openFigures()
						g.figs.row, g.figs.slot = 0, 0
					},
					ops: script(tap("fg_s0_0"), wait(300), tap("fg_p33"), wait(300), tap("fg_p34"), wait(1400), tap("modalx"), wait(300)),
					check: func(p *game.Project) bool {
						f := p.Enemies[1].Frames[game.DirRight]
						return f[0] == 33 && f[1] == 34
					}},
			}},
		{id: "pngsprites", cat: 4, help: "sprites", title: tx("Import sprites from a PNG picture", "Sprites aus einem PNG-Bild importieren"),
			sub:  tx("Sheets of other tools, large figures of two sprites", "Bögen aus anderen Tools, große Figuren aus zwei Sprites"),
			base: room(),
			steps: []howStep{
				{open: []string{"ge.Sprites"},
					text: tx("Under “Sprites” click “From a picture (PNG)” (or drop the file onto the window). The sprites lie side by side without gaps. The program finds out by itself whether they are single ones (24 × 21) or figures of two sprites (48 × 42), one above the other or side by side. Green ones are imported; a click leaves one out. They come behind the sprites already there.",
						"Klicke unter „Sprites“ auf „Aus einem Bild (PNG)“ (oder zieh die Datei ins Fenster). Die Sprites liegen ohne Trenner nebeneinander. Das Programm erkennt selbst, ob es einzelne sind (24 × 21) oder Figuren aus zwei Sprites (48 × 42), übereinander oder nebeneinander. Grüne werden importiert, ein Klick lässt eines weg. Sie kommen hinter die vorhandenen Sprites."),
					ops: script(to("ge_sprpng"), wait(500), do(func(g *App) { g.openSheet(g.howSheet()) }), wide(), wait(2200), tap("sh_ok"), wait(600)),
					check: func(p *game.Project) bool {
						return len(p.Sprites) == 56+8 && game.IsPair(p.Sprites, 56)
					}},
				{open: []string{"ge.Figures"},
					text: tx("Now give them to the player like any other sprite: a figure of two sprites is one place in the list. Sheets with 21 rows of 4 pictures need no more work: choose “Player” or an enemy already when importing, then every movement gets its pictures.",
						"Jetzt gibst du sie der Figur wie jedes andere Sprite: Eine Figur aus zwei Sprites ist ein Platz in der Liste. Bögen mit 21 Reihen zu 4 Bildern machen keine Arbeit mehr: Wähle schon beim Import „Spieler“ oder einen Gegner, dann bekommt jede Bewegung ihre Bilder."),
					begin: func(g *App) {
						g.ge.figure, g.ge.sprSel = 0, 56
						g.ge.p.Hero.Poses = [game.Poses][]int{}
						g.ge.p.Hero.SetTall(false)
					},
					ops: script(tap("ge_ps0_0"), wait(300), tap("ge_ps1_0"), wait(300),
						do(func(g *App) { g.ge.p.Hero.Poses[game.PoseRun] = []int{56, 58, 60, 62} }), wait(900), show("F5", "F5"), play("R70 .20 L40 .20")),
					check: func(p *game.Project) bool { return p.Hero.Pairs(p.Sprites) && p.Hero.Height > 30 }},
			}},
		{id: "move", cat: 4, help: "move", sections: []string{"ge.Move"}, title: tx("How the player moves", "Wie sich die Figur bewegt"),
			sub:  tx("Jump height, speed, gravity, falls, jumping on heads", "Sprunghöhe, Tempo, Schwerkraft, Stürze, Sprung auf den Kopf"),
			base: room("plat"),
			steps: []howStep{
				{open: []string{"ge.Move"},
					text: tx("Under “Player: controls and movement” you set jump height, speed and gravity. Build the platforms for it: with a jump height of 4 characters he reaches a platform 4 characters above him.",
						"Unter „Spieler: Steuerung und Bewegung“ stellst du Sprunghöhe, Tempo und Schwerkraft ein. Baue die Plattformen passend dazu: Mit Sprunghöhe 4 erreicht die Figur eine Plattform 4 Zeichen über ihr."),
					ops:   script(to("ge_mjump"), wait(300), tapN("ge_mjump+", 2), wait(300), tapN("ge_mspeed+", 2), wait(400), show("F5", "F5"), play("R20 RU40 .10 R20 U45 .20")),
					check: func(p *game.Project) bool { return p.Hero.Jump > game.Howto(false).Hero.Jump }},
				{open: []string{"ge.Move"},
					text: tx("Here you also choose the controls: jump with up and shoot with fire, or jump with fire and jump on the enemies' heads. And what a fall from high up costs: nothing, energy or a life.",
						"Hier wählst du auch die Steuerung: springen mit Hoch und schießen mit Feuer, oder springen mit Feuer und den Gegnern auf den Kopf springen. Und was ein Sturz aus großer Höhe kostet: nichts, Energie oder ein Leben."),
					ops:   script(tap("ge_ctl1"), wait(600), to("ge_fall1"), click1(), wait(700), do(func(g *App) { act(g.ge.p, one(16, 17), game.Action{Kind: game.ActEnemy, N: 1, AI: game.AIWalk}) }), show("F5", "F5"), play("R30 RF26 R20 .20")),
					check: func(p *game.Project) bool { return p.Hero.FallMode != game.Howto(false).Hero.FallMode }},
			}},
		{id: "enemy", cat: 4, help: "enemies", title: tx("Place enemies", "Gegner setzen"),
			sub:  tx("Behaviour, speed, notice and follow", "Verhalten, Tempo, entdecken und verfolgen"),
			base: room(),
			steps: []howStep{
				{open: howAct,
					text: tx("Choose the action “Enemy”, then one of the five types and its behaviour: walk to and fro, stand guard, notice the player and follow him, fly. Click on the map where he starts: the cell of his feet.",
						"Wähle die Aktion „Gegner“, dann einen der fünf Typen und sein Verhalten: hin und her laufen, Posten stehen, die Figur entdecken und verfolgen, fliegen. Klicke auf der Karte, wo er beginnt: die Zelle seiner Füße."),
					ops:   script(tap(kindBtn(game.ActEnemy)), tap("ge_ai"+itoa(game.AIGuard)), tapCell(26, 17), wait(300), tapN("ge_p_Enemy type+", 1), tap("ge_ai"+itoa(game.AIPatrolH)), tapCell(20, 9), wait(400)),
					check: func(p *game.Project) bool { return allKind(p, game.ActEnemy, [2]int{26, 17}, [2]int{20, 9}) }},
				{open: []string{"ge.Figures"},
					text: tx("What a type can do is set on the right for all of its kind: hits, damage, points, speed, how far he sees, how long he follows. Enemies are always a little slower than the player, so he can escape.",
						"Was ein Typ kann, stellst du rechts für alle seiner Art ein: Treffer, Schaden, Punkte, Tempo, wie weit er sieht, wie lange er verfolgt. Gegner sind immer etwas langsamer als die Figur, damit sie fliehen kann."),
					begin: func(g *App) { g.ge.figure = 1 },
					ops:   script(to("ge_fig1"), click1(), tapN("ge_fhits+", 1), wait(300), tap("ge_fspd1"), wait(300), tapN("ge_esight+", 2), wait(500)),
					check: func(p *game.Project) bool { return p.Enemies[0].Speed != game.Howto(false).Enemies[0].Speed }},
				{text: tx("F5: the guard walks up and down, notices the player and follows him. The drone flies its round.",
					"F5: Die Wache läuft auf und ab, entdeckt die Figur und verfolgt sie. Die Drohne fliegt ihre Runde."),
					ops: script(show("F5", "F5"), play("R40 .50 F6 .10 F6 .10 F6 .10 F6 .30"))},
			}},
		{id: "boss", cat: 4, help: "enemies", title: tx("A boss", "Ein Endboss"),
			sub:  tx("2 × 2 sprites, many hits, opens the exit when defeated", "2 × 2 Sprites, viele Treffer, öffnet besiegt den Ausgang"),
			base: room("goal"),
			steps: []howStep{
				{open: []string{"ge.Figures"},
					text: tx("A boss is an enemy type with a large size, here 2 × 2 sprites, and many hits. The tick “Boss” makes him shoot more and run faster when half of his energy is gone.",
						"Ein Boss ist ein Gegnertyp mit großer Größe, hier 2 × 2 Sprites, und vielen Treffern. Der Haken „Boss“ lässt ihn mehr schießen und schneller laufen, wenn die Hälfte seiner Energie weg ist."),
					begin: func(g *App) { g.ge.figure = 5; g.ge.p.Enemies[4].Boss = false },
					ops:   script(to("ge_esz3"), wait(500), to("ge_fhits"), wait(500), tap("ge_fboss"), wait(700)),
					check: func(p *game.Project) bool { return p.Enemies[4].Boss }},
				{open: howAct,
					text: tx("Place him: action “Enemy”, type 5, “Guard”. “Defeated: story point 1” makes his defeat count like a story point: doors open and a dialog appears. He does not come back.",
						"Setze ihn: Aktion „Gegner“, Typ 5, „Wache“. „Besiegt: Story-Punkt 1“ lässt seine Niederlage wie einen Story-Punkt zählen: Türen gehen auf, ein Dialog erscheint. Er kommt nicht wieder."),
					ops:   script(tap(kindBtn(game.ActEnemy)), tapN("ge_p_Enemy type+", 4), tap("ge_ai"+itoa(game.AIGuard)), tapN("ge_p_beaten+", 1), tapCell(22, 17), wait(500)),
					check: func(p *game.Project) bool { a := p.ActionAt(22, 17); return a != nil && a.Enemy == 4 && a.Beaten == 1 }},
				{open: howAct,
					text: tx("The exit “works from” story point 1, so only after the fight. For the HUD there is a field “Boss energy bar”. A tip: put a recharge station and a save point in front of his room.",
						"Der Ausgang „funktioniert ab“ Story-Punkt 1, also erst nach dem Kampf. Fürs HUD gibt es das Feld „Boss-Energiebalken“. Ein Tipp: Stell vor seinen Raum eine Ladestation und einen Speicherpunkt."),
					ops:   script(tap(kindBtn(game.ActGoal)), tapN("ge_need+", 1), tapCell(33, 17), wait(400), show("F5", "F5"), play("R12 F8 .6 F8 .6 F8 .6 F8 .6 F8 .6 F8 .6 F8 .10")),
					check: func(p *game.Project) bool { a := p.ActionAt(33, 17); return a != nil && a.Need == 1 }},
			}},
		{id: "sprite", cat: 4, help: "spritesed", sections: []string{"spr.Edit", "ge.Sprites"}, title: tx("Draw a sprite", "Ein Sprite zeichnen"),
			sub:  tx("Colours, tools, mirror – the sprite editor (F6)", "Farben, Werkzeuge, Spiegeln – der Sprite-Editor (F6)"),
			base: room(),
			steps: []howStep{
				{edit: edSpr, open: []string{"spr.Sprites", "spr.Colors"},
					text: tx("F6 opens the sprite editor. “Add” makes a new sprite. Choose one of the colours and draw with the left button; the right button erases. A multicolour sprite has three colours and wide pixels, a hires sprite one colour and fine ones.",
						"F6 öffnet den Sprite-Editor. „Hinzufügen“ macht ein neues Sprite. Wähle eine der Farben und zeichne mit der linken Taste, die rechte radiert. Ein Multicolor-Sprite hat drei Farben und breite Pixel, ein Hires-Sprite eine Farbe und feine."),
					ops: script(tap("sp_add"), wait(300), tap("sp_slot1"), tap("sp_t3"), drag([2]int{8, 6}, [2]int{12, 10}, [2]int{15, 14}), wait(300),
						tap("sp_slot2"), tap("sp_t0"), drag([2]int{8, 8}, [2]int{10, 8}, [2]int{12, 8}, [2]int{14, 8}), wait(300), tap("sp_slot3"), drag([2]int{8, 15}, [2]int{8, 16}), drag([2]int{14, 15}, [2]int{14, 16}), wait(300), wideFor(1500)),
					check: func(p *game.Project) bool { return len(p.Sprites) == 57 && p.Sprites[56].Data != c64.Sprite{}.Data }},
				{edit: edSpr, open: []string{"spr.Edit", "spr.Sprites"},
					text: tx("For the next picture of a movement: “Duplicate”, then change only what moves. “Mirror”, “Shift” and the overlay (O) help: it shows the picture before it faintly behind.",
						"Für das nächste Bild einer Bewegung: „Duplizieren“, dann nur ändern, was sich bewegt. Spiegeln, Verschieben und die Überlagerung (O) helfen: Sie zeigt blass dahinter das Bild davor."),
					begin: func(g *App) { g.spr.cur = len(g.spr.bank.Sprites) - 1 },
					ops:   script(tap("sp_dup"), wait(300), tap("sp_ov"), tapN("sp_su", 2), wait(300), wideFor(1500)),
					check: func(p *game.Project) bool { return len(p.Sprites) == 58 }},
			}},
		{id: "anitest", cat: 4, help: "spritesed", sections: []string{"spr.Test", "spr.Anim"}, title: tx("Test movements and large figures", "Bewegungen und große Figuren testen"),
			sub:  tx("See 1 × 2, 2 × 1 and 2 × 2 sprites move in the editor", "1 × 2, 2 × 1 und 2 × 2 Sprites im Editor in Bewegung sehen"),
			base: room(),
			steps: []howStep{
				{edit: edSpr, open: []string{"spr.Test"},
					text: tx("In the sprite editor (F6) “Big figures in motion” shows figures as the game puts them together. Go on with ▸ to the player or an enemy type, choose pose or direction and press “Play”.",
						"Im Sprite-Editor (F6) zeigt „Große Figuren animiert testen“ Figuren so, wie das Spiel sie zusammensetzt. Blättere mit ▸ zum Spieler oder zu einem Gegnertyp, wähle Pose oder Richtung und drücke „Abspielen“."),
					ops: script(tapN("sp_tfr", 1), tapN("sp_tp+", 1), wait(300), tap("sp_tplay"), wait(1500), tapN("sp_tfr", 5), wait(1500))},
				{edit: edSpr, open: []string{"spr.Test"},
					text: tx("“Show large in the middle” puts the picture in the drawing area. “Edit this picture as a group” opens its sprites as one large picture: you draw across all of them.",
						"„Groß in der Mitte zeigen“ legt das Bild in die Zeichenfläche. „Dieses Bild als Gruppe bearbeiten“ öffnet seine Sprites als ein großes Bild: Du malst über alle hinweg."),
					begin: func(g *App) { g.spr.test = sprTest{w: 1, h: 2, frames: 2, speed: 8, dir: 2, figure: 6, play: true} },
					ops:   script(tap("sp_tbig"), wait(300), wide(), wait(1200), tap("sp_tedit"), wait(300), wide(), wait(500))},
			}},
		// ---- display, sound, end ----------------------------------------------------------------------
		{id: "hud", cat: 5, help: "hud", sections: []string{"ge.HUDFields", "ge.HUDPos", "ge.HUDChars"}, title: tx("Build the display (HUD)", "Die Anzeige bauen (HUD)"),
			sub: tx("Energy bar, score, lives and your own frame", "Energiebalken, Punkte, Leben und eigener Rahmen"),
			base: func(de bool) *game.Project {
				p := game.Howto(de)
				p.HUD.Fields = nil
				return p
			},
			steps: []howStep{
				{open: []string{"ge.HUDFields"},
					text: tx("F3 shows the screen with the HUD. Choose a field on the left, its length, and click in the HUD where it belongs. The game fills the fields: energy, score, lives, grenades, boss. The right button removes one.",
						"F3 zeigt den Bildschirm mit dem HUD. Wähle links ein Feld und seine Länge und klicke im HUD dorthin, wo es hingehört. Das Spiel füllt die Felder: Energie, Punkte, Leben, Granaten, Boss. Die rechte Taste entfernt eines."),
					begin: func(g *App) { g.ge.view = 1 },
					ops:   script(tap("ge_fk"+itoa(game.FieldEnergy)), tapCell(9, 21), wait(300), tap("ge_fk"+itoa(game.FieldScore)), tapCell(20, 22), wait(300), tap("ge_fk"+itoa(game.FieldHearts)), tapCell(30, 22), wait(500)),
					check: func(p *game.Project) bool { return len(p.HUD.Fields) == 3 }},
				{edit: edPet,
					text: tx("F8 opens the HUD in the PETSCII editor: choose a character and a colour and paint letters, lines and frames. Only the HUD can be painted, the room is shown dark.",
						"F8 öffnet das HUD im PETSCII-Editor: Wähle ein Zeichen und eine Farbe und male Buchstaben, Linien und Rahmen. Nur das HUD lässt sich bemalen, der Raum ist abgedunkelt zu sehen."),
					ops:   script(tap("pt_t"+itoa(petText)), tap("pt_col7"), tapCell(27, 24), typed("LEVEL 1", "LEVEL 1"), wait(400), tap("pt_t"+itoa(petDraw)), at("pt_chars", 0, 4, 16, 16), click1(), drag(box(0, 20, 39, 20)...), wait(500)),
					check: func(p *game.Project) bool { return p.HUD.Chars[4*40+27] == 12 }},
				{text: tx("And so it looks in the game.", "Und so sieht es im Spiel aus."),
					ops: script(wide(), show("F5", "F5"), play("R40 .60"))},
			}},
		{id: "font", cat: 5, help: "fonts", sections: []string{"mp.Char"}, title: tx("Change the letters", "Die Schrift ändern"),
			sub:  tx("Characters @ to ?: the font of HUD, dialogs and title", "Zeichen @ bis ?: die Schrift von HUD, Dialogen und Titel"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set", "mp.Char"},
					text: tx("The first 64 characters of the set, framed in yellow, are the letters of the game. Choose one in the map editor (F9) and change its pixels on the left – HUD, dialogs and title show it at once. Your graphics begin at character 64.",
						"Die ersten 64 Zeichen des Satzes, gelb umrandet, sind die Buchstaben des Spiels. Wähle im Map-Editor (F9) eines und ändere links seine Pixel – HUD, Dialoge und Titel zeigen es sofort. Deine Grafik beginnt bei Zeichen 64."),
					ops:   script(chr(5), click1(), to("mp_pix"), wait(300), at("mp_pix", 7, 1, 8, 8), click1(), at("mp_pix", 7, 2, 8, 8), click1(), at("mp_pix", 7, 3, 8, 8), click1(), wait(700)),
					check: func(p *game.Project) bool { return p.Map.Chars[5] != game.Howto(false).Map.Chars[5] }},
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("“Import font” in the menu File takes only these 64 characters from a character set file. “Restore the C64 font” brings the original letters back. The character editor (F7) has more tools: rotate, italic, test text.",
						"„Schrift importieren“ im Menü Datei nimmt nur diese 64 Zeichen aus einer Zeichensatz-Datei. „C64-Schrift wiederherstellen“ holt die Originale zurück. Der Zeichen-Editor (F7) hat mehr Werkzeuge: drehen, spiegeln, Testtext."),
					ops: script(tap("menu_File"), wait(1800), do(func(g *App) { g.menuOpen = -1 }), wait(400))},
			}},
		{id: "sound", cat: 5, help: "sounds", sections: []string{"ge.Sounds", "ge.Media"}, title: tx("Sounds, music, title picture", "Sounds, Musik, Titelbild"),
			sub:  tx("Choose sounds, make your own, load a .sid file", "Sounds wählen, eigene machen, eine .sid-Datei laden"),
			base: room(),
			steps: []howStep{
				{open: []string{"ge.Sounds"},
					text: tx("Every event has a sound: click its name for the next one, ▶ plays it. (The film is silent.)",
						"Jedes Ereignis hat einen Sound: Klicke seinen Namen für den nächsten an, ▶ spielt ihn. (Der Film ist stumm.)"),
					ops:   script(tapN("ge_snd0", 2), tap("ge_sndp0"), wait(600)),
					check: func(p *game.Project) bool { return p.Sounds[0] != game.Howto(false).Sounds[0] }},
				{open: []string{"ge.Sounds"},
					text: tx("The sound generator makes new ones: choose a kind, roll the dice until you like one, choose the event and click “Use”.",
						"Der Sound-Generator macht neue: Wähle eine Art, würfle, bis dir einer gefällt, wähle das Ereignis und klicke auf „Verwenden“."),
					ops:   script(tap("ge_sgk1"), tapN("ge_sgen", 3), wait(300), tap("ge_sgev"), tap("ge_sguse"), wait(800)),
					check: func(p *game.Project) bool { return len(p.CustomSounds) == 1 }},
				{open: []string{"ge.Media"},
					text: tx("Under “Pictures and music” you load the pictures for title, game over and won – Koala, Art Studio or PNG – and the music as a .sid file. A SID file with several tunes can play another one in every room (F4).",
						"Unter „Bilder und Musik“ lädst du die Bilder für Titel, Game Over und Gewonnen – Koala, Art Studio oder PNG – und die Musik als .sid-Datei. Eine SID-Datei mit mehreren Stücken kann in jedem Raum ein anderes spielen (F4)."),
					ops: script(to("ge_pic0"), wait(700), to("ge_sid"), wait(900))},
			}},
		{id: "goal", cat: 5, help: "actions", title: tx("Exit and the end of the game", "Ausgang und Spielende"),
			sub:  tx("Win the game, or go on to another place", "Das Spiel gewinnen oder an anderer Stelle weitermachen"),
			base: room("goal"),
			steps: []howStep{
				{open: howAct,
					text: tx("The action “Goal” is an exit. “Leads to start 0” means: the game is won. With another number it leads to the start of this number, anywhere on the map – so you also make teleporters and doors into houses.",
						"Die Aktion „Ziel“ ist ein Ausgang. „Führt zu Start 0“ heißt: Das Spiel ist gewonnen. Mit einer anderen Nummer führt es zum Start dieser Nummer, irgendwo auf der Karte – so machst du auch Teleporter und Eingänge in Häuser."),
					ops: script(tap(kindBtn(game.ActGoal)), tapN("ge_p_Leads to start+", 2), tapCell(33, 17), wait(300), tap(kindBtn(game.ActStart)), to("ge_p_Number"), do(func(g *App) { g.ge.sx = 320 }), wait(300), tapCell(56, 13), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActGoal, [2]int{33, 17}) && p.ActionAt(33, 17).Target == 2 && allKind(p, game.ActStart, [2]int{56, 13}) && p.ActionAt(56, 13).N == 2
					}},
				{text: tx("In the game: the arrow leads to the platform in the next room.", "Im Spiel: Der Pfeil führt auf die Plattform im nächsten Raum."),
					ops: script(show("F5", "F5"), play("R160 .20 L30 .20"))},
			}},
		{id: "export", cat: 5, help: "files", title: tx("Export the finished game", "Das fertige Spiel exportieren"),
			sub:  tx("A .prg for the C64, VICE or an SD card", "Ein .prg für C64, VICE oder SD-Karte"),
			base: room("goal"),
			steps: []howStep{
				{open: []string{"ge.Game", "ge.Memory"},
					text: tx("Give the game its title, lives and energy under “Game”. “Memory” shows whether everything fits into the C64.",
						"Gib dem Spiel unter „Spiel“ seinen Titel, Leben und Energie. „Speicher“ zeigt, ob alles in den C64 passt."),
					ops:   script(tap("ge_title"), do(func(g *App) { g.ge.titleTF.Set("") }), typed("NIGHT WATCH", "NACHTWACHE"), wait(300), tapN("ge_lives+", 2), wait(700)),
					check: func(p *game.Project) bool { return p.Title != game.Howto(false).Title && p.Lives == 5 }},
				{open: []string{"ge.Build"},
					text: tx("“Export .prg” checks the game first: doors without a story point, exits that lead nowhere, missing sprites. Then it saves a program that runs on a real C64 and in every emulator. “Export .asm” gives the source for ACME. Ctrl+S saves the game itself (.c64jump) to go on later.",
						"„.prg exportieren“ prüft das Spiel zuerst: Türen ohne Story-Punkt, Ausgänge ins Nichts, fehlende Sprites. Dann speichert es ein Programm, das auf einem echten C64 und in jedem Emulator läuft. „.asm exportieren“ gibt den Quelltext für ACME. Strg+S speichert das Spiel selbst (.c64jump) zum Weiterbauen."),
					ops: script(tap("ge_xprg"), wideFor(3000), do(func(g *App) { g.modal = nil }), to("ge_xasm"), wait(500), show("Ctrl + S", "Strg + S"), wait(600))},
			}},
	}
}

// slideGrid paints a column of the block editor.
func slideGrid(id string, cols, rows int) []fop {
	var l []fop
	for i := 0; i < rows; i++ {
		l = append(l, at(id, 0, i, cols, rows), click1())
	}
	return l
}

func slideGridR(id string, cols, rows int) []fop {
	l := slideGrid(id, cols, rows)
	for i := range l {
		if l[i].kind == fClick {
			l[i].n = 1
		}
	}
	return l
}

// dlgRow: the top or bottom line of the dialog box in the PETSCII editor.
func dlgRow(bottom bool) fop {
	return fop{kind: fDrag, cellsOf: func(g *App) [][2]int {
		e := g.pet
		y := e.areaY
		if bottom {
			y += e.areaH - 1
		}
		return box(e.areaX, y, e.areaX+e.areaW-1, y)
	}}
}
