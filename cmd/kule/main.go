// Command kule is the desktop application.
package main

import (
	"fmt"
	"log"
	"os"

	"kule/frontend"
	"kule/internal/app"
	"kule/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println(version.Version)
		return
	}
	if err := app.Run(frontend.Assets()); err != nil {
		log.Fatal(err)
	}
}
