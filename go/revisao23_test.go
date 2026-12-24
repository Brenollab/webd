package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func clicarEm(t *testing.T, a *App, k string) {
	t.Helper()
	a.desenhar()
	i := slices.IndexFunc(a.botoes, func(b area) bool { return b.k == k })
	if i < 0 {
		t.Fatalf("%q not clickable in %s: %+v", k, a.fase, a.botoes)
	}
	a.tecla(fmt.Sprintf("clique:%d:%d", a.botoes[i].x0, a.botoes[i].y0))
	a.trocaT = time.Time{}
}

// bugs found in the 2.3 review
func TestEntrada23(t *testing.T) {
	preparar(t)
	if ehURL("--exec=calc://x") {
		t.Fatal("an option taken as a link")
	}
	if ks, resto := separar("a\xe2\x80"); !slices.Equal(ks, []string{"a"}) || resto != "\xe2\x80" {
		t.Fatalf("%q %q", ks, resto) // used to crash
	}
	if !soLinks("https://a.com/1\nhttps://a.com/2") || soLinks("see https://a.com/1") || soLinks("") {
		t.Fatal("soLinks")
	}
	a := novoApp()
	a.texto = "https://a.com/1"
	guardarHistorico("https://old.com/1")
	a.tecla("roda:up")
	if a.texto != "https://a.com/1" {
		t.Fatal("the wheel replaced the text", a.texto)
	}
	a.tecla("colar:https://a.com/2")
	if a.texto != "https://a.com/1 https://a.com/2" {
		t.Fatal(a.texto)
	}
}

// backspace held down clears the link; tapped, it takes one letter
func TestApagar(t *testing.T) {
	preparar(t)
	a := novoApp()
	a.texto = "https://a.com/123456789"
	for range 8 {
		a.tecla("\x08")
		a.apagaT = a.apagaT.Add(-100 * time.Millisecond) // tapping
	}
	if a.texto != "https://a.com/1" {
		t.Fatal(a.texto)
	}
	for range 5 {
		a.tecla("\x08")
	}
	if a.texto != "" {
		t.Fatal(a.texto)
	}
	a.fase, a.info, a.texto = "nome", &Info{}, "a long name" // the file name is edited, not cleared
	for range 6 {
		a.tecla("\x08")
	}
	if a.texto != "a lon" {
		t.Fatal(a.texto)
	}
}

// every download keeps its own file, whatever the name
func TestEntregar(t *testing.T) {
	dir := preparar(t)
	de, para := filepath.Join(dir, "de"), filepath.Join(dir, "para")
	os.MkdirAll(para, 0o755)
	por := func(txt string) []string {
		t.Helper()
		os.MkdirAll(de, 0o755)
		os.WriteFile(filepath.Join(de, "a.b.mp4"), []byte(txt), 0o644)
		f, erro := entregar(de, para)
		if erro != "" || len(f) != 1 || existe(filepath.Join(de, "a.b.mp4")) {
			t.Fatal(f, erro)
		}
		return f
	}
	por("1")
	por("2")
	if f := por("3"); filepath.Base(f[0]) != "a.b (3).mp4" {
		t.Fatal(f)
	}
	CFG.Repetido = "troca"
	por("4")
	b, _ := os.ReadFile(filepath.Join(para, "a.b.mp4"))
	c, _ := os.ReadFile(filepath.Join(para, "a.b (2).mp4"))
	if string(b) != "4" || string(c) != "2" {
		t.Fatal(string(b), string(c))
	}
}

