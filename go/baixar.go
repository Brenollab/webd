package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The children running now, so webd can end them when it closes (on Windows the job does it).
var (
	travaFilhos sync.Mutex
	filhos      = map[*os.Process]bool{}
)

func registrar(p *os.Process) { travaFilhos.Lock(); filhos[p] = true; travaFilhos.Unlock() }
func soltar(p *os.Process)    { travaFilhos.Lock(); delete(filhos, p); travaFilhos.Unlock() }

func matarTodos() {
	travaFilhos.Lock()
	defer travaFilhos.Unlock()
	for p := range filhos {
		matarArvore(p)
		delete(filhos, p)
	}
}

func rodarFilho(c *exec.Cmd, cb evento) error {
	if err := c.Start(); err != nil {
		return err
	}
	registrar(c.Process)
	defer soltar(c.Process)
	if cb != nil { // so a cancel can stop it
		cb("proc", c.Process)
		defer cb("fim", c.Process)
	}
	return c.Wait()
}

// evento: download progress sent to the full-screen UI.
type evento func(ev string, dado any)

type progresso struct{ feito, total, vel, eta float64 }

type resultado struct {
	ok       bool
	titulo   string
	arquivos []string
	erro     string
	tentar   bool        // some error is worth a try with deno
	nota     string      // said along with the success
	semLeg   string      // why a caption was refused
	ids      []string    // what yt-dlp calls each file's video, in the order of arquivos
	proc     *os.Process // still in vivos: a live that stopped halfway, with its file to be saved
}

func num(x string) float64 {
	f, err := strconv.ParseFloat(x, 64)
	if err != nil {
		return 0
	}
	return f
}

// iniciar starts a child with stdout and stderr merged into one line reader.
func iniciar(c *exec.Cmd, cb evento) (*bufio.Scanner, error) {
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.Stdout, c.Stderr = pw, pw
	err = c.Start()
	pw.Close()
	if err != nil {
		pr.Close()
		return nil, err
	}
	registrar(c.Process)
	if cb != nil {
		cb("proc", c.Process)
	}
	sc := bufio.NewScanner(pr)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	sc.Split(linhasCR)
	return sc, nil
}

// rodarYtdlp runs yt-dlp and draws one progress line (or sends events to cb). outro runs each time
// one video of several is ready and the next one starts.
func rodarYtdlp(cmd []string, quieto bool, cb evento, outro func(resultado)) resultado {
	c := comando(cmd[0], cmd[1:]...)
	sc, err := iniciar(c, cb)
	if err != nil {
		return resultado{erro: err.Error()}
	}
	var r resultado
	vivo, gravou, id := false, false, ""
	for sc.Scan() {
		linha := strings.TrimRight(sc.Text(), "\r ")
		x, ehTempo := lerTempo(linha)
		switch {
		case ehTempo:
			if vivo && !gravou {
				gravou = true
				marcarVivo(c.Process, true)
			}
			if cb != nil {
				cb("tempo", x)
			} else if !quieto {
				aviso := ""
				if vivo {
					aviso = "  ·  " + t("live_parar")
				}
				fmt.Printf("\r    %s%s%s%s\033[K", DM, x, aviso, R)
			}
		case strings.HasPrefix(linha, "@V"):
			if vivo = linha == "@VTrue"; cb != nil {
				cb("vivo", vivo)
			}
		case strings.HasPrefix(linha, "@A"):
			id = linha[2:]
			if site, resto, ok := strings.Cut(id, " "); ok { // as in yt-dlp's own archive
				id = strings.ToLower(site) + " " + resto
			}
		case strings.HasPrefix(linha, "@T"):
			if len(r.arquivos) > 0 {
				outro(r)
			}
			if r.titulo != "" && !quieto {
				nome := r.titulo
				if len(r.arquivos) > 0 {
					nome = filepath.Base(r.arquivos[len(r.arquivos)-1])
				}
				okLinha(nome)
			}
			r.titulo = linha[2:]
			if cb != nil {
				cb("titulo", r.titulo)
			} else if !quieto {
				fmt.Printf("  %s%s%s\n", BD, r.titulo, R)
			}
		case strings.HasPrefix(linha, "@P") && (cb != nil || !quieto):
			p := strings.Split(linha[2:], "|")
			for len(p) < 5 {
				p = append(p, "")
			}
			d := progresso{num(p[0]), num(p[1]), num(p[3]), num(p[4])}
			if d.total == 0 {
				d.total = num(p[2])
			}
			if cb != nil {
				cb("progresso", d)
			} else {
				barra(d.feito, d.total, d.vel, d.eta)
			}
		case strings.HasPrefix(linha, "@F"):
			r.arquivos, r.ids = append(r.arquivos, linha[2:]), append(r.ids, id)
		case strings.Contains(linha, "Unable to download video subtitles"):
			_, r.semLeg, _ = strings.Cut(linha, "': ")
		case strings.Contains(linha, "ERROR:"):
			r.erro = strings.TrimSpace(strings.SplitN(linha, "ERROR:", 2)[1])
			r.tentar = r.tentar || RETENTAR.MatchString(r.erro)
		}
	}
	r.ok = c.Wait() == nil
	soltar(c.Process)
	if gravou && !r.ok {
		r.proc = c.Process
	} else if gravou {
		marcarVivo(c.Process, false)
	}
	if cb != nil {
		cb("fim", c.Process)
	}
	return r
}

