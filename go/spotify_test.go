package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEscolherFaixa(t *testing.T) {
	ed := faixa{titulo: "Shape of You", artistas: "Ed Sheeran", seg: 233.7}
	for _, c := range []struct {
		nome string
		f    faixa
		cs   []candidato
		quer int // index, -1 for none
	}{
		{"official over a copy", ed, []candidato{{Titulo: "Ed Sheeran - Shape of You (Lyrics)", Canal: "Copy", Duracao: 234}, {Titulo: "Shape of You", Canal: "Ed Sheeran - Topic", Duracao: 235}}, 1},
		{"length", ed, []candidato{{Titulo: "Ed Sheeran - Shape of You", Canal: "Ed Sheeran", Duracao: 263}, {Titulo: "Ed Sheeran - Shape of You", Canal: "x", Duracao: 236}}, 1},
		{"3 s off", ed, []candidato{{Titulo: "Ed Sheeran - Shape of You", Canal: "Ed Sheeran", Duracao: 237}}, -1},
		{"30 s preview", ed, []candidato{{Titulo: "Shape of You", Autor: "Ed Sheeran", Duracao: 30}}, -1},
		{"cover, remix, live", ed, []candidato{{Titulo: "Ed Sheeran - Shape of You (Cover)", Canal: "x", Duracao: 234}, {Titulo: "Ed Sheeran - Shape of You Remix", Canal: "x", Duracao: 234}, {Titulo: "Shape of You (Live)", Canal: "Ed Sheeran", Duracao: 234}}, -1},
		{"another artist", ed, []candidato{{Titulo: "Shape of You", Canal: "Someone", Duracao: 234}}, -1},
		{"no length", ed, []candidato{{Titulo: "Ed Sheeran - Shape of You", Canal: "Ed Sheeran"}}, -1},
		{"rock version", faixa{titulo: "LUZ ROJA - Rock Version - Ultra Slowed", artistas: "bxkq, Aaron Kos", seg: 155},
			[]candidato{{Titulo: "bxkq - LUZ ROJA - Ultra Slowed (Official Audio)", Canal: "bxkq", Duracao: 155}, {Titulo: "LUZ ROJA (Rock Version - Ultra Slowed)", Canal: "bxkq", Duracao: 155}}, 1},
		{"unknown word", faixa{titulo: "AL NACER! - Ultra Slowed", artistas: "Sayfalse, Nulteex", seg: 144},
			[]candidato{{Titulo: "AL NACER! - JUMPSTYLE (Ultra Slowed)", Canal: "Sayfalse", Duracao: 146}, {Titulo: "AL NACER! (Ultra Slowed) · Sayfalse · Nulteex", Canal: "Copy", Duracao: 145}}, 1},
		{"feat, remaster, accents", faixa{titulo: "Águas de Março (feat. Tom) - Remastered 2011", artistas: "Elis Regina", seg: 200},
			[]candidato{{Titulo: "Elis Regina - Aguas de Marco", Canal: "x", Duracao: 200}}, 0},
		{"not latin", faixa{titulo: "夜に駆ける", artistas: "YOASOBI", seg: 261}, []candidato{{Titulo: "YOASOBI「夜に駆ける」 Official Music Video", Canal: "Ayase / YOASOBI", Duracao: 261}}, 0},
		{"only signs", faixa{titulo: "???", artistas: "X", seg: 100}, []candidato{{Titulo: "X", Canal: "X", Duracao: 100}}, -1},
	} {
		got, _ := escolherFaixa(c.f, c.cs)
		if (c.quer < 0) != (got == nil) || (got != nil && got != &c.cs[c.quer]) {
			t.Errorf("%s: %+v", c.nome, got)
		}
	}
}