func TestResolucoes(t *testing.T) {
	preparar(t)
	a := novoApp()
	a.fase, a.urls = "escolha", []string{"https://x.com/1"}
	som := []formato{{Vcodec: "none", Acodec: "opus", Ext: "webm", Filesize: 1 << 20}}
	v := func(cod, ext string, w, h, fps float64, mb int) formato {
		return formato{Vcodec: cod, Acodec: "none", Ext: ext, Width: w, Height: h, Fps: fps, Filesize: float64(mb << 20)}
	}
	a.info = &Info{Title: "t", Formats: append(som,
		v("avc1.4D", "mp4", 1080, 1920, 30, 10), v("vp9", "webm", 1080, 1920, 60, 20), // H.264 beats more fps: it plays anywhere
		v("vp9", "webm", 2160, 3840, 60, 90))}
	rots := func(ext string) (out []string) {
		a.extV = slices.Index(VIDEOS, ext)
		for _, o := range a.opcoes() {
			out = append(out, o.rot)
		}
		return
	}
	for ext, quer := range map[string]string{
		"mp4":  "2160p · mp4 · ~91.0 MB|1080p · mp4 · ~11.0 MB", // vertical: the shorter side
		"mkv":  "2160p · mkv · ~91.0 MB|1080p · mkv · ~21.0 MB",
		"mov":  "2160p · mov|1080p · mov · ~11.0 MB", // no VP9 in mov: redone, size unknown
		"webm": "2160p · webm · ~91.0 MB|1080p · webm · ~21.0 MB",
	} {
		if r := strings.Join(rots(ext), "|"); r != quer {
			t.Fatal(ext, r)
		}
	}
	a.playlist = true
	if r := rots("mp4"); strings.Contains(r[0], "MB") {
		t.Fatal("size of one video shown for a whole playlist")
	}
	a.playlist = false
	// the resolution stays when the format changes, and the settings pick where to start
	a.extV = 0
	CFG.QualidadePadrao, CFG.AudioPadrao = 1080, "flac"
	a.preferidos()
	if a.sel[0] != 1 || AUDIOS[a.sel[1]] != "flac" || a.aba != 0 {
		t.Fatal(a.sel)
	}
	clicarEm(t, a, "ext:gif")
	if VIDEOS[a.extV] != "gif" || a.sel[0] != 1 {
		t.Fatal(a.extV, a.sel)
	}
	a.tecla("\t")
	a.tecla("stab")
	if VIDEOS[a.extV] != "gif" {
		t.Fatal(a.extV)
	}
	// the peak rate of a stream without a size, corrected by its twin that has one
	a.info = &Info{Title: "t", Duration: 80, Formats: append(som,
		formato{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 1000, Filesize: 10 << 20},
		formato{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 2000},
		formato{Vcodec: "vp09", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 4000})}
	if r := rots("mkv"); r[0] != "1080p · mkv · ~20.1 MB" {
		t.Fatal(r)
	}
	// the cover counts too, only where it fits and when it is on
	a.aba, a.urls, a.info.Thumbnail = 1, []string{"https://youtu.be/x"}, "https://x/t.jpg"
	com := a.opcoes()
	CFG.AudioCapaETags = false
	sem := a.opcoes()
	if com[0].rot == sem[0].rot || com[5].rot != sem[5].rot { // mp3, wav
		t.Fatal(com[0], sem[0], com[5], sem[5])
	}
}

// the picker opens on what the link is
func TestTipoDoLink(t *testing.T) {
	preparar(t)
	a := novoApp()
	video := []formato{{Vcodec: "avc1", Acodec: "mp4a", Ext: "mp4", Height: 720}}
	abre := func(u string, i Info) int {
		a.urls, a.fase = []string{u}, "probe"
		a.escolher(i)
		if a.fase != "escolha" {
			t.Fatal(a.fase)
		}
		return a.aba
	}
	yt := "https://www.youtube.com/watch?v=x"
	if abre(yt, Info{Formats: video}) != 0 || !strings.Contains(a.opcoes()[a.sel[0]].rot, "mp4") {
		t.Fatal("video")
	}
	if abre(yt, Info{Formats: video, Categories: []string{"Music"}}) != 1 || a.opcoes()[a.sel[1]].palavras[0] != "mp3" {
		t.Fatal("song")
	}
	if abre("https://music.youtube.com/playlist?list=OLAK5uy_x", Info{Type: "playlist"}) != 1 {
		t.Fatal("album")
	}
	CFG.AbaInicial = "video"
	if abre(yt, Info{Formats: video, Categories: []string{"Music"}}) != 0 {
		t.Fatal("the setting must win")
	}
	if abre("https://a.com/x", Info{Formats: []formato{{Vcodec: "none", Acodec: "mp3"}}}) != 1 { // no video there at all
		t.Fatal("sound only")
	}
	a.tecla("right")
	a.tecla("right")
	if a.aba != 1 {
		t.Fatal("a video tab for a link with no video", a.aba)
	}
	if abre("https://a.com/x", Info{Type: "galeria", PlaylistCount: 4}) != 2 || len(a.opcoes()) != 2 {
		t.Fatal("photos", a.opcoes())
	}
	a.quadro(100, 30)
	a.tecla("\r") // typed for the link, landed on the picker
	if a.aba != 2 || a.fase != "escolha" {
		t.Fatal(a.aba, a.fase)
	}
	if a.tecla("down"); !a.abriuT.IsZero() { // a quick pick + Enter must download
		t.Fatal("Enter still blocked after choosing")
	}
	if SEM_FOTO.MatchString("No video formats found!; Confirm you are on the latest version") || !SEM_FOTO.MatchString("Sign in to confirm you're not a bot") {
		t.Fatal("SEM_FOTO")
	}
	if !reFoto.MatchString("https://i.redd.it/a.jpg?x=1") || reFoto.MatchString("https://a.com/jpg") {
		t.Fatal("reFoto")
	}
}

