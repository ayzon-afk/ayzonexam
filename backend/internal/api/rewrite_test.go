package api

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ayzonexam/internal/ai"
)

// countingAI считает запросы «переписать»: второй раз результат берётся из базы.
type countingAI struct {
	ai.Fake
	n atomic.Int32
}

func (c *countingAI) RewriteWriting(ctx context.Context, req ai.RewriteRequest) (ai.RewriteResult, error) {
	c.n.Add(1)
	return c.Fake.RewriteWriting(ctx, req)
}

// «Перепиши на 7.0»: слабые предложения — где разбор нашёл ошибки; первая кнопка — один запрос к AI, дальше из
// базы; до окончания проверки и чужому — нельзя.
func TestWritingRewrite(t *testing.T) {
	counting := &countingAI{}
	h := newHandler(t, Deps{AI: counting})
	ctx := t.Context()
	auth := initData(9601, "")
	do(t, h, "GET", "/api/me", auth, "")
	var uid int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE telegram_id = 9601`).Scan(&uid)

	essay := "Nowadays many people use the internet every day. In nowadays the technology are developing very fast. " +
		"I think it is good thing for students. Some people disagree with this view."
	fb := `{"summary":"s","criteria":{},"mistakes":[
		{"quote":"In nowadays the technology are developing","fix":"Nowadays, technology is developing","why":"w","criterion":"GRA"},
		{"quote":"it is good thing","fix":"it is a good thing","why":"w","criterion":"GRA"}],"corrected":"","next_band":[]}`
	var done, queued int64
	pool.QueryRow(ctx, `INSERT INTO writing_checks (user_id, task, prompt, essay, words, source, lang, status, band, run_after, created_at, finished_at, feedback)
		VALUES ($1, 'task2', 'p', $2, 30, 'text', 'ru', 'done', 6.0, $3, $3, $3, $4) RETURNING id`, uid, essay, now.Add(-time.Hour), fb).Scan(&done)
	pool.QueryRow(ctx, `INSERT INTO writing_checks (user_id, task, essay, words, source, lang, run_after, created_at)
		VALUES ($1, 'task2', 'e', 30, 'text', 'ru', $2, $2) RETURNING id`, uid, now).Scan(&queued)
	path := "/api/writing/checks/" + strconv.FormatInt(done, 10) + "/rewrite"

	r := do(t, h, "GET", path, auth, "")
	sentences, _ := r.body["sentences"].([]any)
	if r.code != 200 || r.body["target"] != 7.0 || len(sentences) != 2 || r.body["items"] != nil ||
		sentences[0] != "In nowadays the technology are developing very fast." || sentences[1] != "I think it is good thing for students." {
		t.Fatalf("слабые предложения: %d %s", r.code, r.raw)
	}
	r = do(t, h, "POST", path, auth, "")
	items, _ := r.body["items"].([]any)
	if r.code != 200 || len(items) != 2 || items[0].(map[string]any)["original"] != sentences[0] {
		t.Fatalf("переписать: %d %s", r.code, r.raw)
	}
	do(t, h, "POST", path, auth, "")
	if g := do(t, h, "GET", path, auth, ""); len(g.body["items"].([]any)) != 2 || counting.n.Load() != 1 {
		t.Fatalf("второй раз — из базы: запросов к AI %d, %s", counting.n.Load(), g.raw)
	}
	if r := do(t, h, "POST", "/api/writing/checks/"+strconv.FormatInt(queued, 10)+"/rewrite", auth, ""); r.code != 409 {
		t.Fatalf("до окончания проверки: %d", r.code)
	}
	if r := do(t, h, "GET", path, initData(9602, ""), ""); r.code != 404 {
		t.Fatalf("чужая проверка: %d", r.code)
	}
}
