# crazyspotify

The words this project uses for what plays, what played, where songs are kept and how the app looks.

## Playback

**Context**:
The playlist, album or station that playback is running through.
_Avoid_: Source, parent

**Autoplay**:
Songs Spotify picks to keep playing after the context ends. A song played this way is an autoplayed song.
_Avoid_: Smart shuffle, radio, recommendations

**Shuffle**:
Playing the songs of the current context in random order. It never adds songs.
_Avoid_: Smart shuffle

**Queue**:
Songs still to come: the ones the user added, then the rest of the context.
_Avoid_: Up next, past queue

## Listening history

**Play**:
One listen of a song that lasted 30 seconds or half the song, whichever is shorter. A song skipped sooner is not a play.
_Avoid_: Stream, scrobble

**Recent**:
The library tab that lists plays, newest first.
_Avoid_: History tab

**Played**:
The view of Recent that keeps every play in order, repeats included.
_Avoid_: Past queue, reverse queue

**Run**:
Plays in a row, selected in Played to be added to a playlist together.
_Avoid_: Chain, session, batch

## Look

**Theme**:
The set of colours the app draws with.
_Avoid_: Skin, colour scheme

**Skin**:
A whole look that can be saved and shared: a theme plus the cassette, art, visualizer and lyrics style.
_Avoid_: Theme, preset

## Playlists

**Pinned playlist**:
The playlist kept open in the right column of the full-screen view, and the target of adds made there.
_Avoid_: Target playlist, active playlist

**Auto-add**:
Adding autoplayed songs to the pinned playlist as they are heard. Songs the user queues during autoplay count as autoplayed.
_Avoid_: Auto-collect, auto-save
