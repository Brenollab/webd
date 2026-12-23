package main

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const BIBLIOTECA = `{"tracks":[{"artist":"A","album":"Al","track":"One","uri":"spotify:track:id1"},
	{"artist":"Me","album":"","track":"Mine","uri":"spotify:local:x"},
	{"artist":"B","album":"Bl","track":"Two: x","uri":"spotify:track:id2"}],"albums":[]}`

func escreverZip(t *testing.T, arq, nome, texto string) {
	f, _ := os.Create(arq)
	z := zip.NewWriter(f)
	w, _ := z.Create(nome)
	w.Write([]byte(texto))
	if z.Close() != nil || f.Close() != nil {
		t.Fatal(arq)
	}
}

func TestLerCurtidas(t *testing.T) {
	dir := preparar(t)
	arq := func(n string) string { return filepath.Join(dir, n) }
	os.WriteFile(arq("YourLibrary.json"), []byte(BIBLIOTECA), 0o644)
	escreverZip(t, arq("d.ZIP"), "Spotify Account Data/YourLibrary.json", BIBLIOTECA)
	for _, n := range []string{"YourLibrary.json", "d.ZIP"} {
		CFG.ArquivoCurtidas = arq(n)
		info, fs, err := lerSpotify(CURTIDAS)
		if err != nil || len(fs) != 2 || info.PlaylistCount != 2 || fs[1].nome() != "B - Two: x" || fs[0].album != "Al" ||
			fs[0].pasta != "Liked Songs" || fs[1].url != "https://open.spotify.com/track/id2" {
			t.Fatal(n, info, fs, err)
		}
	}
	os.WriteFile(arq("other.json"), []byte(`{"a":1}`), 0o644)
	os.WriteFile(arq("bad.zip"), []byte("PK"), 0o644)
	os.WriteFile(arq("none.json"), []byte(`{"tracks":[]}`), 0o644)
	escreverZip(t, arq("history.zip"), "StreamingHistory.json", "[]")
	for n, quer := range map[string]string{"other.json": "sp_arquivo", "bad.zip": "sp_arquivo", "history.zip": "sp_arquivo", ".": "sp_arquivo", "none.json": "sp_sem"} {
		if _, _, err := lerCurtidas(arq(n)); err == nil || err.Error() != t2(quer) {
			t.Error(n, err)
		}
	}
	for _, n := range []string{"", arq("gone.zip")} {
		if _, _, err := lerCurtidas(n); !errors.Is(err, errSemArquivo{}) {
			t.Error(n, err)
		}
	}
}

func TestTelaCurtidas(t *testing.T) {
	dir := preparar(t)
	fingirFerramentas()
	CFG.Spotify, CFG.Pasta, CFG.CurtidasConta = true, dir, false
	a := novoApp()
	a.tecla("\x13")
	if a.fase != "curtidas" || a.texto != "" {
		t.Fatal(a.fase, a.texto)
	}
	for i := range 6 { // each language: file, form and signed in
		CFG.Lingua = []string{"pt", "en"}[i/3]
		a.trocarCurtidas(i%3 > 0)
		a.conectado = i%3 == 2
		for _, d := range [][2]int{{40, 24}, {80, 24}, {120, 30}} {
			tela := ""
			for _, l := range a.quadro(d[0], d[1]) {
				if larg(plano(l)) > max(d[0], 60) {
					t.Errorf("%v: %q", d, plano(l))
				}
				tela += plano(l) + "\n"
			}
			if d[0] == 80 {
				t.Log(tela)
				if strings.Count(tela, "\n") > 27 || !strings.Contains(tela, "Premium") {
					t.Error("too tall for a small terminal")
				}
			}
		}
	}
	a.trocarCurtidas(false)
	arq := filepath.Join(dir, "my_spotify_data.zip")
	a.abriuT = time.Time{}
	a.tecla("colar:" + filepath.Join(dir, "nothing.zip"))
	if a.tecla("\r"); a.fase != "curtidas" || a.aviso != t2("sp_arquivo") || CFG.ArquivoCurtidas != "" {
		t.Fatal(a.fase, a.aviso)
	}
	escreverZip(t, arq, "x/YourLibrary.json", BIBLIOTECA)
	if a.abrirCurtidas(CURTIDAS); a.texto != arq {
		t.Fatal("the zip in the download folder is offered", a.texto)
	}
	a.tecla(`colar:"` + arq + `"`) // dragged into the window
	if a.tecla("\r"); a.fase != "curtidas" {
		t.Fatal("the Enter that got here")
	}
	a.abriuT = time.Time{}
	a.mu.Lock()
	a.tecla("\r")
	a.mu.Unlock()
	for range 200 {
		a.mu.Lock()
		pronto := a.fase == "escolha"
		a.mu.Unlock()
		if pronto {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if a.mu.Lock(); a.fase != "escolha" || len(a.info.faixas) != 2 || a.aba != 1 || CFG.ArquivoCurtidas != arq {
		t.Fatal(a.fase, a.aviso, a.erro, CFG.ArquivoCurtidas)
	}
	a.mu.Unlock()
}
