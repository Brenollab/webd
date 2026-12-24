// Full-screen UI for `webd` with no arguments: paste a link, pick, done.
// Layout and flow inspired by yoinks (MIT, Pablo Stanley); the download engine is webd's.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

var TXT_TELA = map[string]map[string]string{
	"pt": {
		"tagline": "cole. escolha. pronto.",
		"cole":    "Cole um link", "botao": "baixar", "pasta_tit": "Pasta de destino",
		"ajustes": "ajustes", "mudar": "mudar", "editar": "editar arquivo", "ligado": "ligado",
		"desligado": "desligado", "nenhum": "nenhum", "salvo_em": "salvo em {x}  ·  dá para editar à mão",
		"clip": "tem um link copiado  ·  ⇥ cola", "clip_ok": "da área de transferência  ·  ↵ baixa",
		"nao_link": "isso não parece um link: cole o endereço completo",
		"abrindo":  "abrindo o link…", "escolher": "escolher", "aba": "aba", "baixar": "baixar",
		"voltar": "voltar", "sair": "sair", "cancelar": "cancelar", "historico": "histórico",
		"idioma": "english", "tentar": "tentar de novo", "abrir": "abrir pasta",
		"outro": "↵ baixar outro", "galeria": "baixar como galeria", "playlist": "playlist",
		"so_este": "só este", "inteira": "inteira", "comecando": "começando…",
		"processando": "processando…", "parte": "parte {n}", "resta": "{x} restante",
		"pronto": "✓ pronto! ", "onde": "seu arquivo está em:", "prontos": "✓ {ok} de {n} prontos ",
		"mais": "baixar mais um", "renomear": "mudar nome", "nome_tit": "Nome do arquivo", "na_fila": "na fila",
		"este": "cancelar este", "todos": "cancelar todos", "ver": "downloads",
		"lingua": "idioma", "prox_aba": "próxima aba", "ferramentas": "ferramentas", "instala": "instalar/atualizar", "atualiza": "atualizar todas",
		"tira": "desinstalar", "tira_todas": "desinstalar todas", "do_pc": "do PC",
		"ocupado":    "espere: há download ou instalação em andamento",
		"confirma":   "apagar {x} ({mb})? aperte {k} de novo para confirmar",
		"todas":      "todas as ferramentas",
		"tirou":      "✓ {x}: desinstalado",
		"nao_e_dele": "o webd não instalou o {x} aqui: nada para apagar",
		"em_uso":     "não deu para apagar tudo de {x}: feche outro webd aberto e tente de novo",
		"tudo_dia":   "tudo em dia",
		"falta_tit":  "falta o {x}", "falta_q": "isso precisa dele. baixar agora (~{mb} MB) e continuar?",
		"falta_vai": "baixando o {x}, depois segue sozinho", "falta_sim": "↵ baixar o {x}", "falta_nao": "agora não", "sem": "sem {x}",
		"videos": "{n} vídeos", "sem_conv": "sem converter", "melhor": "melhor", "kbps": "kbps do áudio",
		"musicas": "músicas: {n}", "procurando": "procurando", "faltaram": "tentar de novo o que faltou",
		"so_spotify": "mande os links do Spotify separados dos outros",
		"demora":     "converte: demora", "imagens": "imagens: {n}", "formato": "formato", "abrir_arq": "abrir arquivo",
		"cortar": "só um trecho", "corte_tit": "Trecho, ex.: 1:20-2:45", "corte_fora": "o vídeo só tem {x}",
		"itens": "escolher vídeos", "marcar": "marcar", "marcar_todos": "todos/nenhum", "itens_nada": "marque pelo menos um",
		"gravando": "gravando", "parar": "parar e salvar", "salvando": "salvando a gravação…", "versao": "saiu o webd {x}",
		"cookies_tit": "Arquivo cookies.txt, vazio desliga",
		"geral":       "geral", "video": "vídeo", "audio": "áudio", "rede": "rede",
		"arquivo_repetido:copia": "guardar os dois", "arquivo_repetido:troca": "substituir",
		"aba_do_link:auto": "conforme o link", "aba_do_link:video": "vídeo", "aba_do_link:audio": "áudio", "audio_padrao:audio": "original",
		"qualidade_padrao:0": "melhor", "kbps_padrao:0": "melhor", "limite_mb_por_segundo:0": "sem limite",
		"idioma_legenda:pt,en": "pt + en", "idioma_legenda:all": "todos",
	},
	"en": {
		"tagline": "paste. pick. done.",
		"cole":    "Paste a link", "botao": "download", "pasta_tit": "Save to folder",
		"ajustes": "settings", "mudar": "change", "editar": "edit file", "ligado": "on",
		"desligado": "off", "nenhum": "none", "salvo_em": "saved in {x}  ·  editable by hand",
		"clip": "link in your clipboard  ·  ⇥ paste", "clip_ok": "from your clipboard  ·  ↵ download",
		"nao_link": "that doesn't look like a link: paste the full address",
		"abrindo":  "opening the link…", "escolher": "choose", "aba": "tab", "baixar": "download",
		"voltar": "back", "sair": "quit", "cancelar": "cancel", "historico": "history",
		"idioma": "português", "tentar": "try again", "abrir": "open folder",
		"outro": "↵ download another", "galeria": "download as gallery", "playlist": "playlist",
		"so_este": "this one", "inteira": "whole", "comecando": "starting…",
		"processando": "processing…", "parte": "part {n}", "resta": "{x} left",
		"pronto": "✓ done! ", "onde": "find your file in:", "prontos": "✓ {ok} of {n} done ",
		"mais": "add another", "renomear": "rename", "nome_tit": "File name", "na_fila": "queued",
		"este": "cancel this one", "todos": "cancel all", "ver": "downloads",
		"lingua": "language", "prox_aba": "next tab", "ferramentas": "tools", "instala": "install/update", "atualiza": "update all",
		"tira": "uninstall", "tira_todas": "uninstall all", "do_pc": "from the PC",
		"ocupado":    "wait: a download or install is running",
		"confirma":   "delete {x} ({mb})? press {k} again to confirm",
		"todas":      "every tool",
		"tirou":      "✓ {x}: uninstalled",
		"nao_e_dele": "webd didn't install {x} here: nothing to delete",
		"em_uso":     "couldn't delete all of {x}: close any other webd and try again",
		"tudo_dia":   "everything is up to date",
		"falta_tit":  "{x} is missing", "falta_q": "this needs it. download it now (~{mb} MB) and go on?",
		"falta_vai": "downloading {x}, then it goes on by itself", "falta_sim": "↵ download {x}", "falta_nao": "not now", "sem": "no {x}",
		"videos": "{n} videos", "sem_conv": "no conversion", "melhor": "best", "kbps": "audio kbps",
		"musicas": "songs: {n}", "procurando": "searching", "faltaram": "retry what failed",
		"so_spotify": "send Spotify links apart from the others",
		"demora":     "converts: slow", "imagens": "images: {n}", "formato": "format", "abrir_arq": "open file",
		"cortar": "just a part", "corte_tit": "Part, e.g. 1:20-2:45", "corte_fora": "the video is only {x} long",
		"itens": "pick videos", "marcar": "mark", "marcar_todos": "all/none", "itens_nada": "mark at least one",
		"gravando": "recording", "parar": "stop and save", "salvando": "saving the recording…", "versao": "webd {x} is out",
		"cookies_tit": "cookies.txt file, empty turns it off",
		"geral":       "general", "video": "video", "audio": "audio", "rede": "network",
		"arquivo_repetido:copia": "keep both", "arquivo_repetido:troca": "replace",
		"aba_do_link:auto": "by the link", "aba_do_link:video": "video", "aba_do_link:audio": "audio", "audio_padrao:audio": "original",
		"qualidade_padrao:0": "best", "kbps_padrao:0": "best", "limite_mb_por_segundo:0": "no limit",
		"idioma_legenda:pt,en": "pt + en", "idioma_legenda:all": "all",
	},
}

var ABAS = map[string][]string{"pt": {"vídeo", "áudio", "extras"}, "en": {"video", "audio", "extras"}}
var DESC = map[string]map[string]string{
	"pt": {"mp3": "toca em tudo", "m4a": "leve, celular", "ogg": "vorbis, livre",
		"opus": "o menor", "flac": "sem perda", "wav": "sem compressão",
		"alac": "sem perda, apple", "wma": "windows antigo", "aiff": "sem perda, mac"},
	"en": {"mp3": "plays anywhere", "m4a": "light, phones", "ogg": "vorbis, free",
		"opus": "smallest", "flac": "lossless", "wav": "uncompressed",
		"alac": "lossless, apple", "wma": "old windows", "aiff": "lossless, mac"},
}

func tx(chave string, kv ...any) string {
	s := TXT_TELA[CFG.Lingua][chave]
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+fmt.Sprint(kv[i])+"}", fmt.Sprint(kv[i+1]))
	}
	return simplificar(s)
}

// simplificar swaps glyphs the classic console font lacks, before widths are measured.
func simplificar(s string) string {
	if simples() {
		return SIMPLES.Replace(s)
	}
	return s
}

var LOGO = []string{
	"█ █ █ █▀▀ █▀▄ █▀▄",
	"█ █ █ █▀▀ █▀▄ █ █",
	" ▀ ▀  ▀▀▀ ▀▀  ▀▀ ",
}

const SITES = "youtube · x · instagram · tiktok · soundcloud · +1800"

var VIDEOS = []string{"mp4", "mkv", "webm", "mov", "avi", "flv", "ts", "m4v", "3gp", "wmv", "mpg", "ogv", "gif"}
var AUDIOS = []string{"mp3", "m4a", "ogg", "opus", "flac", "wav", "alac", "aiff", "wma", "mka", "ac3",
	"eac3", "mp2", "amr", "wv", "tta", "caf", "au", "oga"}

type extra struct {
	pt, en   string
	palavras []string
}

var EXTRAS = []extra{
	{"legenda · srt", "subtitles · srt", []string{"legenda", "srt"}},
	{"legenda · vtt", "subtitles · vtt", []string{"legenda", "vtt"}},
	{"transcrição · txt", "transcript · txt", []string{"tr", "txt"}},
	{"transcrição · md", "transcript · md", []string{"tr", "md"}},
	{"transcrição · json", "transcript · json", []string{"tr", "json"}},
	{"capa · jpg", "cover · jpg", []string{"capa", "jpg"}},
	{"capa · png", "cover · png", []string{"capa", "png"}},
	{"info · json", "info · json", []string{"info"}},
	{"descrição", "description", []string{"desc"}},
	{"comentários (1000)", "comments (1000)", []string{"comentarios"}},
	{"capítulos separados · mp4", "split by chapters · mp4", []string{"capitulos", "mp4"}},
	{"capítulos separados · mp3", "split by chapters · mp3", []string{"capitulos", "mp3"}},
	{"galeria · imagens", "gallery · images", []string{"galeria"}},
	{"galeria · zip", "gallery · zip", []string{"galeria", "zip"}},
}

type ajuste struct{ chave, pt, en string }

// AJUSTES: the rows of each settings tab.
var AJUSTES = [][]ajuste{{
	{"pasta", "pasta de download", "download folder"},
	{"arquivo_repetido", "arquivo com o mesmo nome", "file with the same name"},
	{"aba_do_link", "aba que abre primeiro", "tab that opens first"},
	{"baixar_direto", "pular a tela de formatos", "skip the format screen"},
	{"duplo_clique", "duplo clique baixa", "double click downloads"},
	{"som_ao_terminar", "som ao terminar", "sound when done"},
	{"abrir_pasta_ao_terminar", "abrir a pasta ao terminar", "open the folder when done"},
	{"guardar_historico", "guardar histórico de links", "keep link history"},
	{"avisar_versao_nova", "avisar quando sair versão nova", "tell me about new versions"},
}, {
	{"video_padrao", "formato padrão", "default format"},
	{"qualidade_padrao", "qualidade padrão", "default quality"},
	{"legenda_embutida", "legenda embutida no vídeo", "subtitles inside the video"},
	{"idioma_legenda", "idioma das legendas", "subtitle language"},
	{"video_capitulos_e_tags", "capítulos e tags no vídeo", "chapters and tags in video"},
	{"tirar_patrocinio", "cortar patrocínio", "cut sponsor segments"},
}, {
	{"audio_padrao", "formato padrão", "default format"},
	{"kbps_padrao", "kbps padrão", "default kbps"},
	{"audio_capa_e_tags", "capa e tags no áudio", "cover and tags in audio"},
	{"spotify", "links do Spotify", "Spotify links"},
}, {
	{"downloads_juntos", "downloads ao mesmo tempo", "downloads at the same time"},
	{"partes_paralelas", "partes baixadas em paralelo", "parallel fragments"},
	{"limite_mb_por_segundo", "limite de velocidade, por download", "speed limit, per download"},
	{"modo_rapido", "modo rápido (YouTube)", "fast mode (YouTube)"},
	{"navegador_cookies", "login pelo navegador", "sign in via browser"},
	{"arquivo_cookies", "login por arquivo cookies.txt", "sign in via cookies.txt"},
}}

// ABAS_AJ: the settings phases; "ajustes" is one tab per group of AJUSTES.
var ABAS_AJ = []string{"ajustes", "idioma", "ferramentas"}

func abasAjustes() []string {
	return []string{tx("geral"), tx("video"), tx("audio"), tx("rede"), tx("lingua"), tx("ferramentas")}
}

// NOME_LINGUA follows the order of OPCOES["lingua"].
var NOME_LINGUA = []string{"English", "Português"}

