// Full-screen UI for `webd` with no arguments: paste a link, pick, done.
// Layout and flow inspired by yoinks (MIT, Pablo Stanley); the download engine is webd's.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-runewidth"
)

var TXT_TELA = map[string]map[string]string{
	"pt": {
		"tagline": "cole. escolha. pronto.",
		"cole":    "Cole um link", "botao": "baixar", "pasta_tit": "Pasta de destino",
		"ajustes": "ajustes", "mudar": "mudar", "editar": "editar arquivo", "ligado": "ligado",
		"desligado": "desligado", "nenhum": "nenhum", "salvo_em": "salvo em {x}  ·  dá para editar à mão",
		"clip": "tem um link copiado  ·  ⇥ cola", "clip_ok": "da área de transferência  ·  ↵ baixa",
		"nao_link": "isso não parece um link: cole o endereço completo",
		"abrindo":  "abrindo o link…", "escolher": "escolher", "aba": "aba", "baixar": "baixar",
		"voltar": "voltar", "sair": "sair", "cancelar": "cancelar", "historico": "histórico",
		"idioma": "english", "tentar": "tentar de novo", "abrir": "abrir pasta",
		"outro": "↵ baixar outro", "galeria": "baixar como galeria", "playlist": "playlist",
		"so_este": "só este", "inteira": "inteira", "comecando": "começando…",
		"processando": "processando…", "parte": "parte {n}", "resta": "{x} restante",
		"pronto": "✓ pronto! ", "onde": "seu arquivo está em:", "prontos": "✓ {ok} de {n} prontos ",
		"videos": "{n} vídeos", "original": "original (sem converter)", "melhor": "melhor",
	},
	"en": {
		"tagline": "paste. pick. done.",
		"cole":    "Paste a link", "botao": "download", "pasta_tit": "Save to folder",
		"ajustes": "settings", "mudar": "change", "editar": "edit file", "ligado": "on",
		"desligado": "off", "nenhum": "none", "salvo_em": "saved in {x}  ·  editable by hand",
		"clip": "link in your clipboard  ·  ⇥ paste", "clip_ok": "from your clipboard  ·  ↵ download",
		"nao_link": "that doesn't look like a link: paste the full address",
		"abrindo":  "opening the link…", "escolher": "choose", "aba": "tab", "baixar": "download",
		"voltar": "back", "sair": "quit", "cancelar": "cancel", "historico": "history",
		"idioma": "português", "tentar": "try again", "abrir": "open folder",
		"outro": "↵ download another", "galeria": "download as gallery", "playlist": "playlist",
		"so_este": "this one", "inteira": "whole", "comecando": "starting…",
		"processando": "processing…", "parte": "part {n}", "resta": "{x} left",
		"pronto": "✓ done! ", "onde": "find your file in:", "prontos": "✓ {ok} of {n} done ",
		"videos": "{n} videos", "original": "original (no conversion)", "melhor": "best",
	},
}

var ABAS = map[string][]string{"pt": {"vídeo", "áudio", "extras"}, "en": {"video", "audio", "extras"}}
var DESC = map[string]map[string]string{
	"pt": {"mp3": "toca em tudo", "m4a": "leve, celular", "ogg": "vorbis, livre",
		"opus": "menor, ótimo", "flac": "sem perda", "wav": "sem compressão",
		"alac": "sem perda, apple", "wma": "windows antigo", "aiff": "sem perda, mac"},
	"en": {"mp3": "plays anywhere", "m4a": "light, phones", "ogg": "vorbis, free",
		"opus": "smallest, great", "flac": "lossless", "wav": "uncompressed",
		"alac": "lossless, apple", "wma": "old windows", "aiff": "lossless, mac"},
}

func tx(chave string, kv ...any) string {
	s := TXT_TELA[CFG.Lingua][chave]
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+fmt.Sprint(kv[i])+"}", fmt.Sprint(kv[i+1]))
	}
	return simplificar(s)
}

// simplificar swaps glyphs the classic console font lacks, before widths are measured.
func simplificar(s string) string {
	if simples() {
		return SIMPLES.Replace(s)
	}
	return s
}

var LOGO = []string{
	"█ █ █ █▀▀ █▀▄ █▀▄",
	"█ █ █ █▀▀ █▀▄ █ █",
	" ▀ ▀  ▀▀▀ ▀▀  ▀▀ ",
}

const SITES = "youtube · x · instagram · tiktok · soundcloud · +1800"

var VIDEOS = []string{"mp4", "mkv", "webm", "mov", "avi", "flv", "ts", "m4v", "3gp", "wmv", "mpg", "ogv", "gif"}
var AUDIOS = []string{"mp3", "m4a", "ogg", "opus", "flac", "wav", "alac", "aiff", "wma", "mka", "ac3",
	"eac3", "mp2", "amr", "wv", "tta", "caf", "au", "oga"}

type extra struct {
	pt, en   string
	palavras []string
}

var EXTRAS = []extra{
	{"legenda · srt", "subtitles · srt", []string{"legenda", "srt"}},
	{"legenda · vtt", "subtitles · vtt", []string{"legenda", "vtt"}},
	{"transcrição · txt", "transcript · txt", []string{"tr", "txt"}},
	{"transcrição · md", "transcript · md", []string{"tr", "md"}},
	{"transcrição · json", "transcript · json", []string{"tr", "json"}},
	{"capa · jpg", "cover · jpg", []string{"capa", "jpg"}},
	{"capa · png", "cover · png", []string{"capa", "png"}},
	{"info · json", "info · json", []string{"info"}},
	{"descrição", "description", []string{"desc"}},
	{"comentários (1000)", "comments (1000)", []string{"comentarios"}},
	{"galeria · imagens", "gallery · images", []string{"galeria"}},
	{"galeria · zip", "gallery · zip", []string{"galeria", "zip"}},
}

type ajuste struct{ chave, pt, en string }

var AJUSTES = []ajuste{
	{"pasta", "pasta de download", "download folder"},
	{"lingua", "idioma", "language"},
	{"video_padrao", "formato de vídeo padrão", "default video format"},
	{"audio_capa_e_tags", "capa e tags no áudio", "cover and tags in audio"},
	{"video_capitulos_e_tags", "capítulos e tags no vídeo", "chapters and tags in video"},
	{"modo_rapido", "modo rápido (YouTube)", "fast mode (YouTube)"},
	{"partes_paralelas", "partes baixadas em paralelo", "parallel fragments"},
	{"navegador_cookies", "login pelo navegador", "sign in via browser"},
	{"tirar_patrocinio", "cortar patrocínio", "cut sponsor segments"},
	{"legenda_embutida", "legenda embutida no vídeo", "subtitles inside the video"},
	{"guardar_historico", "guardar histórico de links", "keep link history"},
}

