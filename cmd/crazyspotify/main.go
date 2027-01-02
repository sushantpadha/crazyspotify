package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sushantpadha/crazyspotify/buildinfo"
	"github.com/sushantpadha/crazyspotify/cli"
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/utils"
	ui "github.com/sushantpadha/crazyspotify/ui/v1"
)

var versionFlag bool

func init() {
	flag.BoolVar(&versionFlag, "version", false, "print build metadata")
}

func main() {
	flag.Parse()
	if versionFlag {
		_ = buildinfo.PrintVersion(os.Stdout)
		return
	}
	if flag.NArg() > 0 && flag.Arg(0) == "version" {
		cli.Run(flag.Args())
		return
	}
	if flag.NArg() > 0 && (flag.Arg(0) == "doctor" || flag.Arg(0) == "cache" || flag.Arg(0) == "skin" || flag.Arg(0) == "help") {
		cli.Run(flag.Args())
		return
	}
	var start launch.Request
	if flag.Arg(0) == "play" {
		start = cli.ParsePlay(flag.Args())
	}
	if err := utils.ValidateStartupConfig(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	switch {
	case !start.IsZero():
		if !cli.PlayInRunning(start) {
			ui.RunTui(start)
		}
	case flag.NArg() > 0:
		cli.Run(flag.Args())
	default:
		ui.RunTui(launch.Request{})
	}
}