var PLATAFORMAS = [][2]string{{"spotify.com", "Spotify"}, {"spotify.link", "Spotify"}, {"youtube.com", "YouTube"}, {"youtu.be", "YouTube"},
	{"x.com", "X / Twitter"}, {"twitter.com", "X / Twitter"}, {"instagram.com", "Instagram"},
	{"threads.net", "Threads"}, {"threads.com", "Threads"}, {"tiktok.com", "TikTok"},
	{"vimeo.com", "Vimeo"}, {"twitch.tv", "Twitch"}, {"reddit.com", "Reddit"}, {"redd.it", "Reddit"},
	{"facebook.com", "Facebook"}, {"soundcloud.com", "SoundCloud"},
	{"bandcamp.com", "Bandcamp"}, {"pinterest.com", "Pinterest"}}

const GIRA = "╭╮╯╰" // a rounded corner going around

// the classic console font (Consolas) lacks these; Windows Terminal falls back to other fonts
var SIMPLES = strings.NewReplacer("❯", "›", "✓", "√", "✗", "×", "▶", "►", "◆", "♦", "↵", "enter", "⇥", "tab", "␣", "space")

const INV = "\033[7m"

func init() { runewidth.DefaultCondition.EastAsianWidth = false }

func larg(s string) int { return runewidth.StringWidth(s) }

func corta(s string, n int) string {
	if larg(s) <= n {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && larg(string(r)) > n-1 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// semCasa shows the user's own folder as ~, but not one whose name only starts the same.
func semCasa(p string) string {
	casa, _ := os.UserHomeDir()
	if resto, ok := strings.CutPrefix(p, casa); ok && casa != "" && (resto == "" || os.IsPathSeparator(resto[0])) {
		return "~" + resto
	}
	return p
}

// cortaEsq: paths keep the end, which is the part that matters.
func cortaEsq(s string, n int) string {
	if larg(s) <= n || n < 2 {
		return s
	}
	r := []rune(s)
	for larg(string(r)) > n-1 { // measured: Japanese or Korean letters take two cells
		r = r[1:]
	}
	return "…" + string(r)
}

func quebra(s string, n int) []string {
	var linhas []string
	atual := ""
	for _, p := range strings.Fields(s) {
		if atual != "" && larg(atual)+1+larg(p) > n {
			linhas = append(linhas, atual)
			atual = p
		} else if atual != "" {
			atual += " " + p
		} else {
			atual = p
		}
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	for i := range linhas {
		linhas[i] = corta(linhas[i], n)
	}
	return linhas
}

func padDir(s string, n int) string { return s + strings.Repeat(" ", max(0, n-larg(s))) }

func hmsTela(seg float64) string {
	s := int(seg)
	h, m, x := s/3600, s%3600/60, s%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, x)
	}
	return fmt.Sprintf("%d:%02d", m, x)
}

func plataforma(u string) string {
	if !strings.Contains(u, "://") {
		u = "https://" + u
	}
	p, err := url.Parse(u)
	host := ""
	if err == nil {
		host = strings.ToLower(p.Hostname())
	}
	host = strings.TrimPrefix(strings.TrimPrefix(host, "www."), "m.")
	for _, kv := range PLATAFORMAS {
		if host == kv[0] || strings.HasSuffix(host, "."+kv[0]) {
			return kv[1]
		}
	}
	return host
}

// seg is a piece of text and its style; a line is a list of them.
type seg struct{ t, e string }
type linha []seg

func pinta(l linha) string {
	var sb strings.Builder
	for _, s := range l {
		if s.e != "" {
			sb.WriteString(s.e + s.t + R)
		} else {
			sb.WriteString(s.t)
		}
	}
	return sb.String()
}

func plano(l linha) string {
	var sb strings.Builder
	for _, s := range l {
		sb.WriteString(s.t)
	}
	return sb.String()
}

type formato struct {
	Acodec         string  `json:"acodec"`
	Vcodec         string  `json:"vcodec"`
	Ext            string  `json:"ext"`
	Height         float64 `json:"height"`
	Width          float64 `json:"width"`
	Fps            float64 `json:"fps"`
	Abr            float64 `json:"abr"`
	Tbr            float64 `json:"tbr"`
	Filesize       float64 `json:"filesize"`
	FilesizeApprox float64 `json:"filesize_approx"`
	Asr            float64 `json:"asr"`
	Canais         float64 `json:"audio_channels"`
}

type Info struct {
	Title         string            `json:"title"`
	Duration      float64           `json:"duration"`
	Uploader      string            `json:"uploader"`
	Thumbnail     string            `json:"thumbnail"`
	Track         string            `json:"track"`
	Ext           string            `json:"ext"`
	WebpageURL    string            `json:"webpage_url"`
	Categories    []string          `json:"categories"`
	Live          bool              `json:"is_live"`
	Type          string            `json:"_type"`
	PlaylistCount int               `json:"playlist_count"`
	Entries       []json.RawMessage `json:"entries"`
	Chapters      []json.RawMessage `json:"chapters"`
	Formats       []formato         `json:"formats"`
	faixas        []faixa           // songs of a Spotify link
}

func nada(c string) bool { return c == "" || c == "none" }

type opcao struct {
	ico, rot, desc string
	palavras       []string
	alt, kbps      int
}

type progTela struct {
	rot, titulo, conv string
	grav              string // time and size so far, when the end isn't known
	vivo              bool   // a live: canceling keeps what was recorded
	parte, arqs       int
	umaParte          bool // audio: one stream, then the conversion
	busca             bool // looking for the song on other sites
	ult               float64
	dados             *progresso
}

// tarefa: one link being downloaded; several run side by side. Guarded by App.mu.
type tarefa struct {
	url, info         string // info: the probe's json, reused by the download
	spec              Spec
	prog              progTela
	proc              *os.Process
	rodando, terminou bool
	cancelada         bool
	parando           bool // a live being saved
	res               resultado
	faixa             *faixa
}

type resTela struct {
	ok, n          int
	arq, erro, det string // det: format, quality and real size
}

type App struct {
	mu                       sync.Mutex
	fase, texto, aviso, erro string
	urls                     []string
	info                     *Info
	aba, extV, histI         int
	abaAj, selAj             int // settings: tab and row
	sel                      [3]int
	kbps                     int // audio quality picked, 0 for the best
	playlist, erroGaleria    bool
	mexeu                    bool // moved in the download list: it stops following the song being downloaded
	refaz                    bool // "try again" repeats the downloads that failed, not the probe
	saindo, fim              bool
	proc                     *os.Process
	gen                      int
	tarefas                  []*tarefa
	selT                     int
	vagas                    chan struct{}
	fimT                     sync.WaitGroup
	res                      resTela
	infoArq, clip            string
	ultimo                   []string // rows on screen now
	ultCols                  int
	nome                     string     // title typed by the user
	corte                    [2]float64 // part of the video picked, zero for all of it
	itens                    []string   // the playlist's videos, on the screen that picks them
	marc                     []bool     // the ones to download, nil for all
	selM                     int
	querItens                bool   // the playlist is being opened to pick from it
	versaoNova               string // newer webd on GitHub
	t0                       time.Time
	atrasos                  [3][]float64
	botoes                   []area // where the clickable buttons were drawn last
	iniOp                    int    // first option the picker shows
	cliqueY                  int    // last click on an option, to spot a double click
	cliqueT                  time.Time
	trocaT                   time.Time // last click that changed the screen
	abriuT                   time.Time // when the picker, or the question about a tool, opened
	falta, faltaDe           string    // the tool being asked for, and the screen that needs it
	depois                   func()    // what to do once it is installed
	semProg                  []string  // missing tools, as of the last check (looking them up every frame is slow)
	apagaT                   time.Time // last backspace
	apagaN                   int       // backspaces in a row, as fast as a key held down
	hs                       []atalho  // shortcuts drawn, clickable too
	rodape                   int       // row of quadro where they start
	linT, iniT, nT           int       // download list: row of quadro where it starts, first one shown, how many
	selI                     int
	ferrs                    []ferramenta
	selF                     int
	instalando, passo        string             // tool being installed and its latest message
	curtidasDepois           string             // links to send once the liked songs can be read
	curtConta, conectado     bool               // liked songs screen: on the login tab, already signed in
	entrando                 context.CancelFunc // stops waiting for the login, nil when not waiting
	confirma                 string             // key that, pressed again, deletes
	confirmaT, ferrT         time.Time
}

// area: screen cells (1-based, inclusive) that act as a key when clicked.
type area struct {
	y0, y1, x0, x1 int
	k              string
}

func novoApp() *App {
	a := &App{fase: "input", histI: -1, t0: time.Now(), clip: areaTransf(), kbps: CFG.KbpsPadrao, vagas: make(chan struct{}, CFG.Juntos)}
	for r := range LOGO {
		for c := range []rune(LOGO[r]) {
			a.atrasos[r] = append(a.atrasos[r], float64((r*31+c*17)*7919%450)/1000)
		}
	}
	return a
}

func (a *App) genAtual() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.gen
}

// audioFonte: the audio the download will pick. yt-dlp lists the best last; aac: the containers
// that prefer that codec. Without a separate audio, the one inside the best video.
func (a *App) audioFonte(aac bool) (r formato) {
	if a.info == nil {
		return
	}
	nota := -1
	for _, f := range a.info.Formats {
		n := 0
		if nada(f.Vcodec) {
			n = 2
		}
		if aac && strings.HasPrefix(f.Acodec, "mp4a") {
			n++
		}
		if !nada(f.Acodec) && n >= nota {
			r, nota = f, n
		}
	}
	return
}

// opcoes: the choices in the current tab.
func (a *App) opcoes() []opcao {
	ba, dur := a.audioFonte(a.aba == 0 && !slices.Contains([]string{"mkv", "webm"}, VIDEOS[a.extV])), 0.0
	if a.info != nil {
		dur = a.info.Duration
	}
	soUm := !a.playlist && len(a.urls) < 2 && a.corte == [2]float64{} && a.marc == nil // the sizes are of the first video only
	switch a.aba {
	case 0:
		ext := VIDEOS[a.extV]
		kbps, sufixo := a.kbps, ""
		if ext == "gif" { // no sound
			kbps = 0
		}
		tamA := 0.0
		if nada(ba.Vcodec) {
			tamA = ou2(ba.Filesize, ba.FilesizeApprox)
		}
		if kbps > 0 {
			tamA, sufixo = float64(kbps)*125*dur, fmt.Sprintf(" · %dk", kbps)
		}
		linhaV := func(rot string, alt int, f formato) opcao {
			o := opcao{ico: "▶", rot: rot + " · " + ext + sufixo, palavras: []string{ext}, alt: alt, kbps: kbps}
			t := ou2(ou2(f.Filesize, f.FilesizeApprox), f.Tbr*a.pico(f.Height)*125*dur) // kbit/s to bytes
			if t > 0 && f.Acodec == "none" {
				t += tamA
			}
			if f.Vcodec != "" && recodifica(ext, f) { // the final size is unknown until it is done
				o.desc = tx("demora")
			} else if t > 0 && soUm && f.Vcodec != "none" && !recodifica(ext, f) {
				o.rot += " · ~" + tam(t)
			}
			return o
		}
		alturas, melhorDe := a.resolucoes(ext)
		var ops []opcao
		for _, h := range alturas[:min(8, len(alturas))] {
			ops = append(ops, linhaV(fmt.Sprintf("%dp", h), h, melhorDe[h]))
		}
		if len(ops) == 0 && a.info != nil && len(a.info.Formats) > 0 { // the site doesn't say the resolutions
			ops = []opcao{linhaV(tx("melhor"), 0, a.info.Formats[len(a.info.Formats)-1])}
		} else if len(ops) == 0 { // a playlist
			for _, h := range []int{0, 2160, 1440, 1080, 720, 480, 360} {
				rot := tx("melhor")
				if h > 0 {
					rot = fmt.Sprintf("%dp", h)
				}
				ops = append(ops, linhaV(rot, h, formato{}))
			}
		}
		return ops
	case 1:
		var ops []opcao
		comTam := func(rot, ext string, q int) string {
			if q > 0 {
				rot += fmt.Sprintf(" · %d kbps", q)
			}
			if t := tamAudio(ext, q, ba, dur); t > 0 && soUm {
				if CFG.AudioCapaETags && a.info.Thumbnail != "" && slices.Contains(CAPA_OK, ext) {
					t += pesoCapa(ext, plataforma(a.urls[0]))
				}
				rot += " · ~" + tam(t)
			}
			return rot
		}
		for _, x := range AUDIOS {
			q := kbpsDe(x, a.kbps)
			ops = append(ops, opcao{ico: "♪", rot: comTam(x, x, q), desc: DESC[CFG.Lingua][x], palavras: []string{x}, kbps: q})
		}
		return append(ops, opcao{ico: "♪", rot: comTam("original", "", 0), desc: tx("sem_conv"), palavras: []string{"audio"}})
	}
	var ops []opcao
	for _, e := range EXTRAS {
		if a.info != nil && a.info.Type == "galeria" && e.palavras[0] != "galeria" {
			continue
		}
		if e.palavras[0] == "capitulos" && (a.info == nil || len(a.info.Chapters) < 2 || a.playlist) {
			continue
		}
		rot := e.pt
		if CFG.Lingua != "pt" {
			rot = e.en
		}
		ops = append(ops, opcao{ico: "◆", rot: rot, palavras: e.palavras})
	}
	return ops
}

