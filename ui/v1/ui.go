package v1

import (
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/ui/v1/app"
)

// RunTui runs the app; start is what to play first, zero for nothing.
func RunTui(start launch.Request) {
	if err := app.Run(start); err != nil {
		logger.Log.Error().Err(err).Msg("failed to run program")
	}
}
