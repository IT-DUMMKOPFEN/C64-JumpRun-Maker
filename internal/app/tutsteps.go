package app

import (
	"c64jumprun/internal/game"
)

// The steps of the tutorial: from a bare map to the finished level of game.Tutorial. Every step
// takes its work from that level ("Show me") and compares with it.

// tutIsMap: the game open is the one of the tutorial.
func (a *App) tutIsMap() bool {
	m := a.ge.p.Map
	c := game.TutComputer[0]
	return m.W == 80 && m.H == 20 && m.At(c[0], c[1]) == a.tutFull().Map.At(c[0], c[1])
}

var tutLevel *game.Project // the finished level (see tutFull)

// tutFull: the finished level in the mode of the tutorial.
func (a *App) tutFull() *game.Project {
	if tutLevel == nil || tutLevel.Map.Multi != a.set.TutorialMC {
		tutLevel = game.Tutorial(a.set.TutorialMC, lang() == 1)
	}
	return tutLevel.Clone()
}

// tutCopy puts the actions of the finished level into these cells.
func (a *App) tutCopy(cells ...[2]int) {
	f := a.tutFull()
	var l []game.Action
	for _, c := range cells {
		if ac := f.ActionAt(c[0], c[1]); ac != nil {
			l = append(l, *ac)
		}
	}
	a.tutPut(l...)
}

