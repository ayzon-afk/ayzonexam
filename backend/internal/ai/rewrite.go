package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// «Перепиши на 7.0» (DECISIONS 2026-11-29): слабые предложения эссе — так, как они звучали бы на балл выше, и
// что поменялось. Отдельный запрос по кнопке ученика, не часть оценки: промпт оценки (gradeInstruction) и
// калибровка не меняются.

type RewriteRequest struct {
	Task      string // task1, task2
	Prompt    string // текст задания
	Essay     string
	Band      float64  // балл эссе
	Target    float64  // на какой балл переписать: 7.0, у сильных — выше
	Sentences []string // слабые предложения; пусто — AI выбирает сам
	Lang      string   // язык пояснений
}

// Rewrite — одно предложение: как написал, как на целевой балл, что поменялось.
type Rewrite struct {
	Original string   `json:"original"`
	Better   string   `json:"rewrite"`
	Changes  []string `json:"changes"`
}

type RewriteResult struct {
	Items []Rewrite `json:"items"`
	Model string    `json:"-"`
}

const maxRewrites = 8

const rewriteInstruction = `You are an experienced IELTS Writing examiner and coach.
The candidate's response scored Band {{BAND}}. Show how individual sentences would sound in a Band {{TARGET}} response.

Rules:
- Keep the candidate's idea and meaning. Do not add new arguments or facts.
- Fix grammar and word errors, use more precise vocabulary and collocations, a wider range of structures and natural cohesion — at Band {{TARGET}} level, not Band 9 showing off.
- Keep a similar length (at most about 1.5 times longer).
- For each sentence give "original" (copied exactly from the list or the response), "rewrite", and "changes": 1–4 short points, each saying what was changed and why it is better, written in {{LANG}}. Quote the English words you changed.
- If a list of sentences is given, rewrite exactly those, in the same order. If the list is empty, choose up to 5 sentences of the response that hold the score below Band {{TARGET}} the most.`

var rewriteSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"items": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"original": map[string]any{"type": "string"},
					"rewrite":  map[string]any{"type": "string"},
					"changes":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required": []string{"original", "rewrite", "changes"},
			},
		},
	},
	"required": []string{"items"},
}

func (g *Gemini) RewriteWriting(ctx context.Context, req RewriteRequest) (RewriteResult, error) {
	lang, ok := langNames[req.Lang]
	if !ok {
		lang = langNames["en"]
	}
	band := strconv.FormatFloat(req.Band, 'f', 1, 64)
	target := strconv.FormatFloat(req.Target, 'f', 1, 64)
	instr := strings.NewReplacer("{{BAND}}", band, "{{TARGET}}", target, "{{LANG}}", lang).Replace(rewriteInstruction)
	task := "Task 2 (essay)"
	if req.Task == "task1" {
		task = "Academic Task 1 (report on a visual)"
	}
	list := "(empty — choose yourself)"
	if len(req.Sentences) > 0 {
		var b strings.Builder
		for i, s := range req.Sentences {
			fmt.Fprintf(&b, "%d. %s\n", i+1, s)
		}
		list = b.String()
	}
	text, model, err := g.generate(ctx, generateRequest{
		SystemInstruction: &content{Parts: []part{{Text: instr}}},
		Contents: []content{{Role: "user", Parts: []part{{Text: "Task: " + task + "\n\nPrompt:\n" + strings.TrimSpace(req.Prompt) +
			"\n\n<response>\n" + req.Essay + "\n</response>\n\nSentences to rewrite:\n" + list}}}},
		GenerationConfig: map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   rewriteSchema,
			"maxOutputTokens":  8192,
		},
	})
	if err != nil {
		return RewriteResult{}, err
	}
	var r RewriteResult
	if err := json.Unmarshal([]byte(text), &r); err != nil {
		return RewriteResult{}, errors.New("gemini: ответ не по формату")
	}
	if err := r.normalize(); err != nil {
		return RewriteResult{}, fmt.Errorf("gemini: %w", err)
	}
	r.Model = model
	return r, nil
}

// normalize убирает пустое и обрезает длинное; без единого предложения ответ негоден — запрос повторится.
func (r *RewriteResult) normalize() error {
	items := r.Items[:0]
	for _, it := range r.Items {
		it.Original, it.Better = clip(it.Original, maxShort), clip(it.Better, maxShort*2)
		if it.Original == "" || it.Better == "" {
			continue
		}
		changes := it.Changes[:0]
		for _, c := range it.Changes {
			if c = clip(c, maxShort); c != "" && len(changes) < 4 {
				changes = append(changes, c)
			}
		}
		it.Changes = changes
		items = append(items, it)
		if len(items) == maxRewrites {
			break
		}
	}
	r.Items = items
	if len(items) == 0 {
		return errors.New("нет переписанных предложений")
	}
	return nil
}

// RewriteWriting в заглушке — те же предложения с пометкой: тесты и разработка без платного API.
func (Fake) RewriteWriting(_ context.Context, req RewriteRequest) (RewriteResult, error) {
	src := req.Sentences
	if len(src) == 0 {
		src = []string{strings.TrimSpace(strings.SplitN(req.Essay, ".", 2)[0]) + "."}
	}
	var r RewriteResult
	for _, s := range src {
		r.Items = append(r.Items, Rewrite{Original: s, Better: "Band " + strconv.FormatFloat(req.Target, 'f', 1, 64) + ": " + s,
			Changes: []string{"«x» → «y»: more precise word."}})
	}
	return r, r.normalize()
}
