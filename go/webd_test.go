package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func preparar(t *testing.T) string {
	dir := t.TempDir()
	definirRaiz(dir)
	CFG = padrao()
	return dir
}

// fingirFerramentas: empty files are enough for achar; nothing runs them.
func fingirFerramentas() {
	os.MkdirAll(BIN, 0o755)
	for _, p := range PROGS {
		os.WriteFile(filepath.Join(BIN, exeDe(p)), nil, 0o755)
	}
}

func spec(t *testing.T, txt string) Spec {
	t.Helper()
	s, erros := montar(strings.Fields(txt), "")
	if len(erros) > 0 {
		t.Fatalf("%q: %v", txt, erros)
	}
	return s
}

func depois(c []string, flag string) string {
	if i := slices.Index(c, flag); i >= 0 && i+1 < len(c) {
		return c[i+1]
	}
	return ""
}

func TestFormatos(t *testing.T) {
	preparar(t)
	if s := spec(t, ""); s.Tipo != "video" || s.Ext != "mp4" {
		t.Fatal(s)
	}
	if s := spec(t, "1080p mkv av1 60fps"); s.Altura != 1080 || s.Ext != "mkv" || s.Codec != "av01" || s.FPS != "[fps>=50]" {
		t.Fatal(s)
	}
	if s := spec(t, "mp3 320k +capa"); s.Tipo != "audio" || s.Ext != "mp3" || s.Abr != "320k" || !s.Mods["+capa"] {
		t.Fatal(s)
	}
	if spec(t, "ogg").Ext != "ogg" || AUD_YT["ogg"] != "vorbis" || spec(t, "wma").Tipo != "audio" {
		t.Fatal("ogg/wma")
	}
	if spec(t, "audio").Ext != "" || spec(t, "128k").Ext != "mp3" {
		t.Fatal("audio")
	}
	if s := spec(t, "tr txt"); s.Tipo != "tr" || s.Trf != "txt" || s.ComVideo {
		t.Fatal(s)
	}
	if !spec(t, "transcrição 720").ComVideo || spec(t, "thumb png").Ext != "png" {
		t.Fatal("tr/thumb")
	}
	if spec(t, "srt").Tipo != "legenda" || spec(t, "info").Tipo != "info" || spec(t, "ts").Ext != "ts" {
		t.Fatal("srt/info/ts")
	}
	if s := spec(t, "galeria cbz 10 chrome"); s.Tipo != "galeria" || s.N != 10 || s.Nav != "chrome" || !s.Mods["cbz"] {
		t.Fatal(s)
	}
	if _, e := montar([]string{"mp33"}, ""); len(e) == 0 || !strings.Contains(e[0], "mp3") {
		t.Fatal(e)
	}

	c, conv := cmdYtdlp(spec(t, "wma 128k"), "https://x", "C:/tmp", "", true)
	if conv == nil || conv.ext != "wma" || slices.Contains(c, "-x") {
		t.Fatal(c)
	}
	c, conv = cmdYtdlp(spec(t, "ogg"), "https://x", "C:/tmp", "", true)
	if conv != nil || depois(c, "--audio-format") != "vorbis" {
		t.Fatal(c)
	}
	c, _ = cmdYtdlp(spec(t, "4k webm"), "https://x", "C:/tmp", "", true)
	if !strings.HasPrefix(depois(c, "-f"), "bv[ext=webm]+ba[ext=webm]") || depois(c, "-S") != "res:2160" {
		t.Fatal(c)
	}
}

// bugs found in the 1.14 review
func TestRevisao114(t *testing.T) {
	preparar(t)
	if !ehURL("youtu.be/abc") || !ehURL("https://x.com/a") || ehURL("mp3") || ehURL("1080") {
		t.Fatal("ehURL")
	}
	if _, e := montar([]string{"zip"}, ""); len(e) == 0 {
		t.Fatal("zip sozinho")
	}
	if _, e := montar([]string{"mp3", "10"}, ""); len(e) == 0 {
		t.Fatal("mp3 10")
	}
	if _, e := montar([]string{"galeria", "zip", "10"}, ""); len(e) > 0 {
		t.Fatal(e)
	}
	s, _ := montar([]string{"mp3"}, "251")
	if c, _ := cmdYtdlp(s, "https://x", "C:/tmp", "", true); depois(c, "-f") != "251" {
		t.Fatal(c)
	}
	if c, _ := cmdYtdlp(spec(t, "flv"), "https://x", "C:/tmp", "", true); !slices.Contains(c, "-S") {
		t.Fatal(c)
	}
}

