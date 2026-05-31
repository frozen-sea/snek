Make a game similar to Snake 2 on the Nokia 3310, but with multiplayer elements from Tron added. Details below:
- Use Go programming language with included Raylib for rendering, input, etc.
- Go is already installed and raylib has been added to the project
- All different game objects should be represented by the same struct, just add more fields to it so that every type of object can be handled
- Store the game objects in one large array of large enough size, use a free list to track free slots in the array
- One player human controlled, one AI
- AI should have different behaviors depending on how far it is from the current apple and get more aggressive if it's behind in score
- Human controls using W = go up, A = go left, S = go down, D = go right and Space to start
- World is a tile map of squares, 10 high and 20 wide, wrap around at edges
- Start in windowed mode with resolution 640 wide and 360 high, but make sure the tiles are square
- Use a fixed timestep to process input and update the game logic
- Limit fps to 60, but never write code that depends on that limit
- Snakes move once per second, direction depends on the last input received
- Snakes move one step forward or can turn left/right if the correct button has been pressed, not possible to move or turn backwards
- There should be multiple levels, first one fully open but later ones should have some walls
- Create a level file format, some example levels and code to randomly select a level every time a match starts
- One apple spawns at a time, both snakes try to get the apple, first snake to touch apple eats it and grows one length
- Round starts with snakes separated on either side of the map, both starting length 5
- If snake runs into itself or opponent or wall, you lose one life and game moves on to next round
- Starting 3 lives, eating 10 apples gives extra life
- Human player on left, lives shown top left of screen
- AI player right, lives shown top right
- Score top middle, starting 0-0 and increasing when a player wins a round
- Make a simple menu system where you have to press a key to start the game, but each round should start automatically after a 3 second pause
- When a match is over show a screen with either WIN/LOSE depending on the outcome for the human
- Keep rendering simple, just color the tiles with a solid color, background should be cleared to a very muted brownish green
- Bright green for human snake, bright yellow for AI, bright red for apple and black for the walls
- No sound for now

Implement little at a time and commit using git, give updates in chat on what was done. Keep going in a loop until 100% sure everything is implemented and fully correct.