// pico: a stream without a size gives its peak rate, not the average. The same picture is often listed
// with a size too, and that tells how far apart the two are; 1 when it isn't.
func (a *App) pico(altura float64) float64 {
	r := 0.0
	for _, x := range a.info.Formats {
		for _, y := range a.info.Formats {
			if x.Height == altura && y.Height == altura && ou2(x.Filesize, x.FilesizeApprox) > 0 && ou2(y.Filesize, y.FilesizeApprox) == 0 &&
				nada(x.Acodec) && x.Tbr < y.Tbr && len(y.Vcodec) > 2 && strings.HasPrefix(x.Vcodec, y.Vcodec[:2]) {
				r = max(r, x.Tbr/y.Tbr) // the closest pair is the same picture
			}
		}
	}
	return ou2(r, 1)
}

func (a *App) soSom() bool {
	return a.info != nil && len(a.info.Formats) > 0 &&
		!slices.ContainsFunc(a.info.Formats, func(f formato) bool { return f.Vcodec != "none" })
}

// CODECS_H264: how yt-dlp ranks the picture for the formats that ask for H.264 first, worst to best.
var CODECS_H264 = []*regexp.Regexp{regexp.MustCompile(`^av0?1`), regexp.MustCompile(`^vp0?9\.0?2`),
	regexp.MustCompile(`^vp0?9`), regexp.MustCompile(`^([hx]265|he?vc?)`), regexp.MustCompile(`^([hx]264|avc)`)}

// recodifica: this format can't just hold the site's picture, ffmpeg has to redo it.
func recodifica(ext string, f formato) bool {
	h264, hevc := CODECS_H264[4].MatchString(f.Vcodec), CODECS_H264[3].MatchString(f.Vcodec)
	switch ext {
	case "wmv", "mpg", "ogv", "gif":
		return true
	case "webm":
		return f.Ext != "webm"
	case "mov", "m4v", "3gp":
		return !h264 && !hevc
	case "ts":
		return !h264
	}
	return false
}

// resolucoes: the heights the site has, best first, and the stream yt-dlp will pick for each (see
// seletor and ordem). Its list comes sorted, so in a tie the last one wins.
func (a *App) resolucoes(ext string) ([]int, map[int]formato) {
	var alturas []int
	melhorDe := map[int]formato{}
	if a.info == nil {
		return nil, nil
	}
	tem := func(ok func(f formato) bool) bool { return slices.ContainsFunc(a.info.Formats, ok) }
	sepV := func(f formato) bool { return !nada(f.Vcodec) && nada(f.Acodec) }
	sepA := func(f formato) bool { return nada(f.Vcodec) && !nada(f.Acodec) }
	web := func(f formato) bool { return f.Ext == "webm" }
	separados := tem(sepV) && tem(sepA)
	soWebm := ext == "webm" && tem(func(f formato) bool { return sepV(f) && web(f) }) && tem(func(f formato) bool { return sepA(f) && web(f) })
	nota := func(f formato) float64 {
		if !querH264(ext) {
			return 0
		}
		return float64(slices.IndexFunc(CODECS_H264, func(r *regexp.Regexp) bool { return r.MatchString(f.Vcodec) }))*1000 + f.Fps
	}
	for _, f := range a.info.Formats {
		h := int(f.Height)
		if f.Width > 0 { // vertical video: 1080x1920 is 1080p
			h = int(min(f.Height, f.Width))
		}
		if nada(f.Vcodec) || h == 0 || (separados && !sepV(f)) || (soWebm && !web(f)) {
			continue
		}
		b, ok := melhorDe[h]
		if !ok {
			alturas = append(alturas, h)
		}
		if !ok || nota(f) >= nota(b) {
			melhorDe[h] = f
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(alturas)))
	return alturas, melhorDe
}

func ou2(a, b float64) float64 {
	if a > 0 {
		return a
	}
	return b
}

// Workers: called with a.mu held; their goroutines lock it themselves.

