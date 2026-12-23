//go:build rede

// Scripted run of the full-screen UI with real downloads: fake keys in, frames out as text.
// go test -tags rede -run TestTelaReal -v   (needs internet, ~30 s)
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	VID    = "https://www.youtube.com/watch?v=jNQXAC9IVRw" // 19 s, "Me at the zoo"
	GAL    = "https://commons.wikimedia.org/wiki/File:Example.jpg"
	GRANDE = "https://www.youtube.com/watch?v=dQw4w9WgXcQ" // 4k mkv takes a while: room to cancel
)

func letras(s string) []string {
	var out []string
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}

type passo struct {
	quando func(a *App) bool
	teclas []string
	quadro string // frame name to save after the keys
}

func TestTelaReal(t *testing.T) {
	dir := t.TempDir()
	bin, _ := filepath.Abs("bin")
	if !existe(bin) {
		bin, _ = filepath.Abs(filepath.Join("..", "bin"))
	}
	definirRaiz(dir) // settings, history, log and caches all go to the test folder
	BIN = bin
	CFG = padrao()
	CFG.Pasta = dir
	salvarConfig()

	fase := func(f string) func(*App) bool { return func(a *App) bool { return a.fase == f } }
	lida := func(a *App) bool { return a.fase == "escolha" && time.Since(a.abriuT) > 500*time.Millisecond }
	com := func(xs ...[]string) []string {
		var out []string
		for _, x := range xs {
			out = append(out, x...)
		}
		return out
	}
	passos := []passo{
		{func(a *App) bool { return a.fase == "input" && time.Since(a.t0) > 2*time.Second }, nil, "1-inicio"}, // logo done animating
		{fase("input"), letras(VID), ""}, // a burst = paste: goes straight to probing
		{fase("escolha"), nil, "2-escolha-video"},
		{fase("escolha"), []string{"\t", "\t"}, "3-escolha-webm"},
		{fase("escolha"), []string{"right", "down", "down", "q", "q", "q"}, "4-escolha-audio-ogg"},
		{lida, []string{"\r"}, ""},
		{fase("baixando"), nil, "5-baixando"},
		{fase("pronto"), nil, "6-pronto"},
		{fase("pronto"), []string{"\r"}, ""},
		{fase("input"), letras(VID + " wma\r"), ""}, // link + format words skip the picker
		{fase("pronto"), nil, "7-pronto-wma"},
		{fase("pronto"), []string{"\x1b"}, ""},
		{fase("input"), []string{"colar:" + GAL}, ""}, // bracketed paste; opens on the gallery
		{lida, []string{"\r"}, "7b-extras-galeria"},
		{fase("pronto"), nil, "7c-pronto-galeria"},
		{fase("pronto"), []string{"\x1b"}, ""},
		{fase("input"), letras(VID), ""},
		{fase("probe"), []string{"\x1b"}, "8-cancelou"},
		{fase("input"), com([]string{"\x1b"}, letras("https://example.com/nada/aqui\r")), ""},
		{fase("erro"), nil, "9-erro"},
		{fase("erro"), []string{"\x1b"}, ""},
		{fase("input"), []string{"\x10"}, "10-ajustes"},
		{fase("ajustes"), []string{"\t", "right"}, "10b-ajustes-mkv"}, // default video → mkv
		{fase("ajustes"), []string{"left", "\t"}, "10f-ajustes-audio"},
		{fase("ajustes"), []string{"\t"}, "10g-ajustes-rede"},
		{fase("ajustes"), []string{"\t", "\t", "\t", "\r"}, "10c-pasta"},
		{fase("pasta"), []string{"\x1b"}, ""},
		{fase("ajustes"), []string{"stab", "stab"}, "10e-idioma"},
		{fase("idioma"), []string{"\t"}, ""},
		{func(a *App) bool {
			return a.fase == "ferramentas" && !slices.ContainsFunc(a.ferrs, func(f ferramenta) bool { return f.est == "" })
		}, []string{"down"}, "10d-ferramentas"},
		{fase("ferramentas"), []string{"\x1b"}, ""},
		{fase("input"), []string{"\x0c"}, "11-portugues"},
		{fase("input"), com([]string{"\x0c"}, letras(GRANDE+" 4k mkv\r")), ""},
		{fase("baixando"), []string{"\x1b"}, "12-esc-cancelou"}, // esc: on purpose, not logged
		{fase("input"), com([]string{"\x1b"}, letras(GRANDE+" 4k mkv\r")), ""},
		{fase("baixando"), nil, ""},
		{func(a *App) bool {
			if len(a.tarefas) == 0 {
				return false
			}
			d := a.tarefas[0].prog.dados
			return d != nil && d.total > 0 && d.feito > d.total/5
		}, nil, "13-baixando"},
		{fase("baixando"), []string{"\x03"}, ""}, // quit mid-download: logged
	}

	a := novoApp()
	inicio, pendente := time.Now(), ""
	var quadros []string
	loopTela(a, func(espera time.Duration) ([]string, bool) {
		time.Sleep(espera)
		a.mu.Lock()
		defer a.mu.Unlock()
		if time.Since(inicio) > 240*time.Second {
			t.Fatalf("travou em %s (%d passos faltando): %s %s", a.fase, len(passos), a.erro, a.aviso)
		}
		if pendente != "" { // frame after the previous keys were handled
			a.t0 = time.Now().Add(-time.Second) // solid logo in the screenshots
			var ls []string
			var cor [][][2]string // styled frame, for README screenshots (WEBD_PRINTS=dir)
			for _, l := range a.quadro(100, 40) {
				ls = append(ls, strings.TrimRight(plano(l), " "))
				var ss [][2]string
				for _, sg := range l {
					ss = append(ss, [2]string{sg.t, sg.e})
				}
				cor = append(cor, ss)
			}
			if d := os.Getenv("WEBD_PRINTS"); d != "" {
				b, _ := json.Marshal(cor)
				os.WriteFile(filepath.Join(d, pendente+".json"), b, 0o644)
			}
			quadros = append(quadros, "===== "+pendente+"\n"+strings.Join(ls, "\n"))
			pendente = ""
		}
		if len(passos) == 0 || !passos[0].quando(a) {
			return nil, true
		}
		p := passos[0]
		passos = passos[1:]
		pendente = p.quadro
		return p.teclas, true
	}, false)
	a.mu.Lock()
	a.saindo = true
	a.cancelar()
	a.apagarInfo()
	a.mu.Unlock()

	os.WriteFile(filepath.Join(os.TempDir(), "webd-quadros.txt"), []byte(strings.Join(quadros, "\n")), 0o644)
	t.Log(strings.Join(quadros, "\n"))
	ents, _ := os.ReadDir(dir)
	var arqs []string
	for _, e := range ents {
		arqs = append(arqs, e.Name())
	}
	t.Log("arquivos:", arqs)
	junto := strings.Join(arqs, "|")
	if !strings.Contains(junto, ".ogg") || !strings.Contains(junto, ".wma") || strings.Contains(junto, ".part") {
		t.Fatal(arqs)
	}
	if jpgs, _ := filepath.Glob(filepath.Join(dir, "*", "*", "*.jpg")); len(jpgs) == 0 {
		t.Fatal("galeria não baixou")
	}
	b, _ := os.ReadFile(salvarLog("teste"))
	log := string(b)
	t.Log(log)
	if strings.Count(log, GRANDE) != 1 || !strings.Contains(log, TXT["en"]["log_faltam"]) || !strings.Contains(log, "example.com/nada") {
		t.Fatal(log)
	}
	var salvo Config
	b, _ = os.ReadFile(CONFIG)
	if json.Unmarshal(b, &salvo) != nil || salvo.VideoPadrao != "mp4" || salvo.Pasta != dir {
		t.Fatal(string(b)) // went to mkv and back
	}
	if !existe(HIST) || !existe(CACHE) {
		t.Fatal("historico/cache")
	}
	if m, _ := filepath.Glob(filepath.Join(CACHE, "webd-*.json")); len(m) != 0 {
		t.Fatal("probe json left behind", m)
	}
}

