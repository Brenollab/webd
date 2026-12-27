package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestMain: a link to the test program stands for yt-dlp when WEBD_FALSO is set.
func TestMain(m *testing.M) {
	if os.Getenv("WEBD_FALSO") != "" {
		os.Exit(ytdlpFalso(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// ytdlpFalso has a playlist of two videos; without deno the second one is refused.
func ytdlpFalso(args []string) int {
	valor := func(op string) string {
		if i := slices.Index(args, op); i >= 0 {
			return args[i+1]
		}
		return ""
	}
	if valor("--playlist-items") == "90-91" {
		return 0
	}
	arq := valor("--download-archive")
	ja, _ := os.ReadFile(arq)
	cod := 0
	for _, id := range []string{"a", "b"} {
		if strings.Contains(string(ja), "youtube "+id) {
			continue
		}
		fmt.Println("@T" + id)
		if id == "b" && slices.Contains(args, "--no-js-runtimes") {
			fmt.Println("ERROR: [youtube] b: HTTP Error 403: Forbidden")
			cod = 1
			continue
		}
		dir := filepath.Dir(filepath.Dir(valor("-o")))
		if p := valor("-P"); p != "" {
			dir = strings.TrimPrefix(p, "home:")
		}
		f := filepath.Join(dir, id+".mp3")
		os.WriteFile(f, []byte(id), 0o644)
		fmt.Printf("@AYoutube %s\n@F%s\n", id, f)
		if a, err := os.OpenFile(arq, os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(a, "youtube "+id)
			a.Close()
		}
	}
	return cod
}

func fingirYtdlp(t *testing.T) string {
	dir := preparar(t)
	fingirFerramentas()
	eu, _ := os.Executable()
	alvo := filepath.Join(BIN, exeDe("yt-dlp"))
	os.Remove(alvo)
	if err := os.Link(eu, alvo); err != nil {
		t.Skip(err) // another drive
	}
	t.Setenv("WEBD_FALSO", "1")
	baixados := filepath.Join(dir, "out")
	os.MkdirAll(baixados, 0o755)
	return baixados
}

func TestPlaylistDeNovo(t *testing.T) {
	pasta := fingirYtdlp(t)
	s := spec(t, "mp3 playlist")
	for _, guarda := range []bool{false, true} { // a refused video gets its second chance, the ready one isn't redone
		CFG.GuardarHistorico = guarda
		r := executar(s, "u", pasta, true, nil, "", nil)
		if !r.ok || r.erro != "" || len(r.arquivos) != 2 || !slices.Equal(r.ids, []string{"youtube a", "youtube b"}) {
			t.Fatalf("%v %+v", guarda, r)
		}
	}
	if r := executar(s, "u", pasta, true, nil, "", nil); !r.ok || r.nota != t2("ja_tem") {
		t.Fatalf("%+v", r)
	}
	if r := executar(spec(t, "mp3 90-91"), "v", pasta, true, nil, "", nil); r.ok || r.erro != t2("itens_fora") {
		t.Fatalf("nothing came: %+v", r)
	}
	if itens, _ := filepath.Glob(filepath.Join(CACHE, "webd-*.txt")); len(itens) > 0 {
		t.Fatal(itens)
	}
}

func TestSpotifyNaoPara(t *testing.T) {
	pasta := fingirYtdlp(t)
	CFG.Spotify = false // the Spotify link fails without the network
	if c := cli([]string{"https://open.spotify.com/track/x", "https://a.b/c", "mp3", "-o", pasta}); c != 1 || !existe(filepath.Join(pasta, "a.mp3")) {
		t.Fatal("the other link must go on", c)
	}
}

func TestRepetirFalhas(t *testing.T) {
	CFG.Pasta = preparar(t)
	fingirFerramentas()
	a := novoApp()
	a.vagas = nil // downloads wait forever
	a.urls = []string{"https://a.b/1", "https://a.b/2", "https://a.b/3"}
	a.baixar(spec(t, "mp3"), "mp3")
	for i, tf := range a.tarefas {
		tf.terminou, tf.res = true, resultado{ok: i == 0, erro: map[bool]string{false: "gone"}[i == 0]}
	}
	a.concluir()
	if a.fase != "pronto" || !strings.Contains(a.res.erro, "a.b/2, https://a.b/3") {
		t.Fatal(a.fase, a.res)
	}
	if a.tecla("t"); a.fase != "baixando" || len(a.tarefas) != 2 || a.tarefas[0].url != a.urls[1] || a.tarefas[0].terminou {
		t.Fatal(a.fase, len(a.tarefas))
	}
}

func TestArtistaComVirgula(t *testing.T) {
	c := candidato{Titulo: "September", Canal: "Earth, Wind & Fire - Topic", Duracao: 215}
	f := faixa{titulo: "September", artistas: "Earth, Wind & Fire", seg: 215}
	if m, dono := escolherFaixa(f, []candidato{c}); m == nil || !dono {
		t.Fatal(m, dono)
	}
	if f.seg = 0; tempoProvavel(f, []candidato{c}) != 215 {
		t.Fatal("the artist's own upload is enough")
	}
}

// TestTeclasAleatorias: no key, in any order or window size, may crash the screen.
func TestTeclasAleatorias(t *testing.T) {
	teclas := []string{"up", "down", "left", "right", "\t", "stab", " ", "\x1b", "\r", "a", "x", "q", "n", "p", "c", "e", "g", "t", "\x08", "\x15",
		"1", ":", "-", "é", "日", "\x10", "\x0c", "\x13", "colar:1:20-2:45", `colar:C:\nada`, "roda:up", "roda:down", "colar:mp3 1-3"}
	infos := []Info{
		{Title: "v", Duration: 100, Formats: []formato{{Vcodec: "avc1", Acodec: "none", Height: 720, Ext: "mp4", Tbr: 100}, {Vcodec: "none", Acodec: "opus", Ext: "webm", Abr: 128}}},
		{Formats: []formato{{Vcodec: "none", Acodec: "mp3", Ext: "mp3"}}},
		{Title: "  ", Formats: []formato{{Ext: "mp4"}}},
		{Title: "ch", Chapters: make([]json.RawMessage, 3), Formats: []formato{{Vcodec: "avc1", Acodec: "mp4a", Height: 720, Ext: "mp4"}}},
		{Title: "pl", Type: "playlist", PlaylistCount: 3, Entries: []json.RawMessage{[]byte(`{"title":"a","duration":3}`), []byte(`null`), []byte(`{"id":"z"}`)}},
		{Title: "empty", Type: "playlist"},
		{Title: "g", Type: "galeria", PlaylistCount: 30},
		{Title: "live", Live: true},
		{Title: "sp", Type: "playlist", faixas: []faixa{{titulo: "x", artistas: "y", n: 1}, {titulo: "日本語", artistas: "z", n: 2}}},
	}
	links := [][]string{{"https://youtube.com/watch?v=1&list=PL1"}, {"https://a.b/c"}, {"https://a.b/c", "https://x.y/z"}}
	enter := []string{"itens", "corte", "nome", "ajustes", "idioma"} // elsewhere it downloads or opens programs
	for semente := range 10 {
		CFG.Pasta = preparar(t)
		fingirFerramentas()
		r, a, k := rand.New(rand.NewSource(int64(semente))), novoApp(), ""
		a.ferrs, a.ferrT = make([]ferramenta, len(PROGS)), time.Now()
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("seed %d, %s, %q: %v", semente, a.fase, k, e)
				}
			}()
			for range 400 {
				if a.fase == "input" && r.Intn(4) == 0 {
					a.urls = links[r.Intn(len(links))]
					a.escolher(infos[r.Intn(len(infos))])
				}
				k = teclas[r.Intn(len(teclas))]
				if k == "\r" && !slices.Contains(enter, a.fase) || k == "e" && a.fase == "ajustes" || strings.Contains("xa", k) && a.fase == "ferramentas" {
					continue
				}
				a.tecla(k)
				a.quadro(r.Intn(150)+1, r.Intn(50)+1)
			}
		}()
	}
}