func (a *App) sondar() {
	if ehSpotify(a.urls[0]) {
		a.sondarSpotify(nil, "")
		return
	}
	gen, link := a.gen, a.urls[0]
	if reDRM.MatchString(link) {
		a.mostrarErro(t("drm"), false)
		return
	}
	a.fase, a.aviso = "probe", ""
	a.apagarInfo()
	base := []string{"-J", "--flat-playlist", "--no-playlist", "--no-warnings",
		"--cache-dir", filepath.Join(CACHE, "yt-dlp")}
	base = append(base, login(loginPadrao())...)
	// fast path first (no JavaScript challenge solver, ~6 s less on YouTube), deno if refused
	var comJS []string
	if d := achar("deno"); d != "" {
		comJS = []string{"--js-runtimes", "deno:" + d}
	}
	jeitos := [][]string{comJS}
	if CFG.ModoRapido {
		jeitos = [][]string{{"--no-js-runtimes"}, comJS}
	}
	yt := ou(achar("yt-dlp"), "yt-dlp")

	// roda runs one probe; false when esc or another link made it useless
	roda := func(exe string, args ...string) (out []byte, errS string, ok, vale bool) {
		c := comando(exe, args...)
		var so, se bytes.Buffer
		c.Stdout, c.Stderr = &so, &se
		if err := c.Start(); err != nil {
			return nil, err.Error(), false, a.genAtual() == gen
		}
		a.mu.Lock()
		if gen != a.gen {
			a.mu.Unlock()
			matarArvore(c.Process)
			c.Wait()
			return
		}
		a.proc = c.Process
		a.mu.Unlock()
		registrar(c.Process)
		ok = c.Wait() == nil
		soltar(c.Process)
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.proc == c.Process {
			a.proc = nil
		}
		return so.Bytes(), se.String(), ok, gen == a.gen
	}
	gdl := achar("gallery-dl")
	fotos := func() (achou, vale bool) {
		if gdl == "" {
			a.mu.Lock()
			defer a.mu.Unlock()
			if gen == a.gen {
				a.voltar(true)
				a.pedir("gallery-dl", a.enviar)
			}
			return true, true
		}
		out, _, _, vale := roda(gdl, append(baseGaleria(loginPadrao()), "--http-timeout", "10", "--retries", "1",
			"--range", fmt.Sprintf("1-%d", MAX_FOTOS), "-g", link)...)
		n := len(reLinha.FindAll(out, -1))
		if !vale || n == 0 {
			return false, vale
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen == a.gen {
			a.urls[0] = link
			a.escolher(Info{Type: "galeria", PlaylistCount: n})
		}
		return true, true
	}

	go func() {
		titulo := ""
		if p := lerReddit(link); p != nil {
			if p.url == "" {
				a.mu.Lock()
				defer a.mu.Unlock()
				switch {
				case gen != a.gen:
				case p.erro != "":
					a.mostrarErro(t(p.erro), false)
					marcar(link, "erro", a.erro)
				default:
					a.escolher(Info{Title: p.titulo, Type: "galeria", PlaylistCount: len(p.fotos)})
				}
				return
			}
			link, titulo = p.url, p.titulo
		}
		foto := reFoto.MatchString(link)
		if foto {
			if achou, vale := fotos(); achou || !vale {
				return
			}
		}
		var out []byte
		errS, ok, vale := "", false, true
		for _, extra := range jeitos {
			out, errS, ok, vale = roda(yt, append(append(slices.Clone(base), extra...), link)...)
			if !vale {
				return
			}
			if ok || !RETENTAR.MatchString(errS) {
				break
			}
		}
		var inf Info
		ok = ok && json.Unmarshal(out, &inf) == nil
		if ok && !foto && reFoto.MatchString("."+inf.Ext) { // a photo whose link didn't say so
			link = ou(inf.WebpageURL, link)
			if achou, vale := fotos(); achou || !vale {
				return
			}
		}
		if !ok && !foto && gdl != "" && !SEM_FOTO.MatchString(errS) { // no video there: maybe photos
			if achou, vale := fotos(); achou || !vale {
				return
			}
			foto = true
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen != a.gen {
			return
		}
		if ok {
			inf.Title = ou(titulo, inf.Title)
			// saved so the download skips a second extraction (yt-dlp --load-info-json)
			os.MkdirAll(CACHE, 0o755)
			if inf.Live { // its addresses expire, and yt-dlp would put the date in the title again
			} else if f, err := os.CreateTemp(CACHE, "webd-*.json"); err == nil {
				f.Write(out)
				f.Close()
				a.infoArq = f.Name()
			}
			a.escolher(inf)
			return
		}
		var linhas []string
		for _, l := range strings.Split(strings.TrimSpace(errS), "\n") {
			if strings.Contains(l, "ERROR:") {
				linhas = append(linhas, l)
			}
		}
		if len(linhas) == 0 {
			linhas = strings.Split(strings.TrimSpace(errS), "\n")
		}
		ult := linhas[len(linhas)-1]
		if _, depois, achou := strings.Cut(ult, "ERROR:"); achou {
			ult = depois
		}
		a.mostrarErro(explicar(ou(strings.TrimSpace(ult), "?")), !foto && !SEM_FOTO.MatchString(errS))
		marcar(a.urls[0], "erro", a.erro)
		if comJS == nil && plataforma(link) == "YouTube" && RETENTAR.MatchString(errS) {
			a.pedir("deno", a.sondar)
		}
	}()
}

// pedir offers to install a missing tool; when it is ready, depois runs from the screen that needed it.
func (a *App) pedir(prog string, depois func()) {
	a.falta, a.faltaDe, a.depois = prog, a.fase, depois
	a.fase, a.aviso, a.abriuT = "falta", "", time.Now()
}

func (a *App) verProgs() {
	a.semProg = nil
	for _, p := range PROGS {
		if achar(p) == "" {
			a.semProg = append(a.semProg, p)
		}
	}
}

// specDe: what a row of the picker downloads.
func specDe(o opcao) Spec {
	spec, _ := montar(o.palavras, "")
	spec.Altura, spec.Abr = o.alt, "" // what is on screen, not the defaults for typed words
	if o.kbps > 0 {
		spec.Abr = fmt.Sprintf("%dk", o.kbps)
	}
	return spec
}

// faltaPara: the missing tool that keeps a row of the picker from working, "" when it works.
func (a *App) faltaPara(o opcao) string {
	if len(a.semProg) > 0 {
		for _, p := range precisa(specDe(o)) {
			if slices.Contains(a.semProg, p) {
				return p
			}
		}
	}
	return ""
}

// escolher opens the picker for what the link has.
func (a *App) escolher(inf Info) {
	a.verProgs()
	a.info, a.fase, a.nome, a.corte, a.marc = &inf, "escolha", "", [2]float64{}, nil
	a.preferidos()
	quer := a.querItens
	if a.querItens = false; quer && a.podeItens() {
		a.abrirItens()
		return
	}
	if CFG.BaixarDireto {
		a.tecla("\r")
		return
	}
	a.abriuT = time.Now()
}

const MAX_FOTOS = 30 // counted when the link opens; the download takes them all

var reLinha = regexp.MustCompile(`(?m)^https?://`)
var reFoto = regexp.MustCompile(`(?i)\.(jpe?g|png|webp|avif|heic|bmp)([?#].*)?$`)

// SEM_FOTO: failures that looking for photos won't solve.
var SEM_FOTO = regexp.MustCompile(`(?i)--cookies|to confirm you|DRM|getaddrinfo|resolve|timed out|HTTP Error 404`)

// ehMusica: the site, or the video's own data, says it is a song.
func (a *App) ehMusica() bool {
	u := a.urls[0]
	return a.soSom() || strings.Contains(u, "music.youtube.com") || strings.Contains(u, "list=OLAK5uy") ||
		slices.Contains([]string{"SoundCloud", "Bandcamp"}, plataforma(u)) ||
		a.info.Track != "" || slices.Contains(a.info.Categories, "Music")
}

// abas: the tabs that make sense for this link.
func (a *App) abas() []int {
	switch {
	case a.info != nil && a.info.Type == "galeria":
		return []int{2}
	case a.info != nil && a.info.faixas != nil:
		return []int{1}
	case a.soSom():
		return []int{1, 2}
	}
	return []int{0, 1, 2}
}

// preferidos starts the picker on what the link is and the settings say.
func (a *App) preferidos() {
	a.sel, a.aba = [3]int{}, 0
	a.extV = max(0, slices.Index(VIDEOS, CFG.VideoPadrao))
	a.irPara(ou3(CFG.QualidadePadrao, 1<<20))
	a.sel[1] = slices.Index(OPCOES["audio_padrao"], any(CFG.AudioPadrao)) // same order as the tab
	if CFG.AbaInicial == "audio" || (CFG.AbaInicial == "auto" && a.ehMusica()) {
		a.aba = 1
	}
	if vis := a.abas(); !slices.Contains(vis, a.aba) {
		a.aba = vis[0]
	}
}

// irPara selects the best resolution up to alt; a.aba is 0.
func (a *App) irPara(alt int) {
	ops := a.opcoes()
	a.sel[0] = max(0, slices.IndexFunc(ops, func(o opcao) bool { return (o.alt > 0 || alt >= 1<<20) && o.alt <= alt }))
	if ops[0].alt > alt && ops[len(ops)-1].alt > alt {
		a.sel[0] = len(ops) - 1
	}
}

func ou3(a, b int) int {
	if a > 0 {
		return a
	}
	return b
}

// trocarExt changes the video container and keeps the resolution picked.
func (a *App) trocarExt(i int) {
	alt := a.opcoes()[a.sel[0]].alt
	a.extV = (i + len(VIDEOS)) % len(VIDEOS)
	a.irPara(ou3(alt, 1<<20))
}

func (a *App) baixar(spec Spec, rotulo string) {
	for _, p := range precisa(spec) {
		if achar(p) == "" {
			a.pedir(p, func() { a.baixar(spec, rotulo) })
			return
		}
	}
	var faixas []faixa
	if a.info != nil {
		for i, f := range a.info.faixas {
			if a.marc == nil || a.marc[i] {
				faixas = append(faixas, f)
			}
		}
	}
	if a.playlist || (a.info != nil && a.info.Type == "playlist" && faixas == nil) {
		spec.Mods["playlist"] = true
		if a.marc != nil {
			spec.Itens = itensDe(a.marc)
		}
	}
	// reuse the probe only where it is safe: one plain video or audio download
	info := ""
	if len(a.urls) == 1 && a.info != nil {
		spec.Nome = a.nome
		if (spec.Tipo == "video" || spec.Tipo == "audio") && !spec.Mods["playlist"] {
			info, a.infoArq = a.infoArq, "" // the download deletes it
		}
	}
	if a.ativas() == 0 {
		a.tarefas = nil // a new batch
		ytBarrado.Store(false)
	}
	for _, f := range faixas {
		a.porFaixa(f, spec, rotulo)
	}
	for i, u := range a.urls {
		if faixas != nil {
			break
		}
		titulo := u
		if i == 0 && a.info != nil && a.info.Title != "" {
			titulo = ou(spec.Nome, a.info.Title)
		}
		a.porLink(u, titulo, info, spec, rotulo)
	}
	a.fase, a.selT, a.mexeu = "baixando", len(a.tarefas)-1, false
}

// porLink queues one link.
func (a *App) porLink(u, titulo, info string, spec Spec, rotulo string) {
	if slices.ContainsFunc(a.tarefas, func(x *tarefa) bool {
		return !x.terminou && x.url == u && x.prog.rot == rotulo && x.spec.Nome == spec.Nome && x.spec.Itens == spec.Itens
	}) {
		return // already downloading exactly this
	}
	if spec.Tipo != "galeria" {
		spec.Temp = pastaTemp(u, rotulo+"|"+spec.Nome+"|"+spec.Itens)
	}
	tf := &tarefa{url: u, info: info, spec: spec, prog: progTela{rot: rotulo, titulo: titulo, umaParte: spec.Tipo == "audio"}}
	a.tarefas = append(a.tarefas, tf)
	marcar(u, "fila", "")
	a.fimT.Add(1)
	go a.rodar(tf, CFG.Pasta, a.vagas)
}

// porFaixa queues one song of a Spotify link.
func (a *App) porFaixa(f faixa, spec Spec, rotulo string) {
	if slices.ContainsFunc(a.tarefas, func(x *tarefa) bool {
		return x.url == f.url && x.prog.rot == rotulo && x.faixa != nil && x.faixa.pasta == f.pasta
	}) {
		return // twice in the list, or already there
	}
	spec.Temp = pastaTemp(f.url, rotulo+"|"+spec.Nome+"|"+f.pasta)
	a.tarefas = append(a.tarefas, &tarefa{url: f.url, faixa: &f, spec: spec,
		prog: progTela{rot: rotulo, titulo: ou(spec.Nome, f.nome()), umaParte: true}})
	marcar(f.url, "fila", "")
	a.fimT.Add(1)
	go a.rodar(a.tarefas[len(a.tarefas)-1], CFG.Pasta, a.vagas)
}

// refazer runs again only what failed.
func (a *App) refazer() {
	velhas := a.tarefas
	a.tarefas = nil
	ytBarrado.Store(false)
	for _, tf := range velhas {
		if tf.res.ok {
			continue
		}
		if tf.faixa != nil {
			a.porFaixa(*tf.faixa, tf.spec, tf.prog.rot)
		} else {
			a.porLink(tf.url, tf.prog.titulo, "", tf.spec, tf.prog.rot)
		}
	}
	a.fase, a.selT, a.mexeu = "baixando", 0, false
}

func (a *App) faltaram() bool {
	return slices.ContainsFunc(a.tarefas, func(tf *tarefa) bool { return tf.terminou && !tf.res.ok })
}

// sondarSpotify reads the links and opens the picker; with a spec (typed words) it goes straight on.
func (a *App) sondarSpotify(spec *Spec, rotulo string) {
	gen, links := a.gen, slices.Clone(a.urls)
	a.fase, a.aviso = "probe", ""
	a.apagarInfo()
	cb := func(ev string, dado any) {
		p, ok := dado.(*os.Process)
		if !ok {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		switch {
		case ev == "fim" && a.proc == p:
			a.proc = nil
		case ev == "proc" && gen != a.gen:
			matarArvore(p)
		case ev == "proc":
			a.proc = p
		}
	}
	go func() {
		var info Info
		var err error
		for i, l := range links {
			var x Info
			var fs []faixa
			if x, fs, err = lerSpotify(l); err != nil || a.genAtual() != gen {
				break
			}
			fs = append(info.faixas, fs...)
			if i > 0 {
				x.Title, x.Uploader, x.Type = info.Title, info.Uploader, "playlist"
				x.Duration += info.Duration
				x.PlaylistCount = len(fs)
			}
			info = x
			info.faixas = fs
		}
		if err == nil && len(info.faixas) == 1 { // one song: say right away whether it was found
			f := &info.faixas[0]
			if c, e := f.procurar(FONTES[0], loginPadrao(), cb); c != nil {
				f.achado = c
			} else if c, _ := f.procurar(FONTES[1], loginPadrao(), cb); c == nil {
				err = errors.New(f.nome() + ": " + ou(e, t("sp_nao_achei")))
			}
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if gen != a.gen {
			return
		}
		if entrar := errors.Is(err, errEntrar{}); entrar || errors.Is(err, errSemArquivo{}) {
			a.abrirCurtidas(strings.TrimSpace(strings.Join(links, " ") + " " + rotulo))
			a.conectado = a.conectado && !entrar // the login ran out
			return
		}
		if err != nil {
			a.mostrarErro(err.Error(), false)
			marcar(links[0], "erro", a.erro)
			return
		}
		marcar(links[0], "ok", "")
		if spec != nil {
			a.voltar(true) // the screen to be on if a tool is missing and the answer is no
			a.texto += " " + rotulo
			a.info = &info
			a.baixar(*spec, rotulo)
			return
		}
		a.escolher(info)
	}()
}

func (a *App) ativas() int {
	n := 0
	for _, tf := range a.tarefas {
		if !tf.terminou {
			n++
		}
	}
	return n
}

// rodar is the goroutine of one download.
func (a *App) rodar(tf *tarefa, pasta string, vagas chan struct{}) {
	defer a.fimT.Done()
	vagas <- struct{}{}
	comeco := time.Now()
	defer func() {
		if tf.faixa != nil && tf.faixa.pasta != "" && time.Since(comeco) > time.Second {
			time.Sleep(PAUSA) // a list goes easy on the site: this slot rests before the next song
		}
		<-vagas
	}()
	if tf.spec.Tipo == "tr" {
		travaTr.Lock()
		defer travaTr.Unlock()
	}
	cancelada := func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return tf.cancelada
	}
	cb := func(ev string, dado any) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if tf.cancelada {
			if p, ok := dado.(*os.Process); ok && ev == "proc" {
				matarArvore(p) // started after the cancel: stop it too
			}
			return
		}
		pr := &tf.prog
		switch ev {
		case "proc":
			tf.proc = dado.(*os.Process)
		case "fim":
			if tf.proc == dado.(*os.Process) {
				tf.proc = nil
			}
		case "busca":
			pr.busca = dado.(bool)
		case "titulo":
			pr.titulo, pr.parte, pr.ult, pr.dados, pr.conv, pr.grav = dado.(string), 0, 0, nil, "", ""
		case "vivo":
			pr.vivo = dado.(bool)
		case "progresso", "tempo":
			d, _ := dado.(progresso)
			if x, ok := dado.(tempo); ok {
				if tf.spec.Corte[1] == 0 {
					pr.grav = x.String()
					return
				}
				d = progresso{feito: x.seg, total: tf.spec.Corte[1] - tf.spec.Corte[0]}
			}
			if d.feito < pr.ult {
				pr.parte++
			}
			pr.ult, pr.dados = d.feito, &d
		case "convertendo":
			pr.conv = dado.(string)
		case "galeria":
			pr.arqs = dado.(int)
		}
	}
	var r resultado
	func() {
		defer func() { // keep the UI alive, show what broke
			if e := recover(); e != nil {
				r = resultado{erro: fmt.Sprint(e)}
			}
		}()
		a.mu.Lock()
		tf.rodando = !tf.cancelada
		if i := slices.Index(a.tarefas, tf); i >= 0 && tf.faixa != nil && !a.mexeu {
			a.selT = i
		}
		a.mu.Unlock()
		if tf.rodando {
			os.MkdirAll(pasta, 0o755)
			if tf.faixa != nil {
				r = baixarFaixa(*tf.faixa, tf.spec, pasta, true, cb, cancelada)
			} else {
				r = executar(tf.spec, tf.url, pasta, true, cb, tf.info, cancelada)
			}
		}
	}()
	if tf.info != "" {
		os.Remove(tf.info)
	}
	fora := cancelada()
	if !fora {
		marcarFim(tf.url, r)
	}
	if tf.spec.Temp != "" && (fora || r.ok) { // a failed one keeps its pieces, so trying again resumes
		os.RemoveAll(tf.spec.Temp)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if tf.cancelada {
		return
	}
	tf.res, tf.terminou, tf.proc = r, true, nil
	if r.ok && tf.faixa != nil {
		guardarHistorico(tf.faixa.de)
	} else if r.ok {
		guardarHistorico(tf.url)
	}
	if a.ativas() > 0 {
		return
	}
	if CFG.AvisarFim {
		os.Stdout.WriteString("\a")
	}
	if n := len(r.arquivos); CFG.AbrirFim && n > 0 {
		abrirPasta(r.arquivos[n-1], pasta)
	}
	if a.fase == "baixando" {
		a.concluir()
	}
}

// concluir shows how the batch ended.
func (a *App) concluir() {
	arq, erro, det, oks := CFG.Pasta, "", "", 0
	var links, faltam []string
	for _, tf := range a.tarefas {
		if !tf.res.ok {
			faltam = append(faltam, tf.prog.titulo)
		}
		if tf.faixa != nil {
			if !slices.Contains(links, tf.faixa.de) {
				links = append(links, tf.faixa.de)
			}
		} else {
			links = append(links, tf.url)
		}
		if tf.res.ok {
			oks++
			if n := len(tf.res.arquivos); n > 0 {
				arq = tf.res.arquivos[n-1]
				if st, err := os.Stat(arq); err == nil && n == 1 && len(a.tarefas) == 1 {
					det = semTam(tf.prog.rot) + " · " + tam(float64(st.Size()))
					if st.IsDir() {
						det = semTam(tf.prog.rot) + " · " + t("arquivos", "n", tf.prog.arqs)
					}
				}
			}
			erro = ou(erro, tf.res.erro) // part of a playlist
			det = ou(tf.res.nota, det)
		} else if erro == "" {
			erro = ou(tf.res.erro, t("falhou"))
		}
	}
	if oks == 0 {
		a.urls = links // "try again" retries what failed, not the last link typed
		a.mostrarErro(erro, false)
		a.refaz = len(a.tarefas) > 1 || a.tarefas[0].faixa != nil // one link: open it again, to pick something else
		return
	}
	if len(faltam) > 0 {
		erro += ": " + strings.Join(faltam, ", ")
	}
	a.res, a.fase = resTela{oks, len(a.tarefas), arq, erro, det}, "pronto"
}

// semTam drops the predicted size from a label.
func semTam(rot string) string {
	r, _, _ := strings.Cut(rot, " · ~")
	return r
}

var reErroSite = regexp.MustCompile(`^\[[\w:]+\] [^ ]+: `)
var reCausa = regexp.MustCompile(`\s*\(caused by .*`)

func (a *App) mostrarErro(msg string, galeria bool) {
	msg = reCausa.ReplaceAllString(reErroSite.ReplaceAllString(msg, ""), "")
	a.erro, a.erroGaleria, a.refaz, a.fase = msg, galeria, false, "erro"
}

// cancelar stops the probe, or every download when they are on screen or webd is closing.
func (a *App) cancelar() {
	a.gen++
	if a.proc != nil {
		matarArvore(a.proc)
		a.proc = nil
	}
	if a.fase == "baixando" || a.saindo {
		for i := len(a.tarefas) - 1; i >= 0; i-- {
			a.cancelarUma(i)
		}
	}
}

// cancelarUma drops one download; its goroutine deletes the half-written files. A live only stops:
// what was recorded can't be downloaded again, so it stays in the list until it is saved.
func (a *App) cancelarUma(i int) {
	tf := a.tarefas[i]
	if tf.aoVivo() {
		if !tf.parando && tf.proc != nil {
			tf.parando = true
			matarArvore(tf.proc)
		}
		return
	}
	a.tarefas = slices.Delete(a.tarefas, i, i+1)
	a.selT = max(0, min(a.selT, len(a.tarefas)-1))
	if tf.terminou {
		return
	}
	tf.cancelada = true
	if tf.proc != nil {
		matarArvore(tf.proc)
		tf.proc = nil
	}
	if !a.saindo { // on purpose: nothing to log. When quitting, the link stays queued for webd.log
		marcar(tf.url, "tirar", "")
	}
}

// aoVivo: a live with something already recorded.
func (tf *tarefa) aoVivo() bool { return tf.prog.vivo && tf.prog.grav != "" && !tf.terminou }

func (a *App) apagarInfo() {
	if a.infoArq != "" {
		os.Remove(a.infoArq)
		a.infoArq = ""
	}
}

func (a *App) valor(k string) string {
	v := campo(&CFG, k).Interface()
	switch x := v.(type) {
	case bool:
		if x {
			return tx("ligado")
		}
		return tx("desligado")
	case string:
		switch {
		case x == "":
			return tx("nenhum")
		case k == "pasta" || k == "arquivo_cookies":
			return cortaEsq(semCasa(x), 24)
		}
	}
	s := fmt.Sprint(v)
	if nome := tx(k + ":" + s); nome != "" {
		return nome
	}
	switch k {
	case "qualidade_padrao":
		return s + "p"
	case "limite_mb_por_segundo":
		return s + " MB/s"
	}
	return s
}

func (a *App) mudar(k string, passo int) {
	a.confirma = ""
	f := campo(&CFG, k)
	if k == "pasta" {
		a.fase, a.texto, a.aviso = "pasta", CFG.Pasta, ""
		return
	}
	if k == "arquivo_cookies" {
		a.fase, a.texto, a.aviso = "cookies", CFG.ArquivoCookies, ""
		return
	}
	if f.Kind() == reflect.Bool {
		f.SetBool(!f.Bool())
		if k == "guardar_historico" && !f.Bool() { // turned off: forget what was kept
			os.Remove(HIST)
			os.Remove(BAIXADOS)
		}
	} else {
		ops := OPCOES[k]
		i := slices.Index(ops, f.Interface())
		f.Set(reflect.ValueOf(ops[((i+passo)%len(ops)+len(ops))%len(ops)]))
	}
	switch k {
	case "kbps_padrao":
		a.kbps = CFG.KbpsPadrao
	case "downloads_juntos": // the ones already going keep their old line
		a.vagas = make(chan struct{}, CFG.Juntos)
	}
	salvarConfig()
}

// recarregar reads config.json again and applies what the App keeps a copy of.
func (a *App) recarregar() {
	antes := CFG
	carregarConfig()
	if CFG.KbpsPadrao != antes.KbpsPadrao {
		a.kbps = CFG.KbpsPadrao
	}
	if CFG.Juntos != antes.Juntos {
		a.vagas = make(chan struct{}, CFG.Juntos)
	}
}

func (a *App) painelAjustes(cols int) []linha {
	var itens [][2]string
	for _, aj := range AJUSTES[a.abaAj] {
		rot := aj.pt
		if CFG.Lingua != "pt" {
			rot = aj.en
		}
		itens = append(itens, [2]string{rot, a.valor(aj.chave)})
	}
	out := caixaLista(a.abaAj, itens, a.selAj, cols)
	return append(out, linha{}, linha{{cortaEsq(tx("salvo_em", "x", semCasa(CONFIG)), cols-4), DM}})
}

// caixaLista: the settings box, with its tabs on the top border and label/value rows.
func caixaLista(aba int, itens [][2]string, sel, cols int) []linha {
	pw := max(40, min(cols-4, 62))
	iw, sep := pw-6, "  "
	if larg(strings.Join(abasAjustes(), sep))+7 > pw {
		sep = " "
	}
	topo := linha{{"╭─ ", DM}}
	for i, nome := range abasAjustes() {
		est := DM
		if i == aba {
			est = BD
		}
		topo = append(topo, seg{nome, est}, seg{sep, ""})
	}
	out := []linha{append(topo, seg{strings.Repeat("─", max(0, pw-1-larg(plano(topo)))) + "╮", DM})}
	for j, it := range itens {
		rot, val := it[0], it[1]
		marca, estilo, estiloV := "  ", "", DM
		if j == sel {
			marca, estilo, estiloV = "❯ ", BD, ""
		}
		esq := corta(marca+rot, iw-larg(val)-2)
		out = append(out, linha{{MARGEM, DM}, {esq, estilo}, {strings.Repeat(" ", max(0, iw-larg(esq)-larg(val))), ""},
			{val, estiloV}, {"  │", DM}})
	}
	return append(out, linha{{"╰" + strings.Repeat("─", pw-2) + "╯", DM}})
}

func (a *App) painelIdioma(cols int) []linha {
	var itens [][2]string
	for i, l := range OPCOES["lingua"] {
		usa := ""
		if l == CFG.Lingua {
			usa = simplificar("✓")
		}
		itens = append(itens, [2]string{NOME_LINGUA[i], usa})
	}
	return caixaLista(a.abaAj, itens, a.selI, cols)
}

func (a *App) abrirAjustes(aba int) {
	if a.abaAj != aba {
		a.abaAj, a.selAj = aba, 0
	}
	a.fase, a.aviso, a.confirma = ABAS_AJ[max(0, aba-len(AJUSTES)+1)], "", ""
	switch a.fase {
	case "idioma":
		a.selI = slices.Index(OPCOES["lingua"], any(CFG.Lingua))
	case "ferramentas":
		a.abrirFerramentas()
	}
}

func (a *App) voltar(manter bool) {
	if (a.fase == "pronto" || a.fase == "erro") && a.ativas() == 0 {
		a.tarefas = nil // seen: don't keep listing them
	}
	a.fase, a.aviso, a.histI = "input", "", -1
	a.texto = ""
	if manter {
		a.texto = strings.Join(a.urls, " ")
	}
	a.info, a.playlist, a.nome, a.corte, a.marc, a.querItens = nil, false, "", [2]float64{}, nil, false
	a.apagarInfo()
	a.clip = areaTransf()
}

func (a *App) enviar() {
	var urls, palavras []string
	for _, p := range strings.Fields(a.texto) {
		p = strings.Trim(p, `"'<>`)
		if ehURL(p) {
			urls = append(urls, p)
		} else {
			palavras = append(palavras, p)
		}
	}
	if len(urls) == 0 {
		a.aviso = ""
		if len(palavras) > 0 {
			a.aviso = tx("nao_link")
		}
		return
	}
	if a.instalando != "" { // the tool may be half replaced
		a.aviso = tx("ocupado")
		return
	}
	spot := slices.ContainsFunc(urls, ehSpotify)
	if spot && (!CFG.Spotify || slices.ContainsFunc(urls, func(u string) bool { return !ehSpotify(u) })) {
		a.aviso = tx("so_spotify")
		if !CFG.Spotify {
			a.aviso = t("sp_off")
		}
		return
	}
	if (spot || len(palavras) == 0) && achar("yt-dlp") == "" {
		a.pedir("yt-dlp", a.enviar)
		return
	}
	a.urls = urls
	a.gen++
	if len(palavras) > 0 { // "link mp3" skips the picker, like the command line
		spec, erros := montar(palavras, "")
		if len(erros) > 0 {
			a.aviso = strings.TrimSpace(strings.Split(erros[0], "\033")[0])
			return
		}
		a.info = nil
		if spot && spec.Tipo != "audio" {
			a.aviso = t("sp_audio")
			return
		}
		if spot {
			a.sondarSpotify(&spec, strings.Join(palavras, " "))
			return
		}
		a.baixar(spec, strings.Join(palavras, " "))
	} else {
		a.sondar()
	}
}

// clique handles a click on what desenhar recorded: one selects a row, two quick ones act on it.
func (a *App) clique(x, y int) bool {
	k := ""
	for _, b := range a.botoes {
		if y >= b.y0 && y <= b.y1 && x >= b.x0 && x <= b.x1 {
			k = b.k
		}
	}
	// the second half of a double click must not hit the screen the first one opened
	if k == "" || time.Since(a.trocaT) < 400*time.Millisecond {
		return true
	}
	if op, ok := strings.CutPrefix(k, "op:"); ok {
		n, _ := strconv.Atoi(op)
		if a.fase == "itens" {
			a.selM = n
			return a.tecla(" ")
		}
		if a.fase == "escolha" && n < len(a.opcoes()) && a.faltaPara(a.opcoes()[n]) != "" { // red: one click asks for the tool
			a.selecionar(n)
			a.abriuT = time.Time{}
		} else if y != a.cliqueY || // same screen row, not same option: the first click may scroll the list
			time.Since(a.cliqueT) > 500*time.Millisecond || (a.fase == "escolha" && !CFG.DuploClique) {
			a.selecionar(n)
			a.cliqueY, a.cliqueT = y, time.Now()
			return true
		}
		k = "\r"
	}
	if ab, ok := strings.CutPrefix(k, "aba:"); ok {
		n, _ := strconv.Atoi(ab)
		if a.fase == "escolha" {
			a.aba = n
		} else if slices.Contains(ABAS_AJ, a.fase) {
			a.abrirAjustes(n)
		}
		return true
	}
	if q, ok := strings.CutPrefix(k, "kbps:"); ok {
		a.kbps = atoi(q) // "best" reads as 0
		return true
	}
	if x, ok := strings.CutPrefix(k, "ext:"); ok {
		a.trocarExt(slices.Index(VIDEOS, x))
		return true
	}
	if n, ok := strings.CutPrefix(k, "tar:"); ok {
		a.selT, a.mexeu = atoi(n), true
		if a.fase == "input" {
			a.verTarefas()
			a.trocaT = time.Now()
		}
		return true
	}
	antes := a.fase
	vivo := a.tecla(k)
	if a.fase != antes {
		a.trocaT = time.Now()
	}
	return vivo
}

// selecionar marks row n of the list on screen.
func (a *App) selecionar(n int) {
	switch {
	case a.fase == "escolha" && n < len(a.opcoes()):
		a.sel[a.aba] = n
	case a.fase == "ajustes" && n < len(AJUSTES[a.abaAj]):
		a.selAj = n
	case a.fase == "idioma" && n < len(NOME_LINGUA):
		a.selI = n
	case a.fase == "ferramentas" && n < len(PROGS):
		a.selF, a.confirma, a.aviso = n, "", "" // the question was about another tool
	}
}

// tecla handles one key; false means quit.
func (a *App) tecla(k string) bool {
	if k == "\x03" {
		return false
	}
	if xy, ok := strings.CutPrefix(k, "clique:"); ok {
		var x, y int
		fmt.Sscanf(xy, "%d:%d", &x, &y)
		return a.clique(x, y)
	}
	if r, ok := strings.CutPrefix(k, "roda:"); ok { // the wheel moves lists, never the text being typed
		if slices.Contains([]string{"input", "pasta", "nome", "curtidas", "corte", "cookies"}, a.fase) {
			return true
		}
		k = r
	}
	a.cliqueT = time.Time{}
	if slices.Contains(ABAS_AJ, a.fase) {
		n := len(abasAjustes())
		switch k {
		case "\t":
			a.abrirAjustes((a.abaAj + 1) % n)
			return true
		case "stab":
			a.abrirAjustes((a.abaAj + n - 1) % n)
			return true
		case "\x1b":
			a.recarregar() // hand edits made meanwhile count too
			a.voltar(false)
			return true
		}
	}
	switch f := a.fase; f {
	case "ajustes":
		switch k {
		case "up", "down":
			d := 1
			if k == "up" {
				d = -1
			}
			n := len(AJUSTES[a.abaAj])
			a.selAj, a.confirma = (a.selAj+d+n)%n, ""
		case "left", "right", "\r", " ":
			p := 1
			if k == "left" {
				p = -1
			}
			a.mudar(AJUSTES[a.abaAj][a.selAj].chave, p)
		case "e", "E":
			abrirArquivo(CONFIG)
		}
	case "idioma":
		switch k {
		case "up", "down":
			a.selI = (a.selI + 1) % len(NOME_LINGUA)
		case "\r", " ":
			CFG.Lingua = OPCOES["lingua"][a.selI].(string)
			salvarConfig()
		}
	case "ferramentas":
		a.teclaFerramentas(k)
	case "itens":
		a.teclaItens(k)
	case "input", "pasta", "nome", "curtidas", "corte", "cookies":
		hist := lerHistorico()
		switch {
		case f == "curtidas" && a.teclaCurtidas(k):
		case k == "\x13" && f == "input" && CFG.Spotify: // ^s
			a.abrirCurtidas(CURTIDAS)
		case k == "\x0e" && f == "input": // ^n
			if a.versaoNova != "" {
				abrirMidia(SITE_VERSOES)
			}
		case f == "corte" && (k == "\r" || k == "\x1b"):
			a.teclaCorte(k)
		case k == "\r" && f == "cookies":
			novo := absoluto(a.texto)
			if novo != "" && !ehCookies(novo) {
				a.aviso = t("cookies_nao")
				return true
			}
			CFG.ArquivoCookies = novo
			salvarConfig()
			a.fase, a.aviso = "ajustes", ""
		case f == "nome" && (k == "\r" || k == "\x1b"):
			if k == "\r" {
				a.nome = strings.TrimSpace(a.texto)
			}
			a.fase, a.texto = "escolha", ""
		case k == "\x1b" && f == "input" && a.texto == "" && len(a.tarefas) > 0: // back to the running downloads
			a.verTarefas()
		case k == "\r" && f == "pasta":
			nova := expandir(a.texto)
			if pastaProibida(nova) {
				a.aviso = t("pasta_sist")
			} else if st, err := os.Stat(nova); err == nil && st.IsDir() {
				CFG.Pasta = nova
				salvarConfig()
				a.fase, a.aviso = "ajustes", ""
			} else {
				a.aviso = t("pasta_nao")
			}
		case k == "\r":
			a.enviar()
		case k == "\x1b" && (f == "pasta" || f == "cookies"):
			a.fase, a.aviso = "ajustes", ""
		case k == "\x1b":
			a.texto, a.aviso = "", ""
		case k == "\x08":
			if r := []rune(a.texto); len(r) > 0 {
				a.texto = string(r[:len(r)-1])
			}
			// held down: the keyboard repeats it faster than anyone taps, so the whole link goes
			if time.Since(a.apagaT) > 70*time.Millisecond {
				a.apagaN = 0
			}
			a.apagaT = time.Now()
			if a.apagaN++; a.apagaN >= 5 && f == "input" {
				a.texto, a.aviso = "", ""
			}
		case k == "\x15": // ^u clears the line
			a.texto = ""
		case k == "\t" && f == "input" && a.texto == "":
			a.clip = areaTransf() // what is copied now, not when the screen opened
			if soLinks(a.clip) {
				a.texto = strings.Join(strings.Fields(a.clip), " ")
			}
		case (k == "up" || k == "down") && f == "input" && len(hist) > 0:
			d := 1
			if k == "down" {
				d = -1
			}
			a.histI = max(-1, min(len(hist)-1, a.histI+d))
			a.texto = ""
			if a.histI >= 0 {
				a.texto = hist[a.histI]
			}
		case k == "\x10" && f == "input": // ^p
			a.recarregar()
			a.abrirAjustes(0)
		case k == "\x0c" && f == "input": // ^l
			CFG.Lingua = map[string]string{"pt": "en", "en": "pt"}[CFG.Lingua]
			salvarConfig()
		case strings.HasPrefix(k, "colar:"):
			cola := strings.Join(strings.Fields(k[6:]), " ")
			if ehURL(cola) && a.texto != "" && !strings.HasSuffix(a.texto, " ") { // one more link, not the end of the last one
				a.texto += " "
			}
			if f == "pasta" || f == "cookies" || f == "curtidas" {
				cola = strings.TrimSpace(k[6:]) // a folder name may have two spaces in a row
			}
			if (f == "curtidas" && a.curtConta) || (f == "pasta" || f == "cookies" || f == "curtidas") && filepath.IsAbs(expandir(cola)) { // takes the place of the old one
				a.texto = ""
			}
			a.texto += cola
			a.aviso = ""
		case len([]rune(k)) == 1 && []rune(k)[0] >= ' ':
			a.texto += k
			a.aviso = ""
		}
	case "probe":
		if k == "\x1b" {
			a.cancelar()
			a.voltar(true)
		}
	case "baixando":
		n := len(a.tarefas)
		switch k {
		case "\r":
			a.voltar(false)
		case "\x1b":
			if a.cancelar(); len(a.tarefas) == 0 {
				a.voltar(n == 1)
			}
		case "up", "down":
			d := 1
			if k == "up" {
				d = -1
			}
			a.selT, a.mexeu = (a.selT+d+n)%n, true
		case "x", "X":
			a.cancelarUma(a.selT)
			if len(a.tarefas) == 0 {
				a.voltar(n == 1)
			} else if a.ativas() == 0 {
				a.concluir()
			}
		}
	case "escolha":
		ops := a.opcoes()
		s := &a.sel[a.aba]
		if k != "\r" { // already choosing: the next Enter is meant
			a.abriuT = time.Time{}
		}
		switch k {
		case "up":
			*s = (*s - 1 + len(ops)) % len(ops)
		case "down":
			*s = (*s + 1) % len(ops)
		case "left", "right":
			vis, d := a.abas(), 1
			if k == "left" {
				d = len(vis) - 1
			}
			a.aba = vis[(slices.Index(vis, a.aba)+d)%len(vis)]
		case "\t":
			if a.aba == 0 {
				a.trocarExt(a.extV + 1)
			}
		case "stab":
			if a.aba == 0 {
				a.trocarExt(a.extV - 1)
			}
		case "q", "Q":
			if a.aba < 2 {
				a.kbps = KBPS[(slices.Index(KBPS, a.kbps)+1)%len(KBPS)]
			}
		case "n", "N":
			if a.podeNome() {
				a.fase, a.texto, a.aviso = "nome", ou(a.nome, a.info.Title), ""
			}
		case "p", "P":
			if a.temLista() {
				a.playlist = !a.playlist
			}
		case "\r":
			if time.Since(a.abriuT) < 400*time.Millisecond { // an Enter meant for the link: nobody read the options yet
				return true
			}
			spec, rot := specDe(ops[*s]), strings.TrimSpace(ops[*s].rot)
			if spec.Tipo == "video" || spec.Tipo == "audio" {
				if spec.Corte = a.corte; spec.corteTxt() != "" {
					rot += " · " + spec.corteTxt()
				}
			}
			a.baixar(spec, rot)
		case "c", "C":
			if a.podeCortar() {
				a.fase, a.texto, a.aviso = "corte", Spec{Corte: a.corte}.corteTxt(), ""
			}
		case "e", "E":
			if a.podeItens() {
				a.abrirItens()
			} else if l := soLista(a.urls[0]); l != "" && a.temLista() && len(a.urls) == 1 {
				a.urls = []string{l}
				a.playlist, a.querItens = false, true
				a.gen++
				a.sondar()
			}
		case "\x1b":
			a.voltar(true)
		}
	case "falta":
		switch {
		case k == "\x1b": // an install already going ends in the background
			a.fase, a.aviso, a.depois = a.faltaDe, "", nil
		case k == "\r" && a.instalando == "" && time.Since(a.abriuT) > 400*time.Millisecond: // not the Enter that got here
			a.aviso = ""
			a.instalarFerramentas([]int{slices.Index(PROGS, a.falta)})
		}
	case "pronto":
		switch k {
		case "\r", "\x1b":
			a.voltar(false)
		case "o", "O":
			abrirPasta(a.res.arq, CFG.Pasta)
		case "f", "F":
			if a.umArquivo() {
				abrirMidia(a.res.arq)
			}
		case "t", "T":
			if a.faltaram() {
				a.refazer()
			}
		}
	case "erro":
		switch {
		case k == "\r" && a.refaz:
			a.refazer()
		case k == "\r":
			a.gen++
			a.sondar()
		case (k == "g" || k == "G") && a.erroGaleria:
			a.gen++
			s, _ := montar([]string{"galeria"}, "")
			a.baixar(s, tx("galeria"))
		case k == "\x1b":
			a.voltar(true)
		}
	}
	return true
}

func (a *App) verTarefas() {
	a.fase, a.aviso = "baixando", ""
	if a.ativas() == 0 {
		a.concluir()
	}
}

func (a *App) umArquivo() bool {
	st, err := os.Stat(a.res.arq)
	return a.res.n == 1 && err == nil && !st.IsDir()
}

// soLinks: the copied text is only links, not a page that has some.
func soLinks(s string) bool {
	p := strings.Fields(s)
	return len(p) > 0 && !slices.ContainsFunc(p, func(x string) bool { return !ehURL(x) })
}

// podeNome: renaming makes sense for one item, not a playlist or several links.
func (a *App) podeNome() bool {
	return len(a.urls) == 1 && a.info != nil && a.info.Type != "playlist" && a.info.Type != "galeria" && !a.playlist
}

func (a *App) temLista() bool {
	return strings.Contains(a.urls[0], "list=") && (a.info == nil || a.info.Type != "playlist")
}

type atalho struct{ k, rot string }

// TECLA: the key a click on a shortcut stands for, when it isn't the label itself.
var TECLA = map[string]string{"↵": "\r", "esc": "\x1b", "⇥": "\t", "^p": "\x10", "^l": "\x0c", "^s": "\x13", "^n": "\x0e", "␣": " ", "^c": "\x03",
	"↑": "up", "←→": "right", "↑↓": ""}

func (a *App) atalhos() []atalho {
	switch a.fase {
	case "input":
		h := []atalho{{"↵", tx("baixar")}}
		if len(lerHistorico()) > 0 {
			h = append(h, atalho{"↑", tx("historico")})
		}
		if len(a.tarefas) > 0 {
			h = append(h, atalho{"esc", tx("ver")})
		}
		if CFG.Spotify {
			h = append(h, atalho{"^s", t("sp_curtidas")})
		}
		if a.versaoNova != "" {
			h = append(h, atalho{"^n", tx("versao", "x", a.versaoNova)})
		}
		return append(h, atalho{"^p", tx("ajustes")}, atalho{"^l", tx("idioma")}, atalho{"^c", tx("sair")})
	case "ajustes":
		return []atalho{{"↑↓", tx("escolher")}, {"←→", tx("mudar")}, {"⇥", tx("prox_aba")}, {"e", tx("editar")}, {"esc", tx("voltar")}}
	case "idioma":
		return []atalho{{"↑↓", tx("escolher")}, {"↵", tx("mudar")}, {"⇥", tx("prox_aba")}, {"esc", tx("voltar")}}
	case "ferramentas":
		return []atalho{{"↑↓", tx("escolher")}, {"↵", tx("instala")}, {"a", tx("atualiza")}, {"x", tx("tira")},
			{"r", tx("tira_todas")}, {"⇥", tx("prox_aba")}, {"esc", tx("voltar")}}
	case "itens":
		return []atalho{{"↑↓", tx("escolher")}, {"␣", tx("marcar")}, {"a", tx("marcar_todos")}, {"↵", "ok"}, {"esc", tx("voltar")}}
	case "pasta", "nome", "corte", "cookies":
		return []atalho{{"↵", "ok"}, {"esc", tx("voltar")}}
	case "curtidas":
		return a.atalhosCurtidas()
	case "probe":
		return []atalho{{"esc", tx("cancelar")}, {"^c", tx("sair")}}
	case "baixando":
		uma, x := tx("cancelar"), tx("este")
		if a.selT < len(a.tarefas) && a.tarefas[a.selT].aoVivo() {
			uma, x = tx("parar"), tx("parar")
		}
		if len(a.tarefas) == 1 {
			return []atalho{{"↵", tx("mais")}, {"esc", uma}, {"^c", tx("sair")}}
		}
		return []atalho{{"↵", tx("mais")}, {"↑↓", tx("escolher")}, {"x", x}, {"esc", tx("todos")}, {"^c", tx("sair")}}
	case "escolha":
		h := []atalho{{"↑↓", tx("escolher")}}
		if len(a.abas()) > 1 {
			h = append(h, atalho{"←→", tx("aba")})
		}
		if a.aba == 0 {
			h = append(h, atalho{"⇥", VIDEOS[a.extV]})
		}
		if a.aba < 2 {
			h = append(h, atalho{"q", tx("kbps")})
		}
		if a.temLista() {
			q := tx("so_este")
			if a.playlist {
				q = tx("inteira")
			}
			h = append(h, atalho{"p", tx("playlist") + ": " + q})
		}
		if a.podeNome() {
			h = append(h, atalho{"n", tx("renomear")})
		}
		if a.podeCortar() {
			h = append(h, atalho{"c", tx("cortar")})
		}
		if a.podeItens() || (a.temLista() && len(a.urls) == 1 && soLista(a.urls[0]) != "") {
			h = append(h, atalho{"e", tx("itens")})
		}
		return append(h, atalho{"↵", tx("baixar")}, atalho{"esc", tx("voltar")})
	case "falta":
		if a.instalando != "" {
			return []atalho{{"esc", tx("voltar")}}
		}
		return []atalho{{"↵", tx("botao")}, {"esc", tx("falta_nao")}}
	case "pronto":
		h := []atalho{{"o", tx("abrir")}}
		if a.umArquivo() {
			h = append(h, atalho{"f", tx("abrir_arq")})
		}
		if a.faltaram() {
			h = append(h, atalho{"t", tx("faltaram")})
		}
		return append(h, atalho{"^c", tx("sair")})
	}
	h := []atalho{{"↵", tx("tentar")}}
	if a.erroGaleria {
		h = append(h, atalho{"g", tx("galeria")})
	}
	return append(h, atalho{"esc", tx("voltar")})
}

// caixa: rounded input frame, title on the border; the button is a rounded box right next to it.
func caixa(titulo string, conteudo linha, largura int, botao string, apagado bool) []linha {
	topo := linha{{"╭─ ", DM}, {titulo, ""}, {" " + strings.Repeat("─", max(0, largura-5-larg(titulo))) + "╮", DM}}
	meio := append(append(linha{{"│ ", DM}, {"❯ ", ""}}, conteudo...), seg{" │", DM})
	base := linha{{"╰" + strings.Repeat("─", largura-2) + "╯", DM}}
	if botao != "" {
		cor, est, borda := "", BD, strings.Repeat("─", larg(botao)+4)
		if apagado {
			cor, est = DM, DM
		}
		topo = append(topo, seg{"╭" + borda + "╮", cor})
		meio = append(meio, seg{"│", cor}, seg{"  " + botao + "  ", est}, seg{"│", cor})
		base = append(base, seg{"╰" + borda + "╯", cor})
	}
	return []linha{topo, meio, base}
}

func botao(txt string) []linha {
	borda := strings.Repeat("─", larg(txt)+6)
	return []linha{{{"╭" + borda + "╮", DM}}, {{"│   ", DM}, {txt, BD}, {"   │", DM}}, {{"╰" + borda + "╯", DM}}}
}

func (a *App) campo(n int, placeholder string) linha {
	txt := a.texto
	if txt == "" {
		return linha{{"█", ""}, {padDir(corta(placeholder, n-1), n-1), DM}}
	}
	r := []rune(txt)
	for larg(string(r)) > n-1 {
		r = r[1:]
	}
	txt = string(r)
	return linha{{txt, ""}, {" ", INV}, {strings.Repeat(" ", max(0, n-1-larg(txt))), ""}}
}

// nivelLogo: how solid a logo glyph is dt seconds after start, 0 (gone) to 3. Each one flickers
// in at a random moment; then, every 4 s, a diagonal wave dissolves the logo and rebuilds it.
func nivelLogo(dt float64, r, c int, atraso float64) int {
	if dt < 1 {
		return max(0, min(3, int(math.Floor((dt-atraso)*10))+1))
	}
	d := math.Mod(dt-1, 4) - 2 - float64(c)*0.05 - float64(r)*0.06 - atraso*0.35
	if passo := int(math.Floor(d / 0.08)); passo >= 0 && passo < 5 {
		return []int{2, 1, 0, 1, 2}[passo]
	}
	return 3
}

func (a *App) quadro(cols, rows int) []linha {
	agora := time.Now()
	gira := string([]rune(GIRA)[int(agora.UnixMilli()/125)%4])
	var linhas []linha
	dt := agora.Sub(a.t0).Seconds()
	for r, lin := range LOGO {
		var l linha
		for c, ch := range []rune(lin) {
			switch n := nivelLogo(dt, r, c, a.atrasos[r][c]); {
			case ch == ' ' || n == 0:
				l = append(l, seg{" ", ""})
			case n == 3:
				l = append(l, seg{string(ch), BD})
			case ch == '▀' || ch == '▄':
				l = append(l, seg{string(ch), DM})
			case n == 2:
				l = append(l, seg{"▒", DM})
			default:
				l = append(l, seg{"░", DM})
			}
		}
		linhas = append(linhas, l)
	}
	linhas = append(linhas, linha{}, linha{{tx("tagline"), ""}}, linha{{corta(SITES, cols), DM}}, linha{})

	a.nT = 0
	bw := max(14, min(64, cols-15))
	switch f := a.fase; f {
	case "input", "pasta", "nome", "corte", "cookies":
		tit, ph, botao := tx("cole"), "https://youtube.com/watch?v=…", tx("botao")
		if f == "pasta" {
			tit, ph, botao = tx("pasta_tit"), "", ""
		} else if f == "nome" {
			tit, ph, botao = tx("nome_tit"), a.info.Title, ""
		} else if f == "corte" {
			tit, ph, botao = tx("corte_tit"), "1:20-2:45", ""
		} else if f == "cookies" {
			tit, ph, botao = tx("cookies_tit"), "", ""
		}
		linhas = append(linhas, caixa(tit, a.campo(bw-6, ph), bw, botao, false)...)
		if a.aviso != "" {
			linhas = append(linhas, linha{{"✗ " + a.aviso, DM}})
		} else if f == "input" && soLinks(a.clip) && (a.texto == "" || a.texto == a.clip) {
			m := tx("clip")
			if a.texto == a.clip {
				m = tx("clip_ok")
			}
			linhas = append(linhas, linha{{m, DM}})
		}
		if f == "input" && len(a.tarefas) > 0 {
			a.linT = len(linhas) + 1
			linhas = append(append(linhas, linha{}), a.painelLista(cols, 4, gira, false)...)
		}
	case "curtidas":
		linhas = append(linhas, a.painelCurtidas(cols, gira)...)
	case "probe":
		u := corta(strings.Join(a.urls, " "), bw-6)
		linhas = append(linhas, caixa(plataforma(a.urls[0]), linha{{padDir(u, bw-6), DM}}, bw, tx("botao"), true)...)
	case "ajustes":
		linhas = append(linhas, a.painelAjustes(cols)...)
	case "idioma":
		linhas = append(linhas, a.painelIdioma(cols)...)
	case "ferramentas":
		linhas = append(linhas, a.painelFerramentas(cols, gira)...)
	case "escolha":
		linhas = append(linhas, a.painelEscolha(cols, rows)...)
	case "itens":
		linhas = append(linhas, a.painelItens(cols, rows)...)
	case "baixando":
		if len(a.tarefas) == 1 {
			linhas = append(linhas, painelBaixando(a.tarefas[0], cols, gira)...)
		} else {
			a.linT = len(linhas)
			linhas = append(linhas, a.painelLista(cols, max(3, min(10, rows-16)), gira, true)...)
		}
	case "falta":
		linhas = append(linhas, linha{{tx("falta_tit", "x", a.falta), BD + RD}})
		if a.instalando != "" {
			linhas = append(linhas, linha{{tx("falta_vai", "x", a.instalando), DM}}, linha{}, linha{{gira + " ", ""}, {corta(a.passo, max(10, cols-8)), DM}})
			break
		}
		for _, l := range quebra(tx("falta_q", "mb", PESO_MB[a.falta]), max(10, min(cols-6, 62))) {
			linhas = append(linhas, linha{{l, DM}})
		}
		if a.aviso != "" {
			for _, l := range quebra(simplificar(a.aviso), max(10, min(cols-6, 62))) {
				linhas = append(linhas, linha{{l, ""}})
			}
		}
		linhas = append(append(linhas, linha{}), botao(tx("falta_sim", "x", a.falta))...)
	case "pronto":
		r := a.res
		topo := tx("pronto")
		if r.n > 1 {
			topo = tx("prontos", "ok", r.ok, "n", r.n)
		}
		linhas = append(linhas, linha{{topo, BD}, {tx("onde"), ""}}, linha{{cortaEsq(semCasa(r.arq), min(cols-4, 70)), DM}})
		if r.det != "" {
			linhas = append(linhas, linha{{r.det, DM}})
		}
		if r.erro != "" {
			ls := quebra("✗ "+r.erro, max(10, min(cols-4, 72)))
			if len(ls) > 4 {
				ls = append(ls[:3], corta(ls[3], larg(ls[3])-1))
			}
			for _, l := range ls {
				linhas = append(linhas, linha{{l, DM}})
			}
		}
		linhas = append(append(linhas, linha{}), botao(tx("outro"))...)
	default:
		for _, l := range quebra("✗ "+a.erro, max(10, min(cols-6, 72))) {
			linhas = append(linhas, linha{{l, BD}})
		}
	}

	// shortcuts, wrapped to the screen width
	linhas = append(linhas, linha{}, linha{})
	sep := seg{"  ·  ", DM}
	var atual linha
	if a.fase == "probe" {
		atual = linha{{gira + " ", ""}, {tx("abrindo"), DM}}
	}
	a.hs, a.rodape = a.atalhos(), len(linhas)
	for _, h := range a.hs {
		item := linha{{simplificar(h.k), ""}, {" " + h.rot, DM}}
		if len(atual) > 0 && larg(plano(append(append(slices.Clone(atual), sep), item...))) > cols-4 {
			linhas = append(linhas, atual)
			atual = nil
		}
		if len(atual) > 0 {
			atual = append(atual, sep)
		}
		atual = append(atual, item...)
	}
	return append(linhas, atual)
}

// MARGEM starts every row of the picker and of the settings; desenhar finds the clickable rows by it.
const MARGEM = "│  "

// MARGEM_Q starts the row of audio qualities.
const MARGEM_Q = "│ ♪ "

// MARGEM_E starts the rows of video formats.
const MARGEM_E = "│ ▪ "

func (a *App) painelEscolha(cols, rows int) []linha {
	info, ops := a.info, a.opcoes()
	if info == nil {
		info = &Info{}
	}
	cw, pw := min(cols-4, 80), 42
	lado := cw >= pw+24
	lw := pw
	if lado {
		lw = cw - pw - 3
	}
	var esq []linha
	tl := quebra(ou(a.nome, ou(info.Title, a.urls[0])), lw)
	for _, l := range tl[:min(4, len(tl))] {
		esq = append(esq, linha{{l, BD}})
	}
	esq = append(esq, linha{})
	var meta string
	if info.faixas != nil && info.Type == "playlist" {
		n := strconv.Itoa(len(info.faixas))
		if info.PlaylistCount > len(info.faixas) { // the public page stops at 100
			n = fmt.Sprintf("%s/%d", n, info.PlaylistCount)
		}
		meta = "▸ Spotify · " + tx("musicas", "n", n)
		if info.Duration > 0 {
			meta += " · " + hmsTela(info.Duration)
		}
	} else if info.Type == "playlist" {
		n := info.PlaylistCount
		if n == 0 {
			n = len(info.Entries)
		}
		meta = "▸ " + plataforma(a.urls[0]) + " · " + tx("videos", "n", n)
	} else if info.Type == "galeria" {
		n := strconv.Itoa(info.PlaylistCount)
		if info.PlaylistCount == MAX_FOTOS {
			n += "+"
		}
		meta = "▸ " + plataforma(a.urls[0]) + " · " + tx("imagens", "n", n)
	} else {
		var p []string
		for _, x := range []string{plataforma(a.urls[0]), map[bool]string{true: hmsTela(info.Duration)}[info.Duration > 0], info.Uploader} {
			if x != "" {
				p = append(p, x)
			}
		}
		meta = "▸ " + strings.Join(p, " · ")
	}
	for _, l := range quebra(meta, lw) {
		esq = append(esq, linha{{l, DM}})
	}
	escolhido := ou(itensDe(a.marc), Spec{Corte: a.corte}.corteTxt())
	if escolhido != "" {
		esq = append(esq, linha{{corta("▸ "+escolhido, lw), BD}})
	}
	if n := len(a.urls) - 1; n > 0 {
		s := ""
		if n > 1 {
			s = "s"
		}
		esq = append(esq, linha{{fmt.Sprintf("+%d link%s", n, s), DM}})
	}

	// panel: the tabs sit on the top border
	var abas linha
	for _, i := range a.abas() {
		nome := ABAS[CFG.Lingua][i]
		if len(abas) > 0 {
			abas = append(abas, seg{" ", ""})
		}
		est := DM
		if i == a.aba {
			est = BD
		}
		abas = append(abas, seg{nome, est})
	}
	usado := 3 + larg(plano(abas)) + 1
	dir := []linha{append(append(linha{{"╭─ ", DM}}, abas...), seg{" " + strings.Repeat("─", max(0, pw-usado-1)) + "╮", DM})}
	vis := max(3, min(10, rows-18))
	if a.aba == 0 { // room for the formats
		vis = max(3, min(8, rows-21))
	}
	sel := a.sel[a.aba]
	ini := max(0, min(sel-vis/2, len(ops)-vis))
	a.iniOp = ini
	iw := pw - 6
	for j := ini; j < min(len(ops), ini+vis); j++ {
		o := ops[j]
		marca, est := "  ", ""
		if j == sel {
			marca, est = "❯ ", BD
		}
		txt := corta(marca+o.ico+" "+o.rot, iw)
		desc, estD := "", DM
		if p := a.faltaPara(o); p != "" {
			o.desc = tx("sem", "x", p)
			est, estD = est+RD, RD
		}
		if larg(o.desc) <= iw-larg(txt)-2 {
			desc = o.desc
		}
		seta := " "
		if j == ini && ini > 0 {
			seta = "↑"
		} else if j == ini+vis-1 && j < len(ops)-1 {
			seta = "↓"
		}
		meio := strings.Repeat(" ", max(0, iw-larg(txt)-larg(desc)))
		dir = append(dir, linha{{MARGEM, DM}, {txt, est}, {meio, ""}, {desc, estD}, {" " + seta + "│", DM}})
	}
	divisa := func(tit string) linha {
		return linha{{"├─ " + tit + " " + strings.Repeat("─", max(0, pw-larg(tit)-5)) + "┤", DM}}
	}
	// a row of choices, the picked one inverted
	escolhas := func(margem string, nomes []string, qual string) linha {
		l := linha{{margem, DM}}
		for i, x := range nomes {
			if i > 0 {
				l = append(l, seg{" ", ""})
			}
			est := DM
			if x == qual {
				est = INV
			}
			l = append(l, seg{x, est})
		}
		return append(l, seg{strings.Repeat(" ", max(0, pw-1-larg(plano(l)))) + "│", DM})
	}
	if a.aba == 0 {
		dir = append(dir, divisa(tx("formato")), escolhas(MARGEM_E, VIDEOS[:9], VIDEOS[a.extV]), escolhas(MARGEM_E, VIDEOS[9:], VIDEOS[a.extV]))
	}
	if a.aba < 2 {
		tit := tx("kbps")
		if k := taxaFonte(a.audioFonte(false)); k > 0 { // more than this only makes the file bigger
			tit += fmt.Sprintf(" · original %.0f", k)
		}
		var nomes []string
		for _, q := range KBPS {
			nomes = append(nomes, nomeKbps(q))
		}
		dir = append(dir, divisa(tit), escolhas(MARGEM_Q, nomes, nomeKbps(a.kbps)))
	}
	dir = append(dir, linha{{"╰" + strings.Repeat("─", pw-2) + "╯", DM}})

	if !lado {
		return append(append(esq, linha{}), dir...)
	}
	var out []linha
	for i := range max(len(esq)+1, len(dir)) {
		var e linha
		if i > 0 && i <= len(esq) { // title starts one row down, like yoinks
			e = esq[i-1]
		}
		l := append(slices.Clone(e), seg{strings.Repeat(" ", max(0, lw-larg(plano(e))+3)), ""})
		if i < len(dir) {
			l = append(l, dir[i]...)
		} else {
			l = append(l, seg{strings.Repeat(" ", pw), ""})
		}
		out = append(out, l)
	}
	return out
}

func (pr progTela) processando() bool {
	d := pr.dados
	return pr.conv != "" || (d != nil && d.total > 0 && d.feito >= d.total && (pr.parte >= 1 || pr.umaParte))
}

// painelLista: one row per download, at most vis of them.
func (a *App) painelLista(cols, vis int, gira string, marcada bool) []linha {
	const lb, ls = 12, 22 // bar and status widths
	lt := max(12, min(cols-4, 84)-lb-ls-6)
	n := len(a.tarefas)
	ini := max(0, n-vis) // the newest ones, or around the selected row
	if marcada {
		ini = max(0, min(a.selT-vis/2, n-vis))
	}
	a.iniT, a.nT = ini, min(n, vis)
	var out []linha
	for i := ini; i < min(n, ini+vis); i++ {
		tf := a.tarefas[i]
		pr, d := tf.prog, tf.prog.dados
		k, st := 0, tx("comecando")
		switch {
		case tf.terminou && tf.res.ok:
			k, st = lb, "✓"
		case tf.terminou:
			st = "✗ " + ou(tf.res.erro, t("falhou"))
		case !tf.rodando:
			st = tx("na_fila")
		case pr.busca:
			st = gira + " " + tx("procurando")
		case tf.parando:
			k, st = lb, gira+" "+tx("salvando")
		case pr.grav != "" && pr.conv == "":
			st = gira + " " + pr.grav
		case pr.processando():
			k, st = lb, gira+" "+tx("processando")
		case pr.arqs > 0:
			st = gira + " " + t("arquivos", "n", pr.arqs)
		case d != nil && d.total > 0:
			frac := min(1, d.feito/d.total)
			k, st = int(frac*lb+0.5), fmt.Sprintf("%3d%%", int(frac*100+0.5))
			if d.vel > 0 {
				st += "  " + tam(d.vel) + "/s"
			}
		case d != nil:
			st = tam(d.feito)
		}
		marca, est := "  ", DM
		if marcada && i == a.selT {
			marca, est = "❯ ", BD
		}
		rot := corta(" · "+semTam(pr.rot), min(23, lt-6))
		nome := corta(pr.titulo, max(4, lt-larg(rot))) + rot
		out = append(out, linha{{marca, BD}, {padDir(nome, lt), est}, {"  ", ""}, {strings.Repeat("━", k), BD},
			{strings.Repeat("─", lb-k), DM}, {"  ", ""}, {padDir(corta(simplificar(st), ls), ls), est}})
	}
	if n > vis {
		out = append(out, linha{{fmt.Sprintf("%d/%d", n-a.ativas(), n), DM}})
	}
	return out
}

func painelBaixando(tf *tarefa, cols int, gira string) []linha {
	pr := tf.prog
	out := []linha{{{corta(pr.titulo, max(8, min(42, cols-larg(pr.rot)-7))) + " · " + pr.rot, DM}}, {}}
	d := pr.dados
	switch {
	case pr.busca:
		out = append(out, linha{{strings.Repeat("─", 30), DM}}, linha{}, linha{{gira + " ", ""}, {tx("procurando"), DM}})
	case tf.parando && pr.conv == "":
		out = append(out, linha{{strings.Repeat("━", 30), BD}, {" 100%", ""}}, linha{}, linha{{gira + " ", ""}, {tx("salvando"), DM}})
	case pr.grav != "" && pr.conv == "":
		msg := ""
		if pr.vivo {
			msg = tx("gravando")
		}
		out = append(out, linha{{gira + " ", ""}, {pr.grav, BD}}, linha{}, linha{{ou(msg, " "), DM}})
	case pr.processando():
		msg := tx("processando")
		if pr.conv != "" {
			msg = t("convertendo", "x", pr.conv)
		}
		out = append(out, linha{{strings.Repeat("━", 30), BD}, {" 100%", ""}}, linha{}, linha{{gira + " ", ""}, {msg, DM}})
	case pr.arqs > 0:
		out = append(out, linha{{gira + " ", ""}, {t("arquivos", "n", pr.arqs), DM}}, linha{}, linha{})
	case d != nil && d.total > 0:
		frac := min(1, d.feito/d.total)
		k := int(frac*30 + 0.5)
		var meta []string
		if pr.parte > 0 {
			meta = append(meta, tx("parte", "n", pr.parte+1))
		}
		vel := ""
		if d.vel > 0 {
			vel = "  " + tam(d.vel) + "/s"
		}
		if d.eta > 0 {
			meta = append(meta, tx("resta", "x", hmsTela(d.eta)))
		}
		out = append(out, linha{{strings.Repeat("━", k), BD}, {strings.Repeat("─", 30-k), DM}, {fmt.Sprintf(" %3d%%", int(frac*100+0.5)), ""}, {padDir(vel, 13), BD}}, // fixed width, or the bar jumps
			linha{}, linha{{ou(strings.Join(meta, "  ·  "), " "), DM}})
	case d != nil:
		out = append(out, linha{{gira + " ", ""}, {tam(d.feito), DM}}, linha{}, linha{})
	default:
		out = append(out, linha{{strings.Repeat("─", 30), DM}, {"   0%", ""}}, linha{}, linha{{gira + " ", ""}, {tx("comecando"), DM}})
	}
	return out
}

func (a *App) desenhar() {
	tl := tamanhoTela()
	cols, rows := tl.cols, tl.rows
	linhas := a.quadro(cols, rows)
	topo := (rows - len(linhas)) / 2
	if topo < 0 { // too short a window: lose the logo, not the shortcuts
		topo = rows - len(linhas)
	}
	// clickable text -> its key and the cells around it that also count (the frame of a button)
	type alvo struct {
		k        string
		alt, lar int
	}
	alvos := map[string]alvo{}
	if a.fase == "input" || a.fase == "pronto" {
		alvos = map[string]alvo{"  " + tx("botao") + "  ": {"\r", 1, 0}, tx("outro"): {"\r", 1, 4},
			tx("clip"): {"\t", 0, 0}, tx("clip_ok"): {"\r", 0, 0}}
	}
	if a.fase == "curtidas" {
		alvos["  "+a.botaoCurtidas()+"  "] = alvo{"\r", 1, 0}
		outra := "sp_aba_conta"
		if a.curtConta {
			outra = "sp_aba_arq"
		}
		alvos[t(outra)] = alvo{"\t", 0, 0}
	}
	if a.fase == "falta" {
		alvos[tx("falta_sim", "x", a.falta)] = alvo{"\r", 1, 4}
	}
	ajustes := slices.Contains(ABAS_AJ, a.fase)
	abas, op := []string(nil), 0
	if a.fase == "itens" {
		op = a.iniOp
	} else if a.fase == "escolha" {
		abas, op = ABAS[CFG.Lingua], a.iniOp
	} else if ajustes {
		abas = abasAjustes()
	}
	a.botoes = a.botoes[:0]
	h := 0                                          // next shortcut to find
	if len(a.ultimo) != rows || a.ultCols != cols { // resized: the terminal moved things around
		a.ultimo, a.ultCols = make([]string, rows), cols
	}
	var sb strings.Builder
	for r := range rows {
		var l linha
		if i := r - topo; i >= 0 && i < len(linhas) {
			l = linhas[i]
		}
		pad := max(0, (cols-larg(plano(l)))/2)
		x := pad + 1
		naQ, naE := false, false
		if i := r - topo - a.linT; i >= 0 && i < a.nT {
			a.botoes = append(a.botoes, area{r + 1, r + 1, x, x + larg(plano(l)) - 1, fmt.Sprintf("tar:%d", a.iniT+i)})
		}
		for i, s := range l {
			fim := x + larg(s.t) - 1
			naQ, naE = naQ || s.t == MARGEM_Q, naE || s.t == MARGEM_E
			if naE && slices.Contains(VIDEOS, s.t) {
				a.botoes = append(a.botoes, area{r + 1, r + 1, x, fim, "ext:" + s.t})
			}
			if naQ && slices.ContainsFunc(KBPS, func(q int) bool { return s.t == nomeKbps(q) }) {
				a.botoes = append(a.botoes, area{r + 1, r + 1, x, fim, "kbps:" + s.t})
			}
			if (a.fase == "escolha" || a.fase == "itens" || ajustes) && s.t == MARGEM {
				a.botoes = append(a.botoes, area{r + 1, r + 1, x, x + larg(plano(l[i:])) - 1, fmt.Sprintf("op:%d", op)})
				op++
			}
			if n := slices.Index(abas, s.t); n >= 0 && i > 0 { // i 0 is the video title
				a.botoes = append(a.botoes, area{r + 1, r + 1, x, fim, fmt.Sprintf("aba:%d", n)})
			}
			if b, ok := alvos[s.t]; ok {
				a.botoes = append(a.botoes, area{r + 1 - b.alt, r + 1 + b.alt, x - b.lar, fim + b.lar, b.k})
			}
			if r-topo >= a.rodape && h < len(a.hs) && s.t == simplificar(a.hs[h].k) {
				k, ok := TECLA[a.hs[h].k]
				if !ok {
					k = a.hs[h].k
				}
				if k != "" {
					a.botoes = append(a.botoes, area{r + 1, r + 1, x, fim + larg(l[i+1].t), k})
				}
				h++
			}
			x += larg(s.t)
		}
		s := simplificar(fmt.Sprintf("\033[%d;1H\033[2K%s%s", r+1, strings.Repeat(" ", pad), pinta(l)))
		if s != a.ultimo[r] { // only the rows that changed, or the logo would redraw everything
			sb.WriteString(s)
			a.ultimo[r] = s
		}
	}
	if sb.Len() > 0 {
		os.Stdout.WriteString(sb.String())
	}
}

var SEQ = map[string]string{"\x1b[A": "up", "\x1b[B": "down", "\x1b[C": "right", "\x1b[D": "left",
	"\x1b[Z": "stab", "\x1bOA": "up", "\x1bOB": "down", "\x1bOC": "right", "\x1bOD": "left"}

// separar turns raw terminal input into keys; an unfinished sequence is returned as resto.
func separar(s string) (ks []string, resto string) {
	for len(s) > 0 {
		if strings.HasPrefix(s, "\x1b[200~") { // bracketed paste
			fim := strings.Index(s, "\x1b[201~")
			if fim < 0 {
				return ks, s
			}
			ks = append(ks, "colar:"+s[6:fim])
			s = s[fim+6:]
			continue
		}
		if strings.HasPrefix(s, "\x1b[<") { // SGR mouse: ESC[<button;x;y M (press) or m (release)
			fim := strings.IndexAny(s, "Mm")
			if fim < 0 {
				return ks, s
			}
			var b, x, y int
			fmt.Sscanf(s[3:fim], "%d;%d;%d", &b, &x, &y)
			switch {
			case s[fim] == 'M' && b == 0:
				ks = append(ks, fmt.Sprintf("clique:%d:%d", x, y))
			case b == 64:
				ks = append(ks, "roda:up")
			case b == 65:
				ks = append(ks, "roda:down")
			}
			s = s[fim+1:]
			continue
		}
		if s[0] == 0x1b && len(s) > 1 && (s[1] == '[' || s[1] == 'O') {
			j := 2
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == ';') {
				j++
			}
			if j >= len(s) {
				return ks, s
			}
			if k, ok := SEQ[s[:j+1]]; ok {
				ks = append(ks, k)
			} // other sequences (F keys, delete…) are ignored
			s = s[j+1:]
			continue
		}
		if !utf8.FullRuneInString(s) { // a letter cut by the end of the read
			return ks, s
		}
		_, n := utf8.DecodeRuneInString(s)
		k := s[:n]
		switch k {
		case "\x7f":
			k = "\x08"
		case "\n":
			k = "\r"
		}
		ks = append(ks, k)
		s = s[n:]
	}
	return ks, ""
}

func lerTeclas() chan []string {
	ch := make(chan []string, 64)
	go func() {
		buf, resto := make([]byte, 8192), ""
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(ch)
				return
			}
			var ks []string
			ks, resto = separar(resto + string(buf[:n]))
			if len(ks) > 0 {
				ch <- ks
			}
		}
	}()
	return ch
}

