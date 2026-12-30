# Demo GIF: reviewing autoplay history in Recent -> Played and saving a run as a playlist.
Output "docs/assets/autoplay-run.gif"

Source "docs/vhs/lib/common.tape"
Set Framerate 12
Source "docs/vhs/lib/launch.tape"

# Open the library and go to the Recent (RE) tab
Sleep 600ms
Type "P"
Sleep 800ms
Tab 4
Sleep 1200ms

# Switch Recent tracks -> Recent contexts -> Played (~ marks autoplayed songs)
Type "R"
Sleep 900ms
Type "R"
Sleep 1500ms

# Move to the first autoplayed song, select the run (m ... m)
Down
Sleep 450ms
Type "m"
Sleep 500ms
Down
Sleep 350ms
Down
Sleep 350ms
Down
Sleep 350ms
Down
Sleep 550ms
Type "m"
Sleep 900ms

# Drop one song from the middle of the run (x)
Up
Sleep 300ms
Up
Sleep 300ms
Up
Sleep 400ms
Type "x"
Sleep 1200ms

# Open playlist picker (+), choose + New playlist, name it and save
Type "+"
Sleep 1000ms
Up
Sleep 500ms
Enter
Sleep 700ms
Type "Autoplay Mix"
Sleep 600ms
Enter
Sleep 1800ms

# Switch to Playlists and open the newly created playlist to show the result
Tab
Sleep 600ms
Up
Sleep 500ms
Enter
Sleep 2500ms
