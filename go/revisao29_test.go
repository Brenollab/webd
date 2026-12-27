package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestComandos29(t *testing.T) {
	preparar(t)
	linha := func(txt string) []string {
		c, _ := cmdYtdlp(spec(t, txt), "https://x", "C:/tmp", "", true)
		return c
	}
	ultimo := func(c []string, op string) string {
		slices.Reverse(c)
		if i := slices.Index(c, op); i > 0 {
			return c[i-1]
		}
		return ""
	}
	if x := depois(linha("mp4 nosponsor"), "--sponsorblock-remove"); x != "default" {
		t.Fatal("cuts more than the sponsors:", x)
	}
	for txt, quer := range map[string]string{"srt": "srt/best", "mp4 +subs": "srt/best", "webm +subs": "vtt/best", "tr": FORMATOS_TR, "tr 720": FORMATOS_TR} {
		if x := ultimo(linha(txt), "--sub-format"); x != quer {
			t.Error(txt, x)
		}
	}
	re := regexp.MustCompile("(?i)^(?:" + strings.ReplaceAll(depois(linha("srt"), "--sub-langs"), ",", "|") + ")$")
	for l, quer := range map[string]bool{"pt": true, "pt-BR": true, "pt-br": true, "en-orig": true, "en": true, "en-eEY6OEpapPo": true, "pt-PT": true, "en-US": true,
		"pt-ar": false, "en-pt": false, "pt-en": false, "pt-PT-hy": false, "pt-zh-CN": false, "pt-PT-zh-Hans": false, "es": false} {
		if re.MatchString(l) != quer {
			t.Error(l)
		}
	}
	if explicar("HTTP Error 429: Too Many Requests") != TXT["en"]["e_muitos"] {
		t.Error("429")
	}
	if x := ultimo(linha("mp3 chapters"), "-o"); !strings.HasPrefix(x, "chapter:") || !strings.Contains(x, "section_title") {
		t.Error(x)
	}
	if spec(t, "comments").Ext != "txt" || spec(t, "comments json").Ext != "json" {
		t.Error("comments")
	}
	for u, quer := range map[string]bool{
		"https://www.youtube.com/playlist?list=PL1": true, "https://music.youtube.com/playlist?list=OLAK5uy_1": true,
		"https://soundcloud.com/a/sets/b": true, "https://a.bandcamp.com/album/b": true, "https://www.youtube.com/@a/videos": true,
		"https://www.youtube.com/watch?v=1&list=PL1": false, "https://www.youtube.com/@a/live": false, "https://a.bandcamp.com/track/b": false,
	} {
		if reLinkLista.MatchString(u) != quer {
			t.Error(u)
		}
	}
}

// Captions of any site become a transcript; those of another download are left alone.
func TestTranscricaoVtt(t *testing.T) {
	dir := preparar(t)
	d := filepath.Join(dir, "V")
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "V."+MARCA_TR+".en.vtt"), []byte("WEBVTT\r\n\r\n1\r\n00:01.500 --> 00:03.000 align:start\r\n<c>Tom &amp; Ann</c>\r\nsay hi\r\n\r\n01:00:02.000 --> 01:00:03.000\r\nbye\r\n"), 0o644)
	os.WriteFile(filepath.Join(d, "V."+MARCA_TR+".pt.srt"), []byte("1\n00:00:02,000 --> 00:00:03,000\noi\n"), 0o644)
	os.WriteFile(filepath.Join(d, "outro.en.srt"), []byte("1\n00:00:02,000 --> 00:00:03,000\noi\n"), 0o644)
	if n := converterTranscricoes("txt", dir, time.Now().Add(-time.Minute)); len(n) != 2 {
		t.Fatal(n)
	}
	en, _ := os.ReadFile(filepath.Join(d, "V.en.txt"))
	pt, _ := os.ReadFile(filepath.Join(d, "V.pt.txt"))
	if string(en) != "[00:00:01] Tom & Ann say hi\n[01:00:02] bye\n" || string(pt) != "[00:00:02] oi\n" || !existe(filepath.Join(d, "outro.en.srt")) {
		t.Fatalf("%q %q", en, pt)
	}
}

func TestComentariosTxt(t *testing.T) {
	dir := preparar(t)
	arq := filepath.Join(dir, "v.info.json")
	os.WriteFile(arq, []byte(`{"title":"T","webpage_url":"u","comments":[{"id":"1","parent":"root","author":"a","text":"x\ny","like_count":4800000},
		{"id":"2","parent":"root","author":"b","text":"z"},{"id":"1.1","parent":"1","author":"c","text":"r\ns"}]}`), 0o644)
	arqs := paraTexto("comentarios", dir, time.Now().Add(-time.Minute))
	if len(arqs) != 1 || existe(arq) {
		t.Fatal(arqs)
	}
	b, _ := os.ReadFile(arqs[0])
	if quer := "T\nu\n3 comments\n\na  ·  ♥ 4800000\nx\ny\n\n    c\n    r\n    s\n\nb\nz\n"; string(b) != quer {
		t.Fatalf("%q", b)
	}
	os.WriteFile(arq, []byte(`{"title":"T","comments":[]}`), 0o644)
	if x := paraTexto("comentarios", dir, time.Now().Add(-time.Minute)); len(x) != 0 {
		t.Fatal(x)
	}
}

// A folder with a repeated name gets a (2), or joins the old one when the settings say to replace.
func TestEntregarPasta(t *testing.T) {
	dir := preparar(t)
	de, para := filepath.Join(dir, "de"), filepath.Join(dir, "para")
	por := func(p, txt string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(txt), 0o644)
	}
	por(filepath.Join(para, "Vol. 1 x", "a"), "old")
	por(filepath.Join(de, "Vol. 1 x", "a"), "new")
	if f, e := entregar(de, para); e != "" || len(f) != 1 || filepath.Base(f[0]) != "Vol. 1 x (2)" {
		t.Fatal(f, e)
	}
	CFG.Repetido = "troca"
	por(filepath.Join(de, "Vol. 1 x", "a"), "new")
	if _, e := entregar(de, para); e != "" {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(filepath.Join(para, "Vol. 1 x", "a")); string(b) != "new" {
		t.Fatal(string(b))
	}
}

// A playlist link is a playlist without the word: the refused video doesn't stop the other, and both are remembered.
func TestPlaylistSemPalavra(t *testing.T) {
	out := fingirYtdlp(t)
	u, s := "https://www.youtube.com/playlist?list=PL1", spec(t, "mp3")
	if !baixarUm(s, u, out, true) || s.Mods["playlist"] || len(lerBaixados()) != 1 {
		t.Fatal(s.Mods, lerBaixados())
	}
}

func TestExtrasCapitulos(t *testing.T) {
	preparar(t)
	fingirFerramentas()
	a := novoApp()
	a.urls, a.aba = []string{"https://a.com/x"}, 2
	conta := func(n int) (r int) {
		a.info = &Info{Chapters: make([]json.RawMessage, n)}
		for _, o := range a.opcoes() {
			if o.palavras[0] == "capitulos" {
				r++
			}
		}
		return
	}
	if conta(0) != 0 || conta(3) != 2 {
		t.Fatal(conta(0), conta(3))
	}
}
