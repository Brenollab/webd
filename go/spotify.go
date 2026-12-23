package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
)

// Spotify. Its audio is locked and stays that way; the public page of a song, album or playlist
// only gives name, artist and length. webd looks for the same recording on YouTube, then on SoundCloud.

// faixa is one song of a Spotify link.
type faixa struct {
	titulo, artistas, album string
	seg                     float64 // 0 for a liked song from the file, which has no lengths
	n                       int     // place in the list, 0 for a song on its own or a liked one
	de, url                 string  // the link pasted and the song's own
	pasta                   string  // folder of the list, inside the download folder
	achado                  *candidato
}

type candidato struct {
	URL      string  `json:"url"`
	Titulo   string  `json:"title"`
	Canal    string  `json:"channel"`
	Autor    string  `json:"uploader"`
	Duracao  float64 `json:"duration"`
	Conferir bool    `json:"channel_is_verified"`
}

const (
	FOLGA    = 2.0 // seconds a match may differ from Spotify
	MAX_SPOT = 100 // songs the public page shows
	PAUSA    = 2 * time.Second
)

var FONTES = []string{"ytsearch10:", "scsearch10:"}

var reSpotify = regexp.MustCompile(`(?i)^(?:https?://)?(?:open\.spotify\.com|spotify\.link)/`)
var reSpotID = regexp.MustCompile(`open\.spotify\.com/(?:[^/?#]+/)*?(track|album|playlist|artist)/([A-Za-z0-9]{22})`)
var reNext = regexp.MustCompile(`(?s)<script id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
var reTotal = regexp.MustCompile(`music:song_count" content="(\d+)"`)

// ytBarrado: YouTube asked for a sign-in; the rest of the batch doesn't insist.
var ytBarrado atomic.Bool

var reClipe = regexp.MustCompile(`(?i)\b(?:video|vídeo|clipe?|videoclipe)\b`)

func ehSpotify(u string) bool { return reSpotify.MatchString(u) }

func pagina(url string) ([]byte, error) {
	resp, cancel, err := get(url, 20*time.Second)
	if err != nil {
		return nil, err
	}
	defer cancel()
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}

func lerSpotify(link string) (Info, []faixa, error) {
	if strings.Contains(link, "spotify.link/") { // the short link phones share: it redirects to the real one
		resp, cancel, err := get("https://"+link[strings.Index(link, "spotify.link/"):], 20*time.Second)
		if err != nil {
			return Info{}, nil, errors.New(t("erro_rede", "x", err))
		}
		link = resp.Request.URL.String()
		resp.Body.Close()
		cancel()
	}
	if reCurtidas.MatchString(link) {
		if viaConta() {
			return curtidasDaConta()
		}
		return lerCurtidas(CFG.ArquivoCurtidas)
	}
	m := reSpotID.FindStringSubmatch(link)
	if m == nil {
		return Info{}, nil, errors.New(t("sp_tipo"))
	}
	html, err := pagina("https://open.spotify.com/embed/" + m[1] + "/" + m[2])
	if err != nil {
		return Info{}, nil, errors.New(t("erro_rede", "x", err))
	}
	info, fs, err := lerEmbed(html, link)
	if err == nil && m[1] == "playlist" && len(fs) >= MAX_SPOT {
		if html, e := pagina("https://open.spotify.com/playlist/" + m[2]); e == nil {
			if n := reTotal.FindSubmatch(html); n != nil {
				info.PlaylistCount = max(len(fs), atoi(string(n[1])))
			}
		}
	}
	return info, fs, err
}

// lerEmbed reads the data of Spotify's embed page.
func lerEmbed(html []byte, link string) (Info, []faixa, error) {
	var d struct {
		Props struct {
			PageProps struct {
				State struct {
					Data struct {
						Entity struct {
							Type, Name, Subtitle, ID string
							Duration                 float64
							Artists                  []struct{ Name string }
							TrackList                []struct {
								URI, Title, Subtitle string
								Duration             float64
							}
						}
					}
				}
			}
		}
	}
	m := reNext.FindSubmatch(html)
	if m == nil || json.Unmarshal(m[1], &d) != nil {
		return Info{}, nil, errors.New(t("sp_mudou"))
	}
	e := d.Props.PageProps.State.Data.Entity
	limpo := func(s string) string { return strings.Join(strings.Fields(s), " ") } // they use no-break spaces
	doID := func(id string) string { return "https://open.spotify.com/track/" + id }
	if e.Type == "track" {
		var nomes []string
		for _, a := range e.Artists {
			nomes = append(nomes, a.Name)
		}
		f := faixa{titulo: limpo(e.Name), artistas: limpo(strings.Join(nomes, ", ")), seg: e.Duration / 1000, de: link, url: doID(e.ID)}
		return Info{Title: f.nome(), Duration: f.seg}, []faixa{f}, nil
	}
	info := Info{Title: limpo(e.Name), Uploader: limpo(e.Subtitle), Type: "playlist", PlaylistCount: len(e.TrackList)}
	var fs []faixa
	for i, x := range e.TrackList {
		id, ok := strings.CutPrefix(x.URI, "spotify:track:")
		if !ok || x.Duration <= 0 { // a podcast episode, or a file from someone's computer
			continue
		}
		f := faixa{titulo: limpo(x.Title), artistas: limpo(x.Subtitle), seg: x.Duration / 1000, n: i + 1,
			de: link, url: doID(id), pasta: nomeArq(ou(info.Title, "Spotify"))}
		if e.Type == "album" {
			f.album = info.Title
		}
		info.Duration += f.seg
		fs = append(fs, f)
	}
	if len(fs) == 0 {
		return Info{}, nil, errors.New(t("sp_vazio"))
	}
	return info, fs, nil
}

// nome: what the file is called.
func (f faixa) nome() string {
	n := f.titulo
	if f.artistas != "" {
		n = f.artistas + " - " + n
	}
	if f.n > 0 {
		n = fmt.Sprintf("%02d - %s", f.n, n)
	}
	return n
}

// troca the characters Windows refuses for the look-alikes yt-dlp uses, so the name is known beforehand.
var PROIBIDOS = strings.NewReplacer(`"`, "＂", "*", "＊", ":", "：", "<", "＜", ">", "＞", "?", "？", "|", "｜", "/", "⧸", `\`, "⧹")

func nomeArq(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, PROIBIDOS.Replace(s))
	r := []rune(s)
	for len(r) > 100 || (!WIN && len(string(r)) > 180) { // no longer than cmdYtdlp lets a title be
		r = r[:len(r)-1]
	}
	s = string(r)
	s = strings.Trim(s, " .") // also keeps ".." from leaving the folder
	if s == "" || regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`).MatchString(s) {
		return "_" + s
	}
	return s
}