// Several downloads at once, one renamed, one canceled while the others go on.
func TestVarios(t *testing.T) {
	dir := t.TempDir()
	bin, _ := filepath.Abs("bin")
	definirRaiz(dir)
	BIN = bin
	CFG = padrao()
	CFG.Pasta = filepath.Join(dir, "saida")
	a := novoApp()
	ate := func(o string, ok func() bool) {
		t.Helper()
		for fim := time.Now().Add(90 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			a.mu.Lock()
			feito := ok()
			fase, erro := a.fase, a.erro
			a.mu.Unlock()
			if feito {
				return
			}
			if time.Now().After(fim) {
				t.Fatal("stuck waiting for", o, fase, erro)
			}
		}
	}
	teclas := func(ks ...string) {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, k := range ks {
			a.tecla(k)
		}
	}
	foto := func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, l := range a.quadro(100, 40) {
			t.Log(plano(l))
		}
	}
	teclas(append(letras(GRANDE+" 4k mkv"), "\r")...) // slow one, canceled below
	teclas("\r")                                      // add another while it runs
	teclas(append(letras(VID), "\r")...)
	ate("picker", func() bool { return a.fase == "escolha" && time.Since(a.abriuT) > 500*time.Millisecond })
	teclas("n", "\x15")
	teclas(letras(`Meu: vídeo / 100%s \1 "ok"?`)...)
	teclas("\r", "right", "\r") // mp3
	teclas("\r")
	teclas(append(letras(VID+" 144 mp4"), "\r")...)
	ate("three running", func() bool {
		return len(a.tarefas) == 3 && a.tarefas[0].prog.dados != nil && a.tarefas[1].rodando && a.tarefas[2].rodando
	})
	foto()
	teclas("\r")
	foto()                      // the paste box with the list under it
	teclas("\x1b", "down", "x") // wraps to the first row: cancel only the big one
	ate("done", func() bool { return a.fase == "pronto" })
	foto()
	a.fimT.Wait()
	var arqs []string
	filepath.Walk(dir, func(p string, i os.FileInfo, _ error) error {
		if !i.IsDir() {
			arqs = append(arqs, p[len(dir)+1:])
		}
		return nil
	})
	t.Log(arqs)
	ents, _ := os.ReadDir(CFG.Pasta)
	if len(ents) != 2 || a.res.ok != 2 || a.res.n != 2 {
		t.Fatal(ents, a.res)
	}
	if m, _ := filepath.Glob(filepath.Join(CACHE, "parcial", "*")); len(m) != 0 {
		t.Fatal("half-written files left", m)
	}
	mp3, _ := filepath.Glob(filepath.Join(CFG.Pasta, "Meu*.mp3"))
	if len(mp3) != 1 {
		t.Fatal("renamed file missing", ents)
	}
	tag, _ := comando(filepath.Join(BIN, exeDe("ffprobe")), "-v", "error", "-show_entries", "format_tags=title", "-of", "csv=p=0", mp3[0]).Output()
	t.Logf("tag %s", tag)
	if !strings.Contains(string(tag), "Meu: v") {
		t.Fatalf("title tag %q", tag)
	}
}