var PLATAFORMAS = [][2]string{{"youtube.com", "YouTube"}, {"youtu.be", "YouTube"},
	{"x.com", "X / Twitter"}, {"twitter.com", "X / Twitter"}, {"instagram.com", "Instagram"},
	{"threads.net", "Threads"}, {"threads.com", "Threads"}, {"tiktok.com", "TikTok"},
	{"vimeo.com", "Vimeo"}, {"twitch.tv", "Twitch"}, {"reddit.com", "Reddit"},
	{"facebook.com", "Facebook"}, {"soundcloud.com", "SoundCloud"},
	{"bandcamp.com", "Bandcamp"}, {"pinterest.com", "Pinterest"}}

const GIRA = "╭╮╯╰" // a rounded corner going around

// the classic console font (Consolas) lacks these; Windows Terminal falls back to other fonts
var SIMPLES = strings.NewReplacer("❯", "›", "✓", "√", "✗", "×", "▶", "►", "◆", "♦", "↵", "enter", "⇥", "tab")

const INV = "\033[7m"

func init() { runewidth.DefaultCondition.EastAsianWidth = false }

func larg(s string) int { return runewidth.StringWidth(s) }

func corta(s string, n int) string {
	if larg(s) <= n {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && larg(string(r)) > n-1 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// cortaEsq: paths keep the end, which is the part that matters.
func cortaEsq(s string, n int) string {
	r := []rune(s)
	if len(r) <= n || n < 2 {
		return s
	}
	return "…" + string(r[len(r)-(n-1):])
}

func quebra(s string, n int) []string {
	var linhas []string
	atual := ""
	for _, p := range strings.Fields(s) {
		if atual != "" && larg(atual)+1+larg(p) > n {
			linhas = append(linhas, atual)
			atual = p
		} else if atual != "" {
			atual += " " + p
		} else {
			atual = p
		}
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	for i := range linhas {
		linhas[i] = corta(linhas[i], n)
	}
	return linhas
}

func padDir(s string, n int) string { return s + strings.Repeat(" ", max(0, n-larg(s))) }

func hmsTela(seg float64) string {
	s := int(seg)
	h, m, x := s/3600, s%3600/60, s%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, x)
	}
	return fmt.Sprintf("%d:%02d", m, x)
}

func plataforma(u string) string {
	if !strings.Contains(u, "://") {
		u = "https://" + u
	}
	p, err := url.Parse(u)
	host := ""
	if err == nil {
		host = strings.ToLower(p.Hostname())
	}
	host = strings.TrimPrefix(strings.TrimPrefix(host, "www."), "m.")
	for _, kv := range PLATAFORMAS {
		if host == kv[0] || strings.HasSuffix(host, "."+kv[0]) {
			return kv[1]
		}
	}
	return host
}

// seg is a piece of text and its style; a line is a list of them.
type seg struct{ t, e string }
type linha []seg

func pinta(l linha) string {
	var sb strings.Builder
	for _, s := range l {
		if s.e != "" {
			sb.WriteString(s.e + s.t + R)
		} else {
			sb.WriteString(s.t)
		}
	}
	return sb.String()
}

func plano(l linha) string {
	var sb strings.Builder
	for _, s := range l {
		sb.WriteString(s.t)
	}
	return sb.String()
}

type formato struct {
	Acodec         string  `json:"acodec"`
	Vcodec         string  `json:"vcodec"`
	Ext            string  `json:"ext"`
	Height         float64 `json:"height"`
	Abr            float64 `json:"abr"`
	Tbr            float64 `json:"tbr"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
}

type Info struct {
	Title         string            `json:"title"`
	Duration      float64           `json:"duration"`
	Uploader      string            `json:"uploader"`
	Type          string            `json:"_type"`
	PlaylistCount int               `json:"playlist_count"`
	Entries       []json.RawMessage `json:"entries"`
	Formats       []formato         `json:"formats"`
}

func nada(c string) bool { return c == "" || c == "none" }

type opcao struct {
	ico, rot, desc string
	palavras       []string
	alt            int
}

type progTela struct {
	rot, titulo, conv string
	i, n, parte, arqs int
	ult               float64
	dados             *progresso
}

type resTela struct {
	ok, n     int
	arq, erro string
}

type App struct {
	mu                       sync.Mutex
	fase, texto, aviso, erro string
	urls                     []string
	info                     *Info
	aba, extV, selAj, histI  int
	sel                      [3]int
	playlist, erroGaleria    bool
	saindo, fim              bool
	proc                     *os.Process
	gen                      int
	prog                     progTela
	res                      resTela
	infoArq, clip, ultimo    string
	inicio, t0               time.Time
	atrasos                  [3][]float64
	botoes                   []area // where the clickable buttons were drawn last
}

// area: screen cells (1-based, inclusive) that act as a key when clicked.
type area struct {
	y0, y1, x0, x1 int
	k              string
}

func novoApp() *App {
	a := &App{fase: "input", histI: -1, t0: time.Now(), inicio: time.Now(), clip: areaTransf()}
	for r := range LOGO {
		for c := range []rune(LOGO[r]) {
			a.atrasos[r] = append(a.atrasos[r], float64((r*31+c*17)*7919%450)/1000)
		}
	}
	return a
}

func (a *App) genAtual() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.gen
}

// opcoes: the choices in the current tab.
func (a *App) opcoes() []opcao {
	switch a.aba {
	case 0:
		ext := VIDEOS[a.extV]
		var fmts []formato
		if a.info != nil {
			fmts = a.info.Formats
		}
		var ba formato
		for _, f := range fmts {
			if !nada(f.Acodec) && nada(f.Vcodec) && max(f.Abr, f.Tbr) > max(ba.Abr, ba.Tbr) {
				ba = f
			}
		}
		tamA := ou2(ba.Filesize, ba.FilesizeApprox)
		var alturas []int
		melhorDe := map[int]formato{}
		nota := func(f formato) float64 {
			n := f.Tbr
			if f.Ext == "mp4" {
				n += 10000
			}
			if strings.HasPrefix(f.Vcodec, "avc") {
				n += 5000
			}
			return n
		}
		for _, f := range fmts {
			h := int(f.Height)
			if nada(f.Vcodec) || h == 0 {
				continue
			}
			b, ok := melhorDe[h]
			if !ok {
				alturas = append(alturas, h)
			}
			if !ok || nota(f) > nota(b) {
				melhorDe[h] = f
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(alturas)))
		var ops []opcao
		for _, h := range alturas[:min(8, len(alturas))] {
			b := melhorDe[h]
			t := ou2(b.Filesize, b.FilesizeApprox)
			if nada(b.Acodec) {
				t += tamA
			}
			rot := fmt.Sprintf("%dp · %s", h, ext)
			if t > 0 && ext != "gif" {
				rot += " · ~" + tam(t)
			}
			ops = append(ops, opcao{ico: "▶", rot: rot, palavras: []string{ext}, alt: h})
		}
		if len(ops) == 0 { // playlists and sites without a format list
			ops = append(ops, opcao{ico: "▶", rot: tx("melhor") + " · " + ext, palavras: []string{ext}})
			for _, h := range []int{1080, 720, 480, 360} {
				ops = append(ops, opcao{ico: "▶", rot: fmt.Sprintf("%dp · %s", h, ext), palavras: []string{ext}, alt: h})
			}
		}
		return ops
	case 1:
		var ops []opcao
		for _, x := range AUDIOS {
			ops = append(ops, opcao{ico: "♪", rot: padDir(x, 5), desc: DESC[CFG.Lingua][x], palavras: []string{x}})
		}
		return append(ops, opcao{ico: "♪", rot: tx("original"), palavras: []string{"audio"}})
	}
	var ops []opcao
	for _, e := range EXTRAS {
		rot := e.pt
		if CFG.Lingua != "pt" {
			rot = e.en
		}
		ops = append(ops, opcao{ico: "◆", rot: rot, palavras: e.palavras})
	}
	return ops
}

func ou2(a, b float64) float64 {
	if a > 0 {
		return a
	}
	return b
}

// Workers: called with a.mu held; their goroutines lock it themselves.

func (a *App) sondar() {
	gen, link := a.gen, a.urls[0]
	a.fase, a.aviso = "probe", ""
	a.apagarInfo()
	base := []string{"-J", "--flat-playlist", "--no-playlist", "--no-warnings",
		"--cache-dir", filepath.Join(CACHE, "yt-dlp")}
	if CFG.NavegadorCookies != "" {
		base = append(base, "--cookies-from-browser", CFG.NavegadorCookies)
	}
	// fast path first (no JavaScript challenge solver, ~6 s less on YouTube), deno if refused
	var comJS []string
	if d := achar("deno"); d != "" {
		comJS = []string{"--js-runtimes", "deno:" + d}
	}
	jeitos := [][]string{comJS}
	if CFG.ModoRapido {
		jeitos = [][]string{{"--no-js-runtimes"}, comJS}
	}
	yt := ou(achar("yt-dlp"), "yt-dlp")

	go func() {
		var out []byte
		errS, ok := "", false
		for _, extra := range jeitos {
			c := comando(yt, append(append(slices.Clone(base), extra...), link)...)
			var so, se bytes.Buffer
			c.Stdout, c.Stderr = &so, &se
			if err := c.Start(); err != nil {
				errS = err.Error()
				break
			}
			a.mu.Lock()
			if gen != a.gen {
				a.mu.Unlock()
				matarArvore(c.Process)
				c.Wait()
				return
			}
			a.proc = c.Process
			a.mu.Unlock()
			registrar(c.Process)
			ok = c.Wait() == nil
			soltar(c.Process)
			out, errS = so.Bytes(), se.String()
			a.mu.Lock()
			if a.proc == c.Process {
				a.proc = nil
			}
			a.mu.Unlock()
			if a.genAtual() != gen || ok || !RETENTAR.MatchString(errS) {
				break
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen != a.gen {
			return
		}
		var inf Info
		if ok && json.Unmarshal(out, &inf) == nil {
			// saved so the download skips a second extraction (yt-dlp --load-info-json)
			os.MkdirAll(CACHE, 0o755)
			if f, err := os.CreateTemp(CACHE, "webd-*.json"); err == nil {
				f.Write(out)
				f.Close()
				a.infoArq = f.Name()
			}
			a.info, a.aba, a.sel, a.fase = &inf, 0, [3]int{}, "escolha"
			if i := slices.Index(VIDEOS, CFG.VideoPadrao); i >= 0 {
				a.extV = i
			}
			return
		}
		var linhas []string
		for _, l := range strings.Split(strings.TrimSpace(errS), "\n") {
			if strings.Contains(l, "ERROR:") {
				linhas = append(linhas, l)
			}
		}
		if len(linhas) == 0 {
			linhas = strings.Split(strings.TrimSpace(errS), "\n")
		}
		ult := linhas[len(linhas)-1]
		if _, depois, achou := strings.Cut(ult, "ERROR:"); achou {
			ult = depois
		}
		a.mostrarErro(explicar(ou(strings.TrimSpace(ult), "?")), true)
		marcar(link, "erro", a.erro)
	}()
}

func (a *App) baixar(spec Spec, rotulo string) {
	if spec.Tipo == "galeria" && achar("gallery-dl") == "" {
		a.mostrarErro(t("falta_cli", "x", "gallery-dl"), false)
		return
	}
	if a.playlist || (a.info != nil && a.info.Type == "playlist") {
		spec.Mods["playlist"] = true
	}
	gen, pasta := a.gen, CFG.Pasta
	a.fase, a.inicio = "baixando", time.Now()
	titulo := a.urls[0]
	if a.info != nil && a.info.Title != "" {
		titulo = a.info.Title
	}
	a.prog = progTela{rot: rotulo, titulo: titulo}

	cb := func(ev string, dado any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen != a.gen {
			if p, ok := dado.(*os.Process); ok && ev == "proc" {
				matarArvore(p) // started after the cancel: stop it too
			}
			return
		}
		pr := &a.prog
		switch ev {
		case "proc":
			a.proc = dado.(*os.Process)
		case "fim":
			if a.proc == dado.(*os.Process) {
				a.proc = nil
			}
		case "titulo":
			pr.titulo, pr.n, pr.parte, pr.ult, pr.dados, pr.conv = dado.(string), pr.n+1, 0, 0, nil, ""
		case "progresso":
			d := dado.(progresso)
			if d.feito < pr.ult {
				pr.parte++
			}
			pr.ult, pr.dados = d.feito, &d
		case "convertendo":
			pr.conv = dado.(string)
		case "galeria":
			pr.arqs = dado.(int)
		}
	}

	urls := slices.Clone(a.urls)
	for _, u := range urls {
		marcar(u, "fila", "")
	}
	// reuse the probe only where it is safe: one plain video or audio download
	info := ""
	if len(urls) == 1 && (spec.Tipo == "video" || spec.Tipo == "audio") && !spec.Mods["playlist"] && a.info != nil {
		info = a.infoArq
	}

	go func() {
		var res []resultado
		defer func() { // keep the UI alive, show what broke
			if e := recover(); e != nil {
				a.mu.Lock()
				defer a.mu.Unlock()
				marcar(urls[min(len(res), len(urls)-1)], "erro", fmt.Sprint(e))
				if gen == a.gen {
					a.mostrarErro(fmt.Sprint(e), false)
				}
			}
		}()
		os.MkdirAll(pasta, 0o755)
		for i, u := range urls {
			a.mu.Lock()
			if gen == a.gen {
				a.prog.i, a.prog.dados, a.prog.conv = i, nil, ""
			}
			a.mu.Unlock()
			r := executar(spec, u, pasta, true, cb, info, func() bool { return a.genAtual() != gen })
			res = append(res, r)
			a.mu.Lock()
			if gen != a.gen {
				if !a.saindo { // esc: canceled on purpose, nothing to log
					for _, x := range urls[i:] {
						marcar(x, "tirar", "")
					}
				}
				a.mu.Unlock()
				return // quitting: the links stay queued and go to webd.log
			}
			a.mu.Unlock()
			marcarFim(u, r)
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen != a.gen {
			return
		}
		var oks []resultado
		erro := ""
		for _, r := range res {
			if r.ok {
				oks = append(oks, r)
			} else if erro == "" {
				erro = r.erro
			}
		}
		if len(oks) == 0 {
			a.mostrarErro(ou(res[len(res)-1].erro, t("falhou")), false)
			return
		}
		arq := pasta
		for _, r := range oks {
			if len(r.arquivos) > 0 {
				arq = r.arquivos[len(r.arquivos)-1]
			}
		}
		a.res = resTela{len(oks), len(res), arq, erro}
		guardarHistorico(a.urls[0])
		a.fase = "pronto"
	}()
}

var reErroSite = regexp.MustCompile(`^\[[\w:]+\] [^ ]+: `)
var reCausa = regexp.MustCompile(`\s*\(caused by .*`)

func (a *App) mostrarErro(msg string, galeria bool) {
	msg = reCausa.ReplaceAllString(reErroSite.ReplaceAllString(msg, ""), "")
	a.erro, a.erroGaleria, a.fase = msg, galeria, "erro"
}

func (a *App) cancelar() {
	a.gen++
	if a.proc != nil {
		matarArvore(a.proc)
		a.proc = nil
	}
	if a.fase == "baixando" { // drop the half-written files of this run
		raiz := CFG.Pasta // playlists and transcripts write one folder down
		p1, _ := filepath.Glob(filepath.Join(raiz, "*.part"))
		p2, _ := filepath.Glob(filepath.Join(raiz, "*", "*.part"))
		for _, f := range append(p1, p2...) {
			if st, err := os.Stat(f); err == nil && !st.ModTime().Before(a.inicio.Add(-time.Second)) {
				os.Remove(f)
			}
		}
	}
}

func (a *App) apagarInfo() {
	if a.infoArq != "" {
		os.Remove(a.infoArq)
		a.infoArq = ""
	}
}

func (a *App) valor(k string) string {
	v := campo(&CFG, k).Interface()
	switch x := v.(type) {
	case bool:
		if x {
			return tx("ligado")
		}
		return tx("desligado")
	case string:
		switch {
		case k == "pasta":
			casa, _ := os.UserHomeDir()
			if casa != "" && strings.HasPrefix(x, casa) {
				x = "~" + x[len(casa):]
			}
			return cortaEsq(x, 24)
		case k == "lingua" && x == "pt":
			return "português"
		case k == "lingua":
			return "english"
		case x == "":
			return tx("nenhum")
		}
		return x
	}
	return fmt.Sprint(v)
}

func (a *App) mudar(k string, passo int) {
	f := campo(&CFG, k)
	if k == "pasta" {
		a.fase, a.texto, a.aviso = "pasta", CFG.Pasta, ""
		return
	}
	if f.Kind() == reflect.Bool {
		f.SetBool(!f.Bool())
		if k == "guardar_historico" && !f.Bool() { // turned off: forget what was kept
			os.Remove(HIST)
		}
	} else {
		ops := OPCOES[k]
		i := slices.Index(ops, f.Interface())
		f.Set(reflect.ValueOf(ops[((i+passo)%len(ops)+len(ops))%len(ops)]))
	}
	salvarConfig()
}

func (a *App) painelAjustes(cols int) []linha {
	pw := max(40, min(cols-4, 62))
	iw, tit := pw-6, tx("ajustes")
	out := []linha{{{"╭─ ", DM}, {tit, BD}, {" " + strings.Repeat("─", pw-5-larg(tit)) + "╮", DM}}}
	for j, aj := range AJUSTES {
		sel, val := j == a.selAj, a.valor(aj.chave)
		rot := aj.pt
		if CFG.Lingua != "pt" {
			rot = aj.en
		}
		marca, estilo, estiloV := "  ", "", DM
		if sel {
			marca, estilo, estiloV = "❯ ", BD, ""
		}
		esq := corta(marca+rot, iw-larg(val)-2)
		out = append(out, linha{{"│  ", DM}, {esq, estilo}, {strings.Repeat(" ", max(0, iw-larg(esq)-larg(val))), ""},
			{val, estiloV}, {"  │", DM}})
	}
	out = append(out, linha{{"╰" + strings.Repeat("─", pw-2) + "╯", DM}})
	arq := CONFIG
	if casa, _ := os.UserHomeDir(); casa != "" && strings.HasPrefix(arq, casa) {
		arq = "~" + arq[len(casa):]
	}
	return append(out, linha{}, linha{{cortaEsq(tx("salvo_em", "x", arq), cols-4), DM}})
}

func (a *App) voltar(manter bool) {
	a.fase, a.aviso, a.histI = "input", "", -1
	a.texto = ""
	if manter {
		a.texto = strings.Join(a.urls, " ")
	}
	a.info, a.playlist = nil, false
	a.apagarInfo()
	a.clip = areaTransf()
}

func (a *App) enviar() {
	var urls, palavras []string
	for _, p := range strings.Fields(a.texto) {
		if ehURL(p) {
			urls = append(urls, p)
		} else {
			palavras = append(palavras, p)
		}
	}
	if len(urls) == 0 {
		a.aviso = ""
		if len(palavras) > 0 {
			a.aviso = tx("nao_link")
		}
		return
	}
	a.urls = urls
	a.gen++
	if len(palavras) > 0 { // "link mp3" skips the picker, like the command line
		spec, erros := montar(palavras, "")
		if len(erros) > 0 {
			a.aviso = strings.TrimSpace(strings.Split(erros[0], "\033")[0])
			return
		}
		a.info = nil
		a.baixar(spec, strings.Join(palavras, " "))
	} else {
		a.sondar()
	}
}

// tecla handles one key; false means quit.
func (a *App) tecla(k string) bool {
	if k == "\x03" {
		return false
	}
	if xy, ok := strings.CutPrefix(k, "clique:"); ok {
		var x, y int
		fmt.Sscanf(xy, "%d:%d", &x, &y)
		k = ""
		for _, b := range a.botoes {
			if y >= b.y0 && y <= b.y1 && x >= b.x0 && x <= b.x1 {
				k = b.k
			}
		}
		if k == "" {
			return true
		}
	}
	switch f := a.fase; f {
	case "ajustes":
		switch k {
		case "up", "down":
			d := 1
			if k == "up" {
				d = -1
			}
			a.selAj = (a.selAj + d + len(AJUSTES)) % len(AJUSTES)
		case "left", "right", "\r", " ":
			p := 1
			if k == "left" {
				p = -1
			}
			a.mudar(AJUSTES[a.selAj].chave, p)
		case "e", "E":
			abrirArquivo(CONFIG)
		case "\x1b":
			carregarConfig() // hand edits made meanwhile count too
			a.voltar(false)
		}
	case "input", "pasta":
		hist := lerHistorico()
		switch {
		case k == "\r" && f == "pasta":
			nova := expandir(a.texto)
			if pastaProibida(nova) {
				a.aviso = t("pasta_sist")
			} else if st, err := os.Stat(nova); err == nil && st.IsDir() {
				CFG.Pasta = nova
				salvarConfig()
				a.fase, a.aviso = "ajustes", ""
			} else {
				a.aviso = t("pasta_nao")
			}
		case k == "\r":
			a.enviar()
		case k == "\x1b" && f == "pasta":
			a.fase, a.aviso = "ajustes", ""
		case k == "\x1b":
			a.texto, a.aviso = "", ""
		case k == "\x08":
			if r := []rune(a.texto); len(r) > 0 {
				a.texto = string(r[:len(r)-1])
			}
		case k == "\x15": // ^u clears the line
			a.texto = ""
		case k == "\t" && f == "input" && a.texto == "":
			a.clip = areaTransf() // what is copied now, not when the screen opened
			if ehURL(a.clip) {
				a.texto = a.clip
			}
		case (k == "up" || k == "down") && f == "input" && len(hist) > 0:
			d := 1
			if k == "down" {
				d = -1
			}
			a.histI = max(-1, min(len(hist)-1, a.histI+d))
			a.texto = ""
			if a.histI >= 0 {
				a.texto = hist[a.histI]
			}
		case k == "\x10" && f == "input": // ^p
			carregarConfig()
			a.fase, a.aviso = "ajustes", ""
		case k == "\x0c" && f == "input": // ^l
			CFG.Lingua = map[string]string{"pt": "en", "en": "pt"}[CFG.Lingua]
			salvarConfig()
		case strings.HasPrefix(k, "colar:"):
			a.texto += strings.Join(strings.Fields(k[6:]), " ")
			a.aviso = ""
		case len([]rune(k)) == 1 && []rune(k)[0] >= ' ':
			a.texto += k
			a.aviso = ""
		}
	case "probe", "baixando":
		if k == "\x1b" {
			a.cancelar()
			a.voltar(true)
		}
	case "escolha":
		ops := a.opcoes()
		s := &a.sel[a.aba]
		switch k {
		case "up":
			*s = (*s - 1 + len(ops)) % len(ops)
		case "down":
			*s = (*s + 1) % len(ops)
		case "left", "right":
			d := 1
			if k == "left" {
				d = 2
			}
			a.aba = (a.aba + d) % 3
		case "\t":
			if a.aba == 0 {
				a.extV = (a.extV + 1) % len(VIDEOS)
			}
		case "p", "P":
			if a.temLista() {
				a.playlist = !a.playlist
			}
		case "\r":
			o := ops[*s]
			spec, _ := montar(o.palavras, "")
			if o.alt > 0 {
				spec.Altura = o.alt
			}
			a.baixar(spec, strings.TrimSpace(o.rot))
		case "\x1b":
			a.voltar(true)
		}
	case "pronto":
		switch k {
		case "\r", "\x1b":
			a.voltar(false)
		case "o", "O":
			abrirPasta(a.res.arq, CFG.Pasta)
		}
	case "erro":
		switch {
		case k == "\r":
			a.gen++
			a.sondar()
		case (k == "g" || k == "G") && a.erroGaleria:
			a.gen++
			s, _ := montar([]string{"galeria"}, "")
			a.baixar(s, tx("galeria"))
		case k == "\x1b":
			a.voltar(true)
		}
	}
	return true
}

func (a *App) temLista() bool {
	return strings.Contains(a.urls[0], "list=") && (a.info == nil || a.info.Type != "playlist")
}

type atalho struct{ k, rot string }

func (a *App) atalhos() []atalho {
	switch a.fase {
	case "input":
		h := []atalho{{"↵", tx("baixar")}}
		if len(lerHistorico()) > 0 {
			h = append(h, atalho{"↑", tx("historico")})
		}
		return append(h, atalho{"^p", tx("ajustes")}, atalho{"^l", tx("idioma")}, atalho{"^c", tx("sair")})
	case "ajustes":
		return []atalho{{"↑↓", tx("escolher")}, {"←→", tx("mudar")}, {"e", tx("editar")}, {"esc", tx("voltar")}}
	case "pasta":
		return []atalho{{"↵", "ok"}, {"esc", tx("voltar")}}
	case "probe", "baixando":
		return []atalho{{"esc", tx("cancelar")}, {"^c", tx("sair")}}
	case "escolha":
		h := []atalho{{"↑↓", tx("escolher")}, {"←→", tx("aba")}}
		if a.aba == 0 {
			h = append(h, atalho{"⇥", VIDEOS[a.extV]})
		}
		if a.temLista() {
			q := tx("so_este")
			if a.playlist {
				q = tx("inteira")
			}
			h = append(h, atalho{"p", tx("playlist") + ": " + q})
		}
		return append(h, atalho{"↵", tx("baixar")}, atalho{"esc", tx("voltar")})
	case "pronto":
		return []atalho{{"o", tx("abrir")}, {"^c", tx("sair")}}
	}
	h := []atalho{{"↵", tx("tentar")}}
	if a.erroGaleria {
		h = append(h, atalho{"g", tx("galeria")})
	}
	return append(h, atalho{"esc", tx("voltar")})
}

// caixa: rounded input frame, title on the border; the button is a rounded cell glued to its right.
func caixa(titulo string, conteudo linha, largura int, botao string, apagado bool) []linha {
	cauda := max(0, largura-5-larg(titulo))
	fim := [3]string{"╮", "│", "╯"}
	if botao != "" {
		fim = [3]string{"┬", "│", "┴"}
	}
	topo := linha{{"╭─ ", DM}, {titulo, ""}, {" " + strings.Repeat("─", cauda) + fim[0], DM}}
	meio := append(append(linha{{"│ ", DM}, {"❯ ", ""}}, conteudo...), seg{" " + fim[1], DM})
	base := linha{{"╰" + strings.Repeat("─", largura-2) + fim[2], DM}}
	if botao != "" {
		bw, cor, est := larg(botao)+4, "", BD
		if apagado {
			cor, est = DM, DM
		}
		topo = append(topo, seg{strings.Repeat("─", bw) + "╮", cor})
		meio = append(meio, seg{"  " + botao + "  ", est}, seg{"│", cor})
		base = append(base, seg{strings.Repeat("─", bw) + "╯", cor})
	}
	return []linha{topo, meio, base}
}

func (a *App) campo(n int, placeholder string) linha {
	txt := a.texto
	if txt == "" {
		return linha{{"█", ""}, {padDir(corta(placeholder, n-1), n-1), DM}}
	}
	r := []rune(txt)
	for larg(string(r)) > n-1 {
		r = r[1:]
	}
	txt = string(r)
	return linha{{txt, ""}, {" ", INV}, {strings.Repeat(" ", max(0, n-1-larg(txt))), ""}}
}

func (a *App) quadro(cols, rows int) []linha {
	agora := time.Now()
	gira := string([]rune(GIRA)[int(agora.UnixMilli()/125)%4])
	var linhas []linha
	// logo: each glyph flickers in ░ → ▒ → solid on start
	dt := agora.Sub(a.t0).Seconds()
	for r, lin := range LOGO {
		var l linha
		for c, ch := range []rune(lin) {
			d := dt - a.atrasos[r][c]
			switch {
			case ch == ' ':
				l = append(l, seg{" ", ""})
			case d > 0.2:
				l = append(l, seg{string(ch), BD})
			case d < 0:
				l = append(l, seg{" ", ""})
			case ch == '▀' || ch == '▄':
				l = append(l, seg{string(ch), DM})
			case d > 0.1:
				l = append(l, seg{"▒", DM})
			default:
				l = append(l, seg{"░", DM})
			}
		}
		linhas = append(linhas, l)
	}
	linhas = append(linhas, linha{}, linha{{tx("tagline"), ""}}, linha{{SITES, DM}}, linha{})

	bw := max(14, min(64, cols-14))
	switch f := a.fase; f {
	case "input", "pasta":
		tit, ph, botao := tx("cole"), "https://youtube.com/watch?v=…", tx("botao")
		if f == "pasta" {
			tit, ph, botao = tx("pasta_tit"), "", ""
		}
		linhas = append(linhas, caixa(tit, a.campo(bw-6, ph), bw, botao, false)...)
		if a.aviso != "" {
			linhas = append(linhas, linha{{"✗ " + a.aviso, DM}})
		} else if f == "input" && ehURL(a.clip) && (a.texto == "" || a.texto == a.clip) {
			m := tx("clip")
			if a.texto == a.clip {
				m = tx("clip_ok")
			}
			linhas = append(linhas, linha{{m, DM}})
		}
	case "probe":
		u := corta(strings.Join(a.urls, " "), bw-6)
		linhas = append(linhas, caixa(plataforma(a.urls[0]), linha{{padDir(u, bw-6), DM}}, bw, tx("botao"), true)...)
	case "ajustes":
		linhas = append(linhas, a.painelAjustes(cols)...)
	case "escolha":
		linhas = append(linhas, a.painelEscolha(cols, rows)...)
	case "baixando":
		linhas = append(linhas, a.painelBaixando(gira)...)
	case "pronto":
		r := a.res
		topo := tx("pronto")
		if r.n > 1 {
			topo = tx("prontos", "ok", r.ok, "n", r.n)
		}
		arq := r.arq
		if casa, _ := os.UserHomeDir(); casa != "" {
			arq = strings.ReplaceAll(arq, casa, "~")
		}
		linhas = append(linhas, linha{{topo, BD}, {tx("onde"), ""}}, linha{{cortaEsq(arq, min(cols-4, 70)), DM}})
		if r.erro != "" {
			linhas = append(linhas, linha{{"✗ " + corta(r.erro, min(cols-6, 70)), DM}})
		}
		b := tx("outro")
		linhas = append(linhas, linha{}, linha{{"╭" + strings.Repeat("─", larg(b)+6) + "╮", DM}},
			linha{{"│   ", DM}, {b, BD}, {"   │", DM}},
			linha{{"╰" + strings.Repeat("─", larg(b)+6) + "╯", DM}})
	default:
		for _, l := range quebra("✗ "+a.erro, max(10, min(cols-6, 72))) {
			linhas = append(linhas, linha{{l, BD}})
		}
	}

	// shortcuts, wrapped to the screen width
	linhas = append(linhas, linha{}, linha{})
	sep := seg{"  ·  ", DM}
	var atual linha
	if a.fase == "probe" {
		atual = linha{{gira + " ", ""}, {tx("abrindo"), DM}}
	}
	for _, h := range a.atalhos() {
		item := linha{{simplificar(h.k), ""}, {" " + h.rot, DM}}
		if len(atual) > 0 && larg(plano(append(append(slices.Clone(atual), sep), item...))) > cols-4 {
			linhas = append(linhas, atual)
			atual = nil
		}
		if len(atual) > 0 {
			atual = append(atual, sep)
		}
		atual = append(atual, item...)
	}
	return append(linhas, atual)
}

func (a *App) painelEscolha(cols, rows int) []linha {
	info, ops := a.info, a.opcoes()
	if info == nil {
		info = &Info{}
	}
	cw, pw := min(cols-4, 80), 42
	lado := cw >= pw+24
	lw := pw
	if lado {
		lw = cw - pw - 3
	}
	var esq []linha
	tl := quebra(ou(info.Title, a.urls[0]), lw)
	for _, l := range tl[:min(4, len(tl))] {
		esq = append(esq, linha{{l, BD}})
	}
	esq = append(esq, linha{})
	var meta string
	if info.Type == "playlist" {
		n := info.PlaylistCount
		if n == 0 {
			n = len(info.Entries)
		}
		meta = "▸ " + plataforma(a.urls[0]) + " · " + tx("videos", "n", n)
	} else {
		var p []string
		for _, x := range []string{plataforma(a.urls[0]), map[bool]string{true: hmsTela(info.Duration)}[info.Duration > 0], info.Uploader} {
			if x != "" {
				p = append(p, x)
			}
		}
		meta = "▸ " + strings.Join(p, " · ")
	}
	for _, l := range quebra(meta, lw) {
		esq = append(esq, linha{{l, DM}})
	}
	if n := len(a.urls) - 1; n > 0 {
		s := ""
		if n > 1 {
			s = "s"
		}
		esq = append(esq, linha{{fmt.Sprintf("+%d link%s", n, s), DM}})
	}

	// panel: the tabs sit on the top border
	var abas linha
	for i, nome := range ABAS[CFG.Lingua] {
		if i > 0 {
			abas = append(abas, seg{" ", ""})
		}
		est := DM
		if i == a.aba {
			est = BD
		}
		abas = append(abas, seg{nome, est})
	}
	usado := 3 + larg(plano(abas)) + 1
	dir := []linha{append(append(linha{{"╭─ ", DM}}, abas...), seg{" " + strings.Repeat("─", max(0, pw-usado-1)) + "╮", DM})}
	vis := max(3, min(10, rows-18))
	sel := a.sel[a.aba]
	ini := max(0, min(sel-vis/2, len(ops)-vis))
	iw := pw - 6
	for j := ini; j < min(len(ops), ini+vis); j++ {
		o := ops[j]
		marca, est := "  ", ""
		if j == sel {
			marca, est = "❯ ", BD
		}
		base := o.rot
		if o.desc == "" {
			base = strings.TrimRight(base, " ")
		}
		txt := corta(marca+o.ico+" "+base, iw)
		desc := ""
		if o.desc != "" {
			desc = corta(o.desc, max(0, iw-larg(txt)-2))
		}
		resto := iw - larg(txt)
		if desc != "" {
			resto -= larg(desc) + 2
		}
		seta := " "
		if j == ini && ini > 0 {
			seta = "↑"
		} else if j == ini+vis-1 && j < len(ops)-1 {
			seta = "↓"
		}
		l := linha{{"│  ", DM}, {txt, est}}
		if desc != "" {
			l = append(l, seg{"  " + desc, DM})
		}
		dir = append(dir, append(l, seg{strings.Repeat(" ", max(0, resto)) + " " + seta + "│", DM}))
	}
	dir = append(dir, linha{{"╰" + strings.Repeat("─", pw-2) + "╯", DM}})

	if !lado {
		return append(append(esq, linha{}), dir...)
	}
	var out []linha
	for i := range max(len(esq)+1, len(dir)) {
		var e linha
		if i > 0 && i <= len(esq) { // title starts one row down, like yoinks
			e = esq[i-1]
		}
		l := append(slices.Clone(e), seg{strings.Repeat(" ", max(0, lw-larg(plano(e))+3)), ""})
		if i < len(dir) {
			l = append(l, dir[i]...)
		} else {
			l = append(l, seg{strings.Repeat(" ", pw), ""})
		}
		out = append(out, l)
	}
	return out
}

func (a *App) painelBaixando(gira string) []linha {
	pr := a.prog
	tit := corta(pr.titulo, 42)
	pre := ""
	if len(a.urls) > 1 {
		pre = fmt.Sprintf("%d/%d  ", pr.i+1, len(a.urls))
	}
	out := []linha{{{pre + tit + " · " + pr.rot, DM}}, {}}
	d := pr.dados
	switch {
	case pr.conv != "" || (d != nil && d.total > 0 && d.feito >= d.total && pr.parte >= 1):
		msg := tx("processando")
		if pr.conv != "" {
			msg = t("convertendo", "x", pr.conv)
		}
		out = append(out, linha{{strings.Repeat("━", 30), BD}, {" 100%", ""}}, linha{}, linha{{gira + " ", ""}, {msg, DM}})
	case pr.arqs > 0:
		out = append(out, linha{{gira + " ", ""}, {t("arquivos", "n", pr.arqs), DM}}, linha{}, linha{})
	case d != nil && d.total > 0:
		frac := min(1, d.feito/d.total)
		k := int(frac*30 + 0.5)
		var meta []string
		if pr.parte > 0 {
			meta = append(meta, tx("parte", "n", pr.parte+1))
		}
		if d.vel > 0 {
			meta = append(meta, tam(d.vel)+"/s")
		}
		if d.eta > 0 {
			meta = append(meta, tx("resta", "x", hmsTela(d.eta)))
		}
		out = append(out, linha{{strings.Repeat("━", k), BD}, {strings.Repeat("─", 30-k), DM}, {fmt.Sprintf(" %3d%%", int(frac*100+0.5)), ""}},
			linha{}, linha{{ou(strings.Join(meta, "  ·  "), " "), DM}})
	case d != nil:
		out = append(out, linha{{gira + " ", ""}, {tam(d.feito), DM}}, linha{}, linha{})
	default:
		out = append(out, linha{{strings.Repeat("─", 30), DM}, {"   0%", ""}}, linha{}, linha{{gira + " ", ""}, {tx("comecando"), DM}})
	}
	return out
}

func (a *App) desenhar() {
	tl := tamanhoTela()
	cols, rows := tl.cols, tl.rows
	linhas := a.quadro(cols, rows)
	topo := max(0, (rows-len(linhas))/2)
	// button label -> extra columns around it that also count (the frame of "download another")
	alvos := map[string]int{"  " + tx("botao") + "  ": 0, tx("outro"): 4}
	if a.fase != "input" && a.fase != "pronto" {
		alvos = nil
	}
	a.botoes = a.botoes[:0]
	var sb strings.Builder
	for r := range rows {
		var l linha
		if i := r - topo; i >= 0 && i < len(linhas) {
			l = linhas[i]
		}
		pad := max(0, (cols-larg(plano(l)))/2)
		x := pad + 1
		for _, s := range l {
			if folga, ok := alvos[s.t]; ok { // the box around it spans the rows above and below
				a.botoes = append(a.botoes, area{r, r + 2, x - folga, x + larg(s.t) - 1 + folga, "\r"})
			}
			x += larg(s.t)
		}
		fmt.Fprintf(&sb, "\033[%d;1H\033[2K%s%s", r+1, strings.Repeat(" ", pad), pinta(l))
	}
	q := simplificar(sb.String())
	if q != a.ultimo {
		os.Stdout.WriteString(q)
		a.ultimo = q
	}
}

var SEQ = map[string]string{"\x1b[A": "up", "\x1b[B": "down", "\x1b[C": "right", "\x1b[D": "left",
	"\x1bOA": "up", "\x1bOB": "down", "\x1bOC": "right", "\x1bOD": "left"}

// separar turns raw terminal input into keys; an unfinished sequence is returned as resto.
func separar(s string) (ks []string, resto string) {
	for len(s) > 0 {
		if strings.HasPrefix(s, "\x1b[200~") { // bracketed paste
			fim := strings.Index(s, "\x1b[201~")
			if fim < 0 {
				return ks, s
			}
			ks = append(ks, "colar:"+s[6:fim])
			s = s[fim+6:]
			continue
		}
		if strings.HasPrefix(s, "\x1b[<") { // SGR mouse: ESC[<button;x;y M (press) or m (release)
			fim := strings.IndexAny(s, "Mm")
			if fim < 0 {
				return ks, s
			}
			var b, x, y int
			fmt.Sscanf(s[3:fim], "%d;%d;%d", &b, &x, &y)
			switch {
			case s[fim] == 'M' && b == 0:
				ks = append(ks, fmt.Sprintf("clique:%d:%d", x, y))
			case b == 64: // the wheel keeps scrolling lists, as it did before mouse mode
				ks = append(ks, "up")
			case b == 65:
				ks = append(ks, "down")
			}
			s = s[fim+1:]
			continue
		}
		if s[0] == 0x1b && len(s) > 1 && (s[1] == '[' || s[1] == 'O') {
			j := 2
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';') {
				j++
			}
			if j >= len(s) {
				return ks, s
			}
			if k, ok := SEQ[s[:j+1]]; ok {
				ks = append(ks, k)
			} // other sequences (F keys, delete…) are ignored
			s = s[j+1:]
			continue
		}
		r := []rune(s)[0]
		k := string(r)
		switch k {
		case "\x7f":
			k = "\x08"
		case "\n":
			k = "\r"
		}
		ks = append(ks, k)
		s = s[len(string(r)):]
	}
	return ks, ""
}

func lerTeclas() chan []string {
	ch := make(chan []string, 64)
	go func() {
		buf, resto := make([]byte, 8192), ""
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(ch)
				return
			}
			var ks []string
			ks, resto = separar(resto + string(buf[:n]))
			if len(ks) > 0 {
				ch <- ks
			}
		}
	}()
	return ch
}

func entrar() {
	modoCru(true)
	os.Stdout.WriteString("\033[?1049h\033[?25l\033[?2004h\033[?1000h\033[?1006h") // + mouse clicks (SGR)
}

func sairTela() {
	os.Stdout.WriteString("\033[?1006l\033[?1000l\033[?2004l\033[?25h\033[?1049l")
	modoCru(false)
}

// loopTela runs the app: draw, wait for keys, handle them. proximas gives the next keys
// (the real keyboard, or a script in the tests).
func loopTela(a *App, proximas func(time.Duration) ([]string, bool), desenha bool) {
	for {
		a.mu.Lock()
		if desenha {
			a.desenhar()
		}
		a.mu.Unlock()
		ks, vivo := proximas(80 * time.Millisecond)
		if !vivo {
			return
		}
		a.mu.Lock()
		// a burst of keys into an empty box is a paste: a link goes straight to download
		colou := a.fase == "input" && a.texto == "" && (len(ks) > 8 || (len(ks) > 0 && strings.HasPrefix(ks[0], "colar:")))
		for _, k := range ks {
			if colou && k == "\r" { // one link per line: keep them apart
				a.texto += " "
				continue
			}
			if !a.tecla(k) {
				a.mu.Unlock()
				return
			}
		}
		if colou && ehURL(strings.TrimSpace(a.texto)) {
			a.texto = strings.TrimSpace(a.texto)
			a.enviar()
		}
		a.mu.Unlock()
	}
}

func rodarTela() {
	if !garantir("yt-dlp", "ffmpeg") {
		return
	}
	a := novoApp()
	entrar()
	ch := lerTeclas()
	loopTela(a, func(espera time.Duration) ([]string, bool) {
		select {
		case ks, ok := <-ch:
			return ks, ok
		case <-time.After(espera):
			return nil, true
		}
	}, true)
	a.mu.Lock()
	a.saindo = true
	a.cancelar()
	a.apagarInfo()
	a.mu.Unlock()
	sairTela()
	fmt.Printf("  %s%s%s\n", DM, t("tchau"), R)
}
