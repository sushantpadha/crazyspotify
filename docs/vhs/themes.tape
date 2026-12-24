# Same screen in four themes.
Output "target/vhs/themes.gif"

Source "docs/vhs/lib/common.tape"
Set Theme "GruvboxDark"

Hide
Type "crazyspotify-demo -theme gruvbox"
Enter
Sleep 2500ms
Show

Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s
Type "P"
Sleep 1s
Screenshot "docs/assets/screens/theme-gruvbox.png"
Sleep 400ms

Hide
Ctrl+C
Sleep 500ms
Type "clear"
Enter
Type "crazyspotify-demo -theme catppuccin-latte"
Enter
Sleep 2500ms
Show

Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s
Type "P"
Sleep 1s
Screenshot "docs/assets/screens/theme-catppuccin-latte.png"
Sleep 400ms

Hide
Ctrl+C
Sleep 500ms
Type "clear"
Enter
Type "crazyspotify-demo -theme overworld"
Enter
Sleep 2500ms
Show

Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s
Type "P"
Sleep 1s
Screenshot "docs/assets/screens/theme-overworld.png"
Sleep 400ms

Hide
Ctrl+C
Sleep 500ms
Type "clear"
Enter
Type "crazyspotify-demo -theme cherry-grove"
Enter
Sleep 2500ms
Show

Type "P"
Sleep 800ms
Enter
Sleep 1200ms
Down
Sleep 500ms
Enter
Sleep 4s
Type "P"
Sleep 1s
Screenshot "docs/assets/screens/theme-cherry-grove.png"
Sleep 400ms
