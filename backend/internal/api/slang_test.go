package api

import (
	"strings"
	"testing"
	"time"
)

// «Как говорят американцы»: список, карточка с переводами, «Повторять», озвучка один раз и слово дня в боте.
func TestSlang(t *testing.T) {
	c := &clock{t: time.Date(2026, 12, 20, 4, 30, 0, 0, time.UTC)} // 09:30 по Ташкенту, свой день рассылки
	msg := &fakeBotAPI{}
	h := newHandler(t, Deps{Now: c.now, Msg: msg})
	const tg = 9501
	auth := initDataAt(tg, c.now())
	if r := do(t, h, "PATCH", "/api/me", auth, `{"goal_band":7,"onboarded":true,"lang":"uz"}`); r.code != 200 {
		t.Fatalf("онбординг: %d %s", r.code, r.raw)
	}

	r := do(t, h, "GET", "/api/slang", auth, "")
	list, _ := r.body["phrases"].([]any)
	word, _ := r.body["word"].(map[string]any)
	if r.code != 200 || len(list) < 150 || word == nil || word["meaning"] == "" {
		t.Fatalf("список: %d, слово дня %v", len(list), word)
	}
	if w := do(t, h, "GET", "/api/slang/word", auth, ""); w.body["phrase"] != word["phrase"] {
		t.Fatalf("слово дня отдельно: %s", w.raw)
	}
	var id float64
	for _, x := range list {
		if p := x.(map[string]any); p["phrase"] == "no cap" {
			id = p["id"].(float64)
			if p["meaning"] != "hazilsiz, rostdan" || p["kind"] != "slang" || p["speaking"] != false {
				t.Fatalf("фраза на узбекском: %v", p)
			}
		}
	}
	path := "/api/slang/" + jsonOf(t, int64(id))
	r = do(t, h, "GET", path, auth, "")
	tr, _ := r.body["translations"].(map[string]any)
	if r.code != 200 || tr["ru"] != "без шуток, реально" || tr["uz"] == "" || !strings.Contains(r.body["dialog"].(string), "B:") || r.body["status"] != "" {
		t.Fatalf("карточка: %s", r.raw)
	}
	if r := do(t, h, "POST", path+"/learn", auth, ""); r.code != 200 || r.body["status"] != "learning" {
		t.Fatalf("повторять: %d %s", r.code, r.raw)
	}
	if r := do(t, h, "GET", "/api/slang/999999", auth, ""); r.code != 404 {
		t.Fatalf("нет фразы: %d", r.code)
	}

	// Озвучка: первый раз — запись в media, второй — та же запись; файл открыт без входа.
	a1 := do(t, h, "GET", path+"/audio", auth, "")
	a2 := do(t, h, "GET", path+"/audio", auth, "")
	url, _ := a1.body["url"].(string)
	if a1.code != 200 || !strings.HasPrefix(url, "/media/") || a2.body["url"] != url {
		t.Fatalf("озвучка: %s / %s", a1.raw, a2.raw)
	}
	if m := do(t, h, "GET", url, "", ""); m.code != 200 || !strings.HasPrefix(m.raw, "RIFF") {
		t.Fatalf("файл озвучки: %d", m.code)
	}

	// Утром — слово дня в том же сообщении, что вопрос дня.
	if err := h.SendDaily(t.Context()); err != nil {
		t.Fatal(err)
	}
	var mine string
	for _, m := range msg.sent {
		if m.chat == tg {
			mine = m.text
		}
	}
	if !strings.Contains(mine, "Kun so‘zi: "+word["phrase"].(string)) {
		t.Fatalf("слово дня в боте: %q", mine)
	}
}

// Каждая фраза банка — с переводом и пояснением на трёх языках и диалогом из реплик A и B.
func TestSlangBank(t *testing.T) {
	rows, err := pool.Query(t.Context(), `SELECT phrase, meaning->>'ru', meaning->>'uz', meaning->>'en', usage->>'ru', usage->>'uz', usage->>'en', dialog FROM slang`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	speaking := 0
	for rows.Next() {
		var f [8]string
		if err := rows.Scan(&f[0], &f[1], &f[2], &f[3], &f[4], &f[5], &f[6], &f[7]); err != nil {
			t.Fatal(err)
		}
		for i, v := range f {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%q: пустое поле %d", f[0], i)
			}
		}
		if !strings.HasPrefix(f[7], "A: ") || !strings.Contains(f[7], "\nB: ") {
			t.Errorf("%q: диалог %q", f[0], f[7])
		}
	}
	pool.QueryRow(t.Context(), `SELECT count(*) FROM slang WHERE speaking`).Scan(&speaking)
	if speaking < 20 {
		t.Fatalf("фраз с пометкой «можно на Speaking»: %d", speaking)
	}
}
