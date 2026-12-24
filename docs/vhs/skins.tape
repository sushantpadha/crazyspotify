# The same screen in three built-in skins: grassland, pastel, phosphor.
Output "target/vhs/skins.gif"

Source "docs/vhs/lib/common.tape"
Source "docs/vhs/lib/launch.tape"

# Play a track from the library; playing closes the panel
Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s

# Settings (,): the Skin row is first, l steps to the next skin
Type ","
Sleep 800ms
Type "l"
Sleep 500ms
Escape
Sleep 1s
Screenshot "docs/assets/screens/skin-grassland.png"
Sleep 400ms

Type ","
Sleep 800ms
Type "l"
Sleep 500ms
Escape
Sleep 1s
Screenshot "docs/assets/screens/skin-pastel.png"
Sleep 400ms

Type ","
Sleep 800ms
Type "l"
Sleep 500ms
Escape
Sleep 1s
Screenshot "docs/assets/screens/skin-phosphor.png"
Sleep 400ms
