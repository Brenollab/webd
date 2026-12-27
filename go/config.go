package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const VERSAO = "2.10"

// Everything webd keeps lives next to webd.exe: tools, settings, history, log and caches.
var ROOT, BIN, CONFIG, HIST, CACHE, LOG, CONTA, BAIXADOS string

func definirRaiz(r string) {
	ROOT = r
	BIN = filepath.Join(r, "bin")
	CONFIG = filepath.Join(r, "config.json")
	HIST = filepath.Join(r, "historico.json")
	CACHE = filepath.Join(r, "cache")
	LOG = filepath.Join(r, "webd.log")
	CONTA = filepath.Join(r, "spotify.login")
	BAIXADOS = filepath.Join(r, "baixados.json")
}

// Config is config.json: editable by hand, and from the settings screen (^p).
type Config struct {
	Pasta               string `json:"pasta"`
	Lingua              string `json:"lingua"`
	VideoPadrao         string `json:"video_padrao"`
	AudioCapaETags      bool   `json:"audio_capa_e_tags"`
	VideoCapitulosETags bool   `json:"video_capitulos_e_tags"`
	ModoRapido          bool   `json:"modo_rapido"`
	PartesParalelas     int    `json:"partes_paralelas"`
	NavegadorCookies    string `json:"navegador_cookies"`
	ArquivoCookies      string `json:"arquivo_cookies"`
	TirarPatrocinio     bool   `json:"tirar_patrocinio"`
	LegendaEmbutida     bool   `json:"legenda_embutida"`
	GuardarHistorico    bool   `json:"guardar_historico"`
	DuploClique         bool   `json:"duplo_clique"`
	Repetido            string `json:"arquivo_repetido"`
	BaixarDireto        bool   `json:"baixar_direto"`
	AbaInicial          string `json:"aba_do_link"`
	AvisarFim           bool   `json:"som_ao_terminar"`
	AbrirFim            bool   `json:"abrir_pasta_ao_terminar"`
	AvisarVersao        bool   `json:"avisar_versao_nova"`
	QualidadePadrao     int    `json:"qualidade_padrao"`
	LegendaIdioma       string `json:"idioma_legenda"`
	AudioPadrao         string `json:"audio_padrao"`
	KbpsPadrao          int    `json:"kbps_padrao"`
	Juntos              int    `json:"downloads_juntos"`
	LimiteVelocidade    int    `json:"limite_mb_por_segundo"`
	Spotify             bool   `json:"spotify"`
	ArquivoCurtidas     string `json:"arquivo_curtidas"`
	CurtidasConta       bool   `json:"curtidas_pela_conta"`
}

func padrao() Config {
	casa, _ := os.UserHomeDir()
	return Config{Pasta: pastaDownloads(casa), Lingua: "en", VideoPadrao: "mp4",
		AudioCapaETags: true, VideoCapitulosETags: true, ModoRapido: true, PartesParalelas: 4,
		GuardarHistorico: true, DuploClique: true, Spotify: true, AvisarVersao: true, Repetido: "copia", AbaInicial: "auto",
		LegendaIdioma: "pt,en", AudioPadrao: "mp3", Juntos: 3}
}

var CFG = Config{Lingua: "en"} // filled by carregarConfig()

// valid choices for the settings that are not free text or on/off
var OPCOES = map[string][]any{
	"lingua":                {"en", "pt"},
	"video_padrao":          paraAny(append(slices.Clone(VID_YT), VID_FF_ORDEM...)),
	"partes_paralelas":      {1, 2, 4, 8, 16},
	"navegador_cookies":     paraAny(append([]string{""}, NAVS...)),
	"arquivo_repetido":      {"copia", "troca"},
	"aba_do_link":           {"auto", "video", "audio"},
	"qualidade_padrao":      {0, 2160, 1440, 1080, 720, 480, 360}, // 0: the best
	"idioma_legenda":        {"pt,en", "pt", "en", "es", "fr", "de", "it", "ja", "ko", "all"},
	"audio_padrao":          paraAny(append(slices.Clone(AUDIOS), "audio")),
	"kbps_padrao":           paraAny(KBPS),
	"downloads_juntos":      {1, 2, 3, 4, 5, 6},
	"limite_mb_por_segundo": {0, 1, 2, 5, 10, 20, 50}, // 0: no limit
}

func paraAny[T any](xs []T) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

// campo returns the struct field behind a config.json key.
func campo(c *Config, chave string) reflect.Value {
	v := reflect.ValueOf(c).Elem()
	for i := range v.NumField() {
		if strings.Split(v.Type().Field(i).Tag.Get("json"), ",")[0] == chave {
			return v.Field(i)
		}
	}
	return reflect.Value{}
}

func chaves() []string {
	tp := reflect.TypeOf(Config{})
	out := make([]string, tp.NumField())
	for i := range out {
		out[i] = tp.Field(i).Tag.Get("json")
	}
	return out
}

