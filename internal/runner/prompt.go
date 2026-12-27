// Package runner opens agent sessions, runs verify commands and decides which
// task starts next.
package runner

import "strings"

// Prompt appends kule's standing instructions to a task prompt.
func Prompt(key, prompt, verify string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(prompt, "\n"))
	b.WriteString("\n\n---\nBu görev kule tarafından yönetiliyor (görev: " + key + ").\n")
	if verify == "" {
		b.WriteString("İş tamamen bittiğinde şunu tek başına çalıştır: kulectl task done\n")
	} else {
		b.WriteString("İş tamamen bittiğinde ve kontrol komutu sende geçtiğinde şunu tek başına çalıştır: kulectl task done\n")
	}
	b.WriteString(`Bir şeye takılırsan dur ve soruyu yaz; "kulectl task done" çalıştırma.` + "\n")
	if verify != "" {
		b.WriteString("Kontrol komutu: " + verify + "\n")
	}
	return b.String()
}