// installs, finds up to date and uninstalls a real tool from the tools screen, in a scratch bin
func TestFerramentasReal(t *testing.T) {
	preparar(t)
	t.Setenv("PATH", "")
	a := novoApp()
	i := slices.Index(PROGS, "gallery-dl")
	passos := []passo{
		{func(a *App) bool { return a.fase == "input" }, []string{"\x10", "stab", "down", "down"}, ""},
		{func(a *App) bool { return a.ferrs[i].est == "ausente" }, []string{"\r"}, ""},
		{func(a *App) bool { return strings.HasSuffix(a.passo, "%") }, []string{"x"}, ""}, // refused while installing
		{func(a *App) bool { return a.instalando == "" && a.ferrs[i].est == "em_dia" }, []string{"x"}, ""},
		{func(a *App) bool { return a.confirma == "x" && time.Since(a.confirmaT) > time.Second }, []string{"x"}, ""},
		{func(a *App) bool { return a.ferrs[i].est == "ausente" }, []string{"\x03"}, ""},
	}
	inicio := time.Now()
	loopTela(a, func(espera time.Duration) ([]string, bool) {
		time.Sleep(espera)
		a.mu.Lock()
		defer a.mu.Unlock()
		if time.Since(inicio) > 90*time.Second {
			t.Fatalf("stuck, %d steps left: %+v %q %q", len(passos), a.ferrs, a.passo, a.aviso)
		}
		if !passos[0].quando(a) {
			return nil, true
		}
		p := passos[0]
		if passos = passos[1:]; len(passos) == 1 {
			t.Logf("%+v", a.ferrs[i])
		}
		return p.teclas, true
	}, false)
	if existe(BIN) {
		t.Fatal("bin left behind")
	}
}