// what Spotify adds to a title and other sites don't write; "rock version" is another recording and stays
const mesma = `(?:remaster(?:ed|izado)?|(?:album|single|original|radio|main|\d{4}) (?:version|versão|edit|mix)|mono|stereo|from|trilha)`

var reSobra = regexp.MustCompile(`(?i)\s*[(\[](?:feat|ft|with|com|con)\b[^)\]]*[)\]]|\s+(?:feat|ft)\.\s.*$|` +
	`\s+-\s+[^-]*\b` + mesma + `\b.*$|\s*[(\[][^)\]]*\b` + mesma + `\b[^)\]]*[)\]]`)

// VARIANTES: another recording of the same song. A match has them only if Spotify's title does.
var VARIANTES = []string{"cover", "remix", "live", "vivo", "karaoke", "instrumental", "nightcore", "slowed", "sped", "speed",
	"reverb", "8d", "boosted", "acoustic", "acustico", "acustica", "demo", "tutorial", "reaction", "react", "loop", "mashup",
	"parody", "parodia", "piano", "lofi", "extended", "reversed", "teaser", "hour", "hours", "hora", "horas"}

// COMUNS: words uploads add around the same song.
var COMUNS = strings.Fields("official oficial audio video videoclipe clipe clip music musica lyrics lyric letra legendado " +
	"traducao visualizer hd hq 4k ft feat with and e from the soundtrack ost topic explicit clean remaster remastered prod by")

func palavrasDe(s string) []string {
	s = strings.NewReplacer("'", "", "’", "", "`", "").Replace(acentos.Replace(strings.ToLower(s)))
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) })
}

