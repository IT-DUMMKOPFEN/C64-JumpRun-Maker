package app

// helpEN: the English help. Lines: "# " title, "## " heading, "- " list, "> " note,
// "= keys | text" key table, "-> topic | link", "@palette" colours.
var helpEN = []helpTopic{
	{id: "start", group: "First steps", title: "Welcome", body: `
# Welcome to C64 JumpRun Maker

**C64 JumpRun Maker** makes complete **jump and run games for the Commodore 64**: rooms seen from the side with ground, platforms and ladders, a figure that runs, jumps, climbs, ducks, crawls and shoots, with enemies, dialogs, keys, doors, HUD, sounds, pictures and music. The result is a finished C64 program (**.prg**) and its **ACME source** (.asm).

The map does not scroll: the game shows it **room by room**. When the figure leaves a room – to the side, up a ladder, through a hole – the room next to it on the map appears.

> How does this or that work? **F12** opens the **short guides**: 30 small how-tos with moving pictures. The window stays open while you work. The film icon in the header of a section opens the guide about it.

> New here? The **tutorial** makes a small game of two rooms with you, step by step. You can stop it at any time and go on later (menu **Help**).

@tutorial

## The fastest start

- **File → New game**, choose a **template**, **Make the game**.
- Press **F5** and play: cursor keys = joystick, Ctrl or Enter = fire.
- Then change whatever you like.

The templates: **Empty** (nothing), **Platforms** (a small figure, fire jumps), **Action** (a tall figure that shoots in all directions), **Adventure** (somebody to talk to, a computer, a key and a locked door), **Cave** (a small figure, lava, a key) and **Space station** (a tall figure, acid, soldiers, a boss). Their graphics are own drawings; you may use them freely.

## A game of your own in eight steps

- **Map**: paint it in the map editor (F9) or load it from CharPad.
- **Characters**: say on the left what is a wall, a platform, a ladder or deadly.
- Put **start 1** on the map and test with F5.
- **Figure**: choose the size and fill the poses with sprites.
- **Movement**: controls, jump height, speed, falling.
- **Enemies, story points, keys, doors** on the map.
- **HUD, sounds, pictures, music**.
- **Save** (.c64jump) and **export** (.prg, .asm).

-> map | The map
-> chars | Walls, platforms and ladders
-> sprites | The player's figure
-> move | Controls and movement
-> actions | The action layer
-> enemies | Enemy behaviour
-> story | Story and dialogs
-> hud | The HUD
-> test | Test and export
-> play | How the game plays
`},
	{id: "screen", title: "The screen", body: `
# The screen

## Menu bar

**File** (new, open, save, load map and sprites, export), **Edit** (undo, redo), **View** (map / screen with HUD, zoom, test), **Tools** (the sprite, character and PETSCII editors) and **Help**. On the right: the language (EN/DE), light/dark and help. **Quit** is in the File menu. The window title shows the mode of the game (Hires / Multicolor).

## Two views

- **Map and actions (F2)**: the whole map with the **action layer** on top. Dashed lines show the rooms (sections). Coloured letters mark actions (S start, G goal, E enemy, * story point, D door, + energy, L life), walls, platforms, ladders and deadly characters are tinted (W switches that).
- **Screen with HUD (F3)**: one room as the C64 shows it, with the HUD. Here you paint the HUD and place its fields. "Section shown" chooses the room.

## Side panels

- **Left**: what the characters are (wall, platform, ladder …), the actions and their settings (map view), or HUD position, characters and fields (HUD view). With the Select tool: the settings of the selected cell and its map character.
- **Right**: the game – map, title, lives, energy, colours, memory, sprites, figures, story, pickups and doors, sounds, pictures and music, test and export.
- Every section folds with a click on its title. The panels scroll with the mouse wheel.

## Tools (far right)

= 1  Select | click a cell: change its action and show its character on the left
= 2  Paint | paint the action chosen on the left (drag for wall, death, platform, ladder and air)
= 3  Erase | remove actions (also the right mouse button)
= 4  Edges | close or open the edge of a room: click near the edge
= 5  Hand | move the view (also the middle mouse button or Space + drag)

Below: undo, redo, the sprite / character / PETSCII / map editor (F6, F7, F8, F9), test (F5) and help.

## Moving around

Mouse wheel scrolls up and down, Shift + wheel sideways, Ctrl + wheel zooms (also + and −). The status bar shows the cell under the mouse, its room and its action.
`},
	{id: "map", group: "Making a game", title: "The map", body: `
# The map

## CharPad maps

**File → Load map (CharPad .ctm)** (or the button under **Game**) reads a **CharPad** project, versions 4, 5, 7 and 9, in **hires** (one colour per character) or **multicolor** (colours 8–15 make a character multicolour; multicolour 1 and 2 are taken from the file). A hires map in a multicolor game keeps its characters hires (colours 8–15 become 0–7); a multicolour map in a hires game shows as hires. The map, the characters and the colour of each character are taken. Blocks (tiles) are resolved into characters.

- The game uses **one character set**: at most **256 different characters** on the map (235 with the HUD on the left or right, because digits, the energy bar and the heart are added).
- Every character has **its own colour** (colour RAM); the background ($D021) and the border are set under **Game**.
- You can change the look of the characters at any time in the **character editor** (F7), and paint the map itself in the **map editor** (F9).
-> fonts | Character editor

## Rooms (sections)

With the HUD above or below a room is **40 × 20 characters**, with the HUD left or right **30 × 25**. A map of 120 × 40 characters therefore has 3 × 2 = six rooms. At most **255 rooms**. The HUD position – and with it the size of the rooms – is chosen when the game is made, together with the number of rooms; the **map editor** (F9) adds or removes rooms later. An imported map is padded to whole rooms.
-> mapeditor | Map editor

- At the edges the player walks, climbs or falls from room to room.
- **Closed edges** (edge tool, 4) make walls between rooms; with **goals** and **starts** as exits you build levels.
-> sections | Rooms, edges and levels

## Colours

@palette
`},
	{id: "chars", title: "Walls, platforms and ladders", body: `
# Walls, platforms and ladders

What a cell is for the figure depends on its **character** – set once, it counts for the whole map. On the left under **Characters: walls, ladders …** choose a character (or click a cell of the map with **Select (1)**) and say what it is:

- **Nothing (background)**: the figure walks in front of it.
- **Wall / floor**: carries and stops from all sides.
- **Platform (open from below)**: carries from above; the figure jumps through it from below.
- **Ladder**: to climb. Its upper end carries like a platform.
- **Deadly**: touching it costs a life (spikes, lava).

The map shows the properties in colour; **W** switches that on and off.

## Painting properties

**Paint properties (P)** makes the mouse a brush: choose a property and drag with the **button held** over the characters on the left or straight over the map. Every character touched gets it; the right button takes it away.

## Single cells

The actions **Wall**, **Death**, **Platform**, **Ladder** and **Air** count for their one cell only and go first. **Air** makes a wall passable at one place, for example: a secret passage.

## Ladders

- **Two characters wide** is best. A ladder may go through platforms; the figure walks over it.
- A ladder that reaches the edge of the room and goes on in the next room leads there.

## Measures that fit

- The tall figure is 32 pixels high: it needs **4 free characters** above the ground, the small one 3.
- Ducked it fits through a passage of **2 characters**.
- With jump height 4, steps and platforms should be **at most 4 characters** apart.
- Right below a hole in the ceiling a platform carries only from the **third row** on.
`},
	{id: "actions", title: "The action layer", body: `
# The action layer

A second layer lies over the map: **one action per cell**. Choose an action on the left and click on the map (Paint, 2). The right mouse button or the eraser (3) removes it. With **Select (1)** you click a cell to change its settings. The figure triggers an action when its body touches the cell.

- **Start** (number 1–32): start 1 is where the game begins. The figure stands on the bottom of the cell. **Back to goal**: touching this start again leads back to this goal.
- **Goal** (number 1–32): **Leads to start** sends the figure to this start, through a door into a house for example. A goal with start **0** wins the game.
- **Enemy**: type 1–5, behaviour and **speed**. He stands on the bottom of the cell. At most **6 enemies per room**; they come back when the figure enters the room again.
-> enemies | Enemy behaviour
- **Story point** (1–100): works only right after the story point before it, shows its dialog and opens the doors of its number.
-> story | Story and dialogs
- **Door**: a wall until story point x is reached.
- **Extra energy** / **Extra life** / **Grenades** / **Ammunition**: collected once.
- **Recharge station**: fills up energy, grenades or ammunition.
-> objects | Using objects, recharge stations
- **Key**, **Locked door**, **Switch**, **Gate**, **Save point**.
-> keyitems | Keys, switches and save points
- **Wall**, **Death**, **Platform**, **Ladder**, **Air**: for this one cell only; otherwise set it for the character.
-> chars | Walls, platforms and ladders

> **36 actions per room** (wall, death, platform, ladder and air do not count). Doors, gates and locked doors need an action on each of their cells – for the tall figure at least 4 on top of each other.
`},
	{id: "sections", title: "Rooms, edges and levels", body: `
# Rooms, edges and levels

## Rooms

When the figure leaves a room and there is a room on that side, it appears – to the side, up (a ladder or a jump through a hole) and down.

## Edges

The **edge tool (4)**: click near the edge of a room. A **red line** shows a closed edge; another click opens it.

- **Closed at the side**: the figure stops there.
- **Closed above**: a ceiling. **Closed below**: a floor.
- At the edge of the map the sides and the ceiling are always closed. **Open below with no room there is an abyss**: falling into it costs a life.

## Levels with exits

- A level is a group of rooms with closed edges around it.
- Its **exit** is a **goal** that leads to the **start** of the next level.
- A goal with start **0** wins the game.
`},
	{id: "figures", title: "The figure editor", body: `
# The figure editor

**Tools → Figure editor: the sprites of all movements … (F10)** – or the button under **Player, enemies, shots**.

- **Left**: the figures: player, five enemies, shots, grenade, explosion. Below them the movement chosen runs, large.
- **Middle**: a row for every movement (player) or direction (enemies) with its pictures and a preview. Large enemies are put together as they stand in the game.
- **Right**: all sprites. A green dot: the game needs it. **Only sprites that are not needed yet** hides the others.

## Giving pictures

1. Click a **place**.
2. Click the **sprites** on the right one after the other: the next place follows by itself.

- Or **drag** a sprite onto a place.
- **Right click** or **Del** empties the place. The **arrow keys** choose another one.
- **Ctrl+Z** undoes, **Ctrl+Y** redoes.
- A figure of two sprites fills both places at once.
- **Empty** movements take the nearest one; the row says which. If **Left** stays empty the game mirrors **Right**.

## New sprites

**From a picture (PNG) …** imports a sheet, **Paint (F6) …** opens the sprite of the place chosen in the sprite editor. Afterwards you are back here.

Speed, hits and behaviour are still set on the right of the game editor.
`},
	{id: "sprites", title: "The player and sprites", body: `
# The player and sprites

## Sprites

**Sprites → Load …** reads **SpritePad** (.spd, .spr), **.c64sprites** and **raw sprites** (.bin, .raw, .prg). **Add …** appends more. **Paint in the sprite editor … (F6)** opens the built-in editor.
-> spritesed | Sprite editor

The game has room for about **158 sprites**, mirrored ones included.

Only the sprites the finished game **really needs** go into it: those of the movements of the player (climbing only with a ladder on the map, shooting only with shots), those of the enemies on the map, and only in the directions they look to. All others stay in your file but not in the export.

## The figure editor

**Tools → Figure editor (F10)** shows all figures and their movements in a large window.
-> figures | The figure editor

## Sprites from a picture (PNG)

**Sprites → From a picture (PNG) …** imports sheets of other tools; you can also drop a PNG file onto the window. The sprites lie side by side without gaps. New ones always come **behind** those already there.

- **Size**: the program finds out whether they are single sprites (24 × 21) or **figures of two sprites** (48 × 42): standing one above the other, lying side by side. You can choose it yourself too, also 24 × 42, 48 × 21 and 48 × 42 of four sprites.
- **There twice, mirrored**: when both directions are in the picture only one is imported, the game mirrors the other. The figures must look to the **right**.
- **Click** a picture to leave it out. A red frame: something does not fit into the two sprites.
- **Colours**: all multicolour sprites share two colours. **From the picture** takes the best ones, **as in the game** keeps those of the game and replaces those of the picture.
- **Use them for**: with sheets of 21 rows of 4 pictures (stand, run, run and shoot, shoot, duck, shoot ducked, crawl, crawl and shoot, jump, fall – each left and right – and climb) the player or an enemy gets all pictures at once.

> The C64 shows at most **8 sprites at one height**. Four large enemies and the player at one height lose parts: put at most three large enemies on one level.

A file holds up to 512 sprites. Only those a figure uses go into the game.

## The figure: whole or legs + upper body

Under **Player, enemies, shots → Player** choose the size:

- **Whole figure**: every pose is one picture: a sprite, or a figure of two sprites (up to 42 pixels high or 48 wide).
- **Legs + upper body**: **legs** and **upper body** are separate. So the figure can run and aim at the same time and you need not draw every combination. Ducked and crawling it is a single sprite. **Upper body** sets how many lines the upper sprite lies above the legs.

## Poses

Below the size stands every pose this figure needs: standing, running, jumping, falling, climbing, ducking, crawling, aiming …

- Click a sprite, then a place (or the other way round). The last, empty place adds a picture; up to **8 pictures** per pose. A right click removes one.
- Draw the figure **looking to the right**. The program mirrors the left side.
- Empty poses take the nearest one. Standing and running are enough to begin with.

## Enemies and shots

Enemies have sprites per direction (3 pictures: 1 2 3 2), and **name**, **speed**, **hits needed**, **damage**, **points** and **shoots at the player**. **Shot** and **enemy shot**: up to 4 sprites in turn.
`},
	{id: "move", title: "Controls and movement", body: `
# Controls and movement

On the right under **Player: controls and movement** you set how the game feels. F5 shows it at once.

## Two kinds of controls

- **Up jumps, fire shoots**: for action games. Holding fire with a direction aims there – to the side, up, diagonally up and down, and straight down in the air.
- **Fire jumps (no shots)**: for platform and adventure games.

## Values

- **Jump height** in characters. Holding jumps this high, a tap lower.
- **Speed** and **Crawling** in pixels per frame.
- **Gravity**: 48 is normal, less floats, more falls heavily. The jump height stays the same.
- **Pixels per picture**: after how many pixels the next picture of running comes.
- **Frames per shot**: how fast held fire shoots.

## Ammunition

With **Shots run out** the player has only as many shots as you set. The action **Ammunition** and a **recharge station** give new ones. The HUD field **Ammunition** shows how many are left.

## Grenades

With **Throws grenades** the **space key** (and, if you like, the **second fire button**) throws a grenade: in a high arc standing, flatter ducked. It bounces off walls and ground and explodes after its time, or at once at an enemy. The explosion hits all enemies in its range, not the player. You set the supply, how hard he throws, the time, the hits and the range. The action **Grenades** gives new ones, the HUD field **Grenades** shows how many are left. The sprites of grenade and explosion are under **Player, enemies, shots**.

## A fall from high up

**Does nothing**, **costs energy** or **costs a life** – from the depth you set, counted from the highest point. A deeper fall costs more energy.

## After losing a life

The figure starts again **at the last save point or start** or **where it entered the room**.

## The body

**Height standing**, **Height ducked** and **Body width** are the measures that touch walls and enemies – however big the sprite is drawn.
`},
	{id: "enemies", title: "Enemy behaviour", body: `
# Enemy behaviour

Every enemy on the map has a **type** (1–5), a **behaviour** and, if you like, its own **speed**. He stands on the bottom of his cell.

## On the ground

- **Walks to and fro**: turns at walls and at the end of his platform. He takes no notice of you.
- **Guard: notices you, follows**: walks to and fro. When he sees you he follows you – and then goes on with his round.
- **Sentry: stands, notices you**: stands at his place, follows you when he sees you and goes back afterwards.
- **Stands there (dialog)**: somebody to talk to. Touching him works like his **story point**. With **Can be shot** he is vulnerable.

All enemies on the ground have gravity: placed in the air they fall down.

## Speed

Every enemy type and every enemy on the map has a **speed**: **Stands**, **Slow**, **Walks**, **Fast** or an exact value in quarter pixels per frame.

> An enemy that follows you is **always slower than the player**, whatever is set. The program shows the limit.

## Defeated enemies

Whoever is defeated stays away, also when you come into the room again. Under **Game** you can switch on **Defeated enemies come back**. The game keeps up to 255 enemies in mind.

## Noticing and following

A guard or a sentry sees you **in front of him**, at about the **same height**, within his sight and only with **no wall** between. Very near he also notices you from behind, and a hit wakes him. For the enemy type (right, **Player, enemies, shots**) you set:

- **Sees as far as**: his sight in characters.
- **Follows for**: so many seconds after he has seen you last.
- **Speed while following**: how fast he walks then.
- **Jumps**: over steps and gaps, so many characters high (0: not at all).
- **Follows over edges**: lets himself fall instead of waiting at the edge.

A guard or a sentry who **shoots at the player** only does so when he has noticed you.

## Flying

**Flies left / right**, **up / down**, **at random**, **and waits**, **after the player**, **from the player**: drones, birds, ghosts. Only walls stop them.

## Size

An enemy type is **1 sprite**, **2 high**, **2 long** or **2 × 2**. With several sprites every direction shows several rows: upper and lower, rear and front. Draw him looking to the right; **mirror** makes the left side.

> The C64 shows 8 sprites on a line. A long enemy or a boss of 2 × 2 needs two there. More than 4 big enemies in a room can slow the game down; 2 × 2 counts double.

## Shot patterns

For an enemy type that shoots, **Shots** chooses the pattern: **at the player**, a **spread of three**, a **cross +** or a **cross ×**.

## Bosses

- **Size**: 2 × 2 sprites are 48 × 42 pixels. Give him many **hits** (up to 250).
- **Boss**: with only half of his hits left he walks with **Speed then** and shoots three times as often.
- **Energy**: when you leave the room the game remembers his hits. When you come back he has exactly as much energy left.
- **Behaviour**: "Guard" fits well: he notices you and follows.
- **Defeated** (of the action on the map): counts as this story point. Its dialog appears, doors open, and the boss does not come back. It must be the turn of that story point.
- **Boss energy bar**: a HUD field that shows how many hits the boss of the room has left.

= Example | Boss: "Defeated: story point 1", exit: "Works from story point 1"
`},
	{id: "story", title: "Story and dialogs", body: `
# Story and dialogs

## Story points

The story is a chain of points **1 to 100**. A story point (on the map, or a figure with behaviour "Story") works only **right after the one before it**: 2 after 1, 3 after 2 … Reaching it

- shows its **dialog**,
- opens all **doors** of its number.

## Dialogs

Under **Story and dialogs** choose the story point and type its text. Long texts are split into pages. **Fire** shows the next page. **//** starts a new page. Letters are shown as capitals; ä ö ü ß become AE OE UE SS.

## Place and frame

Under **Dialogs: place and frame** you decide how dialogs look:

- **Where**: in the middle, top or bottom centred, one of the four corners, or a free position.
- **Width** and **height** of the box, text **from the left** or **centred**.
- **Frame**: thin line, round corners, thick line, blocks, pattern, stars, filled or none; and the colours of frame and text.
- **Paint the frame in the PETSCII editor …** opens the box to design it freely, character by character.

The preview shows the dialog of the chosen story point in the room; **Show it large on the screen** puts it over the screen view (F3).

> The box lies over the room as long as the character set of the game has room for its letters. When the map uses nearly all 256 characters, the lines beside the box are empty while the dialog shows.

## Questions

If the **last line** or the last page (after **//**) of a dialog starts with **?** (for example "?WILL YOU HELP US"), the last page asks a question with **YES** and **NO**: the joystick left / right chooses, fire answers. Only **YES** counts the story point as reached and opens its doors; after **NO** the player can come back and answer again.

## Doors

A **door** is a wall while it is closed. Two settings decide that by the progress of the story:

- **Opens**: from this story point on. **0** means it is open from the start.
- **Closes again**: from this story point on it is closed again. **0** means never. That is how a door shuts behind the player.

An open door cell shows the "open door" character (Pickups and doors).

## Doors with their own pictures

A **block** looks better: in the **map editor** (F9) make a block with 2 to 8 pictures and tick **This block is a door**. Picture 1 is the closed door, the last picture the open one, those between are its movement. Stamp it on the map and paint the action **Door** on it in the game editor – one click fills the whole block. The same works with **Gate** (switch) and **Locked door** (key).

A door block **without** an action opens and closes by itself, as long as the times of its pictures say. It never closes while the player stands in it.
`},
	{id: "pickups", title: "Pickups and doors", body: `
# Pickups and doors

- **Extra energy** gives the energy set under **Game** ("Extra energy").
- **Extra life** gives a life.
- Both are collected **once**; afterwards the cell shows a replacement character.

Under **Pickups and doors** choose for **extra energy**, **extra life** and the **open door** the character and colour the cell shows afterwards: click the button, then a character of the list – it takes the colour it has on the map – and change the colour if you like.

> Tip: draw pickups as single characters (8 × 8). A pickup of 2 × 2 characters needs an action on each of its cells.
`},
	{id: "objects", title: "Using objects, recharge stations", body: `
# Using objects, recharge stations

## Use with down

Story point, switch, goal, save point and recharge station work by touching them. With **Use with down** they wait: the player stands in front of them and presses **down**. That makes computers, levers and doors to enter. Everywhere else down ducks as usual.

- **Computer**: draw it on the map (2 × 2 characters, for example) and paint a **story point** with the same number and **Use with down** on each of its cells. Its text is under **Story and dialogs**.
- **Door to enter**: a **goal** with "Use with down" that leads to a start. Set **Back to goal** and "Use with down" at the start too, and it leads back.

> If an object stands right above a ladder going down, down uses the object. Better put it beside the ladder.

## A fixed order

Story points only work one after the other. Switches, goals and recharge stations can wait for a story point too, with **Works from**.

When something is not on yet, a **hint** comes: the one of the **next missing** story point, else the general one. Both are under **Story and dialogs**. If they are empty, nothing happens.

= Example | Goal: "Works from story point 2"
= Hint at story point 2 | NO POWER. FIND THE COMPUTER.

## Looking different afterwards

Story point, switch and a station that works once can show **another character** after use: a bright screen, a lever turned over. Choose the character under **Characters: walls, ladders …** and click **Take the character above**. This counts for each cell on its own.

## Recharge stations

A **recharge station** fills up **energy**, **grenades** and **ammunition**, whatever is ticked: energy completely, grenades and ammunition to the supply at the start of the game (at least as many as a pickup gives).

- **Works only once**: afterwards it is empty. Cells that touch each other count as one station.
- Without the tick it recharges again and again.
`},
	{id: "keyitems", title: "Keys, switches and save points", body: `
# Keys, switches and save points

## Keys and locked doors

- A **key** has a colour: **red**, **blue** or **yellow**. Touching it picks it up; the cell then shows the extra-energy character.
- A **locked door** of the same colour is a wall. When the player walks against it with a key of its colour, the key is used up and all door cells of this colour in the room open (they show the open-door character). Enemies and shots never pass a locked door.
- The HUD field **Keys** shows the keys the player carries (three cells, in their colours).

## Switches and gates

- A **switch** (number 1–16): walking onto it opens all **gates** with its number – also in other rooms. Gates are walls until then, then they show the open-door character.
- One switch can open many gates; good for riddles: "the switch in the cellar opens the bridge".

## Save points

Touching a **save point** remembers it: after losing a life the player starts there (in its room), not at start 1.
`},
	{id: "rooms", title: "Room overview", body: `
# Room overview

**F4** (View → Room overview …, or the grid button in the toolbar) shows all rooms as small pictures, as the game shows them with the HUD.

- Click a room to select it, double click shows it on the map.
- **Test from here** starts the game test in this room.
- **Copy** and **Paste here** put a room over another one: characters, actions (without starts and goals), edges and tune.
- **Swap with …**, then click another room: the two rooms change places.
- **Tune of the room** (with a SID tune): the song that starts when the player enters.

While the mouse is over the map, the game editor knows the **room under the mouse** – Shift+F5 starts the test there.

## All editors stay in step

The sprite, character and map editors work on the game directly: every change shows in the game editor at once, without saving or asking.
`},
	{id: "hud", title: "The HUD", body: `
# The HUD

Press **F3** (Screen with HUD). The **HUD position** is chosen when the game is made (File → New) and stays fixed, because the size of the rooms depends on it:

- **Top** or **bottom**, 40 × 5 characters: the **C64 letters and graphics** (a character set of its own, switched by the raster interrupt).
- **Right** or **left**, 10 × 25 characters: the **characters of the map** (the program adds digits, the energy bar and a heart).

## Painting

Choose a character and a colour on the left and paint with the HUD tool (right button picks). Much more comfortable: **Paint in the PETSCII editor … (F8)** opens the HUD (top or bottom) in the PETSCII editor at its place on the screen. Only the HUD can be painted there; the room around it shows dimmed.
-> petscii | PETSCII editor

## Fields

The game fills **fields**: choose one on the left and click into the HUD (right button removes):

- **Energy bar**, **Boss energy bar** – pixel exact, length 1–30.
- **Lives (number)** and **Lives (hearts)** – a heart per life, length = most hearts.
- **Score** – 6 digits.
- **Story point** – 3 digits.
- **Grenades**, **Ammunition** – 2 digits each.
`},
	{id: "media", title: "Sounds, pictures, music", body: `
# Sounds, pictures, music

## Sounds

Every event – shot, enemy hit, enemy defeated, player hit, life lost, extra energy, extra life, door opens, story point, next dialog page, next room, goal, **player walks**, **enemy walks**, **player jumps**, **player lands**, **grenade thrown**, **explosion** and **enemy notices the player** – gets a sound: one of the **14 ready-made effects** or one of your **own sounds** (★) from the sound generator. Click a button for the next sound ("none" switches it off), **▶** plays it as the C64 does. The effects use SID voice 3.

-> sounds | Sound generator

## Pictures

**Title**, **game over** and **won** can be C64 pictures: Koala, Art Studio and other C64 bitmap formats (hires or multicolour). Without a picture the game shows a text screen (the title, "GAME OVER", "WELL DONE!").

## Music

**Music (SID) → Load …** takes a **PSID** tune (called once per frame, e.g. from GoatTracker). It plays during the whole game; the engine is placed behind it in memory. **Song** chooses a song of the tune (0 = its start song). The sound effects use voice 3 – a tune that leaves voice 3 free sounds best.

**A tune per room**: in the **room overview (F4)** every room can start its own song of the SID file when the player enters it ("keep the tune" leaves the one that plays). Good for a boss room or a dungeon.
`},
	{id: "sounds", title: "Sound generator", body: `
# Sound generator

Under **Sounds** the generator makes **own sounds** by chance:

- Choose a **kind**: **Shot**, **Death**, **Explosion**, **Walk**, **Enemy death** or **Enemy walk**. Each kind has its own range of waveforms, envelopes, pitches and lengths.
- **Random** makes a new sound and plays it. Click again until you like it; **▶** plays it again.
- **for:** the event that gets it (set by the kind; click for the next event).
- **Use** keeps the sound in the game (★ in the lists) and gives it to that event.

**Own sounds** lists them with **▶** and **✕** (delete; events with it get no sound). They are saved in the .c64jump file and can be chosen for any event.

## Walking sounds

**Player walks** and **Enemy walks** sound again and again while the player or any enemy moves – a little slower than the length of the sound. Other effects come first: a walking sound only starts when voice 3 is free.

> All sounds are played as on the C64: the same values go into the same SID registers frame by frame, in the editor (▶) and in the test.
`},
	{id: "modes", title: "Hires and multicolor", body: `
# Hires and multicolor

Every game is either **hires** or **multicolor**. You choose when the game is made – in the window at the start of the program or with **File → New**, together with the HUD position and the number of rooms – and it cannot be changed later.

## Hires

Every character has 8 × 8 pixels in **one colour** (0–15) on the background.

## Multicolor

- A character with a colour of **8–15** has 4 × 8 **double-wide** pixels in four colours: the background, **multicolour 1**, **multicolour 2** (both for the whole map, under **Game**) and the character colour (0–7).
- A character with a colour of 0–7 stays hires.
- The C64 letters of the HUD at the top or bottom and the dialog box always stay hires (their colours 0–7). A HUD on the left or right uses the characters of the map and can be multicolour.
- The map, the screen with HUD and the character editor show the multicolour characters.

## Sprites

**Sprites** can be hires or multicolour in both kinds of game (switch it in the sprite editor); sprite multicolour 1 and 2 are shared by all sprites.

`},
	{id: "memory", title: "Memory", body: `
# Memory

Under **Memory** the program shows how the C64 memory is used: **engine**, **character sets**, **sprites**, **rooms**, **dialogs**, **pictures**, **music** – and how much is still free. Everything must end below **$B000**.

- The map view shows the **packed size of every room**; the biggest rooms are listed.
- Rooms with repeated objects (trees, walls) pack well – typically 100–400 bytes each.
- Pictures need the most (several KB each); long dialogs add up.

If the game is too big: fewer or calmer rooms, shorter dialogs, fewer pictures.
`},
	{id: "test", title: "Test and export", body: `
# Test and export

## Test (F5)

**F5**, the play button or **Test the game** builds the program and runs it in the **built-in C64 emulator**:

= Cursor keys | joystick in port 2
= Ctrl or Enter | fire (hold: aim and shoot)
= Space | grenade
= M | sound on / off
= Esc | end the test

= W | show walls, platforms, ladders, deadly cells and doors, gates, locks (blue)

The test plays the sound effects and the music through the built-in SID, with its filter. If you hear nothing: **Help → Test the sound** plays three effects and names the sound output of your system.

## Test from a room

**Shift+F5** (or **Game → Test from this room**) starts the test in the **room under the mouse** – the player stands near its middle. **Game → Test without damage**: the player cannot lose energy or lives, good to look at a level in peace. **Game → Show walls and deadly cells in the test** switches the overlay on (also: W in the test).

## Check before the export

**Export** first checks the game (also: **Game → Check the game …**, Shift+F7). The list shows problems: no start 1, no ground, no goal that wins, goals and starts that lead nowhere, rooms that cannot be reached, story points that can never come, locked doors without a key, gates without a switch, too many enemies or actions in a room, an almost full memory. **×** marks serious problems, **!** warnings. Click a problem with **→** to see its place on the map. **Export anyway** exports with warnings.

## Export

- **Export .prg** writes the finished C64 program. LOAD and RUN it on a C64 or in an emulator (VICE).
- **Export .asm** writes the complete **ACME source**: acme --cpu 6510 -f cbm -o game.prg game.asm

## Save

**File → Save** (Ctrl+S) keeps the whole project as **.c64jump** (mode, map, actions, edges, sprites, figures, story, HUD, sounds and own sounds, pictures, music). Drop a .c64jump or a sprite file onto the window to open or add it.

- Before saving, the old file is kept as **.bak** beside it.
- Every 2 minutes with unsaved changes an **automatic backup** is written; **File → Open the automatic backup** brings it back (after a crash, for example).
- **File → Recently opened** lists the last games.

-> play | How the game plays
`},
	{id: "play", title: "How the game plays", body: `
# How the game plays

Joystick in port 2.

= Left / right | run
= Up (or fire, depending on the controls) | jump; hold = higher
= Up / down at a ladder | climb
= Down | duck; with a side crawl
= Hold fire + direction | shoot there (controls "Up jumps")
= Space | throw a grenade (when switched on)

- **Ladders**: the figure does not fall off a ladder unless it ends below. Close beside it, up or down pulls the figure to its middle. In a jump it holds on; **down** in a jump passes the ladder. A side + a new jump jumps off. Beside ground or a platform it steps off to the side.
- **Aiming diagonally down**: hold fire first, then diagonally down. Without fire the figure ducks.
- **On a ladder** it shoots with fire + a side.
- Below a low ceiling it stays ducked until there is room.
- Enemies and their shots cost **energy**. No energy left, deadly characters or an abyss cost a **life**. No lives left: **game over**.
- **Dialogs**: fire shows the next page.
- With **high scores** a list of the 5 best scores follows after a game.
`},
	{id: "spritesed", group: "Built-in editors", title: "Sprite editor", body: `
# Sprite editor

**Tools → Sprite editor: sprites of the game … (F6)** opens the editor with the **sprites of the game** and multicolour 1 and 2. **Back to the game editor** (File menu or top right) takes the changes into the game – one step that Ctrl+Z undoes. Unchanged sprites make no step. It always works on the sprites of the game – files come in with **File → Import** and go out with **File → Export**. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

> Deleting sprites moves the numbers of the sprites behind them. Places of figures whose sprite is gone become empty.

## Sprites on the C64

A sprite is 24 × 21 pixels (63 bytes): **hires** (24 × 21 in the sprite colour) or **multicolour** (12 × 21 double wide pixels: the sprite colour plus multicolour 1 and 2, shared by all sprites). Transparent pixels show the background.

## Drawing

- Tools: **Pencil** (D), **Line** (L), **Rectangle** (R), **Filled box** (B), **Fill** (F).
- Left button: the chosen colour; right button: transparent. **Alt+click** picks a colour, **Shift** draws a straight line.
- Colours **0 – 3**: transparent, sprite colour, multicolour 1, multicolour 2.
- **Mirror left/right** (M) paints both halves, **Overlay sprite** (O) shows a second sprite faded behind.
- **Edit**: flip, shift (Alt+arrows), invert, clear, copy and paste; **Rotate …** (Shift+R) by any angle, also as an animation into the next sprites.

## Figures of two sprites

Under **Sprite** you join a sprite with the next one of the list: **below** or **right**. In the game both are one picture then. If you open the editor with such a figure, both lie in the middle as one large picture.

## Sprite list, groups and animation

On the right: all sprites – **Add**, **Duplicate**, **Delete**, **Move**. **Sprite group** edits 1 × 2 up to 4 × 4 sprites as one large picture. On the left: preview 1× / 2× and the **animation** (from, to, speed, ping-pong; Space plays).

## Big figures in motion

On the left **Big figures in motion** shows figures of several sprites moving – for big players and bosses:

- **Sprites from the list**: size **1×2, 2×1, 2×2** up to 4 × 4, the first sprite, the number of pictures and their order in the list: **picture by picture** (all sprites of picture 1, then picture 2 …) or **part by part**.
- **Player** and **enemy types** (◂ ▸): put together as in the game, for each pose or direction.
- **Play**, ◂ ▸ step through, **Show it large in the middle**.
- **Edit this picture as a group** opens its sprites in the middle as one large picture.

## Import and files

- **File → Import a sheet of sprites (PNG) …** adds sprites from a picture, also figures of two sprites.
-> sprites | Sprites from a picture
- **File → Import from the title picture or an image …** cuts sprites out of the title picture of the game or an image of 320 × 200 pixels (frame, raster of columns × rows, hires/multicolour, background).
- **Import sprites from a file**: .c64sprites, SpritePad (.spd), raw sprites – they replace the sprites in the editor.
- **Export**: sprite file (.c64sprites), ACME source, raw data (64 bytes per sprite), PNG sheet.
- **Save the game** (Ctrl+S) saves the whole game with the sprites.

= D L R B F | pencil, line, rectangle, filled box, fill
= 0 – 3 | colour
= C | hires / multicolour
= X / Y | flip
= I | invert
= M / O / G | mirror, overlay, grid
= ← → | previous / next sprite
= Space | play the animation
= Ctrl+Z / Ctrl+Y | undo / redo

> Ideas from Spritemate (Ingo Hinterding, MIT), MagSpriteEd (Magnar Harestad, MIT) and Sprite Studio 64 (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Character editor", body: `
# Character editor

**Tools → Character editor: characters of the map … (F7)** (or **Edit the characters …** under **Game**) opens the editor with the **first 256 characters of the map**. **Back to the game editor** takes the new look into the game – the map itself stays the same. One step that Ctrl+Z undoes. It always works on the characters of the map; character set files come in with **File → Import** and go out with **File → Export**. Every change reaches the map at once. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

> In a **hires** game every character is hires. In a **multicolor** game the character editor opens in multicolour with the colours of the map; multicolour 1 and 2 changed there are taken into the game.

## Drawing

- Tools: **Pencil** (D), **Line** (L), **Rectangle** (R), **Fill** (F). Left button sets pixels (starting on a set pixel it clears), right button clears, **Shift** draws a straight line.
- Choose the character on the right or with the arrow keys. Drag over the grid to select **several characters**: clear, invert, flip, copy and paste then work on all of them.
- **Tile size** 1×1, 2×1, 1×2, 2×2 edits several characters as one – handy for 16 × 16 tiles.
- **Edit**: flip, rotate, invert, shift (Alt+arrows), copy, paste, clear, **Original** (the C64 ROM character), **Compare with ROM** (B).
- **Test text**: type and see the text in your characters.

## Import and files

- **File → Import characters …**: from the title picture, an image of 320 × 200 or the C64 font.
- **Picture → characters + map …** turns a picture into a character set and a screen map.
- **Import a character set from a file**: .c64font and raw character sets (.bin, .64c). **Start again from a C64 character set** takes the C64 font.
- **Export**: character set file (.c64font), ACME source, raw set (2048 bytes), PNG, picture of all characters (PNG, Art Studio, Koala).

= D L R F | pencil, line, rectangle, fill
= arrows | choose the character
= Alt+arrows | shift
= X / Y / T | flip / rotate
= I | invert
= B / G | compare with ROM, grid
= Ctrl+C / Ctrl+V | copy / paste
= Ctrl+Z / Ctrl+Y | undo / redo

> Ideas from KANJI (AMID64, MIT) and the C64 BDF font editor (garymeg, MIT).
`},
	{id: "mapeditor", title: "Map editor", body: `
# Map editor

**Tools → Map editor: the map of the game … (F9)** (or **Edit the map …** under **Game**) opens the **map of the game** – its characters with their colours, its blocks and the map itself. It comes from the map editor of C64 DPainter. **Back to the game editor** takes the changes into the game (one step that Ctrl+Z undoes); **Ctrl+S** takes them in and saves the game.

## Rooms

The yellow lines show the **rooms** of the game – as big as the play field beside the HUD (40 × 20 or 30 × 25 characters). The HUD never lies on the map. Under **Rooms** you set how many rooms the map has **across** and **down**: new rooms come at the right and at the bottom (with the empty character), removed ones go from there – together with the actions on them. Closed edges stay with their rooms.

**Room with HUD** shows a room as the game shows it, with the HUD: the room under the mouse, or one chosen with ◂ ▸.

## Tools

= 1  Character | draw with the character; right button erases
= 2  Block | stamp the block (on the block raster or freely)
= 3  Eraser | the empty character
= 4  Rectangle | drag a rectangle filled with the character
= 5  Fill | a connected area of equal characters
= 6  Pick | take the character of a cell (also Alt+click with every tool)
= 7  Select | drag a rectangle; copy, cut, delete, paste, make blocks (Ctrl+B)
= 8  Move the view | also with the middle button or Space
= C  Colour brush | change only the colour of the cells

## Colour on the map

Every cell of the map can have its **own colour** – the same stones dark grey here, light grey there. Under **Colour on the map** choose the colour all tools paint with; **Colour of the character** takes the one from the set again.

- The **colour brush (C)** changes **only the colour**, the character stays. Right button: back to the colour of the character. **Shift+click** colours the whole connected area.
- **Colour selection** colours the marked rectangle.
- Pick and Alt+click take character **and** colour; copies and blocks keep the colours.

> In a multicolour game these are the colours 0–7; whether a character is multicolour depends on the character.

## Font: characters @ to ?

The **first 64 characters** of the set (@ to ?, yellow frame) are reserved for the **font of the game**: the HUD at the top or bottom, dialogs and title texts show them. Change them like any other character. **File → Import a font** takes only these 64 from a file, **Put the C64 font back** restores the originals. The graphics of the game start at character 64. In older games and imported maps graphics in this range move behind it by themselves.

## Auto tiles

Paths, rivers and walls with their own corners and edges: draw **16 characters in a row** – character base + n has an edge on the sides where its neighbour does not belong to the group (n = up 1 + right 2 + down 4 + left 8; base + 0 has edges all round, base + 15 none). Under **Auto tiles** choose the base, then paint with the **auto-tile tool (9)**: every cell and its neighbours get the fitting character.

## Animated characters

In the character section, **Frames** (1–8) makes a character an animation: it and the characters after it in the set are shown in turn, **Frames per picture** long each (50 = one second). Water, fire and blinking lights move in the game on every cell that shows the first character.

**Colours** (1–8) lets a character change its colour, **Frames per colour** long each: lamps blink, lava glows, a screen flickers – without more characters. Click a place and choose its colour below. Both work together.

In the game editor the same is on the left under **Characters: walls, ladders …**. In big objects every character that shall move gets its own pictures.

> At most 16 characters with pictures and 15 with colours; in a room at most 96 cells change their colour.

## Actions on the map

**View → Actions of the game** (A) shows the actions of the game over the map – walls, starts, enemies, keys – so you know where they lie while you paint.

## Characters and blocks

- On the left: the **character** with its pixel editor (mirror, turn, invert, shift, copy, paste, clear) and its **colour** – everywhere on the map. In a multicolour game: “Multicolour character” and the four pens BG, MC1, MC2 and the character colour.
- The **character set** (16 × 16): click to choose. Q / W: previous / next character.
- Background, multicolour 1 and 2 and the border of the game.
- On the right: **blocks** of characters: new, from a selection, duplicate, delete; the block editor below fills its cells. **Every block has its own size** (1 × 1 to 16 × 16): **New block** takes the size beside it, **From selection** that of the selection, and **Size** in the block editor changes a block. Those already stamped stay as they are.

## Blocks with names, pictures and doors

- **Name**: shown in the block editor and the tooltip.
- **Pictures** (1–8): a block with several pictures moves in the game – steam, water, machines. Choose a picture and fill it; **Shows for** is set for every picture (50 = one second). The preview runs beside it.
- **This block is a door**: picture 1 is closed (a wall), the last one open. More under "Story and dialogs".
- In the game every block lives whose **first picture** is on the map – stamped or painted by hand. When the pictures have different properties (wall, deadly …) those change too: steam is dangerous only at the right moment.

> At most **16** moving blocks per room, and a block must not lie across the edge of a room.

## Files

- **File → Characters from pictures (PNG, 8 × 8) …** or the button below the character set: pictures are cut into 8 × 8 pixels. New characters come behind those already there, equal ones are used again; what is left over at the right and below (a line with the palette, say) is dropped. Then you stamp the picture onto the map; if you like it becomes a block, pictures of an animation side by side a moving block. Multicolour: the background and two colours hold for all characters, the fourth is one of the first eight colours for each. The import replaces other colours by the most similar ones.
- **File → Import a CharPad project (.ctm)** replaces the map (fitted to the mode of the game and to whole rooms); **Import a character set** takes .c64font, .ctm, .64c, .bin or .chr.
- **File → Export**: CharPad 9 or CharPad 5 (the map is cut into blocks; CharPad knows only one block size, it gets the blocks of the most common one), the map as PNG.

= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+C / Ctrl+X / Ctrl+V | copy / cut / paste
= Ctrl+A | select all
= Ctrl+B | selection → new blocks
= G | character grid
= + / − / Ctrl + wheel | zoom
= arrow keys (Shift) | move by a character (a screen)
`},
	{id: "petscii", title: "PETSCII editor", body: `
# PETSCII editor

**Tools → PETSCII editor: HUD of the game … (F8)** (or **Paint in the PETSCII editor …** in the HUD view) opens the **HUD** – top or bottom, 40 × 5 – at its place on the 40 × 25 screen. Only the **HUD** (yellow frame, with the fields of the game) can be painted; the room around it shows dimmed. **Back to the game editor** takes it into the game (one step, Ctrl+Z undoes it). The **frame of the dialogs** opens the same way from **Dialogs: place and frame**; the light blue box shows where the text goes. The HUD on the left or right uses the characters of the map; change those in the character editor. Petmate files come in with **File → Import** and go out with **File → Export**. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

## Tools

= 1  Draw | the character in the colour – right button erases
= 2  Colorize | only the colour
= 3  Character only | only the character
= 4  Eraser | spaces
= 5  Brush | drag a rectangle to copy it, click to stamp it
= 6  Text | click a cell and type
= 7  Select | a rectangle: invert, delete, mirror, turn, brush; drag to copy
= 8  Block pen 2 × 2 | paints with quarter blocks (80 × 50 "pixels")

- Alt+click picks character and colour, Shift draws straight lines, Alt+arrows shift the screen.
- On the right: the 256 characters in several **arrangements** (ROM order, by shape, letters, lines, blocks, symbols). W A S D move, F inverts, Q / E change the colour.

## Files

- **Open / Save**: Petmate files (.petmate).
- **Convert the title picture or an image …** turns a picture into PETSCII.
- **Export**: C64 program, ACME source, PNG with border.

> Ideas from Petmate (nurpax, MIT), petsciirender (gnacu), PETSCII editor (Marq, WTFPL) and Image-to-PETSCII (amb). The characters are the C64 character ROM © Commodore.
`},
	{id: "keys", group: "Reference", title: "Keyboard shortcuts", body: `
# Keyboard shortcuts

## Game editor

= F1 | help
= W | show walls, platforms and ladders
= F2 / F3 | map and actions / screen with HUD
= F4 | room overview
= F5 | test the game
= F10 | figure editor
= F12 | short guides with moving pictures (again: fold the window)
= Shift+F5 | test from the room under the mouse
= Shift+F7 | check the game
= F6 / F7 / F8 / F9 | sprite / character / PETSCII / map editor
= 1 – 5 | select, paint, erase, edges, hand
= + / − | zoom
= Ctrl + wheel | zoom
= Shift + wheel | scroll sideways
= Space + drag / middle button | move the view
= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+S / Ctrl+O | save / open

## Game test

= Cursor keys | joystick in port 2
= Ctrl or Enter | fire
= M | sound on / off
= W | walls and deadly cells
= Esc | end

## Dialogs

= Esc | close
= Enter | OK

{MACNOTE}
`},
	{id: "files", title: "Files", body: `
# Files

= .c64jump | the project: map, actions, edges, sprites, figures, story, HUD, sounds, pictures, music (JSON)
= .ctm | CharPad map (versions 4, 5, 7, 9; hires or multicolour)
= .spd / .spr | SpritePad sprites
= .c64sprites | sprites of the sprite editor
= .bin / .raw / .prg | raw sprites (64 bytes each) or a raw character set
= .kla / .art / … | C64 pictures for title, game over, won
= .sid | PSID music
= .c64font | character set of the character editor
= .petmate | PETSCII screen (Petmate)
= .prg | the finished game
= .asm | its ACME source

Settings: {SETTINGS}
`},
	{id: "limits", title: "Limits", body: `
# Limits of the test version

- One character set for the map (hires or multicolour): at most 256 different characters (235 with the HUD left or right).
- About **158 sprites** (mirrored ones included).
- **255 rooms**; 36 actions per room (without wall, death, platform, ladder, air); **6 enemies** per room.
- **32** starts and goals, **100** story points, **256** pickups.
- Dialogs: capitals only, one input line per story point ("//" = new page).
- The program must end below **$B000**.
- Tested in the built-in emulator; the raster split at the HUD may be a line off on a real C64.
`},
	{id: "tech", title: "Technical background", body: `
# Technical background

The generated program is a 6502 engine (about 12 KB) plus tables and packed data.

## Memory

= $0801 | BASIC line (SYS)
= $0810 … | engine, tables, packed rooms, dialogs, pictures (up to $AFFF); behind a SID in low memory
= $B000 | characters of the current room
= $B400 | cell flags (wall, deadly, platform, ladder)
= $B800 | actions of the room
= $BC00 | collected pickups, object tables, sprite lists
= $C000 | screen (VIC bank 3)
= $C800 | map character set
= $D000 | system character set (HUD, dialogs) under the I/O area
= $D800 – $FF7F | sprites
= $E000 | bitmap of the pictures

## Engine

- **Flip screen**: the characters, flags and actions of a room are unpacked when the player enters it (an LZ packer of its own).
- **Raster interrupt**: a sorted event list per frame switches the character set for HUD and dialog box and reuses sprites (multiplexer: up to 24 sprites).
- The player moves in 1/256 pixels with acceleration and gravity; enemies in quarter pixels.
- Sound effects on voice 3 (wave, ADSR, start frequency, change per frame, length, pulse width); walking sounds repeat while the figures move; SID music called once per frame.
- Multicolor: $D016 bit 4, $D022/$D023 = multicolour 1 and 2 of the map; characters with colour 8–15 are multicolour.
- Enemy speed in quarter pixels: every frame the speed is added to a remainder; the whole pixels are walked.
- I/O on, no ROMs ($01 = $35), own interrupt vectors.
`},
	{id: "tips", title: "Tips", body: `
# Tips

- **Test early and often** (F5) – after the start is set the game already runs.
- **Walls from characters**: draw your map so that one character means "wall" (trees, stones) – one click makes them all walls.
- Use **single characters** for pickups.
- **Calm rooms** pack better: repeated tiles need little memory.
- Give every room **an idea**: a riddle, a door, a figure that talks.
- Figures that only stand there cannot be shot (except with **Can be shot**) – use them for hints.
- Keep the edges of a level closed and let **goals** lead to the next level.
- The C64 shows 8 sprites on a line: when the player and many enemies stand on the same ground, some are missing.
`},
	{id: "info", title: "Info", body: `
# C64 JumpRun Maker

**Version ` + AppVersion + `** (test version) · by **` + AppAuthor + `** · ` + AppLicense + `

A jump and run maker for the Commodore 64 for Windows, macOS and Linux. It turns a CharPad map, sprites and settings into a complete C64 game – program and ACME source. Sprite, character and PETSCII editor are built in. Interface in English and German.

## What the generated game does

- The map room by room, to the left, right, up and down.
- HUD top, bottom, left or right with energy bar, lives, score and story point.
- A player of 1 or 2 sprites: run, jump, climb, duck, crawl, shoot in 8 directions; damage from falls.
- 5 enemy types with 5 behaviours, optionally shooting; up to 6 enemies per room.
- Sprite multiplexer for up to 24 sprites; raster interrupt for HUD and dialog box.
- Story points 1–100, doors, dialogs with pages; extra energy, extra lives, deadly cells, walls, starts and goals.
- Hires or multicolor games; every enemy with its own speed.
- 14 sound effects plus a sound generator (shot, death, explosion, walk, enemy death, enemy walk) with listening; SID music, title, game over and won pictures.
- Packed data; the whole game in one program, plus its ACME source.

## Graphics of the templates

The characters and figures of the templates were drawn for C64 JumpRun Maker. You may use them freely in your own games and pass those games on.

## Credits

- **Ideas**: Solarus (rooms, story switches), the Adventure Construction Set and SEUCK (games from tables), cadaver's C64 game framework (objects, multiplexed sprites).
- **Sprite editor**: ideas from Spritemate, MagSpriteEd, Sprite Studio 64 (MIT).
- **Character editor**: ideas from KANJI and the C64 BDF font editor (MIT).
- **PETSCII editor**: ideas from Petmate (MIT), petsciirender, ventti/petscii (WTFPL), Image-to-PETSCII.
- **Characters**: C64 character ROM © Commodore.
- **Palettes**: c64gfx.com palette collection, Pepto.
- **Font**: DejaVu Sans (Bitstream Vera / DejaVu fonts license).
- **Libraries**: Go and its standard library (BSD); purego by Ebitengine (Apache 2.0, macOS); xgb by BurntSushi and jezek (BSD, Linux); golang.org/x/image and x/text (BSD).
- **C64 knowledge**: C64-Wiki, codebase64, retro-programming.de.
- Made from the game editor of **C64 DPainter** by IT-Dummköpfen.

-> start | Back to the start
`},
}
