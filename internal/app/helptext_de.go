package app

// helpDE: die deutsche Hilfe (gleiche Themen und Auszeichnung wie helpEN).
var helpDE = []helpTopic{
	{id: "start", group: "Erste Schritte", title: "Willkommen", body: `
# Willkommen bei C64 JumpRun Maker

**C64 JumpRun Maker** baut komplette **Jump-and-Run-Spiele für den Commodore 64**: Räume von der Seite mit Boden, Plattformen und Leitern, eine Figur, die läuft, springt, klettert, sich duckt, kriecht und schießt, dazu Gegner, Dialoge, Schlüssel, Türen, Anzeige, Sounds, Bilder und Musik. Heraus kommt ein fertiges C64-Programm (**.prg**) samt **ACME-Quelltext** (.asm).

Die Karte scrollt nicht: Das Spiel zeigt sie **Raum für Raum**. Verlässt die Figur einen Raum – zur Seite, über eine Leiter, durch ein Loch –, erscheint der Raum, der auf der Karte daneben liegt.

> Neu hier? Das **Tutorial** baut mit dir Schritt für Schritt ein kleines Spiel aus zwei Räumen. Du kannst jederzeit aufhören und später weitermachen (Menü **Hilfe**).

> Wie geht dies oder das? **F12** öffnet die **Kurzanleitungen**: 30 kleine Anleitungen mit bewegten Bildern. Das Fenster bleibt beim Arbeiten offen. Das Film-Symbol in der Überschrift eines Bereichs öffnet die Anleitung dazu.

@tutorial

## Der schnellste Einstieg

- **Datei → Neues Spiel**, eine **Vorlage** wählen, **Spiel anlegen**.
- **F5** drücken und spielen: Cursortasten = Joystick, Strg oder Enter = Feuer.
- Dann nach Lust und Laune ändern.

Die Vorlagen: **Leer** (nichts), **Plattformen** (kleine Figur, Feuer springt), **Action** (große Figur, die in alle Richtungen schießt), **Abenteuer** (jemand zum Reden, ein Computer, ein Schlüssel und eine verschlossene Tür), **Höhle** (kleine Figur, Lava, Schlüssel) und **Raumstation** (große Figur, Säure, Soldaten, Boss). Ihre Grafik ist selbst gezeichnet; du darfst sie frei verwenden.

## Ein eigenes Spiel in acht Schritten

- **Karte**: im Map-Editor malen (F9) oder aus CharPad laden.
- **Zeichen**: links festlegen, was Wand, Plattform, Leiter oder tödlich ist.
- **Start 1** auf die Karte setzen und mit F5 testen.
- **Figur**: Größe wählen und die Posen mit Sprites füllen.
- **Bewegung**: Steuerung, Sprunghöhe, Tempo, Sturz.
- **Gegner, Story-Punkte, Schlüssel, Türen** auf die Karte.
- **Anzeige (HUD), Sounds, Bilder, Musik**.
- **Speichern** (.c64jump) und **exportieren** (.prg, .asm).

-> map | Die Karte
-> chars | Wände, Plattformen und Leitern
-> sprites | Die Spielfigur
-> move | Steuerung und Bewegung
-> actions | Die Aktions-Ebene
-> enemies | Gegner-Verhalten
-> story | Story und Dialoge
-> hud | Das HUD
-> test | Testen und Export
-> play | So spielt sich das Spiel
`},
	{id: "screen", title: "Der Bildschirm", body: `
# Der Bildschirm

## Menüleiste

**Datei** (neu, öffnen, speichern, Karte und Sprites laden, exportieren), **Bearbeiten** (rückgängig, wiederholen), **Ansicht** (Karte / Bildschirm mit HUD, Zoom, Test), **Werkzeuge** (Sprite-, Zeichen- und PETSCII-Editor) und **Hilfe**. Rechts: die Sprache (EN/DE), Hell/Dunkel und Hilfe. **Beenden** steht im Menü Datei. Die Titelleiste zeigt den Modus des Spiels (Hires / Multicolor).

## Zwei Ansichten

- **Karte und Aktionen (F2)**: die ganze Karte mit der **Aktions-Ebene** darüber. Gestrichelte Linien zeigen die Räume (Abschnitte). Farbige Buchstaben markieren Aktionen (S Start, G Ziel, E Gegner, * Story-Punkt, D Tür, + Energie, L Leben), Wände, Plattformen, Leitern und tödliche Zeichen sind farbig hinterlegt (W schaltet das um).
- **Bildschirm mit HUD (F3)**: ein Raum, wie der C64 ihn zeigt, mit HUD. Hier malst du das HUD und setzt seine Felder. „Gezeigter Abschnitt“ wählt den Raum.

## Seitenleisten

- **Links**: was die Zeichen sind (Wand, Plattform, Leiter …), die Aktionen und ihre Einstellungen (Kartenansicht) oder HUD-Position, Zeichen und Felder (HUD-Ansicht). Mit dem Auswahl-Werkzeug: die Einstellungen der gewählten Zelle und ihr Kartenzeichen.
- **Rechts**: das Spiel – Karte, Titel, Leben, Energie, Farben, Speicher, Sprites, Figuren, Story, Pickups und Türen, Sounds, Bilder und Musik, Test und Export.
- Jeder Abschnitt klappt per Klick auf seinen Titel ein und aus. Die Leisten scrollen mit dem Mausrad.

## Werkzeuge (ganz rechts)

= 1  Auswahl | Zelle anklicken: ihre Aktion ändern und ihr Zeichen links zeigen
= 2  Malen | die links gewählte Aktion malen (Mauer, Tod, Plattform, Leiter und Luft per Ziehen)
= 3  Radierer | Aktionen entfernen (auch rechte Maustaste)
= 4  Ränder | Rand eines Raums schließen oder öffnen: nahe am Rand klicken
= 5  Hand | Ansicht verschieben (auch mittlere Maustaste oder Leertaste + Ziehen)

Darunter: rückgängig, wiederholen, Sprite-/Zeichen-/PETSCII-/Map-Editor (F6, F7, F8, F9), Test (F5) und Hilfe.

## Bewegen

Mausrad scrollt hoch und runter, Umschalt + Mausrad seitwärts, Strg + Mausrad zoomt (auch + und −). Die Statuszeile zeigt die Zelle unter der Maus, ihren Raum und ihre Aktion.
`},
	{id: "map", group: "Ein Spiel bauen", title: "Die Karte", body: `
# Die Karte

## CharPad-Karten

**Datei → Karte laden (CharPad .ctm)** (oder der Knopf unter **Spiel**) liest ein **CharPad**-Projekt der Versionen 4, 5, 7 und 9 in **Hires** (eine Farbe pro Zeichen) oder **Multicolor** (Farben 8–15 machen ein Zeichen mehrfarbig; Multicolor 1 und 2 kommen aus der Datei). Eine Hires-Karte in einem Multicolor-Spiel behält Hires-Zeichen (Farben 8–15 werden zu 0–7); eine Multicolor-Karte in einem Hires-Spiel erscheint in Hires. Übernommen werden die Karte, die Zeichen und die Farbe jedes Zeichens. Blöcke (Tiles) werden in Zeichen aufgelöst.

- Das Spiel nutzt **einen Zeichensatz**: höchstens **256 verschiedene Zeichen** auf der Karte (235 mit HUD links oder rechts, weil Ziffern, Energiebalken und Herz dazukommen).
- Jedes Zeichen hat **seine eigene Farbe** (Farb-RAM); Hintergrund ($D021) und Rahmen stellst du unter **Spiel** ein.
- Das Aussehen der Zeichen änderst du jederzeit im **Zeichen-Editor** (F7), die Karte selbst malst du im **Map-Editor** (F9).
-> fonts | Zeichen-Editor

## Räume (Abschnitte)

Mit HUD oben oder unten ist ein Raum **40 × 20 Zeichen** groß, mit HUD links oder rechts **30 × 25**. Eine Karte von 120 × 40 Zeichen hat also 3 × 2 = sechs Räume. Höchstens **255 Räume**. Die HUD-Position – und damit die Größe der Räume – wählst du beim Anlegen des Spiels, zusammen mit der Zahl der Räume; der **Map-Editor** (F9) fügt später Räume hinzu oder entfernt sie. Eine importierte Karte wird auf ganze Räume aufgefüllt.
-> mapeditor | Map-Editor

- An den Rändern läuft, klettert oder fällt der Spieler von Raum zu Raum.
- **Geschlossene Ränder** (Rand-Werkzeug, 4) sind Wände zwischen Räumen; mit **Zielen** und **Starts** als Ausgängen baust du Level.
-> sections | Räume, Ränder und Level

## Farben

@palette
`},
	{id: "chars", title: "Wände, Plattformen und Leitern", body: `
# Wände, Plattformen und Leitern

Was eine Zelle für die Figur ist, bestimmt ihr **Zeichen** – einmal festgelegt gilt es auf der ganzen Karte. Links unter **Zeichen: Wände, Leitern …** wählst du ein Zeichen (oder klickst mit **Auswahl (1)** eine Zelle der Karte an) und sagst, was es ist:

- **Nichts (Hintergrund)**: Die Figur läuft davor.
- **Wand / Boden**: trägt und hält von allen Seiten auf.
- **Plattform (von unten offen)**: trägt von oben; von unten springt die Figur hindurch.
- **Leiter**: zum Klettern. Ihr oberes Ende trägt wie eine Plattform.
- **Tödlich**: Berührung kostet ein Leben (Stacheln, Lava).

Die Karte zeigt die Eigenschaften farbig an; **W** schaltet das ein und aus.

## Eigenschaften malen

**Eigenschaften malen (P)** macht die Maus zum Pinsel: Wähle eine Eigenschaft und ziehe mit **gedrückter Maustaste** über die Zeichen links oder direkt über die Karte. Jedes berührte Zeichen bekommt sie; die rechte Taste nimmt sie weg.

## Einzelne Zellen anders

Die Aktionen **Mauer**, **Tod**, **Plattform**, **Leiter** und **Luft** gelten nur für ihre eine Zelle und gehen vor. Mit **Luft** wird zum Beispiel eine Wand an einer Stelle durchlässig: ein Geheimgang.

## Leitern

- **Zwei Zeichen breit** klettert es sich am besten. Eine Leiter darf durch Plattformen hindurchgehen; die Figur läuft darüber hinweg.
- Eine Leiter, die bis zum Rand des Raums reicht und im Nachbarraum weitergeht, führt dorthin.

## Maße, die passen

- Die große Figur ist 32 Pixel hoch: Sie braucht **4 freie Zeichen** über dem Boden, die kleine 3.
- Geduckt passt sie durch einen Gang von **2 Zeichen**.
- Bei Sprunghöhe 4 sollten Stufen und Plattformen **höchstens 4 Zeichen** auseinanderliegen.
- Direkt unter einem Loch in der Decke trägt eine Plattform erst ab der **dritten Zeile**.
`},
	{id: "actions", title: "Die Aktions-Ebene", body: `
# Die Aktions-Ebene

Über der Karte liegt eine zweite Ebene: **eine Aktion pro Zelle**. Wähle links eine Aktion und klicke in die Karte (Malen, 2). Die rechte Maustaste oder der Radierer (3) entfernt. Mit **Auswahl (1)** klickst du eine Zelle an, um ihre Einstellungen zu ändern. Die Figur löst eine Aktion aus, wenn ihr Körper die Zelle berührt.

- **Start** (Nummer 1–32): Start 1 ist der Spielbeginn. Die Figur steht auf der Unterkante der Zelle. **Zurück zu Ziel**: Wer diesen Start erneut berührt, kommt zurück zu diesem Ziel.
- **Ziel** (Nummer 1–32): **Führt zu Start** schickt die Figur zu diesem Start, zum Beispiel durch eine Tür in ein Haus. Ein Ziel mit Start **0** gewinnt das Spiel.
- **Gegner**: Typ 1–5, Verhalten und **Tempo**. Er steht auf der Unterkante der Zelle. Höchstens **6 Gegner pro Raum**; sie kommen zurück, wenn die Figur den Raum wieder betritt.
-> enemies | Gegner-Verhalten
- **Story-Punkt** (1–100): wirkt nur direkt nach dem Story-Punkt davor, zeigt seinen Dialog und öffnet die Türen seiner Nummer.
-> story | Story und Dialoge
- **Tür**: eine Mauer, bis Story-Punkt x erreicht ist.
- **Extra-Energie** / **Extra-Leben** / **Granaten** / **Munition**: einmal einsammelbar.
- **Ladestation**: füllt Energie, Granaten oder Munition auf.
-> objects | Gegenstände benutzen, Ladestationen
- **Schlüssel**, **Verschlossene Tür**, **Schalter**, **Tor**, **Speicherpunkt**.
-> keyitems | Schlüssel, Schalter und Speicherpunkte
- **Mauer**, **Tod**, **Plattform**, **Leiter**, **Luft**: nur für diese eine Zelle; sonst legst du das beim Zeichen fest.
-> chars | Wände, Plattformen und Leitern

> **36 Aktionen pro Raum** (Mauer, Tod, Plattform, Leiter und Luft zählen nicht). Türen, Tore und verschlossene Türen brauchen eine Aktion auf jeder ihrer Zellen – für die große Figur mindestens 4 übereinander.
`},
	{id: "sections", title: "Räume, Ränder und Level", body: `
# Räume, Ränder und Level

## Räume

Verlässt die Figur einen Raum und gibt es auf dieser Seite einen Raum, erscheint er – zur Seite, nach oben (Leiter oder Sprung durch ein Loch) und nach unten.

## Ränder

Das **Rand-Werkzeug (4)**: nahe am Rand eines Raums klicken. Eine **rote Linie** zeigt einen geschlossenen Rand; ein weiterer Klick öffnet ihn.

- **Seitlich geschlossen**: Die Figur bleibt am Rand stehen.
- **Oben geschlossen**: eine Decke. **Unten geschlossen**: ein Boden.
- Am Rand der Karte sind Seiten und Decke immer geschlossen. **Unten offen und kein Raum darunter ist ein Abgrund**: Wer hineinfällt, verliert ein Leben.

## Level mit Ausgängen

- Ein Level ist eine Gruppe von Räumen mit geschlossenen Rändern darum.
- Sein **Ausgang** ist ein **Ziel**, das zum **Start** des nächsten Levels führt.
- Ein Ziel mit Start **0** gewinnt das Spiel.
`},
	{id: "figures", title: "Der Figuren-Editor", body: `
# Der Figuren-Editor

**Werkzeuge → Figuren-Editor: die Sprites aller Bewegungen … (F10)** – oder der Knopf unter **Spieler, Gegner, Schüsse**.

- **Links** die Figuren: Spieler, fünf Gegner, Schüsse, Granate, Explosion. Darunter läuft die gewählte Bewegung groß.
- **Mitte**: eine Reihe für jede Bewegung (beim Spieler) oder Richtung (bei Gegnern) mit ihren Bildern und einer Vorschau. Große Gegner sind so zusammengesetzt, wie sie im Spiel stehen.
- **Rechts** alle Sprites. Ein grüner Punkt: Das Spiel braucht es. **Nur Sprites, die noch nicht gebraucht werden** blendet die anderen aus.

## Bilder zuweisen

1. Klicke auf einen **Platz**.
2. Klicke rechts nacheinander auf die **Sprites**: Der nächste Platz folgt von selbst.

- Oder **ziehe** ein Sprite auf einen Platz.
- **Rechtsklick** oder **Entf** leert den Platz. Die **Pfeiltasten** wählen einen anderen.
- **Strg+Z** nimmt zurück, **Strg+Y** stellt wieder her.
- Eine Figur aus zwei Sprites füllt beide Plätze auf einmal.
- **Leere** Bewegungen nehmen die nächstliegende; welche, steht in der Reihe. Bleibt **Links** leer, spiegelt das Spiel **Rechts**.

## Neue Sprites

**Aus einem Bild (PNG) …** importiert einen Bogen, **Malen (F6) …** öffnet das Sprite des gewählten Platzes im Sprite-Editor. Danach bist du wieder hier.

Tempo, Treffer und Verhalten stellst du weiter rechts im Game Editor ein.
`},
	{id: "sprites", title: "Die Spielfigur und Sprites", body: `
# Die Spielfigur und Sprites

## Sprites

**Sprites → Laden …** liest **SpritePad** (.spd, .spr), **.c64sprites** und **rohe Sprites** (.bin, .raw, .prg). **Hinzufügen …** hängt weitere an. **Im Sprite-Editor malen … (F6)** öffnet den eingebauten Editor.
-> spritesed | Sprite-Editor

Das Spiel hat Platz für etwa **158 Sprites**, gespiegelte mitgezählt.

Ins fertige Spiel kommen nur die Sprites, die es **wirklich braucht**: die der Bewegungen des Spielers (Klettern nur mit einer Leiter auf der Karte, Schießen nur mit Schüssen), die der Gegner, die auf der Karte stehen, und nur in den Richtungen, in die sie schauen. Alle anderen bleiben in deiner Datei, aber nicht im Export.

## Der Figuren-Editor

**Werkzeuge → Figuren-Editor (F10)** zeigt alle Figuren und ihre Bewegungen in einem großen Fenster.
-> figures | Der Figuren-Editor

## Sprites aus einem Bild (PNG)

**Sprites → Aus einem Bild (PNG) …** importiert Bögen aus anderen Tools; eine PNG-Datei kannst du auch ins Fenster ziehen. Die Sprites liegen ohne Trenner nebeneinander. Neue kommen immer **hinter** die vorhandenen.

- **Größe**: Das Programm erkennt einzelne Sprites (24 × 21) und **Figuren aus zwei Sprites** (48 × 42): stehend übereinander, liegend nebeneinander. Du kannst es auch selbst wählen, dazu 24 × 42, 48 × 21 und 48 × 42 aus vier Sprites.
- **Doppelt, gespiegelt**: Sind beide Blickrichtungen im Bild, wird nur eine importiert, das Spiel spiegelt die andere. Die Figuren müssen nach **rechts** schauen.
- **Klick** auf ein Bild lässt es weg. Ein roter Rahmen: Etwas passt nicht in die zwei Sprites.
- **Farben**: Alle Multicolor-Sprites teilen sich zwei Farben. **Aus dem Bild** nimmt die besten, **wie im Spiel** behält die vorhandenen und ersetzt die des Bildes.
- **Verwenden für**: Bei Bögen mit 21 Reihen zu 4 Bildern (stehen, laufen, laufen und schießen, schießen, ducken, geduckt schießen, kriechen, kriechen und schießen, springen, fallen – je links und rechts – und klettern) bekommt der Spieler oder ein Gegner gleich alle Bilder.

> Der C64 zeigt höchstens **8 Sprites auf einer Höhe**. Stehen vier große Gegner und der Spieler auf einer Höhe, verlieren sie Teile: Setze höchstens drei große Gegner auf eine Ebene.

Eine Datei fasst bis zu 512 Sprites. Ins Spiel kommen nur die, die eine Figur benutzt.

## Die Figur: ganz oder Beine + Oberkörper

Unter **Spieler, Gegner, Schüsse → Spieler** wählst du die Größe:

- **Ganze Figur**: Jede Pose ist ein Bild: ein Sprite, oder eine Figur aus zwei Sprites (bis 42 Pixel hoch oder 48 breit).
- **Beine + Oberkörper**: **Beine** und **Oberkörper** sind getrennt. So kann die Figur laufen und gleichzeitig zielen, ohne dass du jede Kombination malen musst. Geduckt und kriechend ist sie ein einzelnes Sprite. **Oberkörper** stellt ein, wie viele Zeilen das obere Sprite über den Beinen liegt.

## Posen

Unter der Größe steht jede Pose, die diese Figur braucht: Stehen, Laufen, Springen, Fallen, Klettern, Ducken, Kriechen, Zielen …

- Erst ein Sprite anklicken, dann einen Platz (oder umgekehrt). Der letzte, leere Platz hängt ein Bild an; bis zu **8 Bilder** pro Pose. Rechtsklick entfernt eines.
- Male die Figur **nach rechts schauend**. Die linke Seite spiegelt das Programm.
- Leere Posen nehmen die nächstliegende. Zum Anfangen reichen Stehen und Laufen.

## Gegner und Schüsse

Gegner haben Sprites pro Richtung (3 Bilder: 1 2 3 2), dazu **Name**, **Tempo**, **nötige Treffer**, **Schaden**, **Punkte** und **schießt auf den Spieler**. **Schuss** und **Gegnerschuss**: bis zu 4 Sprites im Wechsel.
`},
	{id: "move", title: "Steuerung und Bewegung", body: `
# Steuerung und Bewegung

Rechts unter **Spieler: Steuerung und Bewegung** stellst du ein, wie sich das Spiel anfühlt. F5 zeigt es sofort.

## Zwei Steuerungen

- **Hoch springt, Feuer schießt**: für Ballerspiele. Feuer halten und eine Richtung dazu zielt dorthin – zur Seite, nach oben, schräg nach oben und unten, in der Luft auch gerade nach unten.
- **Feuer springt (keine Schüsse)**: für Plattform- und Abenteuerspiele.

## Werte

- **Sprunghöhe** in Zeichen. Halten springt so hoch, kurz drücken niedriger.
- **Tempo** und **Kriechen** in Pixeln pro Bild.
- **Schwerkraft**: 48 ist normal, weniger schwebt, mehr fällt schwer. Die Sprunghöhe bleibt gleich.
- **Pixel je Laufbild**: nach wie vielen Pixeln beim Laufen das nächste Bild kommt.
- **Bilder pro Schuss**: So schnell schießt gehaltenes Feuer.

## Munition

Mit **Schüsse sind begrenzt** hat der Spieler nur so viele Schüsse wie eingestellt. Nachschub geben die Aktion **Munition** und eine **Ladestation**. Das HUD-Feld **Munition** zeigt den Vorrat.

## Granaten

Mit **Wirft Granaten** wirft die **Leertaste** (auf Wunsch auch der **zweite Feuerknopf**) eine Granate: im Stehen in hohem Bogen, geduckt flacher. Sie prallt von Wänden und Boden ab und explodiert nach ihrer Zeit oder sofort an einem Gegner. Die Explosion trifft alle Gegner in ihrer Reichweite, den Spieler nicht. Du stellst Vorrat, Wurfkraft, Zeit, Treffer und Reichweite ein. Die Aktion **Granaten** gibt Nachschub, das HUD-Feld **Granaten** zeigt den Vorrat. Sprites für Granate und Explosion stehen unter **Spieler, Gegner, Schüsse**.

## Sturz von weit oben

**Bewirkt nichts**, **kostet Energie** oder **kostet ein Leben** – ab der Höhe, die du einstellst, gezählt vom höchsten Punkt. Wer noch tiefer fällt, verliert mehr Energie.

## Nach einem verlorenen Leben

Die Figur beginnt wieder **am letzten Speicherpunkt oder Start** oder dort, **wo sie den Raum betreten hat**.

## Der Körper

**Höhe stehend**, **Höhe geduckt** und **Körperbreite** sind die Maße, die Wände und Gegner berühren – unabhängig davon, wie groß das Sprite gemalt ist.
`},
	{id: "enemies", title: "Gegner-Verhalten", body: `
# Gegner-Verhalten

Jeder Gegner auf der Karte hat einen **Typ** (1–5), ein **Verhalten** und auf Wunsch ein eigenes **Tempo**. Er steht auf der Unterkante seiner Zelle.

## Am Boden

- **Läuft hin und her**: kehrt an Wänden und am Ende seiner Plattform um. Er beachtet dich nicht.
- **Wache: entdeckt und verfolgt**: läuft hin und her. Sieht sie dich, verfolgt sie dich – und läuft danach weiter Streife.
- **Posten: steht, entdeckt dich**: steht an seinem Platz, verfolgt dich, wenn er dich sieht, und geht danach zurück.
- **Steht nur da (Dialog)**: jemand zum Reden. Berührung wirkt wie sein **Story-Punkt**. Mit **Kann erschossen werden** ist er verwundbar.

Alle Boden-Gegner haben Schwerkraft: In die Luft gesetzt, fallen sie herunter.

## Tempo

Jeder Gegner-Typ und jeder Gegner auf der Karte hat ein **Tempo**: **Steht**, **Langsam**, **Geht**, **Schnell** oder ein genauer Wert in Viertel-Pixeln pro Bild.

> Ein Gegner, der dich verfolgt, ist **immer langsamer als der Spieler** – egal, was eingestellt ist. Das Programm zeigt die Grenze an.

## Besiegte Gegner

Wer besiegt ist, bleibt weg – auch wenn du den Raum später wieder betrittst. Unter **Spiel** kannst du **Besiegte Gegner kommen wieder** einschalten. Das Spiel merkt sich bis zu 255 Gegner.

## Entdecken und verfolgen

Eine Wache oder ein Posten sieht dich **vor sich**, auf etwa **gleicher Höhe**, in seiner Sichtweite und nur, wenn **keine Wand** dazwischen ist. Ganz nah merkt er dich auch von hinten, und ein Treffer macht ihn aufmerksam. Beim Gegner-Typ (rechts, **Spieler, Gegner, Schüsse**) stellst du ein:

- **Sieht bis**: Sichtweite in Zeichen.
- **Verfolgt**: so viele Sekunden, nachdem er dich zuletzt gesehen hat.
- **Tempo dabei**: So schnell läuft er dann.
- **Springt**: über Stufen und Lücken, so viele Zeichen hoch (0: gar nicht).
- **Folgt über Kanten**: lässt sich fallen, statt an der Kante zu warten.

Wer **auf den Spieler schießt**, tut das als Wache oder Posten nur, wenn er dich entdeckt hat.

## Fliegend

**Fliegt links / rechts**, **hoch / runter**, **zufällig**, **und wartet**, **zum Spieler**, **vor dem Spieler weg**: Drohnen, Vögel, Geister. Sie halten nur an Wänden.

## Größe

Ein Gegner-Typ ist **1 Sprite** groß, **2 hoch**, **2 lang** oder **2 × 2**. Bei mehreren Sprites zeigt jede Richtung mehrere Reihen: oben und unten, hinten und vorn. Male ihn nach rechts schauend; **Spiegeln** macht die linke Seite.

> Der C64 zeigt 8 Sprites in einer Zeile. Ein langer Gegner oder ein 2 × 2-Boss braucht dort zwei. Mehr als 4 große Gegner in einem Raum können das Spiel verlangsamen; 2 × 2 zählt doppelt.

## Schussmuster

Für einen Gegnertyp, der schießt, wählt **Schüsse** das Muster: **auf den Spieler**, ein **Fächer aus drei**, ein **Kreuz +** oder ein **Kreuz ×**.

## Endbosse

- **Größe**: 2 × 2 Sprites sind 48 × 42 Pixel. Gib ihm viele **Treffer** (bis 250).
- **Boss**: Hat er nur noch die Hälfte seiner Treffer, läuft er mit **Tempo dann** und schießt dreimal so oft.
- **Energie**: Verlässt du den Raum, merkt sich das Spiel seine Treffer. Kommst du zurück, hat er noch genauso viel Energie.
- **Verhalten**: „Wache“ passt gut: Er entdeckt und verfolgt dich.
- **Besiegt** (an der Aktion auf der Karte): zählt als dieser Story-Punkt. Sein Dialog erscheint, Türen gehen auf, und der Boss kommt nicht wieder. Der Story-Punkt muss dabei an der Reihe sein.
- **Boss-Energiebalken**: ein HUD-Feld. Es zeigt, wie viele Treffer der Boss im Raum noch hat.

= Beispiel | Boss: „Besiegt: Story-Punkt 1“, Ausgang: „Funktioniert ab Story-Punkt 1“
`},
	{id: "story", title: "Story und Dialoge", body: `
# Story und Dialoge

## Story-Punkte

Die Story ist eine Kette von Punkten **1 bis 100**. Ein Story-Punkt (auf der Karte oder eine Figur mit Verhalten „Story“) wirkt nur **direkt nach dem davor**: 2 nach 1, 3 nach 2 … Wird er erreicht,

- erscheint sein **Dialog**,
- gehen alle **Türen** seiner Nummer auf.

## Dialoge

Unter **Story und Dialoge** wählst du den Story-Punkt und tippst seinen Text. Lange Texte werden auf Seiten verteilt. **Feuer** zeigt die nächste Seite. **//** beginnt eine neue Seite. Buchstaben erscheinen als Großbuchstaben; ä ö ü ß werden zu AE OE UE SS.

## Position und Rahmen

Unter **Dialoge: Position und Rahmen** bestimmst du, wie Dialoge aussehen:

- **Position**: in der Mitte, oben oder unten mittig, eine der vier Ecken oder frei wählbar.
- **Breite** und **Höhe** des Kastens, Text **ab links** oder **mittig**.
- **Rahmen**: dünne Linie, runde Ecken, dicke Linie, Blöcke, Muster, Sterne, gefüllt oder ohne; dazu die Farben von Rahmen und Text.
- **Rahmen im PETSCII-Editor malen …** öffnet den Kasten zum freien Gestalten, Zeichen für Zeichen.

Die Vorschau zeigt den Dialog des gewählten Story-Punkts im Raum; **Groß auf dem Bildschirm zeigen** legt ihn über die Bildschirm-Ansicht (F3).

> Der Kasten liegt über dem Raum, solange im Zeichensatz des Spiels Platz für seine Buchstaben ist. Nutzt die Karte fast alle 256 Zeichen, sind die Zeilen neben dem Kasten leer, solange der Dialog zu sehen ist.

## Fragen

Beginnt die **letzte Zeile** oder die letzte Seite (nach **//**) eines Dialogs mit **?** (zum Beispiel „?WILL YOU HELP US“), stellt die letzte Seite eine Frage mit **YES** und **NO**: Joystick links / rechts wählt, Feuer antwortet. Nur **YES** zählt den Story-Punkt als erreicht und öffnet seine Türen; nach **NO** kann der Spieler wiederkommen und neu antworten.

## Türen

Eine **Tür** ist eine Mauer, solange sie zu ist. Zwei Angaben bestimmen das nach dem Stand der Story:

- **Öffnet**: ab diesem Story-Punkt. **0** heißt: Sie ist von Anfang an offen.
- **Schließt wieder**: ab diesem Story-Punkt ist sie wieder zu. **0** heißt: nie. So fällt eine Tür hinter dem Spieler zu.

Eine offene Türzelle zeigt das Zeichen „offene Tür“ (Pickups und Türen).

## Türen mit eigenen Bildern

Schöner wird sie als **Block**: Mache im **Map-Editor** (F9) einen Block mit 2 bis 8 Bildern und kreuze **Dieser Block ist eine Tür** an. Bild 1 ist die geschlossene Tür, das letzte Bild die offene, die dazwischen sind ihre Bewegung. Stemple ihn auf die Karte und male im Game Editor die Aktion **Tür** darauf – ein Klick füllt den ganzen Block. Das Gleiche geht mit **Tor** (Schalter) und **Verschlossene Tür** (Schlüssel).

Ein Tür-Block **ohne** Aktion geht von allein auf und zu, so lange, wie die Zeiten seiner Bilder sagen. Er schließt nie, solange der Spieler darin steht.
`},
	{id: "pickups", title: "Pickups und Türen", body: `
# Pickups und Türen

- **Extra-Energie** gibt die unter **Spiel** eingestellte Energie („Extra-Energie“).
- **Extra-Leben** gibt ein Leben.
- Beide gibt es **einmal**; danach zeigt die Zelle ein Ersatz-Zeichen.

Unter **Pickups und Türen** wählst du für **Extra-Energie**, **Extra-Leben** und die **offene Tür** das Zeichen und die Farbe, die die Zelle danach zeigt: Knopf anklicken, dann ein Zeichen der Liste – es übernimmt seine Farbe aus der Karte – und die Farbe nach Wunsch ändern.

> Tipp: Zeichne Pickups als einzelne Zeichen (8 × 8). Ein Pickup aus 2 × 2 Zeichen braucht auf jeder seiner Zellen eine Aktion.
`},
	{id: "objects", title: "Gegenstände benutzen, Ladestationen", body: `
# Gegenstände benutzen, Ladestationen

## Mit Runter benutzen

Story-Punkt, Schalter, Ziel, Speicherpunkt und Ladestation wirken beim Berühren. Mit **Benutzen mit Runter** warten sie: Der Spieler stellt sich davor und drückt **Runter**. So werden sie zu Computern, Hebeln und Türen zum Hineingehen. Überall sonst duckt er sich mit Runter wie gewohnt.

- **Computer**: Zeichne ihn auf die Karte (zum Beispiel 2 × 2 Zeichen) und male auf jede seiner Zellen einen **Story-Punkt** mit derselben Nummer und **Benutzen mit Runter**. Sein Text steht unter **Story und Dialoge**.
- **Tür zum Hineingehen**: ein **Ziel** mit „Benutzen mit Runter“, das zu einem Start führt. Setzt du beim Start **Zurück zu Ziel** und ebenfalls „Benutzen mit Runter“, geht es dort zurück.

> Steht ein Gegenstand genau über einer Leiter nach unten, benutzt Runter den Gegenstand. Setze ihn besser daneben.

## Feste Reihenfolge

Story-Punkte wirken nur der Reihe nach. Schalter, Ziele und Ladestationen können mit **Funktioniert ab** ebenfalls auf einen Story-Punkt warten.

Ist etwas noch nicht dran, kommt ein **Hinweis**: der des **nächsten fehlenden** Story-Punkts, sonst der allgemeine. Beide stehen unter **Story und Dialoge**. Sind sie leer, passiert nichts.

= Beispiel | Ziel: „Funktioniert ab Story-Punkt 2“
= Hinweis bei Story-Punkt 2 | NO POWER. FIND THE COMPUTER.

## Danach anders aussehen

Story-Punkt, Schalter und einmalige Ladestation können nach dem Benutzen ein **anderes Zeichen** zeigen: ein heller Bildschirm, ein umgelegter Hebel. Wähle das Zeichen unter **Zeichen: Wände, Leitern …** und klicke **Zeichen von oben nehmen**. Das gilt für jede Zelle einzeln.

## Ladestationen

Eine **Ladestation** füllt **Energie**, **Granaten** und **Munition** auf, je nachdem, was angekreuzt ist: Energie ganz, Granaten und Munition auf den Vorrat vom Spielanfang (mindestens so viel wie ein Pickup).

- **Funktioniert nur einmal**: Danach ist sie leer. Zellen, die sich berühren, zählen als eine Station.
- Ohne Haken lädt sie immer wieder auf.
`},
	{id: "keyitems", title: "Schlüssel, Schalter und Speicherpunkte", body: `
# Schlüssel, Schalter und Speicherpunkte

## Schlüssel und verschlossene Türen

- Ein **Schlüssel** hat eine Farbe: **rot**, **blau** oder **gelb**. Wer ihn berührt, hebt ihn auf; die Zelle zeigt danach das Extra-Energie-Zeichen.
- Eine **verschlossene Tür** derselben Farbe ist eine Wand. Läuft der Spieler mit einem Schlüssel ihrer Farbe dagegen, wird der Schlüssel verbraucht und alle Türzellen dieser Farbe im Raum gehen auf (sie zeigen das Zeichen der offenen Tür). Gegner und Schüsse kommen nie durch eine verschlossene Tür.
- Das HUD-Feld **Schlüssel** zeigt die Schlüssel, die der Spieler trägt (drei Zellen, in ihren Farben).

## Schalter und Tore

- Ein **Schalter** (Nummer 1–16): Wer ihn berührt, öffnet alle **Tore** mit seiner Nummer – auch in anderen Räumen. Bis dahin sind Tore Wände, danach zeigen sie das Zeichen der offenen Tür.
- Ein Schalter kann viele Tore öffnen; gut für Rätsel: „Der Schalter im Keller öffnet die Brücke.“

## Speicherpunkte

Wer einen **Speicherpunkt** berührt, merkt ihn sich: Nach einem verlorenen Leben startet der Spieler dort (in seinem Raum), nicht an Start 1.
`},
	{id: "rooms", title: "Raumübersicht", body: `
# Raumübersicht

**F4** (Ansicht → Raumübersicht …, oder der Raster-Knopf in der Werkzeugleiste) zeigt alle Räume als kleine Bilder, so wie das Spiel sie mit HUD zeigt.

- Klick wählt einen Raum, Doppelklick zeigt ihn auf der Karte.
- **Test ab hier** startet den Spieltest in diesem Raum.
- **Kopieren** und **Hier einfügen** legen einen Raum über einen anderen: Zeichen, Aktionen (ohne Starts und Ziele), Ränder und Melodie.
- **Tauschen mit …**, dann einen anderen Raum anklicken: Die beiden Räume tauschen die Plätze.
- **Melodie des Raums** (mit einer SID-Melodie): der Song, der startet, wenn der Spieler ihn betritt.

Solange die Maus über der Karte ist, kennt der Game Editor den **Raum unter der Maus** – Umschalt+F5 startet den Test dort.

## Alle Editoren laufen mit

Sprite-, Zeichen- und Map-Editor arbeiten direkt am Spiel: Jede Änderung erscheint sofort im Game Editor, ohne Speichern oder Nachfrage.
`},
	{id: "hud", title: "Das HUD", body: `
# Das HUD

Drücke **F3** (Bildschirm mit HUD). Die **HUD-Position** wird beim Anlegen des Spiels gewählt (Datei → Neu) und bleibt fest, weil die Größe der Räume davon abhängt:

- **Oben** oder **unten**, 40 × 5 Zeichen: die **C64-Buchstaben und -Grafikzeichen** (ein eigener Zeichensatz, umgeschaltet vom Raster-Interrupt).
- **Rechts** oder **links**, 10 × 25 Zeichen: die **Zeichen der Karte** (das Programm fügt Ziffern, Energiebalken und ein Herz hinzu).

## Malen

Wähle links ein Zeichen und eine Farbe und male mit dem HUD-Werkzeug (rechte Taste nimmt auf). Viel bequemer: **Im PETSCII-Editor malen … (F8)** öffnet das HUD (oben oder unten) im PETSCII-Editor an seinem Platz auf dem Bildschirm. Dort lässt sich nur das HUD bemalen; der Raum darum ist abgedunkelt zu sehen.
-> petscii | PETSCII-Editor

## Felder

**Felder** füllt das Spiel: links eines wählen und ins HUD klicken (rechte Taste entfernt):

- **Energiebalken**, **Boss-Energiebalken** – pixelgenau, Länge 1–30.
- **Leben (Zahl)** und **Leben (Herzen)** – ein Herz pro Leben, Länge = höchstens so viele Herzen.
- **Punkte** – 6 Ziffern.
- **Story-Punkt** – 3 Ziffern.
- **Granaten**, **Munition** – je 2 Ziffern.
`},
	{id: "media", title: "Sounds, Bilder, Musik", body: `
# Sounds, Bilder, Musik

## Sounds

Jedes Ereignis – Schuss, Gegner getroffen, Gegner besiegt, Spieler getroffen, Leben verloren, Extra-Energie, Extra-Leben, Tür geht auf, Story-Punkt, nächste Dialogseite, nächster Raum, Ziel – bekommt einen Sound: einen der **14 fertigen Effekte** oder einen **eigenen Sound** (★) aus dem Sound-Generator. Dazu kommen **Spieler läuft**, **Gegner läuft**, **Spieler springt**, **Spieler landet**, **Granate geworfen**, **Explosion** und **Gegner entdeckt den Spieler**. Klick auf einen Knopf wählt den nächsten Sound („keiner“ schaltet ihn ab), **▶** spielt ihn wie der C64. Die Effekte nutzen SID-Stimme 3.

-> sounds | Sound-Generator

## Bilder

**Titel**, **Game Over** und **Gewonnen** können C64-Bilder sein: Koala, Art Studio und andere C64-Bitmap-Formate (Hires oder Multicolor). Ohne Bild zeigt das Spiel einen Textbildschirm (den Titel, „GAME OVER“, „WELL DONE!“).

## Musik

**Musik (SID) → Laden …** nimmt eine **PSID**-Melodie (einmal pro Bild aufgerufen, z. B. aus GoatTracker). Sie spielt im ganzen Spiel; die Engine liegt im Speicher dahinter. **Song** wählt einen Song der Melodie (0 = ihr Start-Song). Die Soundeffekte nutzen Stimme 3 – eine Melodie, die Stimme 3 frei lässt, klingt am besten.

**Eine Melodie pro Raum**: In der **Raumübersicht (F4)** kann jeder Raum einen eigenen Song der SID-Datei starten, wenn der Spieler ihn betritt („Melodie behalten“ lässt die laufende). Gut für einen Bossraum oder einen Kerker.
`},
	{id: "sounds", title: "Sound-Generator", body: `
# Sound-Generator

Unter **Sounds** macht der Generator **eigene Sounds** per Zufall:

- Wähle eine **Art**: **Schuss**, **Tod**, **Explosion**, **Laufen**, **Gegner-Tod** oder **Gegner-Laufen**. Jede Art hat ihren eigenen Bereich an Wellenformen, Hüllkurven, Tonhöhen und Längen.
- **Zufall** macht einen neuen Sound und spielt ihn ab. Klick so lange, bis er dir gefällt; **▶** spielt ihn noch einmal.
- **für:** das Ereignis, das ihn bekommt (von der Art vorgegeben; Klick wählt das nächste).
- **Verwenden** behält den Sound im Spiel (★ in den Listen) und gibt ihn diesem Ereignis.

**Eigene Sounds** listet sie mit **▶** und **✕** (löschen; Ereignisse damit bekommen keinen Sound). Sie werden in der .c64jump-Datei gespeichert und lassen sich jedem Ereignis zuordnen.

## Laufgeräusche

**Spieler läuft** und **Gegner läuft** klingen immer wieder, solange sich der Spieler oder ein Gegner bewegt – etwas langsamer als die Länge des Sounds. Andere Effekte haben Vorrang: Ein Laufgeräusch beginnt nur, wenn Stimme 3 frei ist.

> Alle Sounds klingen wie auf dem C64: Dieselben Werte gehen Bild für Bild in dieselben SID-Register, im Editor (▶) und im Test.
`},
	{id: "modes", title: "Hires und Multicolor", body: `
# Hires und Multicolor

Jedes Spiel ist entweder **Hires** oder **Multicolor**. Du wählst beim Anlegen des Spiels – im Fenster beim Start des Programms oder mit **Datei → Neu**, zusammen mit der HUD-Position und der Zahl der Räume –, später lässt es sich nicht mehr ändern.

## Hires

Jedes Zeichen hat 8 × 8 Pixel in **einer Farbe** (0–15) auf dem Hintergrund.

## Multicolor

- Ein Zeichen mit einer Farbe von **8–15** hat 4 × 8 **doppelt breite** Pixel in vier Farben: Hintergrund, **Multicolor 1**, **Multicolor 2** (beide für die ganze Karte, unter **Spiel**) und die Zeichenfarbe (0–7).
- Ein Zeichen mit einer Farbe von 0–7 bleibt Hires.
- Die C64-Buchstaben des HUD oben oder unten und die Dialogbox bleiben immer Hires (ihre Farben 0–7). Ein HUD links oder rechts nutzt die Zeichen der Karte und kann mehrfarbig sein.
- Karte, Bildschirm mit HUD und Zeichen-Editor zeigen die Multicolor-Zeichen.

## Sprites

**Sprites** können in beiden Spielarten Hires oder Multicolor sein (umschalten im Sprite-Editor); Sprite-Multicolor 1 und 2 teilen sich alle Sprites.
`},
	{id: "memory", title: "Speicher", body: `
# Speicher

Unter **Speicher** zeigt das Programm, wie der C64-Speicher genutzt wird: **Engine**, **Zeichensätze**, **Sprites**, **Räume**, **Dialoge**, **Bilder**, **Musik** – und wie viel noch frei ist. Alles muss unter **$B000** enden.

- Die Kartenansicht zeigt die **gepackte Größe jedes Raums**; die größten Räume werden aufgelistet.
- Räume mit wiederkehrenden Objekten (Bäume, Mauern) packen gut – typisch 100–400 Bytes pro Raum.
- Bilder brauchen am meisten (je mehrere KB); lange Dialoge summieren sich.

Ist das Spiel zu groß: weniger oder ruhigere Räume, kürzere Dialoge, weniger Bilder.
`},
	{id: "test", title: "Testen und Export", body: `
# Testen und Export

## Testen (F5)

**F5**, der Play-Knopf oder **Spiel testen** baut das Programm und startet es im **eingebauten C64-Emulator**:

= Cursortasten | Joystick in Port 2
= Strg oder Enter | Feuer (halten: zielen und schießen)
= Leertaste | Granate
= M | Ton an / aus
= Esc | Test beenden

= W | Wände, Plattformen, Leitern, tödliche Zellen und Türen, Tore, Schlösser (blau) zeigen

Der Test spielt die Soundeffekte und die Musik über den eingebauten SID, mit seinem Filter. Hörst du nichts: **Hilfe → Den Ton testen** spielt drei Effekte und nennt die Tonausgabe deines Systems.

## Test ab einem Raum

**Umschalt+F5** (oder **Spiel → Test ab diesem Raum**) startet den Test im **Raum unter der Maus** – der Spieler steht nahe seiner Mitte. **Spiel → Test ohne Schaden**: Der Spieler verliert weder Energie noch Leben, gut, um ein Level in Ruhe anzusehen. **Spiel → Wände und tödliche Zellen im Test zeigen** schaltet die Überlagerung ein (auch: W im Test).

## Prüfung vor dem Export

**Export** prüft das Spiel zuerst (auch: **Spiel → Das Spiel prüfen …**, Umschalt+F7). Die Liste zeigt Probleme: kein Start 1, kein Boden, kein Ziel, das gewinnt, Ziele und Starts, die ins Leere führen, unerreichbare Räume, Story-Punkte, die nie kommen können, verschlossene Türen ohne Schlüssel, Tore ohne Schalter, zu viele Gegner oder Aktionen in einem Raum, ein fast voller Speicher. **×** markiert ernste Probleme, **!** Warnungen. Klicke ein Problem mit **→** an, um seinen Ort auf der Karte zu sehen. **Trotzdem exportieren** exportiert mit Warnungen.

## Export

- **Export .prg** schreibt das fertige C64-Programm. LOAD und RUN auf dem C64 oder im Emulator (VICE).
- **Export .asm** schreibt den kompletten **ACME-Quelltext**: acme --cpu 6510 -f cbm -o game.prg game.asm

## Speichern

**Datei → Speichern** (Strg+S) sichert das ganze Projekt als **.c64jump** (Modus, Karte, Aktionen, Ränder, Sprites, Figuren, Story, HUD, Sounds und eigene Sounds, Bilder, Musik). Eine .c64jump- oder Sprite-Datei auf das Fenster ziehen öffnet sie bzw. fügt sie hinzu.

- Vor dem Speichern bleibt die alte Datei als **.bak** daneben erhalten.
- Alle 2 Minuten mit ungespeicherten Änderungen wird eine **automatische Sicherung** geschrieben; **Datei → Die automatische Sicherung öffnen** holt sie zurück (zum Beispiel nach einem Absturz).
- **Datei → Zuletzt geöffnet** listet die letzten Spiele.

-> play | So spielt sich das Spiel
`},
	{id: "play", title: "So spielt sich das Spiel", body: `
# So spielt sich das Spiel

Joystick in Port 2.

= Links / Rechts | laufen
= Hoch (oder Feuer, je nach Steuerung) | springen; halten = höher
= Hoch / Runter an einer Leiter | klettern
= Runter | ducken; mit einer Seite dazu kriechen
= Feuer halten + Richtung | dorthin schießen (Steuerung „Hoch springt“)
= Leertaste | Granate werfen (wenn eingeschaltet)

- **Leitern**: Von einer Leiter fällt die Figur nicht herunter, außer sie ist unten zu Ende. Knapp daneben zieht Hoch oder Runter sie in die Mitte. Im Sprung hält sie sich fest; mit **Runter** im Sprung kommt sie daran vorbei. Seite + neuer Sprung springt ab. Neben Boden oder einer Plattform steigt sie zur Seite ab.
- **Schräg nach unten zielen**: erst Feuer halten, dann schräg runter. Ohne Feuer duckt sie sich.
- **Auf der Leiter** schießt sie mit Feuer + Seite.
- Unter einer niedrigen Decke bleibt sie geduckt, bis sie Platz hat.
- Gegner und Gegnerschüsse kosten **Energie**. Keine Energie mehr, tödliche Zeichen oder ein Abgrund kosten ein **Leben**. Keine Leben mehr: **Game Over**.
- **Dialoge**: Feuer blättert weiter.
- Mit **Highscores** folgt nach dem Spiel eine Liste der 5 besten Punktzahlen.
`},
	{id: "spritesed", group: "Eingebaute Editoren", title: "Sprite-Editor", body: `
# Sprite-Editor

**Werkzeuge → Sprite-Editor: Sprites des Spiels … (F6)** öffnet den Editor mit den **Sprites des Spiels** und Multicolor 1 und 2. **Zurück zum Game Editor** (Menü Datei oder oben rechts) übernimmt die Änderungen ins Spiel – ein Schritt, den Strg+Z zurücknimmt. Unveränderte Sprites erzeugen keinen Schritt. Er arbeitet immer mit den Sprites des Spiels – Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

> Wer Sprites löscht, verschiebt die Nummern der Sprites dahinter. Plätze von Figuren, deren Sprite weg ist, werden leer.

## Sprites auf dem C64

Ein Sprite ist 24 × 21 Pixel groß (63 Bytes): **Hires** (24 × 21 in der Sprite-Farbe) oder **Multicolor** (12 × 21 doppelt breite Pixel: Sprite-Farbe plus Multicolor 1 und 2, die alle Sprites teilen). Transparente Pixel zeigen den Hintergrund.

## Malen

- Werkzeuge: **Stift** (D), **Linie** (L), **Rechteck** (R), **gefülltes Rechteck** (B), **Füllen** (F).
- Linke Taste: die gewählte Farbe; rechte Taste: transparent. **Alt+Klick** nimmt eine Farbe auf, **Umschalt** zeichnet eine gerade Linie.
- Farben **0 – 3**: transparent, Sprite-Farbe, Multicolor 1, Multicolor 2.
- **Links/rechts spiegeln** (M) malt beide Hälften, **Überlagerung** (O) zeigt ein zweites Sprite blass dahinter.
- **Bearbeiten**: spiegeln, verschieben (Alt+Pfeile), invertieren, löschen, kopieren und einfügen; **Drehen …** (Umschalt+R) um jeden Winkel, auch als Animation in die nächsten Sprites.

## Figuren aus zwei Sprites

Unter **Sprite** verbindest du ein Sprite mit dem nächsten der Liste: **darunter** oder **rechts**. Im Spiel sind beide dann ein Bild. Öffnest du den Editor mit so einer Figur, liegen beide als ein großes Bild in der Mitte.

## Sprite-Liste, Gruppen und Animation

Rechts: alle Sprites – **Hinzufügen**, **Duplizieren**, **Löschen**, **Verschieben**. **Sprite-Gruppe** bearbeitet 1 × 2 bis 4 × 4 Sprites als ein großes Bild. Links: Vorschau 1× / 2× und die **Animation** (von, bis, Tempo, Ping-Pong; Leertaste spielt).

## Große Figuren animiert testen

Links zeigt **Große Figuren animiert testen** Figuren aus mehreren Sprites in Bewegung – für große Spieler und Bosse:

- **Sprites aus der Liste**: Größe **1×2, 2×1, 2×2** bis 4 × 4, das erste Sprite, die Zahl der Bilder und die Reihenfolge in der Liste: **Bild für Bild** (alle Sprites von Bild 1, dann Bild 2 …) oder **Teil für Teil**.
- **Spieler** und **Gegner-Typen** (◂ ▸): so zusammengesetzt wie im Spiel, je Pose oder Richtung.
- **Abspielen**, ◂ ▸ blättern einzeln, **Groß in der Mitte zeigen**.
- **Dieses Bild als Gruppe bearbeiten** öffnet seine Sprites in der Mitte als ein großes Bild.

## Import und Dateien

- **Datei → Sprite-Bogen importieren (PNG) …** hängt Sprites aus einem Bild an, auch Figuren aus zwei Sprites.
-> sprites | Sprites aus einem Bild
- **Datei → Import aus dem Titelbild oder einem Bild …** schneidet Sprites aus dem Titelbild des Spiels oder einem Bild von 320 × 200 Pixeln (Rahmen, Raster aus Spalten × Zeilen, Hires/Multicolor, Hintergrund).
- **Sprites aus einer Datei importieren**: .c64sprites, SpritePad (.spd), rohe Sprites – sie ersetzen die Sprites im Editor.
- **Export**: Sprite-Datei (.c64sprites), ACME-Quelltext, Rohdaten (64 Bytes pro Sprite), PNG-Bogen.
- **Spiel speichern** (Strg+S) speichert das ganze Spiel mit den Sprites.

= D L R B F | Stift, Linie, Rechteck, gefülltes Rechteck, Füllen
= 0 – 3 | Farbe
= C | Hires / Multicolor
= X / Y | spiegeln
= I | invertieren
= M / O / G | spiegeln beim Malen, Überlagerung, Raster
= ← → | voriges / nächstes Sprite
= Leertaste | Animation abspielen
= Strg+Z / Strg+Y | rückgängig / wiederholen

> Ideen aus Spritemate (Ingo Hinterding, MIT), MagSpriteEd (Magnar Harestad, MIT) und Sprite Studio 64 (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Zeichen-Editor", body: `
# Zeichen-Editor

**Werkzeuge → Zeichen-Editor: Zeichen der Karte … (F7)** (oder **Zeichen bearbeiten …** unter **Spiel**) öffnet den Editor mit den **ersten 256 Zeichen der Karte**. **Zurück zum Game Editor** übernimmt das neue Aussehen ins Spiel – die Karte selbst bleibt gleich. Ein Schritt, den Strg+Z zurücknimmt. Er arbeitet immer mit den Zeichen der Karte; Zeichensatz-Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. Jede Änderung erscheint sofort in der Karte. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

> In einem **Hires**-Spiel ist jedes Zeichen Hires. In einem **Multicolor**-Spiel öffnet der Zeichen-Editor in Multicolor mit den Farben der Karte; dort geänderte Multicolor-Farben 1 und 2 werden ins Spiel übernommen.

## Malen

- Werkzeuge: **Stift** (D), **Linie** (L), **Rechteck** (R), **Füllen** (F). Linke Taste setzt Pixel (beginnt man auf einem gesetzten Pixel, löscht sie), rechte Taste löscht, **Umschalt** zeichnet eine gerade Linie.
- Das Zeichen wählst du rechts oder mit den Pfeiltasten. Ziehen über das Raster wählt **mehrere Zeichen**: Löschen, Invertieren, Spiegeln, Kopieren und Einfügen wirken dann auf alle.
- **Kachelgröße** 1×1, 2×1, 1×2, 2×2 bearbeitet mehrere Zeichen als eines – praktisch für 16 × 16-Kacheln.
- **Bearbeiten**: spiegeln, drehen, invertieren, verschieben (Alt+Pfeile), kopieren, einfügen, löschen, **Original** (das Zeichen aus dem C64-ROM), **Vergleich mit dem ROM** (B).
- **Testtext**: tippen und den Text in deinen Zeichen sehen.

## Import und Dateien

- **Datei → Zeichen importieren …**: aus dem Titelbild, einem Bild von 320 × 200 oder dem C64-Zeichensatz.
- **Bild → Zeichen + Karte …** macht aus einem Bild einen Zeichensatz und eine Bildschirmkarte.
- **Zeichensatz aus einer Datei importieren**: .c64font und rohe Zeichensätze (.bin, .64c). **Neu beginnen mit einem C64-Zeichensatz** nimmt den C64-Zeichensatz.
- **Export**: Zeichensatz-Datei (.c64font), ACME-Quelltext, roher Zeichensatz (2048 Bytes), PNG, Bild aller Zeichen (PNG, Art Studio, Koala).

= D L R F | Stift, Linie, Rechteck, Füllen
= Pfeiltasten | Zeichen wählen
= Alt+Pfeile | verschieben
= X / Y / T | spiegeln / drehen
= I | invertieren
= B / G | Vergleich mit ROM, Raster
= Strg+C / Strg+V | kopieren / einfügen
= Strg+Z / Strg+Y | rückgängig / wiederholen

> Ideen aus KANJI (AMID64, MIT) und dem C64 BDF font editor (garymeg, MIT).
`},
	{id: "mapeditor", title: "Map-Editor", body: `
# Map-Editor

**Werkzeuge → Map-Editor: die Karte des Spiels … (F9)** (oder **Karte bearbeiten …** unter **Spiel**) öffnet die **Karte des Spiels** – ihre Zeichen mit ihren Farben, ihre Blöcke und die Karte selbst. Er stammt aus dem Map-Editor des C64 DPainter. **Zurück zum Game Editor** übernimmt die Änderungen ins Spiel (ein Schritt, den Strg+Z zurücknimmt); **Strg+S** übernimmt sie und speichert das Spiel.

## Räume

Die gelben Linien zeigen die **Räume** des Spiels – so groß wie das Spielfeld neben dem HUD (40 × 20 oder 30 × 25 Zeichen). Das HUD liegt nie auf der Karte. Unter **Räume** stellst du ein, wie viele Räume die Karte **waagerecht** und **senkrecht** hat: Neue Räume kommen rechts und unten dazu (mit dem leeren Zeichen), entfernte gehen dort weg – samt den Aktionen darauf. Geschlossene Ränder bleiben bei ihren Räumen.

**Raum mit HUD** zeigt einen Raum so, wie ihn das Spiel zeigt, mit dem HUD: den Raum unter der Maus oder einen mit ◂ ▸ gewählten.

## Werkzeuge

= 1  Zeichen | mit dem Zeichen malen; rechte Taste radiert
= 2  Block | den Block stempeln (im Block-Raster oder frei)
= 3  Radierer | das leere Zeichen
= 4  Rechteck | ein Rechteck aufziehen, gefüllt mit dem Zeichen
= 5  Füllen | eine zusammenhängende Fläche gleicher Zeichen
= 6  Pipette | das Zeichen einer Zelle nehmen (auch Alt+Klick mit jedem Werkzeug)
= 7  Auswahl | ein Rechteck aufziehen; kopieren, ausschneiden, löschen, einfügen, Blöcke machen (Strg+B)
= 8  Ansicht verschieben | auch mit der mittleren Maustaste oder Leertaste
= C  Farbpinsel | nur die Farbe der Felder ändern

## Farbe auf der Karte

Jedes Feld der Karte kann seine **eigene Farbe** haben – dieselben Steine hier dunkelgrau, dort hellgrau. Unter **Farbe auf der Karte** wählst du die Farbe, mit der alle Werkzeuge malen; **Farbe des Zeichens** nimmt wieder die aus dem Zeichensatz.

- Der **Farbpinsel (C)** ändert **nur die Farbe**, das Zeichen bleibt. Rechte Taste: zurück zur Farbe des Zeichens. **Umschalt+Klick** färbt die ganze zusammenhängende Fläche.
- **Auswahl färben** färbt das markierte Rechteck.
- Pipette und Alt+Klick nehmen Zeichen **und** Farbe auf; Kopieren und Blöcke behalten die Farben.

> In einem Multicolor-Spiel gibt es dafür die Farben 0–7; ob ein Zeichen mehrfarbig ist, bestimmt das Zeichen.

## Schrift: Zeichen @ bis ?

Die **ersten 64 Zeichen** des Satzes (@ bis ?, gelb umrandet) sind für die **Schrift des Spiels** reserviert: HUD oben und unten, Dialoge und Titeltexte zeigen sie. Ändere sie wie jedes andere Zeichen. **Datei → Schrift importieren** nimmt nur diese 64 aus einer Datei, **C64-Schrift wiederherstellen** holt die Originale. Die Spielgrafik beginnt bei Zeichen 64. In älteren Spielen und importierten Karten rückt Grafik aus diesem Bereich von selbst nach hinten.

## Auto-Kacheln

Wege, Flüsse und Mauern mit eigenen Ecken und Rändern: Zeichne **16 Zeichen in Folge** – Zeichen Basis + n hat einen Rand an den Seiten, wo sein Nachbar nicht zur Gruppe gehört (n = oben 1 + rechts 2 + unten 4 + links 8; Basis + 0 hat ringsum Ränder, Basis + 15 keine). Unter **Auto-Kacheln** wählst du die Basis, dann malst du mit dem **Auto-Kachel-Werkzeug (9)**: Jede Zelle und ihre Nachbarn bekommen das passende Zeichen.

## Animierte Zeichen

Im Zeichen-Bereich macht **Bilder** (1–8) ein Zeichen zur Animation: Es und die folgenden Zeichen im Satz werden nacheinander gezeigt, jeweils **Takte pro Bild** lang (50 = eine Sekunde). Wasser, Feuer und blinkende Lichter bewegen sich im Spiel auf jeder Zelle, die das erste Zeichen zeigt.

**Farben** (1–8) lässt ein Zeichen seine Farbe wechseln, jede **Takte pro Farbe** lang: Lampen blinken, Lava glüht, ein Bildschirm flackert – ohne weitere Zeichen. Klicke einen Platz an und wähle darunter seine Farbe. Beides geht auch zusammen.

Im Spiele-Editor findest du dasselbe links unter **Zeichen: Wände, Leitern …**. In großen Objekten bekommt jedes Zeichen, das sich bewegen soll, seine eigenen Bilder.

> Höchstens 16 Zeichen mit Bildern und 15 mit Farben; in einem Raum wechseln höchstens 96 Zellen ihre Farbe.

## Aktionen auf der Karte

**Ansicht → Aktionen des Spiels** (A) zeigt die Aktionen des Spiels über der Karte – Wände, Starts, Gegner, Schlüssel –, damit du beim Malen weißt, wo sie liegen.

## Zeichen und Blöcke

- Links: das **Zeichen** mit seinem Pixel-Editor (spiegeln, drehen, invertieren, verschieben, kopieren, einfügen, leeren) und seiner **Farbe** – überall auf der Karte. In einem Multicolor-Spiel: „Multicolor-Zeichen“ und die vier Stifte BG, MC1, MC2 und die Zeichenfarbe.
- Der **Zeichensatz** (16 × 16): Klick wählt. Q / W: vorheriges / nächstes Zeichen.
- Hintergrund, Multicolor 1 und 2 und der Rahmen des Spiels.
- Rechts: **Blöcke** aus Zeichen: neu, aus einer Auswahl, duplizieren, löschen; der Block-Editor darunter füllt ihre Zellen. **Jeder Block hat seine eigene Größe** (1 × 1 bis 16 × 16): **Neuer Block** nimmt die Größe daneben, **Aus Auswahl** die der Auswahl, und **Größe** im Block-Editor ändert einen vorhandenen. Schon gestempelte bleiben, wie sie sind.

## Blöcke mit Namen, Bildern und Türen

- **Name**: Der Block-Editor und der Tooltip zeigen ihn.
- **Bilder** (1–8): Ein Block mit mehreren Bildern bewegt sich im Spiel – Dampf, Wasser, Maschinen. Wähle ein Bild und fülle es; **Dauer** gilt für jedes Bild einzeln (50 = eine Sekunde). Daneben läuft die Vorschau.
- **Dieser Block ist eine Tür**: Bild 1 ist zu (eine Wand), das letzte offen. Mehr unter „Story und Dialoge“.
- Im Spiel lebt jeder Block, dessen **erstes Bild** auf der Karte steht – gestempelt oder von Hand gemalt. Haben die Bilder verschiedene Eigenschaften (Wand, tödlich …), wechseln die mit: So wird Dampf nur im richtigen Moment gefährlich.

> Höchstens **16** bewegte Blöcke pro Raum, und ein Block darf nicht über eine Raumgrenze reichen.

## Dateien

- **Datei → Zeichen aus Bildern (PNG, 8 × 8) …** oder der Knopf unter dem Zeichensatz: Bilder werden in 8 × 8 Pixel zerschnitten. Neue Zeichen kommen hinter die vorhandenen, gleiche werden wieder benutzt; Reste rechts und unten (etwa eine Palettenzeile) fallen weg. Danach stempelst du das Bild auf die Karte; auf Wunsch wird es ein Block, Animationsbilder nebeneinander ein bewegter Block. Multicolor: Hintergrund und zwei Farben gelten für alle Zeichen, die vierte ist je Zeichen eine der ersten acht Farben. Andere Farben ersetzt der Import durch die ähnlichsten.
- **Datei → CharPad-Projekt importieren (.ctm)** ersetzt die Karte (angepasst an den Modus des Spiels und an ganze Räume); **Zeichensatz importieren** nimmt .c64font, .ctm, .64c, .bin oder .chr.
- **Datei → Export**: CharPad 9 oder CharPad 5 (die Karte wird in Blöcke zerlegt; CharPad kennt nur eine Blockgröße, es bekommt die Blöcke der häufigsten), die Karte als PNG.

= Strg+Z / Strg+Y | rückgängig / wiederholen
= Strg+C / Strg+X / Strg+V | kopieren / ausschneiden / einfügen
= Strg+A | alles auswählen
= Strg+B | Auswahl → neue Blöcke
= G | Zeichenraster
= + / − / Strg + Mausrad | Zoom
= Pfeiltasten (Umschalt) | um ein Zeichen (einen Bildschirm) verschieben
`},
	{id: "petscii", title: "PETSCII-Editor", body: `
# PETSCII-Editor

**Werkzeuge → PETSCII-Editor: HUD des Spiels … (F8)** (oder **Im PETSCII-Editor malen …** in der HUD-Ansicht) öffnet das **HUD** – oben oder unten, 40 × 5 – an seinem Platz auf dem 40 × 25-Bildschirm. Nur das **HUD** (gelb umrandet, mit den Feldern des Spiels) lässt sich bemalen; der Raum darum ist abgedunkelt. Es wird mit **Zurück zum Game Editor** übernommen (ein Schritt, Strg+Z nimmt ihn zurück). Der **Rahmen der Dialoge** öffnet sich genauso über **Dialoge: Position und Rahmen**; der hellblaue Kasten zeigt, wo der Text steht. Das HUD links oder rechts nutzt die Zeichen der Karte; die änderst du im Zeichen-Editor. Petmate-Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

## Werkzeuge

= 1  Zeichnen | das Zeichen in der Farbe – rechte Taste radiert
= 2  Einfärben | nur die Farbe
= 3  Nur Zeichen | nur das Zeichen
= 4  Radierer | Leerzeichen
= 5  Pinsel | Rechteck ziehen zum Kopieren, Klick stempelt
= 6  Text | Zelle anklicken und tippen
= 7  Auswahl | ein Rechteck: invertieren, löschen, spiegeln, drehen, Pinsel; ziehen kopiert
= 8  Blockstift 2 × 2 | malt mit Viertelblöcken (80 × 50 „Pixel“)

- Alt+Klick nimmt Zeichen und Farbe auf, Umschalt zeichnet gerade Linien, Alt+Pfeile verschieben den Bildschirm.
- Rechts: die 256 Zeichen in mehreren **Anordnungen** (ROM-Reihenfolge, nach Form, Buchstaben, Linien, Blöcke, Symbole). W A S D bewegen, F invertiert, Q / E wechseln die Farbe.

## Dateien

- **Öffnen / Speichern**: Petmate-Dateien (.petmate).
- **Titelbild oder ein Bild umwandeln …** macht aus einem Bild PETSCII.
- **Export**: C64-Programm, ACME-Quelltext, PNG mit Rahmen.

> Ideen aus Petmate (nurpax, MIT), petsciirender (gnacu), PETSCII editor (Marq, WTFPL) und Image-to-PETSCII (amb). Die Zeichen sind das C64-Zeichen-ROM © Commodore.
`},
	{id: "keys", group: "Nachschlagen", title: "Tastenkürzel", body: `
# Tastenkürzel

## Game Editor

= F1 | Hilfe
= W | Wände, Plattformen und Leitern zeigen
= F2 / F3 | Karte und Aktionen / Bildschirm mit HUD
= F4 | Raumübersicht
= F5 | Spiel testen
= F10 | Figuren-Editor
= F12 | Kurzanleitungen mit bewegten Bildern (noch einmal: Fenster einklappen)
= Umschalt+F5 | Test ab dem Raum unter der Maus
= Umschalt+F7 | Spiel prüfen
= F6 / F7 / F8 / F9 | Sprite- / Zeichen- / PETSCII- / Map-Editor
= 1 – 5 | Auswahl, Malen, Radierer, Ränder, Hand
= + / − | Zoom
= Strg + Mausrad | Zoom
= Umschalt + Mausrad | seitwärts scrollen
= Leertaste + Ziehen / mittlere Taste | Ansicht verschieben
= Strg+Z / Strg+Y | rückgängig / wiederholen
= Strg+S / Strg+O | speichern / öffnen

## Spieltest

= Cursortasten | Joystick in Port 2
= Strg oder Enter | Feuer
= M | Ton an / aus
= W | Wände und tödliche Zellen
= Esc | beenden

## Dialoge

= Esc | schließen
= Enter | OK

{MACNOTE}
`},
	{id: "files", title: "Dateien", body: `
# Dateien

= .c64jump | das Projekt: Karte, Aktionen, Ränder, Sprites, Figuren, Story, HUD, Sounds, Bilder, Musik (JSON)
= .ctm | CharPad-Karte (Versionen 4, 5, 7, 9; Hires oder Multicolor)
= .spd / .spr | SpritePad-Sprites
= .c64sprites | Sprites des Sprite-Editors
= .bin / .raw / .prg | rohe Sprites (je 64 Bytes) oder ein roher Zeichensatz
= .kla / .art / … | C64-Bilder für Titel, Game Over, Gewonnen
= .sid | PSID-Musik
= .c64font | Zeichensatz des Zeichen-Editors
= .petmate | PETSCII-Bildschirm (Petmate)
= .prg | das fertige Spiel
= .asm | sein ACME-Quelltext

Einstellungen: {SETTINGS}
`},
	{id: "limits", title: "Grenzen", body: `
# Grenzen der Testversion

- Ein Zeichensatz für die Karte (Hires oder Multicolor): höchstens 256 verschiedene Zeichen (235 mit HUD links oder rechts).
- Etwa **158 Sprites** (gespiegelte mitgezählt).
- **255 Räume**; 36 Aktionen pro Raum (ohne Mauer, Tod, Plattform, Leiter, Luft); **6 Gegner** pro Raum.
- **32** Starts und Ziele, **100** Story-Punkte, **256** Pickups.
- Dialoge: nur Großbuchstaben, eine Eingabezeile pro Story-Punkt („//“ = neue Seite).
- Das Programm muss unter **$B000** enden.
- Getestet im eingebauten Emulator; der Raster-Split am HUD kann auf einem echten C64 eine Zeile versetzt sein.
`},
	{id: "tech", title: "Technischer Hintergrund", body: `
# Technischer Hintergrund

Das erzeugte Programm ist eine 6502-Engine (etwa 12 KB) plus Tabellen und gepackte Daten.

## Speicher

= $0801 | BASIC-Zeile (SYS)
= $0810 … | Engine, Tabellen, gepackte Räume, Dialoge, Bilder (bis $AFFF); hinter einer SID im unteren Speicher
= $B000 | Zeichen des aktuellen Raums
= $B400 | Zellen-Flags (Wand, tödlich, Plattform, Leiter)
= $B800 | Aktionen des Raums
= $BC00 | eingesammelte Pickups, Objekt-Tabellen, Sprite-Listen
= $C000 | Bildschirm (VIC-Bank 3)
= $C800 | Karten-Zeichensatz
= $D000 | System-Zeichensatz (HUD, Dialoge) unter dem I/O-Bereich
= $D800 – $FF7F | Sprites
= $E000 | Bitmap der Bilder

## Engine

- **Flip-Screen**: Zeichen, Flags und Aktionen eines Raums werden beim Betreten entpackt (ein eigener LZ-Packer).
- **Raster-Interrupt**: eine sortierte Ereignisliste pro Bild schaltet den Zeichensatz für HUD und Dialogbox um und verwendet Sprites mehrfach (Multiplexer: bis zu 24 Sprites).
- Der Spieler bewegt sich in 1/256 Pixeln mit Beschleunigung und Schwerkraft; Gegner in Viertelpixeln.
- Soundeffekte auf Stimme 3 (Wellenform, ADSR, Startfrequenz, Änderung pro Bild, Länge, Pulsbreite); Laufgeräusche wiederholen sich, während sich die Figuren bewegen; SID-Musik einmal pro Bild.
- Multicolor: $D016 Bit 4, $D022/$D023 = Multicolor 1 und 2 der Karte; Zeichen mit Farbe 8–15 sind mehrfarbig.
- Gegner-Tempo in Viertelpixeln: Jedes Bild wird das Tempo zu einem Rest addiert; die ganzen Pixel werden gelaufen.
- I/O an, keine ROMs ($01 = $35), eigene Interrupt-Vektoren.
`},
	{id: "tips", title: "Tipps", body: `
# Tipps

- **Früh und oft testen** (F5) – sobald der Start gesetzt ist, läuft das Spiel.
- **Mauern aus Zeichen**: Zeichne die Karte so, dass ein Zeichen „Mauer“ bedeutet (Bäume, Steine) – ein Klick macht alle zu Mauern.
- Pickups als **einzelne Zeichen** zeichnen.
- **Ruhige Räume** packen besser: wiederkehrende Kacheln brauchen wenig Speicher.
- Gib jedem Raum **eine Idee**: ein Rätsel, eine Tür, eine Figur, die spricht.
- Figuren, die nur dastehen, kann man nicht abschießen (außer mit **Kann erschossen werden**) – nutze sie für Hinweise.
- Halte die Ränder eines Levels geschlossen und lass **Ziele** zum nächsten Level führen.
- Der C64 zeigt 8 Sprites in einer Zeile: Stehen Spieler und viele Gegner auf demselben Boden, fehlen welche.
`},
	{id: "info", title: "Info", body: `
# C64 JumpRun Maker

**Version ` + AppVersion + `** (Testversion) · von **` + AppAuthor + `** · Frei für den privaten Gebrauch.

Ein Jump-and-Run-Baukasten für den Commodore 64 für Windows, macOS und Linux. Er macht aus einer CharPad-Karte, Sprites und Einstellungen ein komplettes C64-Spiel – Programm und ACME-Quelltext. Sprite-, Zeichen- und PETSCII-Editor sind eingebaut. Oberfläche auf Deutsch und Englisch.

## Was das erzeugte Spiel kann

- Die Karte Raum für Raum, nach links, rechts, oben und unten.
- HUD oben, unten, links oder rechts mit Energiebalken, Leben, Punkten und Story-Punkt.
- Spieler aus 1 oder 2 Sprites: laufen, springen, klettern, ducken, kriechen, schießen in 8 Richtungen; Sturzschaden.
- 5 Gegnerarten mit 5 Verhalten, auf Wunsch schießend; bis zu 6 Gegner pro Raum.
- Sprite-Multiplexer für bis zu 24 Sprites; Raster-Interrupt für HUD und Dialogbox.
- Story-Punkte 1–100, Türen, Dialoge mit Seiten; Extra-Energie, Extra-Leben, tödliche Felder, Mauern, Starts und Ziele.
- Hires- oder Multicolor-Spiele; jeder Gegner mit eigenem Tempo.
- 14 Soundeffekte und ein Sound-Generator (Schuss, Tod, Explosion, Laufen, Gegner-Tod, Gegner-Laufen) mit Vorhören; SID-Musik, Titel-, Game-Over- und Gewonnen-Bild.
- Gepackte Daten; das ganze Spiel in einem Programm, dazu sein ACME-Quelltext.

## Grafiken der Vorlagen

Die Zeichen und Figuren der Vorlagen wurden für C64 JumpRun Maker gezeichnet. Du darfst sie frei in eigenen Spielen verwenden und diese Spiele weitergeben.

## Danksagungen

- **Ideen**: Solarus (Räume, Story-Schalter), das Adventure Construction Set und SEUCK (Spiele aus Tabellen), cadavers C64-Spiel-Framework (Objekte, gemultiplexte Sprites).
- **Sprite-Editor**: Ideen aus Spritemate, MagSpriteEd, Sprite Studio 64 (MIT).
- **Zeichen-Editor**: Ideen aus KANJI und dem C64 BDF font editor (MIT).
- **PETSCII-Editor**: Ideen aus Petmate (MIT), petsciirender, ventti/petscii (WTFPL), Image-to-PETSCII.
- **Zeichen**: C64-Zeichen-ROM © Commodore.
- **Paletten**: Palettensammlung von c64gfx.com, Pepto.
- **Schrift**: DejaVu Sans (Bitstream-Vera-/DejaVu-Lizenz).
- **Bibliotheken**: Go und seine Standardbibliothek (BSD); purego von Ebitengine (Apache 2.0, macOS); xgb von BurntSushi und jezek (BSD, Linux); golang.org/x/image und x/text (BSD).
- **C64-Wissen**: C64-Wiki, codebase64, retro-programming.de.
- Entstanden aus dem Game Editor des **C64 DPainter** von IT-Dummköpfen.

-> start | Zurück zum Anfang
`},
}
