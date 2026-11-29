// Package drill — тренажёр «Мои ошибки»: ошибки из разборов Writing и Speaking, 5 заданий в день и повторение
// по расписанию 1–3–7 дней (DECISIONS 2026-11-29). Задания строятся из пары «было → стало» без AI.
package drill

import (
	"regexp"
	"strings"
)

// token — слово (с апострофом внутри: don't, it's) или один знак препинания, с местом в исходной строке.
type token struct {
	low        string
	start, end int
}

var tokenRe = regexp.MustCompile(`[\p{L}\p{N}]+(?:['’][\p{L}]+)*|[^\s\p{L}\p{N}]`)

// maxTokens — длиннее фразы не сравниваются: ошибка из сочинения — одно предложение, не абзац.
const maxTokens = 80

func tokens(s string) []token {
	var out []token
	for _, m := range tokenRe.FindAllStringIndex(s, maxTokens) {
		out = append(out, token{low: strings.ToLower(strings.ReplaceAll(s[m[0]:m[1]], "’", "'")), start: m[0], end: m[1]})
	}
	return out
}

func (t token) word() bool {
	r := t.low[0]
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 0x80
}

// region — участок, где фразы расходятся: токены [qs, qe) «было» заменены на [fs, fe) «стало».
type region struct{ qs, qe, fs, fe int }

// diff — участки расхождения по наибольшей общей подпоследовательности токенов (регистр не важен).
func diff(q, f []token) []region {
	n, m := len(q), len(f)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if q[i].low == f[j].low {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []region
	i, j := 0, 0
	for i < n || j < m {
		if i < n && j < m && q[i].low == f[j].low {
			i, j = i+1, j+1
			continue
		}
		r := region{qs: i, fs: j}
		for i < n || j < m {
			if i < n && j < m && q[i].low == f[j].low {
				break
			}
			if j == m || i < n && lcs[i+1][j] >= lcs[i][j+1] {
				i++
			} else {
				j++
			}
		}
		r.qe, r.fe = i, j
		out = append(out, r)
	}
	return out
}

// words — слова участка без знаков препинания.
func words(ts []token) []string {
	var out []string
	for _, t := range ts {
		if t.word() {
			out = append(out, t.low)
		}
	}
	return out
}