func baseGaleria(nav string) (cmd []string) {
	// its cache (logins, cookies) goes to webd's folder instead of AppData
	if os.MkdirAll(CACHE, 0o755) == nil {
		cfg := filepath.Join(CACHE, "gallery-dl.json")
		b, _ := json.Marshal(map[string]any{"cache": map[string]string{"file": filepath.Join(CACHE, "gallery-dl.sqlite3")},
			"output": map[string]string{"stdout": "utf-8", "stderr": "utf-8"}}) // or the saved paths lose letters
		if os.WriteFile(cfg, b, 0o644) == nil {
			cmd = append(cmd, "-c", cfg)
		}
	}
	return append(cmd, login(nav)...)
}

func rodarGaleria(s Spec, url, pasta string, quieto bool, cb evento) resultado {
	cmd := append(baseGaleria(s.Nav), "--sleep-request", "0.5")
	if s.N > 0 {
		cmd = append(cmd, "--range", fmt.Sprintf("1-%d", s.N))
	}
	if n := CFG.LimiteVelocidade; n > 0 {
		cmd = append(cmd, "--limit-rate", fmt.Sprintf("%dM", n))
	}
	extras := [][2]string{{"zip", "--zip"}, {"cbz", "--cbz"}, {"meta", "--write-metadata"},
		{"refazer", "--no-skip"}}
	for _, e := range extras {
		if s.Mods[e[0]] {
			cmd = append(cmd, e[1])
		}
	}
	if s.Mods["grandes"] {
		cmd = append(cmd, "--filesize-min", "100k")
	}
	if !quieto {
		fmt.Printf("  %s%s%s\n", BD, url, R)
	}
	alvos := s.Fotos
	if len(alvos) == 0 {
		alvos = []string{url}
		cmd = append(cmd, "-d", pasta)
	} else {
		if s.N > 0 {
			alvos = alvos[:min(s.N, len(alvos))]
		}
		cmd = append(cmd, "-D", filepath.Join(pasta, "Reddit", nomeArq(s.Nome)))
	}
	c := comando(ou(achar("gallery-dl"), "gallery-dl"), append(cmd, alvos...)...)
	sc, err := iniciar(c, cb)
	if err != nil {
		return resultado{erro: err.Error()}
	}
	n, erro, ultimo := 0, "", ""
	for sc.Scan() {
		linha := strings.TrimPrefix(strings.TrimSpace(sc.Text()), "# ") // "# " marks one that was already there
		if strings.Contains(linha, "][error]") {
			p := strings.SplitN(linha, "]", 3)
			erro = strings.TrimSpace(p[len(p)-1])
		} else if linha != "" && !strings.HasPrefix(linha, "[") {
			n, ultimo = n+1, linha
			if cb != nil {
				cb("galeria", n)
			} else if !quieto {
				fmt.Printf("\r    %s↓ %s%s\033[K", DM, t("arquivos", "n", n), R)
			}
		}
	}
	fim := c.Wait() == nil
	ok := n > 0 && (fim || erro != "") // one broken picture must not fail the rest
	if fim && n == 0 {
		erro = ou(erro, t("nao_tem"))
	}
	soltar(c.Process)
	if cb != nil {
		cb("fim", c.Process)
	}
	// the UI points at what was saved (the zip, the only picture or the folder); the CLI shows the count
	arq := t("arquivos", "n", n)
	if cb != nil && ultimo != "" {
		arq = ultimo
		dir := filepath.Dir(ultimo)
		if n > 1 {
			arq = dir
		}
		for _, e := range []string{"zip", "cbz"} {
			if _, err := os.Stat(dir + "." + e); err == nil && s.Mods[e] {
				arq = dir + "." + e
			}
		}
	}
	return resultado{ok: ok, titulo: url, arquivos: []string{arq}, erro: erro}
}

