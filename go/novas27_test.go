package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCorte(t *testing.T) {
	preparar(t)
	s := spec(t, "mp4 1:20-2:45")
	c, _ := cmdYtdlp(s, "https://x", "C:/tmp", "", true)
	if depois(c, "--download-sections") != "*80-165" || slices.Contains(c, "--force-keyframes-at-cuts") || !slices.Contains(c, "--no-embed-chapters") || !strings.Contains(depois(c, "-o"), "[1.20-2.45]") {
		t.Fatal(c)
	}
	for txt, quer := range map[string]string{"1:20-": "*80-inf", "-0:30": "*0-30", "1:00:05-1:00:10": "*3605-3610"} {
		if c, _ = cmdYtdlp(spec(t, "mkv "+txt), "https://x", "C:/tmp", "", true); depois(c, "--download-sections") != quer || !slices.Contains(c, "--force-keyframes-at-cuts") {
			t.Fatal(txt, c)
		}
	}
	for _, ruim := range []string{"2:45-1:20", "0:00-", "srt 1:00-2:00", "gallery 1-5", "1:2-3"} {
		if _, erros := montar(strings.Fields(ruim), ""); len(erros) == 0 {
			t.Fatal("accepted", ruim)
		}
	}
	if c, _ = cmdYtdlp(spec(t, "nosponsor +subs mp4 0:10-0:20"), "https://x", "C:/tmp", "", true); slices.Contains(c, "--sponsorblock-remove") || slices.Contains(c, "--embed-subs") {
		t.Fatal(c)
	}
	// on screen: c, the text, and only video and audio take it
	a := novoApp()
	a.urls = []string{"https://a.com/v"}
	a.info, a.fase = &Info{Title: "v", Duration: 100}, "escolha"
	a.tecla("c")
	for _, k := range "3:00-4:00" {
		a.tecla(string(k))
	}
	if a.tecla("\r"); a.fase != "corte" || a.aviso == "" {
		t.Fatal("a part after the end was taken", a.fase)
	}
	a.tecla("\x15")
	for _, k := range "0:30-9:00" {
		a.tecla(string(k))
	}
	if a.tecla("\r"); a.fase != "escolha" || a.corte != [2]float64{30, 100} {
		t.Fatal(a.fase, a.corte)
	}
}

func TestItens(t *testing.T) {
	preparar(t)
	if x := itensDe([]bool{true, true, true, false, true, false}); x != "1-3,5" || itensDe(nil) != "" {
		t.Fatal(x)
	}
	s := spec(t, "mp3 1-3,5")
	if c, _ := cmdYtdlp(s, "https://x", "C:/tmp", "", true); depois(c, "--playlist-items") != "1-3,5" || !slices.Contains(c, "--yes-playlist") {
		t.Fatal(c)
	}
	a := novoApp()
	a.urls = []string{"https://a.com/pl"}
	inf := Info{Title: "pl", Type: "playlist"}
	for i := range 30 {
		inf.Entries = append(inf.Entries, fmt.Appendf(nil, `{"title":"video %d","id":"x%d","duration":61}`, i+1, i))
	}
	a.escolher(inf)
	a.tecla("e")
	if a.fase != "itens" || len(a.itens) != 30 {
		t.Fatal(a.fase, len(a.itens))
	}
	a.tecla("a") // none
	if a.tecla("\r"); a.fase != "itens" || a.aviso == "" {
		t.Fatal("left with nothing marked")
	}
	a.tecla(" ")
	a.tecla("down")
	a.tecla("down")
	a.desenhar()
	i := slices.IndexFunc(a.botoes, func(b area) bool { return b.k == "op:4" })
	a.tecla(fmt.Sprintf("clique:%d:%d", a.botoes[i].x0, a.botoes[i].y0))
	if a.tecla("\r"); a.fase != "escolha" || itensDe(a.marc) != "1,5" {
		t.Fatal(a.fase, itensDe(a.marc))
	}
	for _, l := range append(a.quadro(80, 30), a.quadro(44, 24)...) {
		if larg(plano(l)) > 80 {
			t.Fatal(plano(l))
		}
	}
	if soLista("https://www.youtube.com/watch?v=a&list=PLabc_1") != "https://www.youtube.com/playlist?list=PLabc_1" || soLista("https://www.youtube.com/watch?v=a&list=RDabc") != "" {
		t.Fatal("soLista")
	}
}

func TestBaixados(t *testing.T) {
	dir := preparar(t)
	um, dois := filepath.Join(dir, "1.mp3"), filepath.Join(dir, "2.mp3")
	os.WriteFile(um, nil, 0o644)
	guardarBaixados("k", []string{"youtube a", "youtube b"}, []string{um, dois})
	arq, tem := jaBaixados("k")
	b, _ := os.ReadFile(arq)
	if string(b) != "youtube a\n" || len(tem) != 1 { // b's file is gone: download it again
		t.Fatalf("%q %v", b, tem)
	}
	if arq, tem = jaBaixados("other"); arq == "" || len(tem) != 0 {
		t.Fatal(arq)
	}
}