// every kind of link opens on the right tab
func TestTipoReal(t *testing.T) {
	bin, _ := filepath.Abs("bin")
	definirRaiz(t.TempDir())
	BIN = bin
	CFG = padrao()
	for _, c := range []struct {
		link string
		aba  int
		tipo string
	}{
		{VID, 0, ""},
		{GRANDE, 1, ""},
		{"https://music.youtube.com/watch?v=lYBUbBu4W08", 1, ""},
		{"https://soundcloud.com/ethmusic/lostin-powers-she-so-heavy", 1, ""},
		{GAL, 2, "galeria"},
		{"https://i.redd.it/8kvhqh2a4nz51.jpg", 2, "galeria"},
		{"https://www.pinterest.com/pin/664281013778109217/", 0, ""}, // a video pin
		{"https://www.pinterest.com/pin/858146903966145189/", 2, "galeria"},
		{"https://imgur.com/a/iX265HX", 0, "playlist"}, // an album of mp4s
		{"https://twitter.com/perrypumas/status/894001459754180609", 2, "galeria"},
		{"https://picsum.photos/id/10/400/300", 2, "galeria"}, // a photo with no extension in the link
	} {
		t.Run(plataforma(c.link), func(t *testing.T) {
			t.Parallel()
			a := novoApp()
			t0 := time.Now()
			a.mu.Lock()
			a.urls = []string{c.link}
			a.sondar()
			f := a.fase
			a.mu.Unlock()
			for f == "probe" && time.Since(t0) < time.Minute {
				time.Sleep(50 * time.Millisecond)
				a.mu.Lock()
				f = a.fase
				a.mu.Unlock()
			}
			if f != "escolha" {
				t.Fatal(c.link, f, a.erro)
			}
			t.Log(c.link, a.aba, a.info.Type, a.info.PlaylistCount, a.opcoes()[a.sel[a.aba]].palavras, time.Since(t0).Round(time.Millisecond))
			if a.aba != c.aba || (c.tipo != "" && a.info.Type != c.tipo) {
				t.Fatal("wrong tab", a.aba, a.info.Type, a.info.Categories, len(a.info.Formats))
			}
		})
	}
}

