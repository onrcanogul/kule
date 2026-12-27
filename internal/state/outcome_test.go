package state

import "testing"

func TestJudge(t *testing.T) {
	for _, c := range []struct {
		name string
		in   SessionDetail
		want Outcome
	}{
		{"nothing known", SessionDetail{}, Outcome{}},
		{"marked question", SessionDetail{Ask: "Arayüzü onaylıyor musun?", Recap: "Arayüz bitti.", Reply: "Bitti."},
			Outcome{OutcomeAsks, "Arayüzü onaylıyor musun?"}},
		{"question at the end", SessionDetail{Recap: "Hazır.", Reply: "Kod hazır.\n\n**Push edeyim mi?**"},
			Outcome{OutcomeAsks, "Push edeyim mi?"}},
		{"question in the middle", SessionDetail{Reply: "Neden kalmış? Kulaklık yüzünden. Düzelttim."},
			Outcome{OutcomeDone, "Neden kalmış? Kulaklık yüzünden. Düzelttim."}},
		{"waits for the user", SessionDetail{Reply: "Tamam, tur seni bekliyor; acelesi yok. Diğer işler bunu beklemeden sürer."},
			Outcome{OutcomeAsks, "Tamam, tur seni bekliyor"}},
		{"waits for your approval", SessionDetail{Recap: "Taslak hazır. Metinler onayınızı bekliyor."},
			Outcome{OutcomeAsks, "Metinler onayınızı bekliyor."}},
		{"waits for another job", SessionDetail{Recap: "LAN testi hazırlığı tamam; yeni paket için 7K build'i bekleniyor.", Reply: "Kapattım."},
			Outcome{OutcomeWaits, "yeni paket için 7K build'i bekleniyor."}},
		{"goes on by itself later", SessionDetail{Recap: "Kod hazır. 7D'nin ölçümü bitince, 22:05 gibi, kendiliğinden başlayacağım."},
			Outcome{OutcomeWaits, "7D'nin ölçümü bitince, 22:05 gibi, kendiliğinden başlayacağım."}},
		{"nothing is waited for", SessionDetail{Recap: "6 dosya değişti, [plan](docs/PLAN.md) güncel. Bekleyen koşu yok, hiçbir oturum seni beklemiyor."},
			Outcome{OutcomeDone, "6 dosya değişti, plan güncel. Bekleyen koşu yok, hiçbir oturum seni beklemiyor."}},
		{"paused half way", SessionDetail{Reply: "Görüntüleri alıyorum.", Steps: []Step{{Text: "Bağla", Status: StepDone}, {Text: "Sına", Status: StepActive}}},
			Outcome{OutcomeWaits, "Sına"}},
		{"english", SessionDetail{Reply: "Done. I'm waiting for your review."}, Outcome{OutcomeAsks, "I'm waiting for your review."}},
	} {
		if got := Judge(c.in); got != c.want {
			t.Errorf("%s:\ngot  %+v\nwant %+v", c.name, got, c.want)
		}
	}
}
