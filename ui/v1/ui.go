package v1

import (
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/ui/v1/app"
)

func RunTui() {
	if err := app.Run(); err != nil {
		logger.Log.Error().Err(err).Msg("failed to run program")
	}
}
