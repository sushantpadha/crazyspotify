package cli

import (
	"fmt"
	"os"

	"github.com/sushantpadha/crazyspotify/buildinfo"
)

func Run(args []string) {
	switch args[0] {
	case "doctor":
		doctorHandler(args)
	case "cache":
		cacheHandler(args)
	case "skin":
		skinHandler(args)
	case "version":
		versionHandler(args)
	default:
		printUsage()
	}
}

func versionHandler(args []string) {
	if len(args) != 1 {
		printUsage()
		return
	}

	_ = buildinfo.PrintVersion(os.Stdout)
}

func printUsage() {
	fmt.Println("Usage: crazyspotify <command>")
	fmt.Println("Flags:")
	fmt.Println("  --version Print build metadata")
	fmt.Println("Commands:")
	fmt.Println("  play    Start with music (play [song|album|artist|playlist] <name or link>)")
	fmt.Println("  doctor  Check setup and print fix hints (--no-network)")
	fmt.Println("  cache   Manage the library cache (cache clear)")
	fmt.Println("  skin    Manage skins (skin list|import <file>|export <name>|remove <name>)")
	fmt.Println("  version Print build metadata")
}