func TestLive(t *testing.T) {
	preparar(t)
	x, ok := lerTempo("frame=  178 fps=0.0 q=-1.0 size=    1024KiB time=01:00:06.01 bitrate=1394.4kbits/s speed=  12x")
	if !ok || x.seg != 3606 || x.bytes != 1024*1024 {
		t.Fatal(x, ok)
	}
	if _, ok = lerTempo("frame=1 size=       0KiB time=N/A bitrate=N/A"); ok {
		t.Fatal("N/A")
	}
	n, l, _ := linhasCR([]byte("abc\rdef"), false)
	if n != 4 || string(l) != "abc" {
		t.Fatal(n, string(l))
	}
	// the window closing: the file is only moved
	s := Spec{Tipo: "video", Ext: "mp4", Temp: t.TempDir()}
	os.WriteFile(filepath.Join(s.Temp, "a live.mp4.part"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(s.Temp, "vazio.mp4.part"), nil, 0o644)
	fechando.Store(true)
	pasta := t.TempDir()
	f := salvarLive(s, pasta, nil)
	fechando.Store(false)
	if len(f) != 1 || filepath.Base(f[0]) != "a live.ts" || !existe(f[0]) {
		t.Fatal(f)
	}
	// esc on a live leaves it in the list until it is saved; anything else goes
	a := novoApp()
	a.fase = "baixando"
	a.tarefas = []*tarefa{{url: "https://a.com/1"}, {url: "https://a.com/2", rodando: true, prog: progTela{vivo: true, grav: "0:10 · 1 MB"}}}
	a.selT = 1
	if !slices.ContainsFunc(a.atalhos(), func(h atalho) bool { return h.rot == tx("parar") }) {
		t.Fatal(a.atalhos())
	}
	if a.tecla("\x1b"); len(a.tarefas) != 1 || a.tarefas[0].url != "https://a.com/2" || a.fase != "baixando" {
		t.Fatal(len(a.tarefas), a.fase)
	}
}

func TestCookies(t *testing.T) {
	dir := preparar(t)
	arq := filepath.Join(dir, "cookies.txt")
	os.WriteFile(arq, []byte("# Netscape HTTP Cookie File\r\n.a.com\tTRUE\t/\tTRUE\t0\tn\tv\r\n"), 0o644)
	if !ehCookies(arq) || ehCookies(CONFIG) || ehCookies(dir) {
		t.Fatal("ehCookies")
	}
	a := novoApp()
	a.fase = "ajustes"
	a.mudar("arquivo_cookies", 1)
	a.tecla("colar:" + dir)
	if a.tecla("\r"); a.fase != "cookies" || a.aviso == "" {
		t.Fatal("took a folder")
	}
	a.tecla("colar:\"" + arq + "\"")
	if a.tecla("\r"); a.fase != "ajustes" || CFG.ArquivoCookies != arq {
		t.Fatal(a.fase, a.aviso, CFG.ArquivoCookies)
	}
	c, _ := cmdYtdlp(spec(t, "mp3"), "https://x", "C:/tmp", "", true)
	um, dois := depois(c, "--cookies"), depois(baseGaleria(loginPadrao()), "--cookies")
	if um == arq || dois == arq || um == dois || !ehCookies(um) || !ehCookies(dois) { // the user's own file is never handed over
		t.Fatal(um, dois)
	}
	if apagarCopias(); existe(um) || existe(dois) || !existe(arq) {
		t.Fatal("copies")
	}
	if c, _ = cmdYtdlp(spec(t, "mp3 firefox"), "https://x", "C:/tmp", "", true); depois(c, "--cookies-from-browser") != "firefox" || slices.Contains(c, "--cookies") {
		t.Fatal(c)
	}
	os.Remove(arq)
	if loginPadrao() != "" {
		t.Fatal("a file that is gone")
	}
}

func TestVersaoNova(t *testing.T) {
	preparar(t)
	tag := "v99.1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, `{"tag_name":%q}`, tag) }))
	defer srv.Close()
	a := novoApp()
	if a.verVersao(srv.URL); a.versaoNova != "99.1" || !slices.ContainsFunc(a.atalhos(), func(h atalho) bool { return h.k == "^n" }) {
		t.Fatal(a.versaoNova)
	}
	for _, x := range []string{"v" + VERSAO, "v1.0", ""} {
		tag, a.versaoNova = x, ""
		if a.verVersao(srv.URL); a.versaoNova != "" {
			t.Fatal(x)
		}
	}
	tag, CFG.AvisarVersao = "v99.1", false
	if a.verVersao(srv.URL); a.versaoNova != "" {
		t.Fatal("asked while off")
	}
}