func TestTempoProvavel(t *testing.T) {
	ed := faixa{titulo: "Shape of You", artistas: "Ed Sheeran"} // from the liked songs file
	clipe := candidato{Titulo: "Ed Sheeran - Shape of You (Official Music Video)", Canal: "Ed Sheeran", Duracao: 263}
	letra := candidato{Titulo: "Ed Sheeran - Shape of You (Lyrics)", Canal: "Copy", Duracao: 234}
	previa := candidato{Titulo: "Shape of You", Autor: "Ed Sheeran", Duracao: 30}
	aoVivo := candidato{Titulo: "Shape of You (Live)", Canal: "Ed Sheeran", Duracao: 250}
	for _, c := range []struct {
		cs   []candidato
		quer float64
	}{
		{[]candidato{clipe, {Titulo: "Shape of You", Canal: "Ed Sheeran - Topic", Duracao: 234}}, 234},
		{[]candidato{clipe, letra, letra}, 234},
		{[]candidato{letra}, 0},
		{[]candidato{previa, previa, aoVivo}, 0},
		{nil, 0},
	} {
		if got := tempoProvavel(ed, c.cs); got != c.quer {
			t.Errorf("%+v: %v", c.cs, got)
		}
	}
	if c, _ := escolherFaixa(ed, []candidato{letra}); c != nil {
		t.Error("no length, no match")
	}
}

const EMBED = `<html><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"state":{"data":{"entity":ENT}}}}}</script></html>`

func TestLerEmbed(t *testing.T) {
	preparar(t)
	ler := func(ent string) (Info, []faixa, error) {
		return lerEmbed([]byte(strings.Replace(EMBED, "ENT", ent, 1)), "https://open.spotify.com/x")
	}
	i, fs, err := ler(`{"type":"track","name":"Song","id":"abc","duration":213560,"artists":[{"name":"A"},{"name":"B"}]}`)
	if err != nil || len(fs) != 1 || i.Title != "A, B - Song" || i.Type != "" || fs[0].seg != 213.56 || fs[0].pasta != "" {
		t.Fatal(i, fs, err)
	}
	i, fs, err = ler(`{"type":"playlist","name":"..\\..\\My: list","subtitle":"me","trackList":[
		{"uri":"spotify:track:1","title":"One","subtitle":"A,\u00a0B","duration":1000},
		{"uri":"spotify:episode:2","title":"Talk","duration":1000},
		{"uri":"spotify:track:3","title":"Three","subtitle":"C","duration":2000}]}`)
	if err != nil || len(fs) != 2 || fs[1].nome() != "03 - C - Three" || fs[0].artistas != "A, B" || i.Duration != 3 {
		t.Fatal(i, fs, err)
	}
	if p := fs[0].pasta; strings.ContainsAny(p, `\/:`) || strings.HasPrefix(p, ".") {
		t.Fatal("folder must stay inside the download folder", p)
	}
	for _, x := range []string{`null`, `{"type":"playlist","name":"x","trackList":[]}`} {
		if _, _, err := ler(x); err == nil {
			t.Fatal("private or empty", x)
		}
	}
	if _, _, err := lerEmbed([]byte("<html>"), ""); err == nil {
		t.Fatal("changed page")
	}
	for _, x := range []string{"..", ".", "", "CON", "nul.txt", "a/b\\c"} {
		if n := nomeArq(x); n == "" || n == "." || n == ".." || strings.EqualFold(n, x) {
			t.Fatal("bad name", x, n)
		}
	}
	for l, quer := range map[string]bool{"https://open.spotify.com/intl-pt/track/4cOdK2wGLETKBW3PvgPWqT?si=1": true, "open.spotify.com/user/x/playlist/37i9dQZF1DXcBWIGoYBM5M": true,
		"https://open.spotify.com/episode/512ojhOuo1ktJprKbVcKyQ": false} {
		if !ehSpotify(l) || (reSpotID.FindString(l) != "") != quer {
			t.Fatal(l)
		}
	}
	if ehSpotify("https://a.com/?u=https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT") {
		t.Fatal("another site")
	}
}