// hand edits that make no sense go back to the factory value; settings reach the command
func TestAjustes(t *testing.T) {
	dir := preparar(t)
	pasta := filepath.Join(dir, "videos")
	b, _ := json.Marshal(pasta)
	os.WriteFile(CONFIG, []byte(`{"partes_paralelas": "muito", "lingua": "fr", "modo_rapido": "sim",
		"video_padrao": "xyz", "pasta": `+string(b)+`, "historico": ["https://a.com/1"]}`), 0o644)
	carregarConfig()
	if CFG.PartesParalelas != 4 || CFG.Lingua != "en" || !CFG.ModoRapido || CFG.VideoPadrao != "mp4" || CFG.Pasta != pasta {
		t.Fatal(CFG)
	}
	var salvo map[string]any
	b, _ = os.ReadFile(CONFIG)
	if json.Unmarshal(b, &salvo) != nil || len(salvo) != len(chaves()) || salvo["historico"] != nil {
		t.Fatal(string(b)) // rewritten complete, history moved out
	}
	if h := lerHistorico(); len(h) != 1 || h[0] != "https://a.com/1" {
		t.Fatal(h)
	}
	CFG.NavegadorCookies, CFG.TirarPatrocinio, CFG.VideoPadrao, CFG.ModoRapido = "firefox", true, "mkv", false
	s := spec(t, "")
	if s.Nav != "firefox" || !s.Mods["sem-patrocinio"] || s.Ext != "mkv" {
		t.Fatal(s)
	}
	c, _ := cmdYtdlp(s, "https://x", "C:/tmp", "", CFG.ModoRapido)
	if slices.Contains(c, "--no-js-runtimes") || !slices.Contains(c, "--sponsorblock-remove") || !slices.Contains(c, "firefox") {
		t.Fatal(c)
	}
	c, _ = cmdYtdlp(spec(t, "mp3"), "https://x", "C:/tmp", "i.json", true)
	if !slices.Equal(c[len(c)-2:], []string{"--load-info-json", "i.json"}) || !slices.Contains(c, "--no-js-runtimes") ||
		!slices.Contains(c, "--embed-thumbnail") {
		t.Fatal(c)
	}
	if depois(c, "--cache-dir") != filepath.Join(dir, "cache", "yt-dlp") {
		t.Fatal(c)
	}
}

func TestLog(t *testing.T) {
	preparar(t)
	marcar("https://a.com/1", "fila", "")
	marcar("https://a.com/1", "fila", "")
	marcar("https://a.com/2", "fila", "")
	marcar("https://a.com/3", "fila", "")
	marcar("https://a.com/2", "erro", "404")
	marcar("https://a.com/3", "tirar", "")
	arq := salvarLog("teste")
	b, _ := os.ReadFile(arq)
	txt := string(b)
	if strings.Count(txt, "a.com/1") != 1 || !strings.Contains(txt, "a.com/2  (404)") || strings.Contains(txt, "a.com/3") {
		t.Fatal(txt)
	}
	if salvarLog("de novo") != "" {
		t.Fatal("a second save with nothing new must not write")
	}
}

func TestTeclas(t *testing.T) {
	ks, resto := separar("ab\x1b[A\x1b[200~https://x.com/a\r\nhttps://y.com\x1b[201~\x1b")
	if !slices.Equal(ks, []string{"a", "b", "up", "colar:https://x.com/a\r\nhttps://y.com", "\x1b"}) || resto != "" {
		t.Fatalf("%q %q", ks, resto)
	}
	if ks, resto = separar("x\x1b[20"); !slices.Equal(ks, []string{"x"}) || resto != "\x1b[20" {
		t.Fatalf("%q %q", ks, resto)
	}
	ks, _ = separar("\x1b[<0;10;5M\x1b[<0;10;5m\x1b[<65;1;1M\x1b[<2;3;3M")
	if !slices.Equal(ks, []string{"clique:10:5", "roda:down"}) {
		t.Fatalf("mouse %q", ks)
	}
	if ks, resto = separar("\x1b[<0;1"); len(ks) != 0 || resto != "\x1b[<0;1" {
		t.Fatalf("%q %q", ks, resto)
	}
	if !adulto("Pornhub") || !adulto("xsexy") || adulto("Essex") || adulto("YouTube") {
		t.Fatal("adulto")
	}
	if !novaOuIgual("2026.12.12", "2026.12.12") || novaOuIgual("1.31.9", "1.31.10") {
		t.Fatal("versao")
	}
}