// escolherFaixa: the candidate that is the same recording, nil when none surely is.
func escolherFaixa(f faixa, cs []candidato) (melhor *candidato, oficial bool) {
	junto := func(s string) string { return strings.Join(palavrasDe(s), "") }
	inteiro := palavrasDe(f.titulo)
	titulo := palavrasDe(reSobra.ReplaceAllString(f.titulo, ""))
	if len(titulo) == 0 {
		titulo = inteiro
	}
	if len(titulo) == 0 {
		return nil, false
	}
	conhecidas := append(palavrasDe(f.artistas), inteiro...)
	nota := math.Inf(1)
	for i, c := range cs {
		dif := math.Abs(c.Duracao - math.Round(f.seg)) // the search rounds to whole seconds
		if c.Duracao <= 0 || dif > FOLGA {
			continue
		}
		canal := ou(c.Canal, c.Autor)
		tem := palavrasDe(c.Titulo)
		falta := slices.ContainsFunc(titulo, func(p string) bool { return !slices.Contains(tem, p) })
		if falta && !strings.Contains(strings.Join(tem, ""), strings.Join(titulo, "")) {
			continue
		}
		if slices.ContainsFunc(VARIANTES, func(v string) bool { return slices.Contains(tem, v) != slices.Contains(inteiro, v) }) {
			continue
		}
		onde, canalJ := junto(c.Titulo+" "+canal), junto(canal)
		artista, dono := false, c.Conferir
		for _, a := range append(strings.Split(f.artistas, ", "), f.artistas) { // or one name with a comma in it
			if j := junto(a); j != "" && strings.Contains(onde, j) {
				artista = true
				dono = dono || canalJ == j || canalJ == j+"topic" || canalJ == j+"vevo"
			}
		}
		if !artista {
			continue
		}
		n := dif + float64(i)*0.05
		if !dono {
			n += 5
		}
		for _, p := range tem { // "jumpstyle", "dance": probably not just the song
			if !slices.Contains(conhecidas, p) && !slices.Contains(COMUNS, p) {
				n += 6
			}
		}
		if n < nota {
			melhor, oficial, nota = &cs[i], dono, n
		}
	}
	return melhor, oficial
}

// tempoProvavel guesses the length of a liked song: uploads of the same recording agree on it, and
// the artist's own audio counts more than a music video. 0 when there is no agreement.
func tempoProvavel(f faixa, cs []candidato) float64 {
	seg, melhor := 0.0, 1 // one upload by a stranger is not enough
	for _, c := range cs {
		if c.Duracao <= 31 { // SoundCloud's preview has 30 s
			continue
		}
		f.seg = c.Duracao
		votos := 0
		for _, x := range cs {
			if y, dono := escolherFaixa(f, []candidato{x}); y != nil {
				if votos++; dono && !reClipe.MatchString(x.Titulo) {
					votos += 2
				}
			}
		}
		if votos > melhor {
			seg, melhor = c.Duracao, votos
		}
	}
	return seg
}

// buscar asks a site for candidates.
func buscar(fonte, texto, nav string, cb evento) ([]candidato, string) {
	args := []string{"-J", "--flat-playlist", "--no-warnings", "--no-js-runtimes", "--cache-dir", filepath.Join(CACHE, "yt-dlp")}
	args = append(args, login(nav)...)
	c := comando(achar("yt-dlp"), append(args, fonte+texto)...)
	var so, se bytes.Buffer
	c.Stdout, c.Stderr = &so, &se
	if err := c.Start(); err != nil {
		return nil, err.Error()
	}
	registrar(c.Process)
	if cb != nil {
		cb("proc", c.Process)
	}
	err := c.Wait()
	soltar(c.Process)
	if cb != nil {
		cb("fim", c.Process)
	}
	var r struct{ Entries []candidato }
	if err != nil || json.Unmarshal(so.Bytes(), &r) != nil {
		_, erro, _ := strings.Cut(strings.TrimSpace(se.String()), "ERROR:")
		return nil, explicar(ou(strings.TrimSpace(erro), t("falhou")))
	}
	return r.Entries, ""
}

// procurar finds the song in one source.
func (f faixa) procurar(fonte, nav string, cb evento) (*candidato, string) {
	sem := f.seg == 0
	artista, _, _ := strings.Cut(f.artistas, ", ")
	if sem { // the liked songs file only names the main one
		artista = f.artistas
	}
	titulo := ou(strings.TrimSpace(reSobra.ReplaceAllString(f.titulo, "")), f.titulo)
	cs, erro := buscar(fonte, artista+" "+titulo, nav, cb)
	if sem {
		f.seg = tempoProvavel(f, cs)
	}
	c, oficial := escolherFaixa(f, cs)
	if (!oficial || sem) && erro == "" && strings.HasPrefix(fonte, "yt") { // the artist's own audio is on a "Topic" channel
		mais, _ := buscar(fonte, `"`+artista+` - Topic" `+titulo, nav, cb)
		cs = append(cs, mais...)
		if sem {
			f.seg = tempoProvavel(f, cs)
		}
		c, _ = escolherFaixa(f, cs)
	}
	return c, erro
}

