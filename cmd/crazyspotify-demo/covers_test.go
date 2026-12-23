package main

import (
	"context"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/art"
)

func TestEveryAlbumHasItsOwnCover(t *testing.T) {
	seen := map[string]string{}
	for _, a := range newCatalog().Albums {
		img, err := coverProvider{}.Fetch(context.Background(), coverScheme+a.ID)
		if err != nil {
			t.Fatal(err)
		}
		drawn := art.Blocks(img, 24, 12, nil)
		if other := seen[drawn]; other != "" {
			t.Errorf("%s looks like %s", a.Name, other)
		}
		seen[drawn] = a.Name
	}
}