// the settings reach yt-dlp, and what is picked on screen wins over them
func TestAjustes23(t *testing.T) {
	preparar(t)
	CFG.QualidadePadrao, CFG.KbpsPadrao, CFG.LimiteVelocidade, CFG.LegendaIdioma = 720, 128, 5, "es"
	c, _ := cmdYtdlp(spec(t, "mp4"), "https://x", "C:/tmp", "", true)
	if depois(c, "-S") != "res:720,vcodec:h264,fps,acodec:aac" || depois(c, "--limit-rate") != "5M" || depois(c, "--concurrent-fragments") != "1" {
		t.Fatal(c)
	}
	if spec(t, "best").Altura != 0 || spec(t, "480").Altura != 480 || spec(t, "mp3").Abr != "128k" || spec(t, "flac").Abr != "" || spec(t, "mp3 320k").Abr != "320k" {
		t.Fatal("defaults")
	}
	if c, _ = cmdYtdlp(spec(t, "srt"), "https://x", "C:/tmp", "", true); !strings.HasPrefix(depois(c, "--sub-langs"), "es(") || strings.Contains(depois(c, "--sub-langs"), ",") {
		t.Fatal(c)
	}
	// every setting has a name for each value, and changing it survives a reload
	a := novoApp()
	for i, grupo := range AJUSTES {
		a.abaAj = i
		for _, aj := range grupo {
			if aj.chave == "pasta" || aj.chave == "arquivo_cookies" {
				continue
			}
			antes := a.valor(aj.chave)
			a.mudar(aj.chave, 1)
			novo := a.valor(aj.chave)
			carregarConfig()
			if novo == "" || novo == antes || a.valor(aj.chave) != novo {
				t.Fatal(aj.chave, antes, novo, a.valor(aj.chave))
			}
		}
	}
}

func TestCliqueDownloads(t *testing.T) {
	preparar(t)
	a := novoApp()
	for i := range 3 {
		a.tarefas = append(a.tarefas, &tarefa{url: fmt.Sprint(i), prog: progTela{titulo: "v", rot: "mp4"}})
	}
	a.fase = "baixando"
	clicarEm(t, a, "tar:1")
	if a.selT != 1 {
		t.Fatal(a.selT)
	}
	a.fase = "input"
	clicarEm(t, a, "tar:2")
	if a.fase != "baixando" || a.selT != 2 {
		t.Fatal(a.fase, a.selT)
	}
}