// baixarFaixa finds the song and downloads it, going on to the next source when one fails.
func baixarFaixa(f faixa, s Spec, pasta string, quieto bool, cb evento, cancelado func() bool) resultado {
	if cancelado == nil {
		cancelado = func() bool { return false }
	}
	pasta = filepath.Join(pasta, f.pasta)
	s.Nome = nomeArq(ou(s.Nome, f.nome()))
	s.Tags = [][2]string{{"title", f.titulo}, {"artist", f.artistas}, {"album", f.album}}
	if f.album != "" && f.n > 0 {
		s.Tags = append(s.Tags, [2]string{"track", strconv.Itoa(f.n)})
	}
	if arq := jaTem(pasta, s); f.pasta != "" && CFG.Repetido == "copia" && arq != "" {
		return resultado{ok: true, titulo: s.Nome, arquivos: []string{arq}} // the list was downloaded before
	}
	os.MkdirAll(pasta, 0o755)
	temp, erro := s.Temp, ""
	for _, fonte := range FONTES {
		yt := strings.HasPrefix(fonte, "yt")
		if yt && ytBarrado.Load() {
			erro = t("robo")
			continue
		}
		c := f.achado
		if c == nil || !yt {
			if cb != nil {
				cb("busca", true)
			}
			var e string
			c, e = f.procurar(fonte, s.Nav, cb)
			if cb != nil {
				cb("busca", false)
			}
			erro = ou(erro, e)
			if yt && e == t("robo") {
				ytBarrado.Store(true)
			}
		}
		if cancelado() {
			break
		}
		if c == nil {
			continue
		}
		s.Temp = filepath.Join(temp, filepath.Base(pastaTemp(c.URL, ""))) // pieces of one source never complete another's
		r := executar(s, c.URL, pasta, quieto, cb, "", cancelado)
		if r.ok || cancelado() {
			return r
		}
		if yt && r.erro == t("robo") {
			ytBarrado.Store(true)
		}
		if !strings.Contains(r.erro, "DRM") { // locked on SoundCloud is the same as not there
			erro = ou(erro, r.erro) // YouTube's reason matters more than the fallback's
		}
	}
	if f.pasta != "" {
		os.Remove(pasta) // only if nothing got there
	}
	return resultado{titulo: s.Nome, erro: ou(erro, t("sp_nao_achei"))}
}

// jaTem: the file this song was saved as before, "" if none.
func jaTem(pasta string, s Spec) string {
	ext := s.Ext
	if ext == "alac" {
		ext = "m4a"
	}
	itens, _ := os.ReadDir(pasta)
	for _, it := range itens {
		e := filepath.Ext(it.Name())
		if strings.TrimSuffix(it.Name(), e) == s.Nome && (ext == "" || e == "."+ext) {
			return filepath.Join(pasta, it.Name())
		}
	}
	return ""
}

// spotifyCLI: Spotify links typed after webd.
func spotifyCLI(links []string, s Spec, pasta string) bool {
	if !CFG.Spotify {
		fmt.Printf("  %s%s%s\n", RD, t("sp_off"), R)
		return false
	}
	if s.Palavras == "" && s.Fmt == "" {
		s, _ = montar([]string{CFG.AudioPadrao}, "")
	}
	if s.Tipo != "audio" {
		fmt.Printf("  %s%s%s\n", RD, t("sp_audio"), R)
		return false
	}
	if !garantir(precisa(s)...) {
		return false
	}
	pasta = ou(pasta, CFG.Pasta)
	certo := true
	for _, l := range links {
		info, fs, err := lerSpotify(l)
		if err != nil {
			falha(err.Error())
			marcar(l, "erro", err.Error())
			certo = false
			continue
		}
		n := strconv.Itoa(len(fs))
		if info.PlaylistCount > len(fs) { // the public page stops at 100
			n = fmt.Sprintf("%d/%d", len(fs), info.PlaylistCount)
		}
		fmt.Printf("  %s%s%s  %s\n", BD, info.Title, R, DM+t("sp_faixas", "n", n)+R)
		for _, f := range fs {
			marcar(f.url, "fila", "")
			s.Temp = pastaTemp(f.url, s.Palavras+"|"+pasta)
			comeco := time.Now()
			r := baixarFaixa(f, s, pasta, true, nil, nil)
			marcarFim(f.url, r)
			if r.ok {
				os.RemoveAll(s.Temp)
				okLinha(f.nome())
			} else {
				falha(f.nome() + ": " + r.erro)
				certo = false
			}
			if f.pasta != "" && time.Since(comeco) > time.Second {
				time.Sleep(PAUSA)
			}
		}
	}
	return certo
}