func tutSteps() []tutStep {
	one := func(c [2]int) [][2]int { return [][2]int{c} }
	// a step that paints an action into cells
	// (setting: the control that must be set first)
	paint := func(kind int, setting string, title, text [2]string, cells [][2]int, ok func(ac *game.Action) bool) tutStep {
		return tutStep{title: title, text: text, cells: cells, view: 1, section: "ge.Act",
			enter: func(a *App) { a.collapsed["ge.Props"] = false },
			targetFn: func(a *App) string {
				if a.ge.kind != kind || a.ge.tool != gePaint {
					return "ge_k" + itoa(kind)
				}
				if ok != nil && !ok(&a.ge.tpl) {
					return setting
				}
				return ""
			},
			done: func(a *App) bool { return a.tutHas(cells, kind, ok) },
			show: func(a *App) { a.tutCopy(cells...) }}
	}
	// a step that gives characters their property
	prop := func(from, to int, title, text [2]string) tutStep {
		r := game.TutProps[from:to]
		return tutStep{title: title, text: text, section: "ge.CharProps", view: 1,
			enter: func(a *App) { a.ge.propChar = int(r[0].First) },
			targetFn: func(a *App) string {
				for _, q := range r {
					if c := uint16(a.ge.propChar); c >= q.First && c <= q.Last && a.ge.p.Map.Prop(c) != q.Prop {
						return "ge_prop" + itoa(int(q.Prop))
					}
				}
				return "ge_propchars"
			},
			done: func(a *App) bool {
				for _, q := range r {
					for c := q.First; c <= q.Last; c++ {
						if a.ge.p.Map.Prop(c) != q.Prop {
							return false
						}
					}
				}
				return true
			},
			show: func(a *App) {
				a.ge.push()
				for _, q := range r {
					for c := q.First; c <= q.Last; c++ {
						a.ge.p.Map.SetProp(c, q.Prop)
					}
				}
			}}
	}
	tested := func(a *App) bool { return a.ge.tests > a.tut.tests0 }
	return []tutStep{
		{title: tx("Welcome to the tutorial", "Willkommen im Tutorial"),
			text: tx("Together we make a small jump and run: two rooms, a figure with all its pictures, a guard, a computer that opens a door, and a boss in front of the exit. The map is painted already and the sprites are loaded, but nothing works yet. Do each step yourself, or click “Show me”. Move this window by its title bar; “–” folds it.",
				"Zusammen bauen wir ein kleines Jump-and-Run: zwei Räume, eine Figur mit allen Bildern, eine Wache, ein Computer, der eine Tür öffnet, und ein Boss vor dem Ausgang. Die Karte ist schon gemalt und die Sprites sind geladen, aber noch funktioniert nichts. Mach jeden Schritt selbst oder klicke auf „Zeig es mir“. Verschiebe dieses Fenster an der Titelleiste; „–“ klappt es ein.")},
		{title: tx("The screen", "Der Bildschirm"), target: "esec_ge.Act", view: 1,
			text: tx("Middle: the map. The dashed lines are the rooms; the game shows one room at a time. Left: what the characters are, and the actions you paint. Right: everything about the game. Far right: the tools. F1 opens the help at any time, Ctrl+Z undoes.",
				"In der Mitte: die Karte. Die gestrichelten Linien sind die Räume; das Spiel zeigt immer einen Raum. Links: was die Zeichen sind, und die Aktionen, die du malst. Rechts: alles zum Spiel. Ganz rechts: die Werkzeuge. F1 öffnet jederzeit die Hilfe, Strg+Z macht rückgängig.")},
		prop(0, 2, tx("1. Ground and walls", "1. Boden und Wände"),
			tx("The figure must know what carries him. Left, under “Characters”, click a grass character, then “Wall / floor”. Do the same with the second grass character and the four bricks. This counts for the whole map at once.",
				"Die Figur muss wissen, was sie trägt. Klicke links unter „Zeichen“ ein Gras-Zeichen an, dann „Wand / Boden“. Mach dasselbe mit dem zweiten Gras-Zeichen und den vier Mauersteinen. Das gilt sofort für die ganze Karte.")),
		prop(2, 5, tx("2. Platforms, ladders, spikes", "2. Plattformen, Leitern, Stacheln"),
			tx("The platform characters are “Platform (open from below)”: the figure jumps up through them. The two halves of the ladder are “Ladder”, the red spikes are “Deadly”. Key W shows or hides the colours on the map.",
				"Die Plattform-Zeichen sind „Plattform (von unten offen)“: Die Figur springt von unten hindurch. Die beiden Hälften der Leiter sind „Leiter“, die roten Stacheln „Tödlich“. Die Taste W zeigt oder versteckt die Farben auf der Karte.")),
		paint(game.ActStart, "ge_p_Number", tx("3. The start", "3. Der Start"),
			tx("Start 1 is where the game begins. Choose the action “Start” on the left (number 1) and click the marked cell. The figure stands on the bottom of his cell.",
				"Bei Start 1 beginnt das Spiel. Wähle links die Aktion „Start“ (Nummer 1) und klicke auf die markierte Zelle. Die Figur steht auf der Unterkante ihrer Zelle."),
			one(game.TutStart), func(ac *game.Action) bool { return ac.N == 1 && ac.Target == 0 }),
		{noAuto: true, title: tx("4. A first test", "4. Ein erster Test"), target: "ge_play",
			text: tx("Already playable! Press F5 (or the play button, marked). Ctrl or Enter = fire starts the game, the cursor keys are the joystick, up jumps. Without sprites the figure is a circle. Esc closes the test.",
				"Schon spielbar! Drücke F5 (oder den Play-Knopf, markiert). Strg oder Enter = Feuer startet das Spiel, die Cursortasten sind der Joystick, Hoch springt. Ohne Sprites ist die Figur ein Kreis. Esc schließt den Test."),
			done: tested, show: (*App).gameTest},
		{title: tx("5. The size of the figure", "5. Die Größe der Figur"), section: "ge.Figures", figure: 1, target: "ge_tall1",
			text: tx("Under “Player, enemies, shots” choose the size: one sprite (21 pixels) or two sprites on top of each other. With two, legs and upper body are separate: he can run and aim at the same time. Click “2 sprites high”.",
				"Unter „Spieler, Gegner, Schüsse“ wählst du die Größe: ein Sprite (21 Pixel) oder zwei Sprites übereinander. Bei zwei sind Beine und Oberkörper getrennt: Sie kann laufen und gleichzeitig zielen. Klicke auf „2 Sprites hoch“."),
			done: func(a *App) bool { return a.ge.p.Hero.Tall },
			show: func(a *App) { a.ge.push(); a.ge.p.Hero.SetTall(true) }},
		{title: tx("6. The pictures of the figure", "6. Die Bilder der Figur"), section: "ge.Figures", figure: 1, target: "ge_ps" + itoa(game.PoseStand) + "_0",
			text: tx("Every pose has places for sprites: standing, running (up to 8 pictures), jumping, climbing, ducking, aiming … Click a sprite above, then a place. Draw him looking to the right; the left side is mirrored. Try the first place, then let “Show me” fill all poses.",
				"Jede Pose hat Plätze für Sprites: Stehen, Laufen (bis zu 8 Bilder), Springen, Klettern, Ducken, Zielen … Klicke oben ein Sprite an, dann einen Platz. Male sie nach rechts schauend; die linke Seite wird gespiegelt. Probiere den ersten Platz, dann lass „Zeig es mir“ alle Posen füllen."),
			done: func(a *App) bool {
				h := &a.ge.p.Hero
				for _, ps := range []int{game.PoseStand, game.PoseRun, game.PoseClimb, game.PoseUpperStand, game.PoseAimSide, game.PoseDuck} {
					if len(h.Poses[ps]) == 0 {
						return false
					}
				}
				return true
			},
			show: func(a *App) {
				a.ge.push()
				h, f := &a.ge.p.Hero, a.tutFull()
				h.Poses = f.Hero.Poses
				h.SetTall(true)
				a.ge.p.Shot, a.ge.p.EShot = f.Shot, f.EShot
			}},
		{noAuto: true, title: tx("7. How he moves", "7. Wie sie sich bewegt"), section: "ge.Move", target: "ge_mjump",
			text: tx("Under “Player: controls and movement” you set what a jump and run lives from: jump height, speed, gravity, what a fall costs and where he starts again. Change the jump height to 6 characters, press F5 and feel the difference. Then set it back to 4: the level is made for that.",
				"Unter „Spieler: Steuerung und Bewegung“ stellst du ein, wovon ein Jump-and-Run lebt: Sprunghöhe, Tempo, Schwerkraft, was ein Sturz kostet und wo sie neu beginnt. Stell die Sprunghöhe auf 6 Zeichen, drücke F5 und spüre den Unterschied. Stell sie dann zurück auf 4: Dafür ist das Level gebaut."),
			done: tested, show: (*App).gameTest},
		{title: tx("8. Paint a platform", "8. Eine Plattform malen"), target: "ge_maped", view: 1, cells: game.TutPlatform,
			text: tx("A platform is missing at the marked cells. F9 (or the button marked) opens the map editor: choose the platform character there, paint the five cells and go back with Esc. A platform works at once, because its character has the property already.",
				"An den markierten Zellen fehlt eine Plattform. F9 (oder der markierte Knopf) öffnet den Map-Editor: Wähle dort das Plattform-Zeichen, male die fünf Zellen und geh mit Esc zurück. Die Plattform wirkt sofort, denn ihr Zeichen hat die Eigenschaft schon."),
			done: func(a *App) bool {
				for _, c := range game.TutPlatform {
					if a.ge.p.Map.Prop(a.ge.p.Map.At(c[0], c[1])) != 2 {
						return false
					}
				}
				return true
			},
			show: func(a *App) {
				a.ge.push()
				f := a.tutFull()
				for _, c := range game.TutPlatform {
					a.ge.p.Map.Set(c[0], c[1], f.Map.At(c[0], c[1]))
				}
			}},
		{title: tx("9. The pictures of the enemies", "9. Die Bilder der Gegner"), section: "ge.Figures", figure: 2, target: "ge_fig1",
			text: tx("E1 … E5 are five types of enemies with name, size, sprites, hits, damage and points. On the ground a type only needs pictures to the right. “Show me” sets ours: a guard, a drone, a soldier of 2 sprites, a long hound and a boss of 2 × 2 sprites. Click through them.",
				"E1 … E5 sind fünf Gegnertypen mit Name, Größe, Sprites, Treffern, Schaden und Punkten. Am Boden braucht ein Typ nur Bilder nach rechts. „Zeig es mir“ setzt unsere: eine Wache, eine Drohne, ein Soldat aus 2 Sprites, ein langer Hund und ein Boss aus 2 × 2 Sprites. Klick sie durch."),
			done: func(a *App) bool {
				p := a.ge.p
				return p.Enemies[0].Frames[game.DirRight][0] >= 0 && p.Enemies[4].Size == game.SizeBig && p.Enemies[4].Fourth[game.DirRight][0] >= 0
			},
			show: func(a *App) {
				a.ge.push()
				a.ge.p.Enemies = a.tutFull().Enemies
				a.ge.nameFor = -1
			}},
		paint(game.ActEnemy, "ge_ai"+itoa(game.AIGuard), tx("10. A guard", "10. Eine Wache"),
			tx("Action “Enemy”, type 1, behaviour “Guard: notices you, follows”. Click the marked cell. He walks to and fro, turns at walls and edges, and follows the player when he sees him. Other behaviours only patrol, stand on their post or fly.",
				"Aktion „Gegner“, Typ 1, Verhalten „Wache: entdeckt und verfolgt“. Klicke auf die markierte Zelle. Sie läuft hin und her, dreht an Wänden und Kanten um und verfolgt die Figur, wenn sie sie sieht. Andere Verhalten laufen nur Streife, stehen auf ihrem Posten oder fliegen."),
			one(game.TutGuard), func(ac *game.Action) bool { return ac.Enemy == 0 && ac.AI == game.AIGuard }),
		{title: tx("11. Grenades", "11. Granaten"), section: "ge.Move", target: "ge_gren", view: 1,
			text: tx("Tick “Throws grenades (space)”. Below you set the supply, how hard he throws and the explosion. In the game: space, in a high arc standing, flatter ducked.",
				"Setze den Haken bei „Wirft Granaten (Leertaste)“. Darunter stellst du Vorrat, Wurfkraft und Explosion ein. Im Spiel: Leertaste, im Stehen in hohem Bogen, geduckt flacher."),
			done: func(a *App) bool { return a.ge.p.Hero.Grenades },
			show: func(a *App) {
				a.ge.push()
				f := a.tutFull()
				a.ge.p.Hero.Grenades = true
				a.ge.p.Grenade, a.ge.p.Blast = f.Grenade, f.Blast
			}},
		paint(game.ActGren, "", tx("12. Things to collect", "12. Dinge zum Einsammeln"),
			tx("The bomb on the platform is only a picture so far. Paint the action “Grenades” over it. Extra energy, extra life, keys and ammunition work the same way: a character on the map, an action over it.",
				"Die Bombe auf der Plattform ist bisher nur ein Bild. Male die Aktion „Granaten“ darüber. Extra-Energie, Extra-Leben, Schlüssel und Munition gehen genauso: ein Zeichen auf der Karte, eine Aktion darüber."),
			one(game.TutGren), nil),
		paint(game.ActEnergy, "", tx("13. Extra energy", "13. Extra-Energie"),
			tx("The same with the yellow flash in front of the door: action “Extra energy”.",
				"Dasselbe mit dem gelben Blitz vor der Tür: Aktion „Extra-Energie“."),
			one(game.TutEnergy), nil),
		paint(game.ActStory, "ge_use", tx("14. The computer", "14. Der Computer"),
			tx("A story point is something that happens in a fixed order. Action “Story point”, number 1, and tick “Use with down”: now the player must stand in front of it and press down. Paint all four cells of the computer. “Show me” also makes its screen light up afterwards.",
				"Ein Story-Punkt ist etwas, das in fester Reihenfolge passiert. Aktion „Story-Punkt“, Nummer 1, und den Haken bei „Benutzen mit Runter“ setzen: Jetzt muss sie davorstehen und Runter drücken. Male alle vier Zellen des Computers. „Zeig es mir“ lässt danach auch seinen Bildschirm leuchten."),
			game.TutComputer, func(ac *game.Action) bool { return ac.N == 1 && ac.Use }),
		{title: tx("15. Dialogs", "15. Dialoge"), section: "ge.Story", story: 1, target: "ge_story",
			text: tx("Under “Story and dialogs” every story point has a text; “//” starts a new page. Below it is the hint that comes while something still needs this point. Type something for point 1 and point 2, or take ours. The C64 shows capital letters.",
				"Unter „Story und Dialoge“ hat jeder Story-Punkt einen Text; „//“ beginnt eine neue Seite. Darunter steht der Hinweis, der kommt, solange noch etwas diesen Punkt braucht. Tippe etwas für Punkt 1 und Punkt 2 ein oder nimm unsere Texte. Der C64 zeigt Großbuchstaben."),
			done: func(a *App) bool { return a.ge.p.Story[0] != "" && a.ge.p.Story[1] != "" },
			show: func(a *App) {
				a.ge.push()
				f := a.tutFull()
				a.ge.p.Story, a.ge.p.Hints = f.Story, f.Hints
				a.ge.storyFor, a.ge.hintFor = -1, -1
			}},
		paint(game.ActDoor, "ge_p_Open from story", tx("16. The door", "16. Die Tür"),
			tx("Action “Door”, open from story 1: a wall until the computer has been used. Paint the four marked cells on the right of the room.",
				"Aktion „Tür“, offen ab Story 1: eine Mauer, bis der Computer benutzt wurde. Male die vier markierten Zellen rechts im Raum."),
			game.TutDoor, func(ac *game.Action) bool { return ac.N == 1 }),
		paint(game.ActCheck, "", tx("17. A save point", "17. Ein Speicherpunkt"),
			tx("Now the second room. Action “Save point” on the flag: after losing a life he starts here again.",
				"Jetzt der zweite Raum. Aktion „Speicherpunkt“ auf die Fahne: Nach einem verlorenen Leben beginnt sie wieder hier."),
			one(game.TutFlag), nil),
		paint(game.ActStation, "ge_fill0", tx("18. A recharge station", "18. Eine Ladestation"),
			tx("Before a boss a recharge station is fair: action “Recharge station”, tick “Energy” and “Grenades”, use with down. Paint its four cells.",
				"Vor einem Boss ist eine Ladestation nur fair: Aktion „Ladestation“, Haken bei „Energie“ und „Granaten“, benutzen mit Runter. Male ihre vier Zellen."),
			game.TutStation, func(ac *game.Action) bool { return ac.Fill&game.FillEnergy != 0 }),
		paint(game.ActEnemy, "ge_p_beaten", tx("19. The boss", "19. Der Boss"),
			tx("Action “Enemy”, type 5, behaviour “Guard”, and “Defeated: story point 2”. Defeating him then counts like the computer: his dialog comes, and he does not return.",
				"Aktion „Gegner“, Typ 5, Verhalten „Wache“ und „Besiegt: Story-Punkt 2“. Ihn zu besiegen zählt dann wie der Computer: Sein Dialog erscheint, und er kommt nicht wieder."),
			one(game.TutBoss), func(ac *game.Action) bool { return ac.Enemy == 4 && ac.Beaten == 2 }),
		paint(game.ActGoal, "ge_need", tx("20. The exit", "20. Der Ausgang"),
			tx("Action “Goal” on the arrow: number 1, leads to start 0 (the game is won), works from story point 2. Until the boss is defeated only the hint comes.",
				"Aktion „Ziel“ auf den Pfeil: Nummer 1, führt zu Start 0 (das Spiel ist gewonnen), funktioniert ab Story-Punkt 2. Bis der Boss besiegt ist, kommt nur der Hinweis."),
			one(game.TutExit), func(ac *game.Action) bool { return ac.Target == 0 && ac.Need == 2 }),
		{title: tx("21. A blinking sign", "21. Ein blinkendes Schild"), section: "ge.CharProps", target: "ge_acn", view: 1,
			enter: func(a *App) { a.ge.propChar = game.TutCharExit },
			text: tx("The arrow shall catch the eye. It is chosen on the left: set “Colours” to 2 or more, click the places and choose the colours. With “Animation” a character shows several pictures: steam, water, fire.",
				"Der Pfeil soll auffallen. Er ist links schon gewählt: Stell „Farben“ auf 2 oder mehr, klicke die Plätze an und wähle die Farben. Mit „Animation“ zeigt ein Zeichen mehrere Bilder: Dampf, Wasser, Feuer."),
			done: func(a *App) bool { return a.ge.p.Map.ColAnimOf(game.TutCharExit) != nil },
			show: func(a *App) {
				a.ge.push()
				if ca := a.tutFull().Map.ColAnimOf(game.TutCharExit); ca != nil {
					a.ge.p.Map.SetColAnim(ca.Char, ca.Colors, ca.Speed)
				}
			}},
		{title: tx("22. The display (HUD)", "22. Die Anzeige (HUD)"), view: 2, section: "ge.HUDFields", target: "ge_fk0",
			text: tx("F3 shows the screen with the HUD. Its letters are painted already (F8 opens the PETSCII editor); now it needs fields the game fills. Choose “Energy bar” on the left and click behind ENERGY. “Show me” places all fields: energy, score, hearts, grenades, boss.",
				"F3 zeigt den Bildschirm mit dem HUD. Seine Buchstaben sind schon gemalt (F8 öffnet den PETSCII-Editor); jetzt braucht es Felder, die das Spiel füllt. Wähle links „Energiebalken“ und klicke hinter ENERGY. „Zeig es mir“ setzt alle Felder: Energie, Punkte, Herzen, Granaten, Boss."),
			done: func(a *App) bool {
				for _, f := range a.ge.p.HUD.Fields {
					if f.Kind == game.FieldEnergy {
						return true
					}
				}
				return false
			},
			show: func(a *App) { a.ge.push(); a.ge.p.HUD.Fields = a.tutFull().HUD.Fields }},
		{title: tx("23. Sounds, pictures, music", "23. Sounds, Bilder, Musik"), section: "ge.Sounds", target: "ge_snd0", view: 1,
			text: tx("Every event has a sound already. Click a sound for the next one, ▶ plays it; below is a generator for your own. Under “Pictures and music” you load a title picture and a .sid file. Nothing to do here now.",
				"Jedes Ereignis hat schon einen Sound. Klicke einen Sound an, um den nächsten zu nehmen, ▶ spielt ihn; darunter ist ein Generator für eigene. Unter „Bilder und Musik“ lädst du ein Titelbild und eine .sid-Datei. Hier ist jetzt nichts zu tun.")},
		{title: tx("24. The title", "24. Der Titel"), section: "ge.Game", target: "ge_title",
			text: tx("Give your game a name. Below are the lives, the energy and whether defeated enemies come back.",
				"Gib deinem Spiel einen Namen. Darunter stehen die Leben, die Energie und ob besiegte Gegner wiederkommen."),
			done: func(a *App) bool { return a.ge.p.Title != "" && a.ge.p.Title != game.New().Title },
			show: func(a *App) {
				a.ge.push()
				a.ge.p.Title = a.tutFull().Title
			}},
		{noAuto: true, title: tx("25. Play it", "25. Spiel es"), target: "ge_play",
			text: tx("F5: up the ladder, use the computer with down, over the spikes, through the door – then the boss. Hold fire and a direction to aim. In the menu Game you find “Test without damage”; Shift+F5 starts in the room under the mouse.",
				"F5: die Leiter hoch, den Computer mit Runter benutzen, über die Stacheln, durch die Tür – dann der Boss. Halte Feuer und eine Richtung, um zu zielen. Im Menü Spiel findest du „Test ohne Schaden“; Umschalt+F5 beginnt im Raum unter der Maus."),
			done: tested, show: (*App).gameTest},
		{noAuto: true, title: tx("26. Save and export", "26. Speichern und exportieren"), section: "ge.Build", target: "ge_xprg",
			text: tx("Ctrl+S saves your game as .c64jump. “Export .prg” checks it first and makes a program for a real C64 or an emulator; “Export .asm” gives the ACME source.",
				"Strg+S speichert dein Spiel als .c64jump. „.prg exportieren“ prüft es zuerst und macht ein Programm für einen echten C64 oder einen Emulator; „.asm exportieren“ gibt den ACME-Quelltext."),
			done: func(a *App) bool { return a.ge.exports > a.tut.expo0 },
			show: func(a *App) { a.gameDoExport("prg") }},
		{title: tx("Done!", "Geschafft!"),
			text: tx("Your first jump and run is ready. Go on building: a third room (map editor, “Rooms”), keys and locked doors, switches and gates, a soldier on a platform. File → New game has templates to take apart. Have fun!",
				"Dein erstes Jump-and-Run ist fertig. Bau weiter: ein dritter Raum (Map-Editor, „Räume“), Schlüssel und verschlossene Türen, Schalter und Tore, ein Soldat auf einer Plattform. Datei → Neues Spiel hat Vorlagen zum Auseinandernehmen. Viel Spaß!")},
	}
}
