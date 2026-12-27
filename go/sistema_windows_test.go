package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEhSetup(t *testing.T) {
	for _, c := range []struct {
		exe  string
		args []string
		quer bool
	}{
		{`C:\d\webd-setup.exe`, nil, true},
		{`C:\d\webd-setup (1).exe`, nil, true}, // a second download
		{`C:\setup\webd.exe`, nil, false},
		{`C:\d\webd.exe`, []string{"setup"}, true},
		{`C:\d\webd.exe`, []string{"setup", "--remove"}, false},
		{`C:\d\webd-setup.exe`, []string{"--version"}, false},
	} {
		if ehSetup(c.exe, c.args) != c.quer {
			t.Error(c)
		}
	}
}

func TestAspaSolta(t *testing.T) {
	for path, quer := range map[string]string{
		`C:\a;C:\nodejs";C:\b`: `C:\nodejs"`,
		`C:\a;"C:\x;y";C:\b`:   "",
		`C:\a;"C:\x y";C:\b;`:  "",
		`C:\a;C:\b`:            "",
	} {
		if r := aspaSolta(path); r != quer {
			t.Errorf("%s: %q", path, r)
		}
	}
}

// webd moved: the old folder leaves the PATH, everything else stays as it was and in order.
func TestArrumarPath(t *testing.T) {
	dir := t.TempDir()
	por := func(nome string, exe bool) string {
		p := filepath.Join(dir, nome)
		os.MkdirAll(p, 0o755)
		if exe {
			os.WriteFile(filepath.Join(p, "webd.exe"), nil, 0o644)
		}
		return p
	}
	eu, outro, outra := por("eu", true), por("outro", true), por("x", false)
	morto1, morto2, alheia := filepath.Join(dir, "a", "webd", "go"), filepath.Join(dir, "b", "webd"), filepath.Join(dir, "nao-existe")
	for _, c := range []struct {
		de   []string
		tira bool
		quer []string
	}{
		{[]string{outra, morto1, alheia, morto2 + `\`}, false, []string{outra, alheia, eu}},
		{[]string{outra, eu + `\`}, false, []string{outra, eu + `\`}},
		{[]string{outro, outra}, false, []string{eu, outro, outra}},
		{[]string{outra, eu, morto1}, true, []string{outra, morto1}},
		{[]string{`%NADA_WEBD%\webd`, outra}, false, []string{`%NADA_WEBD%\webd`, outra, eu}},
		{nil, false, []string{eu}},
	} {
		if r := arrumarPath(c.de, eu, c.tira); !slices.Equal(r, c.quer) {
			t.Errorf("%v\n got %v\nwant %v", c.de, r, c.quer)
		}
	}
}

func TestTrazerAntiga(t *testing.T) {
	dir := t.TempDir()
	velha, nova := filepath.Join(dir, "webd"), filepath.Join(dir, "p", "webd")
	os.MkdirAll(filepath.Join(velha, "bin"), 0o755)
	for _, n := range []string{"webd.exe", "config.json", "bin/x", "meu video.mp4"} {
		os.WriteFile(filepath.Join(velha, n), []byte("a"), 0o644)
	}
	trazerAntiga(velha, nova)
	if !existe(filepath.Join(nova, "config.json")) || !existe(filepath.Join(nova, "bin", "x")) || existe(filepath.Join(velha, "webd.exe")) || !existe(filepath.Join(velha, "meu video.mp4")) {
		t.Fatal("moved wrong")
	}
	os.MkdirAll(filepath.Join(velha, ".git"), 0o755)
	os.WriteFile(filepath.Join(velha, "webd.exe"), nil, 0o644)
	os.RemoveAll(nova)
	if trazerAntiga(velha, nova); !existe(filepath.Join(velha, "webd.exe")) {
		t.Fatal("touched a clone")
	}
}

// Typing webd with the exe gone says why, instead of "not recognized".
func TestAvisoSemExe(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "webd.cmd"), []byte(strings.ReplaceAll(AVISO, "\n", "\r\n")), 0o644)
	c := exec.Command("cmd", "/c", "webd", "a b")
	c.Env = append(os.Environ(), "PATH="+dir)
	out, err := c.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "Windows Defender") {
		t.Fatalf("%v %s", err, out)
	}
	eu, _ := os.Executable()
	if os.Link(eu, filepath.Join(dir, "webd.exe")) != nil {
		t.Skip()
	}
	c = exec.Command("cmd", "/c", "webd.cmd", "-test.run=^$")
	c.Env = append(os.Environ(), "PATH="+dir)
	if out, err := c.CombinedOutput(); err != nil || strings.Contains(string(out), "Defender") {
		t.Fatalf("%v %s", err, out)
	}
}

func TestYtdlpVelho(t *testing.T) {
	preparar(t)
	fingirFerramentas()
	if x := explicar("weird"); x != "weird" {
		t.Fatal(x)
	}
	d := time.Now().Add(-40 * 24 * time.Hour)
	os.Chtimes(achar("yt-dlp"), d, d)
	if x := explicar("weird"); !strings.Contains(x, "webd update") || explicar("") != "" {
		t.Fatal(x)
	}
}
