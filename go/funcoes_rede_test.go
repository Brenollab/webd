//go:build rede

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each function that doesn't just save a video, on real sites.
// go test -tags rede -run TestFuncoesReal -v
func TestFuncoesReal(t *testing.T) {
	dir := t.TempDir()
	bin, _ := filepath.Abs("bin")
	definirRaiz(dir)
	BIN = bin
	CFG = padrao()
	const ted = "https://www.ted.com/talks/tim_urban_inside_the_mind_of_a_master_procrastinator"
	for _, c := range []struct{ nome, link, pal, arq, tem string }{
		{"desc", VID, "desc", "*.txt", "Intro"},
		{"comments", VID, "comments", "*.comments.txt", "♥"},
		{"chapters", VID, "mp3 chapters", "*/01 - *.mp3", ""},
		{"no-chapters", "https://www.youtube.com/watch?v=YE7VzlLtp-4", "mp3 64k chapters", "*.mp3", ""},
		{"auto-srt", "https://www.youtube.com/watch?v=arj7oStGLkU", "srt", "*.en.srt", "-->"},
		{"tr-ted", ted, "tr txt", "*/*.en.txt", "[00:00:"},
		{"tr-youtube", VID, "tr txt", "*/*.txt", "[00:00:"},
		{"empty-gallery", "https://commons.wikimedia.org/wiki/Category:Nonexistent_zzqq_webd", "gallery", "", ""},
	} {
		t.Run(c.nome, func(t *testing.T) {
			t.Parallel()
			s, _ := montar(strings.Fields(c.pal), "")
			out := filepath.Join(dir, c.nome)
			if s.Tipo != "galeria" {
				s.Temp = pastaTemp(c.link, c.nome)
			}
			r := executar(s, c.link, out, true, nil, "", nil)
			if c.arq == "" {
				if r.ok || r.erro == "" {
					t.Fatal("nothing came and it says it did", r)
				}
				return
			}
			m, _ := filepath.Glob(filepath.Join(out, c.arq))
			if !r.ok || len(m) == 0 {
				todos, _ := filepath.Glob(filepath.Join(out, "*"))
				t.Fatal(r.ok, r.erro, todos)
			}
			b, _ := os.ReadFile(m[0])
			if !strings.Contains(string(b), c.tem) {
				t.Fatalf("%.300s", b)
			}
			t.Log(r.nota, m)
			if c.nome == "chapters" {
				p, _ := comando(achar("ffprobe"), "-v", "error", "-show_entries", "format_tags=title,track,artist", "-of", "csv", m[0]).CombinedOutput()
				t.Logf("%s", p)
			} else if c.tem != "" {
				t.Logf("%.400s", b)
			}
		})
	}
}

// The path the tools report must exist: Windows' own code page would lose these letters.
func TestNomeReal(t *testing.T) {
	dir := t.TempDir()
	bin, _ := filepath.Abs("bin")
	definirRaiz(dir)
	BIN = bin
	CFG = padrao()
	const nome = "Canção ？日本 ♥"
	s, _ := montar([]string{"mp3", "64k"}, "")
	s.Nome = nome
	r := executar(s, VID, filepath.Join(dir, "yt"), true, nil, "", nil)
	if !r.ok || len(r.arquivos) != 1 || !existe(r.arquivos[0]) || !strings.Contains(r.arquivos[0], nome) {
		t.Errorf("%v %q %q", r.ok, r.arquivos, r.erro)
	}
	s, _ = montar([]string{"gallery"}, "")
	s.Fotos, s.Nome = []string{"https://upload.wikimedia.org/wikipedia/commons/a/a9/Example.jpg"}, nome
	r = rodarGaleria(s, VID, dir, true, func(string, any) {})
	if !r.ok || len(r.arquivos) != 1 || !existe(r.arquivos[0]) {
		t.Errorf("%v %q %q", r.ok, r.arquivos, r.erro)
	}
}