// carregarConfig reads config.json over the factory values. A missing key or a hand edit that
// makes no sense (wrong type, unknown option) goes back to the factory value; the file is
// rewritten whenever it was not already complete and valid.
func carregarConfig() {
	novo, mexeu := padrao(), false
	bruto := map[string]json.RawMessage{}
	dados, err := os.ReadFile(CONFIG)
	dados = bytes.TrimPrefix(dados, []byte("\ufeff")) // some editors add it
	if err != nil || json.Unmarshal(dados, &bruto) != nil {
		if mexeu = true; len(dados) > 0 { // a typo while editing by hand must not lose every setting
			_ = os.WriteFile(CONFIG+".bak", dados, 0o644)
		}
	}
	if h, ok := bruto["historico"]; ok { // 1.14 kept the history inside config.json
		if _, err := os.Stat(HIST); err != nil {
			_ = os.WriteFile(HIST, h, 0o644)
		}
		mexeu = true
	}
	for _, k := range chaves() {
		raw, ok := bruto[k]
		f := campo(&novo, k)
		tmp := reflect.New(f.Type())
		if !ok || json.Unmarshal(raw, tmp.Interface()) != nil || (k == "pasta" && pastaProibida(tmp.Elem().String())) {
			mexeu = true
			continue
		}
		if ops, tem := OPCOES[k]; tem && !slices.Contains(ops, tmp.Elem().Interface()) {
			mexeu = true
			continue
		}
		f.Set(tmp.Elem())
	}
	if len(bruto) != len(chaves()) {
		mexeu = true
	}
	CFG = novo
	if mexeu {
		salvarConfig()
	}
}

func salvarConfig() {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if enc.Encode(CFG) == nil {
		_ = os.MkdirAll(ROOT, 0o755)
		if os.WriteFile(CONFIG+".tmp", b.Bytes(), 0o644) == nil { // swapped in at once: a crash halfway loses nothing
			_ = os.Rename(CONFIG+".tmp", CONFIG)
		}
	}
}

func lerHistorico() []string {
	var h []any
	dados, err := os.ReadFile(HIST)
	if err != nil || json.Unmarshal(dados, &h) != nil {
		return nil
	}
	var out []string
	for _, u := range h {
		if s, ok := u.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func guardarHistorico(url string) {
	if !CFG.GuardarHistorico {
		return
	}
	h := []string{url}
	for _, u := range lerHistorico() {
		if u != url && len(h) < 50 {
			h = append(h, u)
		}
	}
	if b, err := json.MarshalIndent(h, "", "  "); err == nil {
		_ = os.WriteFile(HIST, b, 0o644)
	}
}

// Unfinished or failed links go to webd.log on exit.

type erroLink struct{ url, msg string }

var (
	travaLog sync.Mutex
	fila     []string
	erros    []erroLink
)

// marcar: estado is fila (queued), ok, erro (failed) or tirar (canceled on purpose).
func marcar(url, estado, erro string) {
	travaLog.Lock()
	defer travaLog.Unlock()
	if estado == "fila" {
		fila = append(fila, url)
		return
	}
	if i := slices.Index(fila, url); i >= 0 {
		fila = slices.Delete(fila, i, i+1)
	}
	erros = slices.DeleteFunc(erros, func(e erroLink) bool { return e.url == url })
	if estado == "erro" {
		if erro == "" {
			erro = t("falhou")
		}
		erros = append(erros, erroLink{url, erro})
	}
}

// fechando: the window is closing or Ctrl+C was pressed; children die with no error message.
var fechando atomic.Bool

// marcarFim records how a download ended. One killed by the closing window stays queued, so
// webd.log lists it as unfinished instead of failed.
func marcarFim(url string, r resultado) {
	if !r.ok && r.erro == "" {
		time.Sleep(300 * time.Millisecond) // the close signal reaches webd and its children together
	}
	switch {
	case fechando.Load():
	case r.ok && r.erro == "":
		marcar(url, "ok", "")
	default:
		marcar(url, "erro", r.erro)
	}
}

// salvarLog appends this run's unfinished and failed links to webd.log; returns its path or "".
func salvarLog(motivo string) string {
	travaLog.Lock()
	var f []string
	for _, u := range fila { // a link queued twice is listed once
		if !slices.Contains(f, u) {
			f = append(f, u)
		}
	}
	e := erros
	fila, erros = nil, nil
	travaLog.Unlock()
	if len(f) == 0 && len(e) == 0 {
		return ""
	}
	linhas := []string{"== " + time.Now().Format("2006-01-02 15:04") + "  ·  " + motivo}
	if len(f) > 0 {
		linhas = append(linhas, t("log_faltam"))
		for _, u := range f {
			linhas = append(linhas, "  "+u)
		}
	}
	if len(e) > 0 {
		linhas = append(linhas, t("log_erros"))
		for _, x := range e {
			linhas = append(linhas, "  "+x.url+"  ("+x.msg+")")
		}
	}
	arq, err := os.OpenFile(LOG, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return ""
	}
	defer arq.Close()
	if _, err := arq.WriteString(strings.Join(linhas, "\n") + "\n\n"); err != nil {
		return ""
	}
	return LOG
}