func entrar() {
	modoCru(true)
	os.Stdout.WriteString("\033[?1049h\033[?25l\033[?2004h\033[?1000h\033[?1006h") // + mouse clicks (SGR)
}

func sairTela() {
	os.Stdout.WriteString("\033[?1006l\033[?1000l\033[?2004l\033[?25h\033[?1049l")
	modoCru(false)
}

// loopTela runs the app: draw, wait for keys, handle them. proximas gives the next keys
// (the real keyboard, or a script in the tests).
func loopTela(a *App, proximas func(time.Duration) ([]string, bool), desenha bool) {
	for {
		a.mu.Lock()
		if desenha {
			a.desenhar()
		}
		a.mu.Unlock()
		ks, vivo := proximas(80 * time.Millisecond)
		if !vivo {
			return
		}
		a.mu.Lock()
		// a burst of keys into an empty box is a paste: a link goes straight to download
		colou := a.fase == "input" && a.texto == "" && ((len(ks) > 8 && utf8.RuneCountInString(ks[0]) == 1) || (len(ks) > 0 && strings.HasPrefix(ks[0], "colar:")))
		for _, k := range ks {
			if colou && k == "\r" { // one link per line: keep them apart
				a.texto += " "
				continue
			}
			if !a.tecla(k) {
				a.mu.Unlock()
				return
			}
		}
		if colou && ehURL(strings.TrimSpace(a.texto)) {
			a.texto = strings.TrimSpace(a.texto)
			a.enviar()
		}
		a.mu.Unlock()
	}
}

func rodarTela() {
	if !garantir("yt-dlp", "ffmpeg") {
		return
	}
	a := novoApp()
	entrar()
	go a.verVersao(API_WEBD)
	ch := lerTeclas()
	loopTela(a, func(espera time.Duration) ([]string, bool) {
		select {
		case ks, ok := <-ch:
			return ks, ok
		case <-time.After(espera):
			return nil, true
		}
	}, true)
	a.mu.Lock()
	a.saindo = true
	a.cancelar()
	a.apagarInfo()
	a.mu.Unlock()
	fim := make(chan struct{})
	go func() { a.fimT.Wait(); close(fim) }()
	select { // lets the canceled downloads delete their half-written files
	case <-fim:
	case <-time.After(2 * time.Second):
	}
	sairTela()
	if gravando() > 0 {
		fmt.Printf("  %s%s%s\n", DM, tx("salvando"), R)
		esperarVivos(2 * time.Minute)
	}
	fmt.Printf("  %s%s%s\n", DM, t("tchau"), R)
}
