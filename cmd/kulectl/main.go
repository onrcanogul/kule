// Command kulectl is the small CLI called by agent hooks and by the user.
package main

import (
	"fmt"
	"io"
	"os"

	"kule/internal/version"
)

const usage = `kullanım: kulectl <komut>

  hook <agent>       agent hook olayını kule'ye iletir
  run <görev>        görevin agent'ını bulunduğun dizinde açar
  status             planın durumunu yazar
  plan validate      kule.yaml dosyasını denetler
  install-hooks      agent hook'larını kurar
  task done          görevin bittiğini bildirir
  --version          sürümü yazar
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintln(stdout, version.Version)
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
	case "hook", "run", "status", "plan", "install-hooks", "task":
		fmt.Fprintln(stderr, "henüz yok")
	default:
		fmt.Fprintf(stderr, "bilinmeyen komut: %s\n\n%s", args[0], usage)
		return 2
	}
	return 0
}
