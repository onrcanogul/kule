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
  uninstall-hooks    kule'nin eklediği hook'ları kaldırır
  replay             kayıtlı olayları baştan oynatıp durumla karşılaştırır
  task done          görevin bittiğini bildirir
  --version          sürümü yazar
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintln(stdout, version.Version)
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
	case "plan":
		if len(args) < 2 || args[1] != "validate" {
			fmt.Fprintln(stderr, "kullanım: kulectl plan validate [yol]")
			return 2
		}
		return planValidate(args[2:], stdout, stderr)
	case "status":
		return status(args[1:], stdout, stderr)
	case "hook":
		return hook(args[1:], stdin, stdout)
	case "run":
		return runTask(args[1:], stdout, stderr)
	case "install-hooks", "uninstall-hooks":
		return installHooks(args[0] == "install-hooks", args[1:], stdout, stderr)
	case "replay":
		return replay(args[1:], stdout, stderr)
	case "task":
		if len(args) != 2 || args[1] != "done" {
			fmt.Fprintln(stderr, "kullanım: kulectl task done")
			return 2
		}
		return taskDone(stdout, stderr)
	default:
		fmt.Fprintf(stderr, "bilinmeyen komut: %s\n\n%s", args[0], usage)
		return 2
	}
	return 0
}