// a missing tool: no goes back, yes installs it and does what was asked. In a scratch bin.
func faltaReal(t *testing.T, link string, meio, resto []passo) *App {
	bin, _ := filepath.Abs("bin")
	dir := preparar(t)
	t.Setenv("PATH", "")
	os.CopyFS(filepath.Join(BIN, "yt-dlp_win"), os.DirFS(filepath.Join(bin, "yt-dlp_win")))
	CFG.Pasta = filepath.Join(dir, "saida")
	a := novoApp()
	pergunta := func(a *App) bool { return a.fase == "falta" && time.Since(a.abriuT) > 500*time.Millisecond }
	passos := append([]passo{{func(a *App) bool { return a.fase == "input" }, []string{"colar:" + link, "\r"}, ""}}, meio...)
	passos = append(passos, passo{pergunta, []string{"\r"}, ""}, passo{func(a *App) bool { return strings.HasSuffix(a.passo, "%") }, nil, "x"})
	passos = append(passos, resto...)
	inicio := time.Now()
	loopTela(a, func(espera time.Duration) ([]string, bool) {
		time.Sleep(espera)
		a.mu.Lock()
		defer a.mu.Unlock()
		if time.Since(inicio) > 100*time.Second {
			t.Fatalf("stuck, %d steps left: %s %s %q %q %q", len(passos), a.fase, a.falta, a.passo, a.aviso, a.erro)
		}
		if !passos[0].quando(a) {
			return nil, true
		}
		p := passos[0]
		passos = passos[1:]
		if p.quadro != "" {
			for _, l := range a.quadro(90, 30)[5:] {
				t.Log(plano(l))
			}
		}
		return p.teclas, true
	}, false)
	return a
}

func TestFaltaFFmpeg(t *testing.T) {
	abriu := func(a *App) bool { return a.fase == "escolha" && time.Since(a.abriuT) > 500*time.Millisecond }
	faltaReal(t, "https://soundcloud.com/ethmusic/lostin-powers-she-so-heavy", []passo{
		{abriu, []string{"\r"}, "red"},
		{func(a *App) bool { return a.fase == "falta" }, []string{"\x1b"}, "question"},
		{abriu, []string{"\r"}, ""},
	}, []passo{{func(a *App) bool { return a.fase == "pronto" }, []string{"\x03"}, "done"}})
	if m, _ := filepath.Glob(filepath.Join(CFG.Pasta, "*.mp3")); len(m) != 1 {
		t.Fatal("no mp3")
	}
}

func TestFaltaGaleria(t *testing.T) {
	a := faltaReal(t, "https://i.redd.it/8kvhqh2a4nz51.jpg", nil,
		[]passo{{func(a *App) bool { return a.fase == "escolha" }, []string{"\x03"}, "gallery"}})
	if a.info.Type != "galeria" {
		t.Fatal(a.info)
	}
}

// Spotify's page and the search still answer the way webd reads them (no download)
func TestSpotifyReal(t *testing.T) {
	bin, _ := filepath.Abs("bin")
	preparar(t)
	BIN = bin
	info, fs, err := lerSpotify("https://open.spotify.com/intl-pt/track/4cOdK2wGLETKBW3PvgPWqT?si=x")
	if err != nil || len(fs) != 1 || info.Title != "Rick Astley - Never Gonna Give You Up" {
		t.Fatal(info, fs, err)
	}
	if c, e := fs[0].procurar(FONTES[0], "", nil); c == nil || !strings.Contains(c.Canal, "Rick Astley") {
		t.Fatal(c, e)
	}
	fs[0].seg = 0 // a liked song: the length comes from the uploads that agree
	if c, e := fs[0].procurar(FONTES[0], "", nil); c == nil || c.Duracao < 211 || c.Duracao > 216 {
		t.Fatal(c, e)
	}
	info, fs, err = lerSpotify("https://open.spotify.com/playlist/37i9dQZF1DX5Ejj0EkURtP")
	if err != nil || len(fs) != MAX_SPOT || info.PlaylistCount <= MAX_SPOT { // it has 150
		t.Fatal(info.PlaylistCount, len(fs), err)
	}
}
