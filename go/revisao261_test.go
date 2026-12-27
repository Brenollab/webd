package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// bugs found in the 2.6.1 review

func TestTranscricaoPastaComColchetes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "music [2024]")
	os.MkdirAll(filepath.Join(dir, "v"), 0o755)
	os.WriteFile(filepath.Join(dir, "v", "v.webd-tr.en.json3"), []byte(`{"events":[{"tStartMs":1000,"segs":[{"utf8":"hi"}]}]}`), 0o644)
	if n := converterTranscricoes("txt", dir, time.Now().Add(-time.Minute)); len(n) != 1 || !existe(filepath.Join(dir, "v", "v.en.txt")) {
		t.Fatal(n)
	}
}

func TestConfigQuebradaGuardaCopia(t *testing.T) {
	preparar(t)
	ruim := `{"lingua": "pt" "pasta": "x"}`
	os.WriteFile(CONFIG, []byte(ruim), 0o644)
	carregarConfig()
	if b, _ := os.ReadFile(CONFIG + ".bak"); string(b) != ruim {
		t.Fatalf("%q", b)
	}
	os.WriteFile(CONFIG, []byte("\ufeff{\"lingua\": \"pt\"}"), 0o644)
	if carregarConfig(); CFG.Lingua != "pt" {
		t.Fatal("a file saved with a BOM lost the settings")
	}
}

func TestRecarregar(t *testing.T) {
	preparar(t)
	salvarConfig()
	a := novoApp()
	b, _ := os.ReadFile(CONFIG)
	os.WriteFile(CONFIG, []byte(strings.NewReplacer(`"downloads_juntos": 3`, `"downloads_juntos": 6`, `"kbps_padrao": 0`, `"kbps_padrao": 320`).Replace(string(b))), 0o644)
	if a.recarregar(); cap(a.vagas) != 6 || a.kbps != 320 {
		t.Fatal(cap(a.vagas), a.kbps)
	}
}

func TestPastaDigitada(t *testing.T) {
	preparar(t)
	if p := expandir("/data/$x_nope/a"); p != "/data/$x_nope/a" {
		t.Fatal(p)
	}
	a := novoApp()
	a.fase, a.texto = "pasta", CFG.Pasta
	nova := filepath.Join(t.TempDir(), "two  spaces")
	if a.tecla("colar:" + nova + "\r\n"); a.texto != nova {
		t.Fatal(a.texto)
	}
}

func TestCortaEsqLarga(t *testing.T) {
	if s := cortaEsq(strings.Repeat("日本", 60), 40); larg(s) > 40 {
		t.Fatal(larg(s))
	}
}

func TestNomesCompridos(t *testing.T) {
	preparar(t)
	for _, p := range []string{"mp4", "tr", "mp4 playlist"} {
		s, _ := montar(strings.Fields(p), "")
		cmd, _ := cmdYtdlp(s, "https://a.com/1", "/d", "", true)
		if c := strings.Join(cmd, " "); strings.Contains(c, "%(title)s.%(ext)s") {
			t.Fatal("a title with no limit", c)
		}
	}
	if n := nomeArq(strings.Repeat("日", 100)); !WIN && len(n) > 180 {
		t.Fatal(len(n))
	}
}

func TestLegendaSoDentro(t *testing.T) {
	preparar(t)
	if c, _ := cmdYtdlp(spec(t, "mp4 +legenda"), "https://a.com/1", "/d", "", true); depois(c, "--compat-options") != "no-keep-subs" {
		t.Fatal("caption files left next to the video", c)
	}
}

func TestLimparSondas(t *testing.T) {
	preparar(t)
	os.MkdirAll(CACHE, 0o755)
	velha, nova := filepath.Join(CACHE, "webd-1.json"), filepath.Join(CACHE, "webd-2.json")
	for _, p := range []string{velha, nova} {
		os.WriteFile(p, []byte("{}"), 0o644)
	}
	antes := time.Now().Add(-48 * time.Hour)
	os.Chtimes(velha, antes, antes)
	if limparVelhos(); existe(velha) || !existe(nova) {
		t.Fatal("probes")
	}
}

func TestBaixarArquivoIgual(t *testing.T) {
	s := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer s.Close()
	dst := filepath.Join(t.TempDir(), "x")
	if err := baixarUmaVez(s.URL+"/tela.go", dst, ""); err != nil {
		t.Fatal(err)
	}
	a, _ := os.ReadFile("tela.go")
	if b, _ := os.ReadFile(dst); string(a) != string(b) {
		t.Fatal("different")
	}
}
