package main

import (
	"fmt"
	"strings"
)

// Everything here is invented: no real artists, albums or people.

type track struct {
	URI, Name, Artist, Album string
	DurMs                    int
	artistID, albumID        string
}

type album struct {
	ID, Name, Artist, artistID string
	Tracks                     []*track
}

type playlist struct {
	ID, Name, Desc string
	Tracks         []*track
}

type catalog struct {
	Tracks    []*track
	ByURI     map[string]*track
	Albums    []*album
	Artists   []string // names; id = "ar%02d"
	Playlists []*playlist
	Liked     []*track
}

func (c *catalog) artistID(name string) string {
	for i, a := range c.Artists {
		if a == name {
			return fmt.Sprintf("ar%02d", i+1)
		}
	}
	return ""
}

var albumDefs = []struct {
	artist, album string
	tracks        []string
}{
	{"Moth Cartography", "Atlas of Small Rooms", []string{"Paper Compass", "Lamp in the Hallway", "Slow Tide Inventory", "North of the Kitchen", "Dust Meridian", "Folding the Map"}},
	{"Moth Cartography", "Night Survey", []string{"Chalk Lines", "Stairwell Weather", "Cartographer's Sleep", "Last Bus to Elsewhere", "Pocket Lighthouse"}},
	{"Tangerine Cassette", "Side B Summer", []string{"Rewind Sunshine", "Orange Static", "Bike Lane Boulevard", "Mixtape for Nobody", "Dial Tone Daydream", "Sticky Window Seat"}},
	{"Halcyon Ferrules", "Brass Hours", []string{"Copper Morning", "The Long Exhale", "Tin Roof Lullaby", "Kettle Song", "Quarter Past Blue", "Hinge"}},
	{"Orbit Kitchen", "Dinner at Apogee", []string{"Salt and Gravity", "Zero-G Soufflé", "Moonlit Colander", "Orbit Kitchen Theme", "Spoon Satellite", "Midnight Pantry"}},
	{"Wren Quartz", "Glass Season", []string{"First Frost Signal", "Window Breath", "Quartz Hearts", "Thaw", "Ice Cream Winter", "Small Hours Radio"}},
	{"The Lantern Ledger", "Accounts of Light", []string{"Credit in Candlelight", "Balance Sheet Sunrise", "Ink and Ember", "Paid in Full Moons", "Ledger Lullaby"}},
	{"Dusk Almanac", "Field Notes for Evening", []string{"Swallows Over Parking Lots", "Blue Hour Bakery", "Almanac Waltz", "Streetlight Census", "Cooling Asphalt", "Porch Light Parade"}},
	{"Pebble Weather", "Skipping Stones", []string{"Ripple Count", "Cloudy With a Chance of You", "Gravel Road Heart", "Umbrella Etiquette", "Tidepool Telephone", "Sunday Drizzle"}},
}

var playlistDefs = []struct {
	name, desc string
	pick       []int // indices into Tracks
}{
	{"Late Night Compile", "Headphones on, tests running", seq(0, 3, 14)},
	{"Rainy Window Focus", "Soft and steady", seq(2, 2, 18)},
	{"Road Trip Cassettes", "Windows down", seq(1, 4, 11)},
	{"Sunday Slow Morning", "Coffee first", seq(5, 3, 13)},
	{"Deep Work", "No lyrics, no problem", seq(3, 5, 9)},
	{"Evening Walk", "", seq(7, 2, 15)},
	{"Throwback Tape", "Rewind", seq(0, 7, 8)},
	{"Dinner Party", "Low volume, high taste", seq(4, 3, 12)},
}

// seq returns n indices starting at start with the given step, wrapped to the catalog size later.
func seq(start, step, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = start + i*step
	}
	return out
}

func newCatalog() *catalog {
	c := &catalog{ByURI: map[string]*track{}}
	albumByName := map[string]*album{}
	for _, d := range albumDefs {
		if c.artistID(d.artist) == "" {
			c.Artists = append(c.Artists, d.artist)
		}
		al := &album{ID: fmt.Sprintf("al%02d", len(c.Albums)+1), Name: d.album, Artist: d.artist, artistID: c.artistID(d.artist)}
		albumByName[d.album] = al
		c.Albums = append(c.Albums, al)
		for _, name := range d.tracks {
			n := len(c.Tracks)
			t := &track{
				URI: fmt.Sprintf("spotify:track:demo%03d", n+1), Name: name, Artist: d.artist, Album: d.album,
				DurMs: (150 + (n*53+n*n*7)%120) * 1000, artistID: al.artistID, albumID: al.ID,
			}
			c.Tracks = append(c.Tracks, t)
			c.ByURI[t.URI] = t
			al.Tracks = append(al.Tracks, t)
		}
	}
	for i, d := range playlistDefs {
		p := &playlist{ID: fmt.Sprintf("pl%02d", i+1), Name: d.name, Desc: d.desc}
		for _, ix := range d.pick {
			p.Tracks = append(p.Tracks, c.Tracks[ix%len(c.Tracks)])
		}
		c.Playlists = append(c.Playlists, p)
	}
	for i := 0; i < len(c.Tracks); i += 2 {
		c.Liked = append(c.Liked, c.Tracks[i])
	}
	return c
}

// tracks looks up URIs, skipping unknown ones.
func (c *catalog) tracks(uris []string) []*track {
	var out []*track
	for _, u := range uris {
		if t := c.ByURI[u]; t != nil {
			out = append(out, t)
		}
	}
	return out
}

func (t *track) matches(q string) bool {
	return strings.Contains(strings.ToLower(t.Name+" "+t.Artist+" "+t.Album), q)
}
