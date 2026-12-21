//go:build rede

// Scripted run of the full-screen UI with real downloads: fake keys in, frames out as text.
// go test -tags rede -run TestTelaReal -v   (needs internet, ~30 s)
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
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
		{fase("escolha"), []string{"right", "down", "down"}, "4-escolha-audio-ogg"},
		{fase("escolha"), []string{"\r"}, ""},
		{fase("baixando"), nil, "5-baixando"},
		{fase("pronto"), nil, "6-pronto"},
		{fase("pronto"), []string{"\r"}, ""},
		{fase("input"), letras(VID + " wma\r"), ""}, // link + format words skip the picker
		{fase("pronto"), nil, "7-pronto-wma"},
		{fase("pronto"), []string{"\x1b"}, ""},
		{fase("input"), []string{"colar:" + GAL}, ""}, // bracketed paste; gallery from the extras tab
		{fase("escolha"), com([]string{"right", "right"}, strings.Split(strings.Repeat("down ", 10), " ")[:10]), "7b-extras-galeria"},
		{fase("escolha"), []string{"\r"}, ""},
		{fase("pronto"), nil, "7c-pronto-galeria"},
		{fase("pronto"), []string{"\x1b"}, ""},
		{fase("input"), letras(VID), ""},
		{fase("probe"), []string{"\x1b"}, "8-cancelou"},
		{fase("input"), com([]string{"\x1b"}, letras("https://example.com/nada/aqui\r")), ""},
		{fase("erro"), nil, "9-erro"},
		{fase("erro"), []string{"\x1b"}, ""},
		{fase("input"), []string{"\x10"}, "10-ajustes"},
		{fase("ajustes"), []string{"down", "down", "right"}, "10b-ajustes-mkv"}, // default video → mkv
		{fase("ajustes"), []string{"left", "up", "up", "\r"}, "10c-pasta"},
		{fase("pasta"), []string{"\x1b"}, ""},
		{fase("ajustes"), []string{"\x1b", "\x0c"}, "11-portugues"},
		{fase("input"), com([]string{"\x0c"}, letras(GRANDE+" 4k mkv\r")), ""},
		{fase("baixando"), []string{"\x1b"}, "12-esc-cancelou"}, // esc: on purpose, not logged
		{fase("input"), com([]string{"\x1b"}, letras(GRANDE+" 4k mkv\r")), ""},
		{fase("baixando"), nil, ""},
		{func(a *App) bool { d := a.prog.dados; return d != nil && d.total > 0 && d.feito > d.total/5 }, nil, "13-baixando"},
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
