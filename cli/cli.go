package cli

import (
	"fmt"
	"os"

	"github.com/sushantpadha/lazify/buildinfo"
)

func Run(args []string) {
	switch args[0] {
	case "doctor":
		doctorHandler(args)
	case "cache":
		cacheHandler(args)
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
	fmt.Println("Usage: lazify <command>")
	fmt.Println("Flags:")
	fmt.Println("  --version Print build metadata")
	fmt.Println("Commands:")
	fmt.Println("  doctor  Check setup and print fix hints (--no-network)")
	fmt.Println("  cache   Manage the library cache (cache clear)")
	fmt.Println("  version Print build metadata")
}
