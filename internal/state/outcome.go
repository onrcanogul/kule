package state

import (
	"regexp"
	"strings"
)

// Outcome says how a session at rest left its last turn, in the agent's words.
type Outcome struct {
	Kind string // one of the values below; empty when nothing is known
	Text string
}

const (
	OutcomeAsks  = "asks"  // the user has to answer
	OutcomeWaits = "waits" // something else has to happen first
	OutcomeDone  = "done"
)

const maxOutcome = 300 // characters

var (
	link     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	markup   = regexp.MustCompile("(?m)\\*\\*|`|^\\s*(#+|[-*]|\\d+\\.)\\s+")
	sentence = regexp.MustCompile(`([.!?;])["')]*\s+|\n+`)
	waiting  = regexp.MustCompile(`(?i)bekl(iyor|eniyor|iyorum|iyoruz|emede)\b|(bitince|gelince|açılınca|verince)\b.*(başla|hazırla|sürdür|tamamla|devam ed)|\b(waiting (for|on)|awaiting)\b`)
	you      = regexp.MustCompile(`(?i)\b(sen|siz)(i|in|den)\b|(onay|cevap|cevab|karar|yanıt)[ıi]n[ıi]z|\b(sana|size)\b|\byou(r)?\b`)
)

// Judge reads how a turn ended. The question an agent marks as such counts
// most. Without one its closing words are searched, which can be wrong: the
// text goes along so that the user sees what it was read from.
func Judge(d SessionDetail) Outcome {
	if d.Ask != "" {
		return Outcome{OutcomeAsks, OneLine(plain(d.Ask), maxOutcome)}
	}
	reply := sentences(d.Reply)
	if n := len(reply); n > 0 && strings.HasSuffix(reply[n-1], "?") {
		return Outcome{OutcomeAsks, OneLine(reply[n-1], maxOutcome)}
	}
	text, list := d.Recap, sentences(d.Recap)
	if len(list) == 0 {
		text, list = d.Reply, reply
	}
	if len(list) == 0 {
		return Outcome{}
	}
	waits := ""
	for _, s := range list {
		if !waiting.MatchString(s) {
			continue
		}
		if you.MatchString(s) {
			return Outcome{OutcomeAsks, OneLine(s, maxOutcome)}
		}
		if waits == "" {
			waits = s
		}
	}
	if waits != "" {
		return Outcome{OutcomeWaits, OneLine(waits, maxOutcome)}
	}
	if d.Recap == "" {
		// Without a closing summary an open step means it paused half way, for
		// example until a job in the background is over.
		for _, s := range d.Steps {
			if s.Status != StepDone {
				return Outcome{OutcomeWaits, OneLine(s.Text, maxOutcome)}
			}
		}
	}
	return Outcome{OutcomeDone, OneLine(plain(text), maxOutcome)}
}

func plain(s string) string {
	return strings.TrimSpace(markup.ReplaceAllString(link.ReplaceAllString(s, "$1"), ""))
}

func sentences(s string) []string {
	s = plain(s)
	var out []string
	add := func(part string) {
		if part = strings.TrimSuffix(strings.TrimSpace(part), ";"); part != "" {
			out = append(out, part)
		}
	}
	from := 0
	for _, at := range sentence.FindAllStringIndex(s, -1) {
		add(s[from:at[1]])
		from = at[1]
	}
	add(s[from:])
	return out
}
