# One PNG per headline feature. Run through `make demo-assets`.
# Every Screenshot needs a short Sleep after it, or vhs never writes the file.
Output "target/vhs/screens.gif"

Source "docs/vhs/lib/common.tape"
Source "docs/vhs/lib/launch.tape"

# Library in the side panel (P), open a playlist, play a track
Type "P"
Sleep 800ms
Enter
Sleep 1500ms
Screenshot "docs/assets/screens/library.png"
Sleep 400ms
Down
Down
Enter
Sleep 5s

# Player: cassette only, then lyrics (y), then visualizer (v)
Type "y"
Type "v"
Sleep 1s
Screenshot "docs/assets/screens/player.png"
Sleep 400ms
Type "y"
Sleep 1s
Screenshot "docs/assets/screens/lyrics.png"
Sleep 400ms
Type "v"
Sleep 1s
Screenshot "docs/assets/screens/visualizer.png"
Sleep 400ms

# Add two tracks to the queue (a), then open the queue (Q)
Type "P"
Sleep 800ms
Up
Type "a"
Sleep 400ms
Up
Type "a"
Sleep 400ms
Type "P"
Sleep 800ms
Type "P"
Sleep 600ms
Type "Q"
Sleep 1s
Screenshot "docs/assets/screens/queue.png"
Sleep 400ms
Escape

# Settings (,)
Type ","
Sleep 1s
Screenshot "docs/assets/screens/settings.png"
Sleep 400ms
Escape

# Search (/): type a query, Enter, Tab to the tracks tab
Source "docs/vhs/lib/relaunch.tape"
Type "P"
Sleep 800ms
Type "/"
Type "lantern"
Sleep 400ms
Enter
Sleep 1500ms
Tab
Sleep 1500ms
Screenshot "docs/assets/screens/search.png"
Sleep 400ms

# Filter (f) the current list
Source "docs/vhs/lib/relaunch.tape"
Type "P"
Sleep 800ms
Enter
Sleep 1500ms
Type "f"
Type "kitchen"
Sleep 800ms
Screenshot "docs/assets/screens/filter.png"
Sleep 400ms

# Recent (RE tab, four Tabs along)
Source "docs/vhs/lib/relaunch.tape"
Type "P"
Sleep 800ms
Tab 4
Sleep 1s
Screenshot "docs/assets/screens/recent.png"
Sleep 400ms

# Played (R twice): a run of four plays (m, Down, m), one dropped (x)
Type "RR"
Sleep 600ms
Down
Type "m"
Down 4
Type "m"
Up 2
Type "x"
Sleep 600ms
Screenshot "docs/assets/screens/played.png"
Sleep 400ms

# Full screen (P twice) with a pinned playlist (t); Tab switches column
Source "docs/vhs/lib/relaunch.tape"
Type "P"
Sleep 600ms
Type "P"
Sleep 800ms
Down
Type "t"
Sleep 1500ms
Screenshot "docs/assets/screens/fullscreen.png"
Sleep 400ms

# Visualizer colours: settings (,), row 6 "Visualizer colours", l x3 = gradient
Source "docs/vhs/lib/relaunch.tape"
Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s
Type "y"
Sleep 1s
Type ","
Sleep 800ms
Down 5
Type "l"
Type "l"
Type "l"
Sleep 500ms
Escape
Sleep 1500ms
Screenshot "docs/assets/screens/visualizer-gradient.png"
Sleep 400ms

# Album art: settings (,), row 7 "Cassette style", l x2 = art. Last, as the style is saved.
Source "docs/vhs/lib/relaunch.tape"
Type ","
Sleep 800ms
Down 6
Type "l"
Type "l"
Sleep 500ms
Escape
Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Enter
Sleep 5s
Screenshot "docs/assets/screens/art.png"
Sleep 400ms
