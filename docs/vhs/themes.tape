# Same screen in the gruvbox theme.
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