// executar downloads one link with a spec. Tries the fastest way first: cached probe info,
// then a fresh run, then with deno solving the JavaScript challenge.
func executar(s Spec, url, pasta string, quieto bool, cb evento, info string, cancelado func() bool) resultado {
	inicio := time.Now().Add(-2 * time.Second)
	var r resultado
	if cancelado == nil {
		cancelado = func() bool { return false }
	}
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return resultado{erro: t("pasta_nao") + ": " + pasta}
	}
	if reDRM.MatchString(url) {
		return resultado{erro: t("drm")}
	}
	if p := lerReddit(url); p != nil {
		switch {
		case p.erro != "":
			return resultado{erro: t(p.erro)}
		case s.Tipo == "galeria" && p.url == "":
			s.Fotos, s.Nome = p.fotos, p.titulo
		case p.url == "":
			return resultado{erro: t("rd_fotos")}
		default:
			url, s.Nome = p.url, ou(s.Nome, p.titulo)
		}
	}
	if s.Tipo != "galeria" && reLinkLista.MatchString(url) { // a playlist, even without the word
		s.Mods = maps.Clone(s.Mods)
		s.Mods["playlist"] = true
	}
	// a single download is finished apart and only then handed over: yt-dlp would take an old file with
	// the same name (another quality, another video) as this one, already done
	destino, aparte := pasta, s.Temp != "" && !s.Mods["playlist"] && s.Tipo != "galeria" && s.Tipo != "tr"
	if aparte {
		pasta = filepath.Join(s.Temp, "pronto")
		os.RemoveAll(pasta)
		os.MkdirAll(pasta, 0o755)
	}
	if s.Tipo == "galeria" {
		r = rodarGaleria(s, url, pasta, quieto, cb)
	} else {
		type jeito struct {
			info   string
			rapido bool
		}
		rap := CFG.ModoRapido
		var jeitos []jeito
		if info != "" {
			jeitos = append(jeitos, jeito{info, rap})
		}
		jeitos = append(jeitos, jeito{"", rap})
		if rap {
			jeitos = append(jeitos, jeito{"", false})
		}
		var conv *conversao
		var antes resultado // what earlier tries got from a playlist
		var entregues, jaTem []string
		chave, lista := "", s.Mods["playlist"] && (s.Tipo == "video" || s.Tipo == "audio")
		if lista {
			if CFG.GuardarHistorico {
				chave = chaveBaixados(s, url, pasta)
			}
			if s.Pular, jaTem = jaBaixados(chave); s.Pular != "" {
				defer os.Remove(s.Pular)
			}
		}
		for i, j := range jeitos {
			var cmd []string
			cmd, conv = cmdYtdlp(s, url, pasta, j.info, j.rapido)
			r = rodarYtdlp(cmd, quieto, cb, func(rp resultado) {
				if aparte && conv == nil { // the link had several: what is ready must survive a cancel
					ja, _ := entregar(pasta, destino)
					entregues = append(entregues, ja...)
				}
				if chave != "" && conv == nil {
					guardarBaixados(chave, rp.ids, rp.arquivos)
				}
			})
			if r.proc != nil { // a live that was stopped, or dropped
				defer marcarVivo(r.proc, false)
				if !cancelado() {
					if r.arquivos = salvarLive(s, pasta, cb); len(r.arquivos) == 0 {
						r.erro = t("live_nada")
					}
				}
				break // never again: it would start another recording
			}
			if lista && !r.ok && r.tentar && len(r.arquivos) > 0 && i < len(jeitos)-1 && s.Pular != "" && !cancelado() { // only what was refused
				antes.arquivos, antes.ids = append(antes.arquivos, r.arquivos...), append(antes.ids, r.ids...)
				continue
			}
			// cached media links expire, so any failure there retries fresh
			if r.ok || len(r.arquivos) > 0 || cancelado() || (j.info == "" && !RETENTAR.MatchString(r.erro)) {
				break
			}
		}
		r.arquivos, r.ids = append(antes.arquivos, r.arquivos...), append(antes.ids, r.ids...)
		if lista && r.ok && len(r.arquivos)+len(jaTem) == 0 {
			r.ok, r.erro = false, t(map[bool]string{true: "itens_fora", false: "nao_tem"}[s.Itens != ""])
		}
		if len(r.arquivos) > 0 && !cancelado() { // one private video must not fail the rest of a playlist
			if r.ok || len(r.arquivos) == 1 && !s.Mods["playlist"] {
				r.erro = ""
			}
			r.ok = true
		}
		if r.ok && conv != nil && !fechando.Load() {
			if cb != nil {
				cb("convertendo", conv.ext)
			}
			var novos []string
			for _, a := range r.arquivos {
				if n := converter(a, conv.ext, conv.tentativas, s.Abr, quieto, cb); n != "" {
					novos = append(novos, n)
				} else {
					r.ok, r.erro = false, t("convertendo", "x", conv.ext)+" "+t("falhou")
				}
			}
			r.arquivos = novos
		}
		if chave != "" && len(r.arquivos) > 0 && (conv == nil || r.ok) {
			guardarBaixados(chave, r.ids, r.arquivos)
		} else if chave != "" && r.ok && len(jaTem) > 0 {
			r.arquivos, r.nota = jaTem[:1], t("ja_tem")
		}
		if r.ok && (s.Tipo == "desc" || s.Tipo == "comentarios" && s.Ext != "json") {
			if r.arquivos = paraTexto(s.Tipo, pasta, inicio); len(r.arquivos) == 0 {
				r.ok, r.erro = false, ou(r.erro, t("nao_tem"))
			}
		}
		if r.ok && aparte && s.Mods["capitulos"] && !cancelado() {
			r.nota = arrumarCapitulos(pasta, s.Tipo == "audio" && CFG.AudioCapaETags, cb)
		}
		if r.ok && s.Tipo == "tr" {
			if r.arquivos = converterTranscricoes(s.Trf, pasta, inicio); len(r.arquivos) == 0 {
				r.ok, r.erro = false, ou(r.erro, r.semLeg, t("sem_legenda"))
			}
		}
		if r.ok && aparte && !cancelado() {
			var erro string
			r.arquivos, erro = entregar(pasta, destino)
			r.arquivos = append(entregues, r.arquivos...)
			if r.erro = ou(erro, r.erro); erro != "" || len(r.arquivos) == 0 {
				r.ok = false
				r.erro = ou(r.erro, r.semLeg, t(map[bool]string{true: "sem_legenda", false: "nao_tem"}[s.Tipo == "legenda"]))
			}
		}
	}
	if r.ok && r.semLeg != "" {
		r.nota = ou(r.nota, t("falta_leg", "x", explicar(r.semLeg)))
	}
	r.erro = explicar(r.erro)
	return r
}

