package player

import (
	"context"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot"
)

// Remote talks to a daemon that another crazyspotify runs at host:port. It
// starts nothing and follows no events.
func Remote(host string, port int) *Player {
	return &Player{librespot: &librespot.Librespot{
		Client: librespot.NewLibrespotApiClient(librespot.NewLibrespotApiServer(host, port)),
	}}
}

// Answers reports whether a crazyspotify daemon answers, logged in or not.
// Another program on the port does not count: it has no pairing endpoint.
func (p *Player) Answers(ctx context.Context) bool {
	l, err := p.requireLibrespot()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err = l.Client.GetAuthCode(ctx)
	return err == nil
}