func TestTranscricao(t *testing.T) {
	dir := preparar(t)
	sub := filepath.Join(dir, "Video")
	os.MkdirAll(sub, 0o755)
	j := `{"events":[{"tStartMs":0,"segs":[{"utf8":"Oi "},{"utf8":"mundo"}]},{"tStartMs":3500,"segs":[{"utf8":"\n"}]},{"tStartMs":61000,"segs":[{"utf8":"tchau"}]}]}`
	os.WriteFile(filepath.Join(sub, "Video.webd-tr.pt.json3"), []byte(j), 0o644)
	os.WriteFile(filepath.Join(sub, "Video.webd-tr.pt-BR.json3"), []byte(j), 0o644) // same text: collapses
	if n := converterTranscricoes("txt", dir, time.Now().Add(-time.Minute)); len(n) != 1 {
		t.Fatal(n)
	}
	b, _ := os.ReadFile(filepath.Join(sub, "Video.pt.txt"))
	if string(b) != "[00:00:00] Oi mundo\n[00:01:01] tchau\n" {
		t.Fatalf("%q", b)
	}
	if m, _ := filepath.Glob(filepath.Join(sub, "*.json3")); len(m) != 0 {
		t.Fatal(m)
	}
}

func TestPastaProibida(t *testing.T) {
	ruins := []string{`C:\`, `C:`, `C:\Windows`, `c:\windows\system32`, `C:\Program Files\x`, `C:\ProgramData`, `pasta`, ``}
	boas := []string{`D:\Videos`, `C:\Windowsx`}
	if runtime.GOOS != "windows" {
		ruins = []string{`/`, `/etc`, `/usr/bin`, `/var/log`, `/boot`, `pasta`, ``}
		boas = []string{`/mnt/hd/videos`, `/etcx`, `/tmp/x`}
	}
	for _, p := range ruins {
		if !pastaProibida(p) {
			t.Error("deveria recusar", p)
		}
	}
	casa, _ := os.UserHomeDir()
	for _, p := range append(boas, filepath.Join(casa, "Downloads")) {
		if pastaProibida(p) {
			t.Error("deveria aceitar", p)
		}
	}
	dir := preparar(t)
	os.WriteFile(CONFIG, []byte(`{"pasta": "C:\\Windows\\System32"}`), 0o644)
	carregarConfig()
	if CFG.Pasta == `C:\Windows\System32` {
		t.Fatal("hand-edited system folder kept")
	}
	// remover only deletes webd's own files from bin
	os.MkdirAll(filepath.Join(dir, "bin", "yt-dlp_win"), 0o755)
	os.WriteFile(filepath.Join(dir, "bin", "ffmpeg.exe"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "bin", "meu.txt"), []byte("x"), 0o644)
	entrada = bufio.NewReader(strings.NewReader("s\n"))
	remover()
	if !existe(filepath.Join(dir, "bin", "meu.txt")) || existe(filepath.Join(dir, "bin", "ffmpeg.exe")) || existe(filepath.Join(dir, "bin", "yt-dlp_win")) {
		t.Fatal("remover")
	}
}

// a download that doesn't match its published SHA-256 is never kept
func TestHash(t *testing.T) {
	dir := preparar(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("abc")) }))
	defer srv.Close()
	soma := sha256.Sum256([]byte("abc"))
	certo, arq := hex.EncodeToString(soma[:]), filepath.Join(dir, "x.exe")
	if !baixarArquivo(srv.URL+"/x.exe", arq, certo) || !existe(arq) {
		t.Fatal("matching file refused")
	}
	os.Remove(arq)
	if baixarArquivo(srv.URL+"/x.exe", arq, strings.Repeat("0", 64)) || existe(arq) || existe(arq+".part") {
		t.Fatal("mismatching file kept")
	}
}

// clicking a drawn button acts like enter; a click elsewhere does nothing
func TestClique(t *testing.T) {
	preparar(t)
	a := novoApp()
	a.desenhar()
	if a.botoes[0].k != "\r" || a.botoes[0].y1 != a.botoes[0].y0+2 {
		t.Fatal("input: download button not found", a.botoes)
	}
	a.fase, a.res = "pronto", resTela{ok: 1, n: 1, arq: "x.mp3"}
	a.desenhar()
	if a.botoes[0].k != "\r" || a.botoes[0].y1 != a.botoes[0].y0+2 {
		t.Fatal("pronto: button not found", a.botoes)
	}
	b := a.botoes[0]
	a.tecla("clique:1:1")
	if a.fase != "pronto" {
		t.Fatal("click outside acted")
	}
	a.tecla(fmt.Sprintf("clique:%d:%d", b.x0, b.y1))
	if a.fase != "input" {
		t.Fatal("click on the button did nothing", a.fase)
	}
}

// settings, tabs, language, tools and quitting, with the mouse only
func TestMouse(t *testing.T) {
	preparar(t)
	t.Setenv("PATH", "")
	os.MkdirAll(BIN, 0o755)
	deno := filepath.Join(BIN, exeDe("deno"))
	os.WriteFile(deno, []byte("x"), 0o644)
	a := novoApp()
	vivo := true
	clicar := func(k string, n int) {
		t.Helper()
		a.mu.Lock()
		defer a.mu.Unlock()
		a.desenhar()
		i := slices.IndexFunc(a.botoes, func(b area) bool { return b.k == k })
		if i < 0 {
			t.Fatalf("%q not clickable in %s: %+v", k, a.fase, a.botoes)
		}
		b := a.botoes[i]
		for range n {
			vivo = a.tecla(fmt.Sprintf("clique:%d:%d", b.x1, b.y1)) && vivo
			a.desenhar()
		}
		a.trocaT = time.Time{} // as if some time went by
	}
	row := func(chave string) string { // opens its tab first
		for i, grupo := range AJUSTES {
			if n := slices.IndexFunc(grupo, func(j ajuste) bool { return j.chave == chave }); n >= 0 {
				if a.abaAj != i {
					clicar(fmt.Sprintf("aba:%d", i), 1)
				}
				return fmt.Sprintf("op:%d", n)
			}
		}
		return ""
	}
	clicar("\x10", 1) // ^p settings
	clicar(row("tirar_patrocinio"), 1)
	if a.fase != "ajustes" || CFG.TirarPatrocinio || AJUSTES[a.abaAj][a.selAj].chave != "tirar_patrocinio" {
		t.Fatal("one click must only select", a.fase, a.selAj)
	}
	a.cliqueT = time.Time{}
	clicar(row("tirar_patrocinio"), 2)
	clicar(row("duplo_clique"), 2)
	if !CFG.TirarPatrocinio || CFG.DuploClique {
		t.Fatal("double click must change the setting")
	}
	clicar(row("duplo_clique"), 2) // turned off, it still works in the settings
	if !CFG.DuploClique {
		t.Fatal("couldn't turn the double click back on")
	}
	clicar("aba:4", 1)
	clicar("op:1", 2)
	if a.fase != "idioma" || CFG.Lingua != "pt" {
		t.Fatal("language", a.fase, CFG.Lingua)
	}
	clicar("op:0", 2)
	clicar("aba:5", 1)
	clicar("op:3", 1) // deno
	clicar("x", 3)    // an impatient click is not a yes
	if !existe(deno) || a.confirma != "x" {
		t.Fatal("deleted without time to read the question")
	}
	a.confirmaT = time.Time{}
	clicar("op:1", 1) // another tool: the question is gone
	clicar("op:3", 1)
	clicar("x", 1)
	if !existe(deno) {
		t.Fatal("deleted after picking another tool")
	}
	a.confirmaT = time.Time{}
	clicar("x", 1)
	if existe(deno) {
		t.Fatal("confirmed and not deleted")
	}
	clicar("\x1b", 2) // the second click lands on the start screen: ignored
	if a.fase != "input" || CFG.Lingua != "en" || !vivo {
		t.Fatal("esc", a.fase, CFG.Lingua, vivo)
	}
	clicar("\x03", 1)
	if vivo {
		t.Fatal("^c quit did nothing")
	}
}

// one click on a format selects it, two quick clicks download it
func TestDuploClique(t *testing.T) {
	preparar(t)
	fingirFerramentas()
	novo := func() *App {
		a := novoApp()
		a.vagas = nil // the download waits forever: no network
		a.fase, a.urls = "escolha", []string{"https://x.com/1"}
		a.info = &Info{Title: "x", Formats: []formato{{Vcodec: "avc1", Height: 1080}, {Vcodec: "avc1", Height: 720}, {Vcodec: "avc1", Height: 480}}}
		a.desenhar()
		return a
	}
	linhas := func(a *App) []area {
		return slices.DeleteFunc(slices.Clone(a.botoes), func(b area) bool { return !strings.HasPrefix(b.k, "op:") })
	}
	clicar := func(a *App, i int) {
		b := linhas(a)[i]
		a.tecla(fmt.Sprintf("clique:%d:%d", b.x0+5, b.y0))
		a.desenhar()
	}
	a := novo()
	if ls := linhas(a); len(ls) != 3 || ls[1].y0 != ls[0].y0+1 {
		t.Fatal("rows", a.botoes)
	}
	clicar(a, 2)
	if a.fase != "escolha" || a.sel[0] != 2 {
		t.Fatal("one click must only select", a.fase, a.sel)
	}
	clicar(a, 1)
	if a.fase != "escolha" || a.sel[0] != 1 {
		t.Fatal("clicks on different rows are not a double click", a.fase, a.sel)
	}
	a.cliqueT = a.cliqueT.Add(-time.Second)
	clicar(a, 1)
	if a.fase != "escolha" {
		t.Fatal("slow clicks are not a double click")
	}
	clicar(a, 1)
	if a.fase != "baixando" || a.tarefas[0].spec.Altura != 720 {
		t.Fatal("double click did not download 720p", a.fase)
	}
	a = novo()
	CFG.DuploClique = false
	clicar(a, 1)
	clicar(a, 1)
	if a.fase != "escolha" || a.sel[0] != 1 {
		t.Fatal("double click turned off must only select", a.fase, a.sel)
	}
	CFG.DuploClique = true
	a = novo()
	clicar(a, 0)
	a.tecla("down")
	clicar(a, 0)
	if a.fase != "escolha" {
		t.Fatal("a key between the clicks must cancel the double click")
	}
	a.aba = 2 // longer than the panel: the first click scrolls it
	a.cliqueT = time.Time{}
	a.desenhar()
	i := len(linhas(a)) - 1
	y := linhas(a)[i].y0
	clicar(a, i)
	quer := a.sel[2]
	clicar(a, slices.IndexFunc(linhas(a), func(b area) bool { return b.y0 == y }))
	if a.fase != "baixando" || a.sel[2] != quer {
		t.Fatal("double click after a scroll", a.fase, a.sel[2], quer)
	}
}

// the tools screen deletes one tool, or all, only on the second press, and only webd's files
func TestFerramentas(t *testing.T) {
	preparar(t)
	t.Setenv("PATH", "") // the PC's own tools must not show up
	criar := func() {
		os.MkdirAll(BIN, 0o755)
		for _, n := range []string{exeDe("ffmpeg"), exeDe("ffprobe"), exeDe("deno"), "mine.txt"} {
			os.WriteFile(filepath.Join(BIN, n), []byte("x"), 0o644)
		}
	}
	tem := func(n string) bool { return existe(filepath.Join(BIN, n)) }
	criar()
	a := novoApp()
	teclar := func(ks ...string) {
		for _, k := range ks {
			a.mu.Lock()
			a.tecla(k)
			a.quadro(80, 30)
			a.mu.Unlock()
		}
	}
	espera := func() { a.confirmaT = time.Time{} } // as if the question had been read
	teclar("\x10", "stab") // ^p, last tab
	if a.fase != "ferramentas" {
		t.Fatal("did not open", a.fase)
	}
	teclar("x") // yt-dlp: nothing there
	if a.confirma != "" {
		t.Fatal("asked to delete a tool that isn't webd's")
	}
	teclar("down", "x", "up", "down", "x") // ffmpeg: moving away cancels the question
	if !tem(exeDe("ffmpeg")) {
		t.Fatal("deleted without confirming")
	}
	espera()
	teclar("x")
	if tem(exeDe("ffmpeg")) || tem(exeDe("ffprobe")) || !tem(exeDe("deno")) {
		t.Fatal("must delete ffmpeg and nothing else")
	}
	criar()
	a.ferrT = time.Time{}
	teclar("\t", "\t", "\t", "\t", "\t", "\t", "r")
	if !tem(exeDe("deno")) {
		t.Fatal("deleted all without confirming")
	}
	espera()
	teclar("r")
	if tem(exeDe("deno")) || tem(exeDe("ffmpeg")) || !tem("mine.txt") {
		t.Fatal("must delete every tool and keep other files")
	}
	teclar("\x1b", "colar:https://x.com/1", "\r")
	if a.fase != "falta" || a.falta != "yt-dlp" {
		t.Fatal("a missing tool must be offered", a.fase, a.falta)
	}
	if teclar("\x1b"); a.fase != "input" || a.texto == "" {
		t.Fatal("saying no must keep the link", a.fase, a.texto)
	}
	a.fase, a.instalando = "ferramentas", "deno"
	criar()
	teclar("r")
	espera()
	teclar("r")
	if !tem(exeDe("deno")) {
		t.Fatal("deleted during an install")
	}
}

// the logo builds up, stays solid, and a wave crosses it now and then without ever hiding it all
func TestLogo(t *testing.T) {
	a := novoApp()
	contar := func(dt float64) (cheios, total int) {
		for r := range LOGO {
			for c := range []rune(LOGO[r]) {
				total++
				if nivelLogo(dt, r, c, a.atrasos[r][c]) == 3 {
					cheios++
				}
			}
		}
		return
	}
	if n, _ := contar(0); n != 0 {
		t.Fatal("starts solid")
	}
	for _, ciclo := range []float64{1, 5, 9, 4001} {
		menor := 1000
		for i := range 40 {
			n, total := contar(ciclo + float64(i)/10)
			menor = min(menor, n)
			if n != total && (i < 20 || i > 38) {
				t.Fatalf("not solid in the pause: cycle %v +%d", ciclo, i)
			}
			if n < total/4 {
				t.Fatalf("logo almost gone: %d of %d", n, total)
			}
		}
		if _, total := contar(ciclo); menor > total*3/4 {
			t.Fatal("no wave", menor)
		}
	}
}

// streams without a size used to show only the audio's size on every resolution
func TestTamanhos(t *testing.T) {
	preparar(t)
	a := novoApp()
	a.info = &Info{Duration: 80, Formats: []formato{
		{Vcodec: "none", Acodec: "opus", Tbr: 128, Filesize: 1 << 20},
		{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 9000},
		{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 3000, Filesize: 79 << 20},
		{Vcodec: "av01", Acodec: "none", Ext: "mp4", Height: 1080, Tbr: 1000, Filesize: 29 << 20},
		{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 720, Tbr: 1048.576},
	}}
	for ext, quer := range map[string]string{"mp4": "80.0 MB", "mkv": "30.0 MB"} {
		a.extV = slices.Index(VIDEOS, ext)
		ops := a.opcoes()
		if !strings.Contains(ops[0].rot, quer) || !strings.Contains(ops[1].rot, "11.0 MB") {
			t.Fatal(ext, ops)
		}
	}
	a.extV = slices.Index(VIDEOS, "wmv")
	if strings.Contains(a.opcoes()[0].rot, "MB") {
		t.Fatal("size shown for a re-encoded format")
	}
}

// n renames before downloading; esc keeps the old name
func TestNome(t *testing.T) {
	dir := preparar(t)
	a := novoApp()
	a.fase, a.urls, a.info = "escolha", []string{"https://x.com/1"}, &Info{Title: "old"}
	for _, k := range []string{"n", "\x15", "a", "b", "\r"} {
		a.tecla(k)
	}
	if a.fase != "escolha" || a.nome != "ab" {
		t.Fatal(a.fase, a.nome)
	}
	for _, k := range []string{"n", "c", "\x1b"} {
		a.tecla(k)
	}
	if a.fase != "escolha" || a.nome != "ab" {
		t.Fatal(a.fase, a.nome)
	}
	s := spec(t, "mp4")
	s.Nome, s.Temp = `a\1`, filepath.Join(dir, "tmp")
	c, _ := cmdYtdlp(s, "https://x", dir, "", true)
	if o := depois(c, "-o"); filepath.IsAbs(o) || !strings.HasPrefix(o, ".") || depois(c, "title") != `(?s)\A.*\Z` || !slices.Contains(c, `a\\1`) {
		t.Fatal(c)
	}
}

// the kbps picked on screen reaches yt-dlp, changes the predicted size and skips lossless formats
func TestKbps(t *testing.T) {
	preparar(t)
	a := novoApp()
	a.fase, a.urls = "escolha", []string{"https://x.com/1"}
	a.info = &Info{Title: "t", Duration: 100, Formats: []formato{
		{Vcodec: "none", Acodec: "mp4a.40.2", Abr: 128, Filesize: 1 << 20},
		{Vcodec: "none", Acodec: "opus", Abr: 130, Filesize: 2 << 20},
		{Vcodec: "avc1", Acodec: "none", Ext: "mp4", Height: 720, Tbr: 1000, Filesize: 10 << 20},
	}}
	rot := func(x string) string {
		for _, o := range a.opcoes() {
			if o.palavras[0] == x {
				return o.rot
			}
		}
		return ""
	}
	clicar := func(k string) {
		t.Helper()
		a.desenhar()
		i := slices.IndexFunc(a.botoes, func(b area) bool { return b.k == k })
		if i < 0 {
			t.Fatalf("%q not clickable: %+v", k, a.botoes)
		}
		a.tecla(fmt.Sprintf("clique:%d:%d", a.botoes[i].x0, a.botoes[i].y0))
	}
	if r := rot("mp4"); r != "720p · mp4 · ~11.0 MB" {
		t.Fatal(r)
	}
	clicar("kbps:128")
	if r := rot("mp4"); r != "720p · mp4 · 128k · ~11.5 MB" {
		t.Fatal(r)
	}
	a.aba = 1
	clicar("kbps:320")
	for x, quer := range map[string]string{"mp3": "mp3 · 320 kbps · ~3.8 MB", "wma": "wma · 192 kbps · ~2.5 MB",
		"wav": "wav · ~18.3 MB", "audio": "original · ~2.0 MB"} {
		if r := rot(x); r != quer {
			t.Fatal(x, r)
		}
	}
	a.tecla("q")
	if a.kbps != 256 {
		t.Fatal(a.kbps)
	}
	clicar("kbps:best")
	if r := rot("opus"); a.kbps != 0 || r != "opus · ~2.0 MB" { // same codec: a plain copy
		t.Fatal(a.kbps, r)
	}
	for _, l := range []string{"pt", "en"} { // every row of the panel must be as wide as its frame
		CFG.Lingua = l
		for a.aba = range 2 {
			for _, a.kbps = range KBPS {
				ls := a.painelEscolha(100, 60)
				for _, r := range ls {
					if larg(plano(r)) != larg(plano(ls[0])) {
						t.Fatalf("%q", plano(r))
					}
				}
			}
		}
	}

	c, _ := cmdYtdlp(spec(t, "opus 96k"), "https://x", "C:/tmp", "", true)
	if depois(c, "--postprocessor-args") != "ExtractAudio:-acodec libopus -b:a 96k" {
		t.Fatal(c)
	}
	c, _ = cmdYtdlp(spec(t, "720 mp4 128k"), "https://x", "C:/tmp", "", true)
	if depois(c, "--postprocessor-args") != "CopyStream:-c:a aac -b:a 128k" {
		t.Fatal(c)
	}
	for _, x := range []string{"opus", "mp4", "flac 320k"} {
		if c, _ = cmdYtdlp(spec(t, x), "https://x", "C:/tmp", "", true); slices.Contains(c, "--postprocessor-args") {
			t.Fatal(x, c)
		}
	}
}