var travaEntrega sync.Mutex // two downloads must not pick the same free name

// entregar moves what a download made to its folder. An older file with the same name stays, unless
// the settings say to replace it.
func entregar(de, para string) (feitos []string, erro string) {
	travaEntrega.Lock()
	defer travaEntrega.Unlock()
	itens, _ := os.ReadDir(de)
	for _, it := range itens {
		alvo := filepath.Join(para, it.Name())
		ext := filepath.Ext(alvo)
		if it.IsDir() {
			ext = ""
		}
		for i := 2; CFG.Repetido == "copia" && existe(alvo); i++ {
			alvo = filepath.Join(para, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(it.Name(), ext), i, ext))
		}
		if err := mover(filepath.Join(de, it.Name()), alvo); err != nil {
			erro = err.Error()
			continue
		}
		feitos = append(feitos, alvo)
	}
	return
}

// mover: a rename, or a copy when the folder is on another drive. A folder joins the one already there.
func mover(de, para string) error {
	if os.Rename(de, para) == nil {
		return nil
	}
	if itens, err := os.ReadDir(de); err == nil {
		err = os.MkdirAll(para, 0o755)
		for _, it := range itens {
			if e := mover(filepath.Join(de, it.Name()), filepath.Join(para, it.Name())); e != nil {
				err = e
			}
		}
		return err
	}
	src, err := os.Open(de)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(para)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if e := dst.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(para)
	}
	return err // the caller deletes the temporary folder
}