// no line may be wider than the window, or the terminal wraps it and breaks the screen
func TestLarguras(t *testing.T) {
	preparar(t)
	t.Setenv("PATH", "")
	arq := filepath.Join(ROOT, strings.Repeat("name ", 40)+".mp3")
	longo := strings.Repeat("título comprido ", 12)
	monta := map[string]func(a *App){
		"input":       func(a *App) { a.clip = "https://a.com/1" },
		"probe":       func(a *App) {},
		"escolha":     func(a *App) {},
		"escolha1":    func(a *App) { a.aba = 1 },
		"escolha2":    func(a *App) { a.aba = 2 },
		"nome":        func(a *App) { a.texto = longo },
		"baixando":    func(a *App) { a.tarefas = a.tarefas[:1] },
		"baixando2":   func(a *App) {},
		"pronto":      func(a *App) { a.res = resTela{ok: 1, n: 1, arq: arq, det: "ogg · 192 kbps · 3 MB", erro: longo} },
		"erro":        func(a *App) { a.erro, a.erroGaleria = longo, true },
		"ajustes":     func(a *App) { a.abrirAjustes(0) },
		"ajustes1":    func(a *App) { a.abrirAjustes(1) },
		"ajustes2":    func(a *App) { a.abrirAjustes(2) },
		"ajustes3":    func(a *App) { a.abrirAjustes(3) },
		"idioma":      func(a *App) { a.abrirAjustes(4) },
		"ferramentas": func(a *App) { a.ferrs, a.ferrT = make([]ferramenta, len(PROGS)), time.Now(); a.abrirAjustes(5) },
	}
	for _, l := range []string{"pt", "en"} {
		for nome, f := range monta {
			for _, cols := range []int{60, 80, 100, 120, 200} {
				a := novoApp()
				CFG.Lingua = l
				a.urls = []string{"https://www.youtube.com/watch?v=" + strings.Repeat("x", 60) + "&list=1"}
				a.info = &Info{Title: longo, Duration: 99999, Uploader: longo}
				for range 6 {
					a.tarefas = append(a.tarefas, &tarefa{rodando: true, prog: progTela{titulo: longo, rot: "1080p · mp4 · 128k · ~80.0 MB", dados: &progresso{feito: 1e9, total: 9e9, vel: 9e8, eta: 99999}}})
				}
				a.fase = strings.TrimRight(nome, "123")
				f(a)
				for _, rows := range []int{24, 30, 50} {
					ls := a.quadro(cols, rows)
					for _, li := range ls {
						if larg(plano(li)) > cols {
							t.Errorf("%s %s %d: %d wide %q", l, nome, cols, larg(plano(li)), plano(li))
						}
					}
					if len(ls) > rows+3 && cols >= 80 { // only the logo may be cut
						t.Errorf("%s %s %dx%d: %d rows", l, nome, cols, rows, len(ls))
					}
				}
			}
		}
	}
}

// without ffmpeg: what needs it is red and asks to install it, text still works
func TestSemFerramenta(t *testing.T) {
	preparar(t)
	t.Setenv("PATH", "")
	os.MkdirAll(BIN, 0o755)
	os.WriteFile(filepath.Join(BIN, exeDe("yt-dlp")), nil, 0o755)
	a := novoApp()
	a.urls, a.fase = []string{"https://a.com/x"}, "probe"
	a.escolher(Info{Title: "t", Formats: []formato{{Vcodec: "avc1", Acodec: "mp4a", Ext: "mp4", Height: 720}, {Vcodec: "avc1", Acodec: "mp4a", Ext: "mp4", Height: 360}}})
	vermelhas := func() (n int) {
		for _, l := range a.quadro(100, 40) {
			if strings.Contains(pinta(l), RD) {
				n++
			}
		}
		return n
	}
	if n := vermelhas(); n != 2 {
		t.Fatal("red video rows", n)
	}
	a.aba = 2
	var texto []string
	for _, o := range a.opcoes() {
		if a.faltaPara(o) == "" {
			texto = append(texto, o.palavras[0])
		}
	}
	if strings.Join(texto, " ") != "tr tr tr info desc comentarios" {
		t.Fatal("work without ffmpeg:", texto)
	}
	a.aba = 0
	a.desenhar()
	y := 0
	for _, b := range a.botoes {
		if b.k == "op:1" {
			y = b.y0
			a.clique(b.x0+5, b.y0)
			break
		}
	}
	if y == 0 || a.fase != "falta" || a.falta != "ffmpeg" || a.sel[0] != 1 {
		t.Fatal("one click on a red row must ask", y, a.fase, a.falta, a.sel)
	}
	a.tecla("\r") // too soon: the same Enter that got here
	if a.instalando != "" {
		t.Fatal("installed without an answer")
	}
	a.desenhar()
	if !slices.ContainsFunc(a.botoes, func(b area) bool { return b.k == "\r" && b.y1 > b.y0 }) {
		t.Fatal("no button to click")
	}
	if a.tecla("\x1b"); a.fase != "escolha" || a.sel[0] != 1 || len(a.tarefas) != 0 {
		t.Fatal("no must go back to the picker", a.fase)
	}
	os.WriteFile(filepath.Join(BIN, exeDe("ffmpeg")), nil, 0o755)
	if a.verProgs(); vermelhas() != 0 {
		t.Fatal("still red with ffmpeg there")
	}
	if explicar("Sign in to confirm you’re not a bot. Use --cookies") != TXT[CFG.Lingua]["robo"] {
		t.Fatal("bot check")
	}
}
