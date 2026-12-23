package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// A live has no end to wait for: when it is stopped, or drops, what was recorded is kept.

// vivos: the yt-dlp processes recording a live, until their file is safe. Guarded by travaFilhos.
var vivos = map[*os.Process]bool{}

func marcarVivo(p *os.Process, grava bool) {
	travaFilhos.Lock()
	defer travaFilhos.Unlock()
	if delete(vivos, p); grava {
		vivos[p] = true
	}
}

// pararVivos ends the recordings; false when there are none.
func pararVivos() bool {
	travaFilhos.Lock()
	defer travaFilhos.Unlock()
	for p := range vivos {
		matarArvore(p)
	}
	return len(vivos) > 0
}

func gravando() int {
	travaFilhos.Lock()
	defer travaFilhos.Unlock()
	return len(vivos)
}

// esperarVivos waits for the stopped recordings to reach their folder.
func esperarVivos(max time.Duration) {
	for fim := time.Now().Add(max); gravando() > 0 && time.Now().Before(fim); {
		time.Sleep(50 * time.Millisecond)
	}
}

// reTempo: the progress ffmpeg writes when it is the one downloading (lives and sections).
var reTempo = regexp.MustCompile(`size=\s*(\d+)Ki?B time=(\d+):(\d+):(\d+)`)

type tempo struct{ seg, bytes float64 }

func lerTempo(linha string) (tempo, bool) {
	m := reTempo.FindStringSubmatch(linha)
	if m == nil {
		return tempo{}, false
	}
	return tempo{num(m[2])*3600 + num(m[3])*60 + num(m[4]), num(m[1]) * 1024}, true
}

func (x tempo) String() string { return hmsTela(x.seg) + " · " + tam(x.bytes) }

// linhasCR: like bufio.ScanLines, but ffmpeg redraws its progress with \r and never sends a \n.
func linhasCR(b []byte, fim bool) (int, []byte, error) {
	if i := bytes.IndexAny(b, "\r\n"); i >= 0 {
		return i + 1, b[:i], nil
	}
	if fim && len(b) > 0 {
		return len(b), b, nil
	}
	return 0, nil, nil
}

var reFaixa = regexp.MustCompile(`\.f[\w-]+$`)

// salvarLive turns the half-written files of a stopped live into finished ones in pasta. They are
// MPEG-TS, readable wherever they were cut.
func salvarLive(s Spec, pasta string, cb evento) (feitos []string) {
	time.Sleep(300 * time.Millisecond) // the close signal reaches webd and its children together
	grupos := map[string][]string{}    // picture and sound may come apart: title.f1.mp4, title.f2.m4a
	itens, _ := os.ReadDir(s.Temp)
	for _, it := range itens {
		nome, ok := strings.CutSuffix(it.Name(), ".part")
		if i, err := it.Info(); !ok || err != nil || i.Size() == 0 {
			continue
		}
		nome = reFaixa.ReplaceAllString(strings.TrimSuffix(nome, filepath.Ext(nome)), "")
		grupos[nome] = append(grupos[nome], filepath.Join(s.Temp, it.Name()))
	}
	for nome, partes := range grupos {
		dst := filepath.Join(pasta, nome)
		var entra, mapa []string
		for i, p := range partes {
			n := string(rune('0' + i))
			entra = append(entra, "-i", p)
			if s.Tipo != "audio" {
				mapa = append(mapa, "-map", n+":v?")
			}
			mapa = append(mapa, "-map", n+":a?")
		}
		pronto := false
		for _, x := range tentativasLive(s) {
			if fechando.Load() { // no time for it
				break
			}
			sai := dst + "." + x[0]
			args := slices.Concat([]string{"-y", "-v", "error"}, entra, mapa, x[1:], []string{sai})
			if rodarFilho(comando(achar("ffmpeg"), args...), cb) == nil {
				feitos, pronto = append(feitos, sai), true
				break
			}
			os.Remove(sai)
		}
		for i, p := range partes { // as it was recorded: players open it
			if ts := dst + strings.Repeat("+", i) + ".ts"; !pronto && mover(p, ts) == nil {
				feitos = append(feitos, ts)
			}
		}
	}
	return
}

// tentativasLive: extension and ffmpeg options, best first; the last always takes what a live has.
func tentativasLive(s Spec) [][]string {
	if s.Tipo == "audio" {
		original := []string{"mka", "-c", "copy"}
		if tem(AUD_FF, s.Ext) { // the usual conversion comes next
			return [][]string{original}
		}
		if s.Ext == "" {
			return [][]string{{"m4a", "-c", "copy"}, original}
		}
		ext, extra := s.Ext, []string{}
		switch s.Ext {
		case "alac":
			ext, extra = "m4a", []string{"-c:a", "alac"}
		case "vorbis", "ogg":
			ext, extra = "ogg", []string{"-c:a", "libvorbis"}
		case "opus":
			extra = []string{"-c:a", "libopus"}
		}
		if s.Abr != "" {
			extra = append(extra, "-b:a", s.Abr)
		}
		return [][]string{append([]string{ext}, extra...), original}
	}
	original := []string{"mkv", "-c", "copy"}
	if tem(VID_FF, s.Ext) || s.Ext == "" || s.Ext == "mkv" {
		return [][]string{original}
	}
	return [][]string{{s.Ext, "-c", "copy"}, original}
}