// pastaTemp: where the pieces of one download wait; the same request finds them again and resumes.
func pastaTemp(url, pedido string) string {
	soma := sha256.Sum256([]byte(url + "|" + pedido))
	return filepath.Join(CACHE, "parcial", hex.EncodeToString(soma[:6]))
}

// limparVelhos drops the pieces of failed downloads nobody resumed in a week, and the probes a
// closed window left behind.
func limparVelhos() {
	itens, _ := os.ReadDir(filepath.Join(CACHE, "parcial"))
	for _, it := range itens {
		if i, err := it.Info(); err == nil && time.Since(i.ModTime()) > 7*24*time.Hour {
			os.RemoveAll(filepath.Join(CACHE, "parcial", it.Name()))
		}
	}
	itens, _ = os.ReadDir(CACHE)
	for _, it := range itens {
		if i, err := it.Info(); err == nil && strings.HasPrefix(it.Name(), "webd-") && time.Since(i.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(CACHE, it.Name()))
		}
	}
}

// reDRM: services whose films are all locked. Their pages have a trailer, which is not what was asked.
var reDRM = regexp.MustCompile(`(?i)^(?:https?://)?(?:[\w-]+\.)*(?:netflix|primevideo|disneyplus|hbomax|max|hulu|paramountplus)\.com/|^(?:https?://)?tv\.apple\.com/`)

// reNavTrancado: Chrome, Edge and the like lock their cookies on Windows.
var reNavTrancado = regexp.MustCompile(`(?i)could not copy .* cookie database|failed to decrypt with DPAPI|could not find .* cookies database`)

// errosComuns: what yt-dlp says, and the text that explains it. The first match wins.
var errosComuns = []struct {
	re    *regexp.Regexp
	chave string
}{
	{regexp.MustCompile(`(?i)getaddrinfo failed|Failed to resolve|Name or service not known|name resolution|No address associated`), "e_internet"},
	{regexp.MustCompile(`HTTP Error 429|Too Many Requests`), "e_muitos"},
	{regexp.MustCompile(`(?i)No space left on device`), "e_disco"},
	{regexp.MustCompile(`(?i)in your country|from your location|geo.?restrict|IP address is blocked`), "e_pais"},
	{regexp.MustCompile(`(?i)private video|video is private`), "e_privado"},
	{regexp.MustCompile(`(?i)members.only|join this channel|premium members`), "e_membros"},
	{regexp.MustCompile(`(?i)not currently live|is offline`), "e_offline"},
	{regexp.MustCompile(`(?i)will begin in|premieres in`), "e_futuro"},
	{regexp.MustCompile(`(?i)no video could be found in this tweet|there is no video in this post`), "e_semvideo"},
	{regexp.MustCompile(`(?i)video is unavailable|video unavailable|no longer available|has been removed|HTTP Error (?:404|410)|404 Not Found`), "e_sumiu"},
	{regexp.MustCompile(`^Unsupported URL`), "e_site"},
}

