package main

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
)

const (
	API_WEBD     = "https://api.github.com/repos/Brenollab/webd/releases/latest"
	SITE_VERSOES = "https://github.com/Brenollab/webd/releases/latest"
)

// versaoNova: the newer webd on GitHub, "" when there is none.
func versaoNova(api string) string {
	var r release
	lerJSON(api, &r)
	if v := strings.TrimPrefix(r.Tag, "v"); reNum.MatchString(v) && !novaOuIgual(VERSAO, v) {
		return v
	}
	return ""
}

// verVersao looks once per opening. It only tells: the user updates.
func (a *App) verVersao(api string) {
	if !CFG.AvisarVersao {
		return
	}
	if v := versaoNova(api); v != "" {
		a.mu.Lock()
		a.versaoNova = v
		a.mu.Unlock()
	}
}

// podeCortar: a part only makes sense for the picture or the sound of one finished video.
func (a *App) podeCortar() bool {
	return a.podeNome() && a.aba < 2 && !a.info.Live && a.info.faixas == nil
}

func (a *App) teclaCorte(k string) {
	if k == "\r" {
		txt := strings.NewReplacer(" ", "", "–", "-").Replace(a.texto)
		c, ok := lerCorte(txt)
		switch {
		case txt == "":
			c = [2]float64{}
		case !ok:
			a.aviso = tx("corte_tit")
			return
		case a.info.Duration > 0 && c[0] >= a.info.Duration:
			a.aviso = tx("corte_fora", "x", hmsTela(a.info.Duration))
			return
		case a.info.Duration > 0 && c[1] > a.info.Duration:
			c[1] = a.info.Duration
		}
		a.corte = c
	}
	a.fase, a.texto, a.aviso = "escolha", "", ""
}

type entrada1 struct {
	Type, Title, ID, URL string
	Duration             float64
}

// podeItens: a playlist whose videos are listed. A channel's page lists its tabs instead.
func (a *App) podeItens() bool {
	if a.info == nil || a.info.Type != "playlist" || len(a.urls) != 1 {
		return false
	}
	if len(a.info.faixas) > 1 {
		return true
	}
	var e struct {
		Entries []json.RawMessage
	}
	return len(a.info.Entries) > 1 && json.Unmarshal(a.info.Entries[0], &e) == nil && e.Entries == nil
}

func (a *App) abrirItens() {
	a.itens = nil
	nome := func(tit string, dur float64) {
		if dur > 0 {
			tit += "\x00" + hmsTela(dur)
		}
		a.itens = append(a.itens, tit)
	}
	for _, f := range a.info.faixas {
		nome(f.nome(), f.seg)
	}
	if a.itens == nil {
		for _, b := range a.info.Entries {
			var e entrada1
			_ = json.Unmarshal(b, &e)
			end := ""
			if e.URL != "" {
				end = strings.ReplaceAll(path.Base(e.URL), "-", " ")
			}
			nome(ou(e.Title, end, e.ID, "?"), e.Duration)
		}
	}
	if len(a.marc) != len(a.itens) {
		a.marc = slices.Repeat([]bool{true}, len(a.itens))
		a.selM = 0
	}
	a.fase, a.aviso = "itens", ""
}

func (a *App) teclaItens(k string) {
	n := len(a.itens)
	nenhum := !slices.Contains(a.marc, true)
	a.aviso = ""
	switch k {
	case "up":
		a.selM = (a.selM + n - 1) % n
	case "down":
		a.selM = (a.selM + 1) % n
	case " ":
		a.marc[a.selM] = !a.marc[a.selM]
	case "a", "A":
		a.marc = slices.Repeat([]bool{slices.Contains(a.marc, false)}, n)
	case "\r", "\x1b":
		if nenhum && k == "\r" {
			a.aviso = tx("itens_nada")
			return
		}
		if nenhum || !slices.Contains(a.marc, false) {
			a.marc = nil
		}
		a.fase = "escolha"
	}
}

func (a *App) painelItens(cols, rows int) []linha {
	n, vis := len(a.itens), max(3, min(14, rows-16))
	pw := max(30, min(cols-4, 74))
	iw := pw - 6
	ini := max(0, min(a.selM-vis/2, n-vis))
	a.iniOp = ini
	marcados := 0
	for _, m := range a.marc {
		if m {
			marcados++
		}
	}
	topo := fmt.Sprintf("%s %d/%d ", tx("itens"), marcados, n)
	out := []linha{{{corta(a.info.Title, pw), BD}}, {}, {{"╭─ " + topo + strings.Repeat("─", max(0, pw-4-larg(topo))) + "╮", DM}}}
	for i := ini; i < min(n, ini+vis); i++ {
		tit, dur, _ := strings.Cut(a.itens[i], "\x00")
		cur, est, marca := "  ", DM, "·"
		if a.marc[i] {
			est, marca = "", simplificar("✓")
		}
		if i == a.selM {
			cur, est = "❯ ", BD
		}
		txt := corta(fmt.Sprintf("%s%s %2d  %s", cur, marca, i+1, strings.Join(strings.Fields(tit), " ")), iw-larg(dur)-1)
		seta := " "
		if i == ini && ini > 0 {
			seta = "↑"
		} else if i == ini+vis-1 && i < n-1 {
			seta = "↓"
		}
		out = append(out, linha{{MARGEM, DM}, {txt, est}, {strings.Repeat(" ", max(0, iw-larg(txt)-larg(dur))), ""}, {dur, DM}, {" " + seta + "│", DM}})
	}
	out = append(out, linha{{"╰" + strings.Repeat("─", pw-2) + "╯", DM}})
	if a.aviso != "" {
		out = append(out, linha{{"✗ " + a.aviso, DM}})
	}
	return out
}