func TestTelaSpotify(t *testing.T) {
	dir := preparar(t)
	fingirFerramentas()
	CFG.Pasta = dir
	CFG.Spotify = false
	a := novoApp()
	a.texto = "https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT"
	if a.enviar(); a.fase != "input" || a.aviso != t2("sp_off") {
		t.Fatal("turned off", a.fase, a.aviso)
	}
	CFG.Spotify = true
	a.texto += " https://x.com/1"
	if a.enviar(); a.fase != "input" || a.aviso != tx("so_spotify") {
		t.Fatal("mixed links", a.fase, a.aviso)
	}
	a.texto = "https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT mp4"
	if a.enviar(); a.fase != "input" || a.aviso != t2("sp_audio") {
		t.Fatal("only audio", a.fase, a.aviso)
	}

	a.vagas = nil // downloads wait forever: no network
	link := "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M"
	fs := []faixa{{titulo: "One", artistas: "A", seg: 60, n: 1, de: link, url: "u1", pasta: "L"}, {titulo: "Two", artistas: "B", seg: 60, n: 2, de: link, url: "u2", pasta: "L"},
		{titulo: "Two", artistas: "B", seg: 60, n: 3, de: link, url: "u2", pasta: "L"}}
	a.urls, a.fase = []string{link}, "probe"
	a.escolher(Info{Title: "L", Type: "playlist", PlaylistCount: 150, Duration: 180, faixas: fs})
	tela := ""
	for _, l := range a.quadro(100, 40) {
		tela += plano(l) + "\n"
	}
	if a.aba != 1 || !slices.Equal(a.abas(), []int{1}) || !strings.Contains(tela, "3/150") || a.podeNome() {
		t.Fatal("picker", a.aba, tela)
	}
	a.abriuT = time.Time{}
	a.tecla("\r")
	if a.fase != "baixando" || len(a.tarefas) != 2 || a.tarefas[1].faixa.titulo != "Two" || a.tarefas[0].spec.Mods["playlist"] {
		t.Fatal("one download per song, repeated ones once", a.fase, len(a.tarefas))
	}
	a.tarefas[0].terminou, a.tarefas[0].res = true, resultado{ok: true, arquivos: []string{dir}}
	a.tarefas[1].terminou, a.tarefas[1].res = true, resultado{erro: "not found"}
	a.concluir()
	if a.fase != "pronto" || !strings.Contains(a.res.erro, "02 - B - Two") || !a.faltaram() {
		t.Fatal("must say which song is missing", a.fase, a.res)
	}
	a.quadro(100, 40)
	a.tecla("t")
	if a.fase != "baixando" || len(a.tarefas) != 1 || a.tarefas[0].url != "u2" {
		t.Fatal("retry only the missing one", a.fase, len(a.tarefas))
	}
	a.tarefas[0].terminou, a.tarefas[0].res = true, resultado{erro: "not found"}
	a.concluir()
	if a.fase != "erro" || !a.refaz || a.urls[0] != link {
		t.Fatal("all failed", a.fase, a.urls)
	}
	if a.tecla("\r"); a.fase != "baixando" || len(a.tarefas) != 1 {
		t.Fatal("try again", a.fase)
	}

	// a song already in the list's folder isn't searched nor downloaded again
	os.MkdirAll(filepath.Join(dir, "L"), 0o755)
	os.WriteFile(filepath.Join(dir, "L", "01 - A - One.mp3"), nil, 0o644)
	s, _ := montar([]string{"mp3"}, "")
	if r := baixarFaixa(fs[0], s, dir, true, nil, nil); !r.ok {
		t.Fatal(r)
	}
	s.Ext = "alac"
	os.WriteFile(filepath.Join(dir, "L", s.Nome+"01 - A - One.m4a"), nil, 0o644)
	if r := baixarFaixa(fs[0], s, dir, true, nil, nil); !r.ok || filepath.Ext(r.arquivos[0]) != ".m4a" {
		t.Fatal("alac is saved as m4a", r)
	}
	// the same song in two lists goes to both folders
	a.tarefas = nil
	outra := fs[0]
	outra.pasta = "M"
	a.info = &Info{faixas: []faixa{fs[0], outra}}
	if a.baixar(s, "alac"); len(a.tarefas) != 2 || a.tarefas[0].spec.Temp == a.tarefas[1].spec.Temp {
		t.Fatal("two lists", len(a.tarefas))
	}
	c := strings.Join(func() []string {
		s.Tags = [][2]string{{"title", `a\b: %(x)s`}, {"album", ""}}
		c, _ := cmdYtdlp(s, "u", dir, "", true)
		return c
	}(), "\n")
	if !strings.Contains(c, "title:%(meta_title)s\n--replace-in-metadata\nmeta_title\n") || !strings.Contains(c, `a\\b: %(x)s`) || strings.Contains(c, "meta_album") {
		t.Fatal(c)
	}
}

func t2(k string) string { return t(k) }