// explicar swaps yt-dlp's raw errors for what happened and what to do about it.
func explicar(erro string) string {
	if reNavTrancado.MatchString(erro) {
		return t("nav_trancado")
	}
	if strings.HasPrefix(erro, "[DRM]") || strings.Contains(erro, "is DRM protected") {
		return t("drm")
	}
	if strings.Contains(erro, "not a bot") {
		return t("robo")
	}
	for _, e := range errosComuns {
		if e.re.MatchString(erro) {
			return t(e.chave)
		}
	}
	if strings.Contains(erro, "confirm you") || strings.Contains(erro, "--cookies") {
		return t("pede_login")
	}
	// sites change every few weeks and only a new yt-dlp follows them
	if st, err := os.Stat(achar("yt-dlp")); erro != "" && err == nil && time.Since(st.ModTime()) > 30*24*time.Hour {
		return erro + "  ·  " + t("yt_velho")
	}
	return erro
}

func converter(arq, ext string, tentativas [][]string, abr string, quieto bool, cb evento) string {
	if strings.EqualFold(filepath.Ext(arq), "."+ext) || !existe(arq) {
		return arq
	}
	dst := strings.TrimSuffix(arq, filepath.Ext(arq)) + "." + ext
	if !quieto && cb == nil {
		fmt.Printf("\r    %s%s%s\033[K", DM, t("convertendo", "x", ext), R)
	}
	for _, args := range tentativas {
		args = append([]string{}, args...)
		if abr != "" {
			for i := range args {
				if (args[i] == "-b:a" || args[i] == "-q:a") && i+1 < len(args) {
					args = append(args[:i], args[i+2:]...)
					break
				}
			}
			if args[0] == "-c" { // copy
				args = append(args, "-c:a", "aac")
			}
			args = append(args, "-b:a", abr)
		}
		c := comando(achar("ffmpeg"), append(append([]string{"-y", "-v", "error", "-i", arq}, args...), dst)...)
		if rodarFilho(c, cb) == nil {
			os.Remove(arq)
			return dst
		}
	}
	os.Remove(dst)
	return ""
}

func hms(seg float64) string {
	s := int(seg)
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s%3600/60, s%60)
}

type trecho struct {
	ini   float64
	texto string
}

func trechosJSON3(arq string) ([]trecho, error) {
	b, err := os.ReadFile(arq)
	if err != nil {
		return nil, err
	}
	var d struct {
		Events []struct {
			T    float64 `json:"tStartMs"`
			Segs []struct {
				U string `json:"utf8"`
			} `json:"segs"`
		} `json:"events"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	var out []trecho
	for _, ev := range d.Events {
		var sb strings.Builder
		for _, s := range ev.Segs {
			sb.WriteString(s.U)
		}
		if txt := strings.Join(strings.Fields(sb.String()), " "); txt != "" {
			out = append(out, trecho{ev.T / 1000, txt})
		}
	}
	return out, nil
}

// travaTr: a transcript converts every caption file in the folder, so one download at a time
var travaTr sync.Mutex

// converterTranscricoes: captions → [HH:MM:SS] text in md/txt/json.
// Languages with the same text collapse into one file.
func converterTranscricoes(trf, pasta string, desde time.Time) (feitos []string) {
	arqs := achados(pasta, "*."+MARCA_TR+".*")
	sort.Slice(arqs, func(i, j int) bool {
		di, dj := filepath.Dir(arqs[i]), filepath.Dir(arqs[j])
		if di != dj {
			return di < dj
		}
		return len(filepath.Base(arqs[i])) < len(filepath.Base(arqs[j]))
	})
	vistos := map[string]bool{}
	for _, arq := range arqs {
		if st, err := os.Stat(arq); err != nil || st.ModTime().Before(desde) {
			continue
		}
		trechos := lerTrechos(arq)
		if len(trechos) == 0 {
			os.Remove(arq)
			continue
		}
		chaveS := filepath.Dir(arq)
		for _, x := range trechos {
			chaveS += fmt.Sprintf("\x00%v\x00%s", x.ini, x.texto)
		}
		if vistos[chaveS] {
			os.Remove(arq)
			continue
		}
		vistos[chaveS] = true
		titulo, idioma, _ := strings.Cut(strings.TrimSuffix(filepath.Base(arq), filepath.Ext(arq)), "."+MARCA_TR+".")
		var corpo string
		switch trf {
		case "json":
			type item struct {
				Inicio float64 `json:"inicio"`
				Tempo  string  `json:"tempo"`
				Texto  string  `json:"texto"`
			}
			itens := []item{}
			for _, x := range trechos {
				itens = append(itens, item{float64(int(x.ini*1000+0.5)) / 1000, hms(x.ini), x.texto})
			}
			var sb strings.Builder
			enc := json.NewEncoder(&sb)
			enc.SetEscapeHTML(false)
			enc.SetIndent("", "  ")
			enc.Encode(map[string]any{"titulo": titulo, "idioma": idioma, "trechos": itens})
			corpo = sb.String()
		case "md":
			partes := make([]string, len(trechos))
			for i, x := range trechos {
				partes[i] = "**[" + hms(x.ini) + "]** " + x.texto
			}
			corpo = "# " + titulo + "\n\n" + strings.Join(partes, "\n\n") + "\n"
		default:
			partes := make([]string, len(trechos))
			for i, x := range trechos {
				partes[i] = "[" + hms(x.ini) + "] " + x.texto
			}
			corpo = strings.Join(partes, "\n") + "\n"
		}
		novo := filepath.Join(filepath.Dir(arq), titulo+"."+idioma+"."+trf)
		if os.WriteFile(novo, []byte(corpo), 0o644) == nil {
			os.Remove(arq)
			feitos = append(feitos, novo)
		}
	}
	return feitos
}

func okLinha(nome string) { fmt.Printf("\r    %s✓%s %s%s%s\033[K\n", GR, R, DM, nome, R) }
func falha(msg string)    { fmt.Printf("\r    %s✗ %s%s\033[K\n", RD, msg, R) }

var travaSaida sync.Mutex

func baixarUm(s Spec, url, pasta string, quieto bool) bool {
	if s.Tipo != "galeria" {
		s.Temp = pastaTemp(url, s.Palavras+"|"+s.Fmt+"|"+pasta)
	}
	if s.Tipo == "tr" {
		travaTr.Lock()
		defer travaTr.Unlock()
	}
	r := executar(s, url, pasta, quieto, nil, "", nil)
	if r.ok && s.Temp != "" {
		os.RemoveAll(s.Temp)
	}
	marcarFim(url, r)
	nome := ou(r.titulo, url)
	if len(r.arquivos) > 0 {
		nome = filepath.Base(r.arquivos[len(r.arquivos)-1])
	}
	travaSaida.Lock()
	defer travaSaida.Unlock()
	switch {
	case quieto && r.ok:
		fmt.Printf("  %s✓%s %s\n", GR, R, nome)
		if r.erro != "" { // part of a playlist
			falha(r.erro)
		} else if r.nota != "" {
			fmt.Printf("    %s%s%s\n", DM, r.nota, R)
		}
	case quieto:
		fmt.Printf("  %s✗%s %s  %s%s%s\n", RD, R, url, DM, r.erro, R)
	case r.ok:
		okLinha(nome)
		if r.erro != "" { // part of a playlist
			falha(r.erro)
		} else if r.nota != "" {
			fmt.Printf("    %s%s%s\n", DM, r.nota, R)
		}
	default:
		if r.titulo == "" {
			fmt.Printf("  %s%s%s\n", BD, url, R)
		}
		falha(ou(r.erro, t("falhou")))
	}
	return r.ok
}

func baixar(urls []string, s Spec, pasta string, jobs int) bool {
	pasta = ou(pasta, CFG.Pasta)
	if !garantir(precisa(s)...) {
		return false
	}
	os.MkdirAll(pasta, 0o755)
	for _, u := range urls {
		marcar(u, "fila", "")
	}
	fmt.Println()
	ok := 0
	if jobs > 1 && len(urls) > 1 {
		var wg sync.WaitGroup
		var mu sync.Mutex
		vez := make(chan struct{}, jobs)
		for _, u := range urls {
			wg.Add(1)
			vez <- struct{}{}
			go func() {
				defer wg.Done()
				if baixarUm(s, u, pasta, true) {
					mu.Lock()
					ok++
					mu.Unlock()
				}
				<-vez
			}()
		}
		wg.Wait()
	} else {
		for _, u := range urls {
			if baixarUm(s, u, pasta, false) {
				ok++
			}
		}
	}
	if len(urls) > 1 {
		fmt.Printf("\n  %s%s%s\n", DM, t("resumo", "ok", ok, "n", len(urls), "pasta", pasta), R)
	} else {
		fmt.Printf("  %s%s%s\n", DM, pasta, R)
	}
	return ok == len(urls)
}

func listarFormatos(url, nav string) bool {
	if garantir("yt-dlp") {
		args := []string{"-F", "-q", "--encoding", "utf-8", "--no-playlist", "--no-warnings", "--cache-dir", filepath.Join(CACHE, "yt-dlp")}
		args = append(args, login(nav)...)
		if d := achar("deno"); d != "" {
			args = append(args, "--js-runtimes", "deno:"+d)
		}
		c := comando(achar("yt-dlp"), append(args, url)...)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		return c.Run() == nil
	}
	return false
}

var reAdulto = regexp.MustCompile(`(?i)porn|xxx|hentai|xvideos|xnxx|xham|fap|rule34|nsfw|redtube|` +
	`youporn|spankbang|nuvid|slutload|tnaflix|naked|nude|lewd|beeg|nubiles|manyvids|chaturbate|` +
	`stripchat|bongacams|camsoda|cam4|erome|eroprofile|erocast|eporner|drtuber|empflix|` +
	`youjizz|thisvid|redgifs|e621|exhentai|motherless|8muses|hitomi`)

// adulto: also "sex" when not preceded by "s" (RE2 has no lookbehind).
func adulto(n string) bool {
	if reAdulto.MatchString(n) {
		return true
	}
	l := strings.ToLower(n)
	for i := strings.Index(l, "sex"); i >= 0; {
		if i == 0 || l[i-1] != 's' {
			return true
		}
		j := strings.Index(l[i+1:], "sex")
		if j < 0 {
			break
		}
		i += j + 1
	}
	return false
}

func sites(filtro string, todos bool) {
	if !garantir("yt-dlp") {
		return
	}
	nomes := map[string]bool{}
	out, _ := comando(achar("yt-dlp"), "--list-extractors").Output()
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasSuffix(l, "(CURRENTLY BROKEN)") {
			nomes[l] = true
		}
	}
	if g := achar("gallery-dl"); g != "" {
		out, _ := comando(g, "--list-extractors").Output()
		for _, l := range strings.Split(string(out), "\n") {
			if _, depois, ok := strings.Cut(l, "Category: "); ok {
				if f := strings.Fields(depois); len(f) > 0 {
					nomes[f[0]] = true
				}
			}
		}
	}
	var lista []string
	for n := range nomes {
		if (todos || !adulto(n)) && strings.Contains(strings.ToLower(n), strings.ToLower(filtro)) {
			lista = append(lista, n)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return strings.ToLower(lista[i]) < strings.ToLower(lista[j]) })
	const larg = 26
	cols := max(1, (tamanhoTela().cols-2)/larg)
	for i := 0; i < len(lista); i += cols {
		var sb strings.Builder
		sb.WriteString("  ")
		for _, n := range lista[i:min(i+cols, len(lista))] {
			if len(n) > larg-2 {
				n = n[:larg-2]
			}
			sb.WriteString(fmt.Sprintf("%-*s", larg, n))
		}
		fmt.Println(sb.String())
	}
	fmt.Printf("\n  %s%s%s\n", DM, t("sites_n", "n", len(lista)), R)
}
