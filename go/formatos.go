package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var ALTURAS = map[string]int{"8k": 4320, "4320": 4320, "4k": 2160, "2160": 2160, "2k": 1440,
	"1440": 1440, "1080": 1080, "720": 720, "480": 480, "360": 360, "240": 240, "144": 144}
var CODECS = map[string]string{"h264": "avc", "avc": "avc", "av1": "av01", "vp9": "vp9",
	"hevc": "hev", "h265": "hev"}
var FPS = map[string]string{"60fps": "[fps>=50]", "30fps": "[fps<=30]"}
var NAVS = []string{"chrome", "edge", "firefox", "brave", "opera", "vivaldi", "chromium", "safari"}

var VID_YT = []string{"mp4", "mkv", "webm", "avi", "flv", "gif"}

// ffmpeg-only formats: list of attempts, the first that works wins (copy, then re-encode)
var VID_FF_ORDEM = []string{"mov", "ts", "m4v", "3gp", "wmv", "mpg", "ogv"}
var X264 = []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p", "-c:a", "aac"}
var VID_FF = map[string][][]string{
	"mov": {{"-c", "copy", "-c:s", "mov_text"}, append(slices.Clone(X264), "-c:s", "mov_text")},
	// the filter only takes H.264: any other picture would be copied into a file nothing plays
	"ts":  {{"-c", "copy", "-bsf:v", "h264_mp4toannexb", "-sn"}, append(slices.Clone(X264), "-sn")},
	"m4v": {{"-c", "copy", "-c:s", "mov_text"}, append(slices.Clone(X264), "-c:s", "mov_text")},
	"3gp": {{"-c", "copy", "-sn"}, append(slices.Clone(X264), "-sn")},
	"wmv": {{"-c:v", "wmv2", "-q:v", "2", "-c:a", "wmav2", "-b:a", "192k"}},
	"mpg": {{"-c:v", "mpeg2video", "-q:v", "2", "-c:a", "mp2", "-b:a", "192k"}},
	"ogv": {{"-c:v", "libtheora", "-q:v", "7", "-c:a", "libvorbis", "-q:a", "5"}},
}
var AUD_YT = map[string]string{"mp3": "mp3", "m4a": "m4a", "aac": "aac", "opus": "opus",
	"ogg": "vorbis", "vorbis": "vorbis", "flac": "flac", "wav": "wav", "alac": "alac"}
var AUD_FF = map[string][][]string{
	"aiff": {{"-vn", "-c:a", "pcm_s16be"}},
	"mka":  {{"-vn", "-c:a", "copy"}},
	"wma":  {{"-vn", "-c:a", "wmav2", "-b:a", "192k"}},
	"ac3":  {{"-vn", "-c:a", "ac3"}},
	"eac3": {{"-vn", "-c:a", "eac3"}},
	"mp2":  {{"-vn", "-c:a", "mp2", "-b:a", "256k"}},
	"amr":  {{"-vn", "-c:a", "libopencore_amrnb", "-ar", "8000", "-ac", "1"}},
	"wv":   {{"-vn", "-c:a", "wavpack"}},
	"tta":  {{"-vn", "-c:a", "tta"}},
	"caf":  {{"-vn", "-c:a", "alac"}},
	"au":   {{"-vn", "-c:a", "pcm_s16be"}},
	"oga":  {{"-vn", "-c:a", "flac"}},
}
var CAPA_EXT = []string{"jpg", "png", "webp"}
var SUB_EXT = []string{"srt", "vtt", "ass", "lrc"}
var TR_EXT = []string{"md", "txt", "json"}
var TIPOS = []string{"tr", "capa", "legenda", "info", "desc", "comentarios", "galeria", "audio"}
var MODS = []string{"playlist", "+legenda", "+capa", "+capitulos", "capitulos", "sem-patrocinio",
	"live", "hdr", "pior", "melhor", "zip", "cbz", "meta", "grandes", "refazer"}
var ALIAS = map[string]string{
	"best": "melhor", "video": "melhor", "worst": "pior", "thumb": "capa", "thumbnail": "capa",
	"cover": "capa", "subs": "legenda", "subtitles": "legenda", "legendas": "legenda",
	"transcript": "tr", "transcricao": "tr", "gallery": "galeria", "comments": "comentarios",
	"description": "desc", "descricao": "desc", "chapters": "capitulos",
	"nosponsor": "sem-patrocinio", "sponsorblock": "sem-patrocinio", "redo": "refazer",
	"big": "grandes", "+subs": "+legenda", "+thumb": "+capa", "+chapters": "+capitulos",
	"jpeg": "jpg", "jpeg2": "jpg", "musica": "mp3", "music": "mp3",
}

// VOCAB: every known word, for "did you mean" suggestions.
var VOCAB = func() []string {
	set := map[string]bool{}
	for _, m := range []map[string]int{ALTURAS} {
		for k := range m {
			set[k] = true
		}
	}
	for _, m := range []map[string]string{CODECS, FPS, AUD_YT, ALIAS} {
		for k := range m {
			set[k] = true
		}
	}
	for _, m := range []map[string][][]string{VID_FF, AUD_FF} {
		for k := range m {
			set[k] = true
		}
	}
	for _, l := range [][]string{NAVS, VID_YT, CAPA_EXT, SUB_EXT, TR_EXT, TIPOS, MODS} {
		for _, k := range l {
			set[k] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}()

func flagsLegenda() []string {
	l := "all,-live_chat"
	if CFG.LegendaIdioma != "all" {
		// pt, pt-PT, countries, the original and named ones (11 letters); not pt-ar, one of the dozens YouTube
		// translates from other captions. yt-dlp ignores case, so only countries that aren't also a language
		var ls []string
		for _, x := range strings.Split(CFG.LegendaIdioma, ",") {
			ls = append(ls, x+`(-(`+x+`|br|us|gb|au|nz|ie|mx|ch|at|jp|kr|419|orig|[\w-]{11}))?`)
		}
		l = strings.Join(ls, ",")
	}
	// YouTube's automatic captions repeat every line in vtt, not in srt
	return []string{"--write-subs", "--write-auto-subs", "--sub-langs", l, "--sub-format", "srt/best", "--sleep-subtitles", "1", "--ignore-errors"}
}

// Spec is what the format words ask for.
type Spec struct {
	Tipo, Ext, Codec, FPS, Abr, Nav, Fmt, Palavras, Trf string
	Nome, Temp                                          string      // chosen title; folder for half-written files
	Tags                                                [][2]string // what the file says inside, over the site's
	Fotos                                               []string    // direct addresses of a gallery, instead of the link
	Altura, N                                           int
	Pular                                               string     // file with the videos of the playlist already here
	Itens                                               string     // which videos of a playlist
	Corte                                               [2]float64 // only this part, in seconds; end 0 is the end of the video
	Mods                                                map[string]bool
	ComVideo                                            bool
}

var acentos = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e",
	"ê", "e", "è", "e", "í", "i", "ì", "i", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u",
	"ü", "u", "ç", "c", "ñ", "n")
var reP = regexp.MustCompile(`^\d{3,4}p$`)
var reAbr = regexp.MustCompile(`^\d{2,3}k$`)
var reDig = regexp.MustCompile(`^\d+$`)

func norm(tk string) string {
	tk = acentos.Replace(strings.ToLower(tk))
	if a, ok := ALIAS[tk]; ok {
		tk = a
	}
	if reP.MatchString(tk) {
		tk = tk[:len(tk)-1]
	}
	return tk
}

// reCorte: a part of the video, "1:20-2:45", "1:20-" or "-0:30".
var reCorte = regexp.MustCompile(`^(\d+(?::\d\d){1,2})?-(\d+(?::\d\d){1,2})?$`)

func lerCorte(x string) (c [2]float64, ok bool) {
	m := reCorte.FindStringSubmatch(x)
	if m == nil {
		return
	}
	for i := range c {
		for _, p := range strings.Split(m[i+1], ":") {
			c[i] = c[i]*60 + num(p)
		}
	}
	return c, c[1] > c[0] || (m[2] == "" && c[0] > 0)
}

// corteTxt: "1:20-2:45", "" for the whole video.
func (s Spec) corteTxt() string {
	if s.Corte == [2]float64{} {
		return ""
	}
	fim := ""
	if s.Corte[1] > 0 {
		fim = hmsTela(s.Corte[1])
	}
	return hmsTela(s.Corte[0]) + "-" + fim
}

func tem[K comparable, V any](m map[K]V, k K) bool { _, ok := m[k]; return ok }

// montar turns format words into a Spec. Returns the spec and the errors.
func montar(tokens []string, fmtID string) (Spec, []string) {
	s := Spec{Tipo: "video", Mods: map[string]bool{}, Nav: loginPadrao(), Fmt: fmtID,
		Palavras: strings.Join(tokens, " ")}
	// settings that act like format words the user always types
	if CFG.TirarPatrocinio {
		s.Mods["sem-patrocinio"] = true
	}
	if CFG.LegendaEmbutida {
		s.Mods["+legenda"] = true
	}
	var errs, exts, tipos []string
	for _, bruto := range tokens {
		tk := norm(bruto)
		switch {
		case tem(ALTURAS, tk):
			s.Altura = ALTURAS[tk]
		case tem(CODECS, tk):
			s.Codec = CODECS[tk]
		case tem(FPS, tk):
			s.FPS = FPS[tk]
		case reAbr.MatchString(tk):
			s.Abr = tk
		case reDig.MatchString(tk) && len(tk) < 4 && atoi(tk) < 144:
			s.N = atoi(tk)
		case reItens.MatchString(tk) && strings.ContainsAny(tk, ",-"):
			s.Itens = tk
		case strings.Contains(tk, ":") && reCorte.MatchString(tk):
			var ok bool
			if s.Corte, ok = lerCorte(tk); !ok {
				errs = append(errs, t("corte_ruim", "x", bruto))
			}
		case slices.Contains(NAVS, tk):
			s.Nav = tk
		case slices.Contains(TIPOS, tk):
			tipos = append(tipos, tk)
		case slices.Contains(MODS, tk):
			s.Mods[tk] = true
		case slices.Contains(VID_YT, tk) || tem(VID_FF, tk) || tem(AUD_YT, tk) || tem(AUD_FF, tk) ||
			slices.Contains(CAPA_EXT, tk) || slices.Contains(SUB_EXT, tk) || slices.Contains(TR_EXT, tk):
			exts = append(exts, tk)
		default:
			e := t("nao_conheco", "x", bruto)
			if perto := parecido(tk, VOCAB); perto != "" {
				e += "  " + DM + t("quis_dizer", "x", perto) + R
			}
			errs = append(errs, e)
		}
	}
	extDe := func(ok func(string) bool) string { // the last word of that group wins
		for i := len(exts) - 1; i >= 0; i-- {
			if ok(exts[i]) {
				return exts[i]
			}
		}
		return ""
	}
	em := func(l []string) func(string) bool { return func(x string) bool { return slices.Contains(l, x) } }
	vidYT, audYT := em(VID_YT), func(x string) bool { return tem(AUD_YT, x) }
	vidFF, audFF := func(x string) bool { return tem(VID_FF, x) }, func(x string) bool { return tem(AUD_FF, x) }
	ultimo := ""
	if len(tipos) > 0 {
		ultimo = tipos[len(tipos)-1]
	}
	switch {
	case slices.Contains(tipos, "galeria"):
		s.Tipo = "galeria"
	case slices.Contains(tipos, "tr"):
		s.Tipo, s.Trf = "tr", ou(extDe(em(TR_EXT)), "md")
		s.ComVideo = s.Altura > 0 || extDe(vidYT) != "" || s.Mods["melhor"]
		s.Ext = ou(extDe(vidYT), "mp4")
	case slices.Contains(tipos, "capa"):
		s.Tipo, s.Ext = "capa", ou(extDe(em(CAPA_EXT)), "jpg")
	case slices.Contains(tipos, "legenda") || extDe(em(SUB_EXT)) != "":
		s.Tipo, s.Ext = "legenda", extDe(em(SUB_EXT))
	case ultimo == "info" || ultimo == "desc" || ultimo == "comentarios":
		s.Tipo = ultimo
		if ultimo == "comentarios" {
			s.Ext = ou(extDe(func(x string) bool { return x == "json" }), "txt")
		}
	case slices.Contains(tipos, "audio") || extDe(audYT) != "" || extDe(audFF) != "" || (s.Abr != "" && len(exts) == 0):
		s.Tipo = "audio"
		s.Ext = ou(extDe(audYT), extDe(audFF))
		if s.Ext == "" && s.Abr != "" {
			s.Ext = "mp3"
		}
		if q := kbpsDe(s.Ext, CFG.KbpsPadrao); s.Abr == "" && q > 0 {
			s.Abr = fmt.Sprintf("%dk", q)
		}
	default:
		s.Ext = ou(extDe(vidYT), extDe(vidFF))
		if s.Ext == "" && fmtID == "" {
			s.Ext = CFG.VideoPadrao
		}
		if s.Altura == 0 && fmtID == "" && !s.Mods["melhor"] && !s.Mods["pior"] {
			s.Altura = CFG.QualidadePadrao
		}
	}
	if s.Tipo != "galeria" {
		for _, x := range []string{"cbz", "grandes", "meta", "refazer", "zip"} {
			if s.Mods[x] {
				errs = append(errs, t("so_galeria", "x", x))
			}
		}
		if s.N > 0 {
			errs = append(errs, t("so_galeria", "x", s.N))
		}
	}
	if s.Itens != "" {
		if s.Mods["playlist"] = true; s.Tipo == "galeria" {
			errs = append(errs, t("so_lista", "x", s.Itens))
		}
	}
	if c := s.corteTxt(); c != "" && s.Tipo != "video" && s.Tipo != "audio" {
		errs = append(errs, t("so_corte", "x", c))
	}
	return s, errs
}

func ou(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// parecido: the closest known word, like Python's difflib.get_close_matches(n=1, cutoff=0.6).
func parecido(tk string, vocab []string) string {
	melhor, nota := "", 0.6
	for _, v := range vocab {
		if r := semelhanca(tk, v); r >= nota && (melhor == "" || r > nota) {
			melhor, nota = v, r
		}
	}
	return melhor
}

// semelhanca: 2*matches/total, matches counted as the longest common subsequence.
func semelhanca(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra)+len(rb) == 0 {
		return 0
	}
	ant := make([]int, len(rb)+1)
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		for j := 1; j <= len(rb); j++ {
			if ra[i-1] == rb[j-1] {
				cur[j] = ant[j-1] + 1
			} else {
				cur[j] = max(ant[j], cur[j-1])
			}
		}
		ant = cur
	}
	return 2 * float64(ant[len(rb)]) / float64(len(ra)+len(rb))
}

const PROGRESSO = "download:@P%(progress.downloaded_bytes)s|%(progress.total_bytes)s|" +
	"%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s"

func seletor(s Spec) string {
	if s.Fmt != "" {
		return s.Fmt
	}
	if s.Mods["pior"] {
		return "worst*[ext=mp4]/worst*"
	}
	vc := ""
	if s.Codec != "" {
		vc = "[vcodec~=" + s.Codec + "]"
	}
	ex := s.FPS
	if s.Mods["hdr"] {
		ex += "[dynamic_range!=SDR]"
	}
	degraus := []string{"bv" + vc + ex + "+ba", "bv+ba", "b"}
	if s.Ext == "webm" {
		degraus = append([]string{"bv" + vc + ex + "[ext=webm]+ba[ext=webm]"}, degraus...)
	}
	var out []string
	for _, d := range degraus {
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return strings.Join(out, "/")
}

// ordem: what yt-dlp must prefer. res counts the shorter side, so 1080 is also right for vertical video.
func ordem(s Spec) string {
	alt := s.Altura
	if alt == 0 && s.Ext == "gif" {
		alt = 480
	}
	var o []string
	if alt > 0 {
		o = append(o, fmt.Sprintf("res:%d", alt))
	}
	if querH264(s.Ext) { // same resolution: the codecs every player opens
		o = append([]string{ou(strings.Join(o, ""), "res")}, "vcodec:h264", "fps", "acodec:aac")
	}
	return strings.Join(o, ",")
}

func querH264(ext string) bool {
	return tem(VID_FF, ext) || slices.Contains([]string{"mp4", "flv", "avi"}, ext)
}

// VP9: a real-time encode, only for sites that have no webm.
const VP9 = "VideoConvertor:-c:v libvpx-vp9 -deadline realtime -cpu-used 5 -row-mt 1 -crf 32 -b:v 0 -c:a libopus"

// failures worth one more try with deno solving YouTube's JavaScript challenges
var RETENTAR = regexp.MustCompile(`(?i)challenge|javascript|js runtime|signature|nsig|` +
	`format is not available|403|forbidden|expired|ffmpeg exited`)

var CAPA_OK = []string{"mp3", "m4a", "opus", "ogg", "vorbis", "flac", "alac"} // audio that holds a cover

// conversao: the ffmpeg pass that runs after yt-dlp, for formats it cannot make itself.
type conversao struct {
	ext        string
	tentativas [][]string
}

// cmdYtdlp is the yt-dlp command line for a spec, plus the conversion to run after.
// info: probe JSON to reuse (skips a second extraction). rapido: skip the JavaScript challenge
// solver (~6 s less on YouTube); executar() retries with it when refused.
func cmdYtdlp(s Spec, url, pasta, info string, rapido bool) ([]string, *conversao) {
	plist := s.Mods["playlist"]
	// file names stop at 255 bytes on Linux, and whole paths at 260 letters on most Windows
	titulo, curto := "%(title).120s", "%(title).80s"
	if !WIN {
		titulo, curto = "%(title).180B", "%(title).180B"
	}
	if c := s.corteTxt(); c != "" { // so it doesn't pass for the whole video
		titulo += " [" + strings.ReplaceAll(c, ":", ".") + "]"
	}
	var saida string
	switch {
	case plist:
		saida = filepath.Join(pasta, "%(playlist&{}|)s", "%(playlist_index&{:02d} - |)s"+titulo+".%(ext)s")
	case s.Tipo == "tr" || s.Mods["capitulos"]:
		saida = filepath.Join(pasta, curto, curto+".%(ext)s")
	default:
		saida = filepath.Join(pasta, titulo+".%(ext)s")
	}
	var extra []string
	if s.Temp != "" { // yt-dlp ignores -P when -o is absolute
		saida = "." + strings.TrimPrefix(saida, filepath.Clean(pasta))
		extra = append(extra, "-P", "home:"+pasta, "-P", "temp:"+s.Temp)
	}
	if s.Mods["capitulos"] {
		dir := filepath.Dir(saida)
		if plist {
			dir = filepath.Join(dir, curto)
		}
		extra = append(extra, "-o", "chapter:"+filepath.Join(dir, "%(section_number)02d - "+strings.ReplaceAll(curto, "(title)", "(section_title)")+".%(ext)s"))
	}
	if s.Tipo == "tr" { // so its captions aren't taken for the ones of another download
		extra = append(extra, "-o", "subtitle:"+strings.TrimSuffix(saida, "%(ext)s")+MARCA_TR+".%(ext)s")
	}
	if s.Nome != "" { // changes the title itself, so the file name and the tags follow
		extra = append(extra, "--replace-in-metadata", "title", `(?s)\A.*\Z`, strings.ReplaceAll(s.Nome, `\`, `\\`))
	}
	for _, tg := range s.Tags {
		if campo := "meta_" + tg[0]; tg[1] != "" { // made from the title, then replaced: a literal would need escaping
			extra = append(extra, "--parse-metadata", "title:%("+campo+")s",
				"--replace-in-metadata", campo, `(?s)\A.*\Z`, strings.ReplaceAll(tg[1], `\`, `\\`))
		}
	}
	yt := ou(achar("yt-dlp"), "yt-dlp")
	pl := "--no-playlist"
	if plist {
		pl = "--yes-playlist"
	}
	partes := CFG.PartesParalelas
	if n := CFG.LimiteVelocidade; n > 0 { // yt-dlp limits each fragment, not their sum
		partes = 1
		extra = append(extra, "--limit-rate", fmt.Sprintf("%dM", n))
	}
	// the packed yt-dlp ignores PYTHONUTF8: without --encoding, letters outside Windows' code page vanish from the paths
	c := []string{yt, "--encoding", "utf-8", "--no-warnings", "--color", "never", pl, "-o", saida,
		"--progress", "--newline", "--progress-template", PROGRESSO,
		"--print", "video:@V%(is_live)s", "--print", "video:@T%(title)s",
		"--print", "after_move:@A%(extractor_key)s %(id)s", "--print", "after_move:@F%(filepath)s",
		"--downloader-args", "ffmpeg:-stats -flush_packets 1", // it downloads lives and sections: say how far, lose nothing when stopped
		"--no-simulate", "--concurrent-fragments", strconv.Itoa(partes),
		"--cache-dir", filepath.Join(CACHE, "yt-dlp")}
	c = append(c, extra...)
	if rapido {
		c = append(c, "--no-js-runtimes")
	} else if d := achar("deno"); d != "" {
		c = append(c, "--js-runtimes", "deno:"+d)
	}
	if ff := achar("ffmpeg"); ff != "" {
		c = append(c, "--ffmpeg-location", filepath.Dir(ff))
	}
	c = append(c, login(s.Nav)...)
	if s.Itens != "" {
		c = append(c, "--playlist-items", s.Itens)
	}
	if s.Pular != "" {
		c = append(c, "--download-archive", s.Pular)
	}
	if s.corteTxt() != "" {
		fim := "inf"
		if s.Corte[1] > 0 {
			fim = fmt.Sprint(s.Corte[1])
		}
		c = append(c, "--download-sections", fmt.Sprintf("*%v-%s", s.Corte[0], fim))
		// a copy can only start where the picture is whole, up to seconds before. mp4 hides those seconds
		// and webm takes too long to redo; the others are encoded again to start right
		if s.Tipo == "video" && s.Ext != "mp4" && s.Ext != "webm" {
			c = append(c, "--force-keyframes-at-cuts")
		}
	}
	m, tipo, ext := s.Mods, s.Tipo, s.Ext
	var conv *conversao

	switch {
	case tipo == "capa":
		c = append(c, "--write-thumbnail", "--skip-download", "--convert-thumbnails", ext)
	case tipo == "legenda":
		c = append(append(c, "--skip-download"), flagsLegenda()...)
		if ext != "" {
			c = append(c, "--convert-subs", ext)
		}
	case tipo == "info":
		c = append(c, "--skip-download", "--write-info-json")
	case tipo == "desc":
		c = append(c, "--skip-download", "--write-description")
	case tipo == "comentarios":
		// all comments of a big video take hours: keep the first 1000 (top ones)
		c = append(c, "--skip-download", "--write-comments", "--write-info-json", "--no-write-playlist-metafiles",
			"--extractor-args", "youtube:max_comments=1000")
	case tipo == "tr" && !s.ComVideo:
		c = append(append(c, "--skip-download"), flagsLegenda()...)
		c = append(c, "--sub-format", FORMATOS_TR)
	case tipo == "audio":
		if a, ok := AUD_YT[ext]; ok {
			c = append(c, "-f", ou(s.Fmt, "ba/b"), "-x", "--audio-format", a,
				"--audio-quality", strings.ToUpper(ou(s.Abr, "0")))
			if enc := ENCODER[ext]; enc != "" && s.Abr != "" {
				// yt-dlp copies audio that already is in the format asked, whatever the kbps: moved to
				// another container first and given an encoder, it always converts
				c = append(c, "--use-postprocessor", "FFmpegVideoRemuxer:preferedformat=mka",
					"--postprocessor-args", "ExtractAudio:-acodec "+enc+" -b:a "+s.Abr)
			}
		} else {
			c = append(c, "-f", ou(s.Fmt, "ba/b"))
			if ext != "" {
				conv = &conversao{ext, AUD_FF[ext]}
			} else {
				c = append(c, "-x") // some sites only have the video: take its sound out, as it is
			}
		}
	default:
		c = append(c, "-f", seletor(s))
		if o := ordem(s); o != "" && s.Fmt == "" {
			c = append(c, "-S", o)
		}
		switch {
		case tipo == "tr":
			c = append(append(c, flagsLegenda()...), "--sub-format", FORMATOS_TR, "--merge-output-format", ext)
		case tem(VID_FF, ext):
			c = append(c, "--merge-output-format", "mkv")
			conv = &conversao{ext, VID_FF[ext]}
		case ext == "gif":
			c = append(c, "--recode-video", "gif", "--postprocessor-args", "VideoConvertor:-an")
		case ext != "":
			if ext == "webm" {
				c = append(c, "--merge-output-format", "webm/mkv", "--recode-video", ext, "--postprocessor-args", VP9)
			} else {
				c = append(c, "--merge-output-format", ext, "--remux-video", ext)
			}
			if s.Abr != "" && tipo == "video" { // the picture is copied, only the sound is encoded again
				enc, antes := "aac", "FFmpegVideoRemuxer"
				if ext == "webm" {
					enc, antes = "libopus", "FFmpegVideoConvertor"
				}
				c = append(c, "--use-postprocessor", antes+":preferedformat="+ext, "--use-postprocessor", "FFmpegCopyStream",
					"--postprocessor-args", "CopyStream:-c:a "+enc+" -b:a "+s.Abr)
			}
		}
	}

	// free extras: tags and cover in audio, tags and chapters in video
	if tipo == "audio" && slices.Contains(CAPA_OK, ext) && CFG.AudioCapaETags {
		c = append(c, "--embed-metadata", "--embed-thumbnail")
	} else if tipo == "video" && slices.Contains([]string{"mp4", "mkv", "mov", "webm"}, ext) &&
		!m["capitulos"] && CFG.VideoCapitulosETags {
		c = append(c, "--embed-metadata", "--embed-chapters")
	}
	if m["+legenda"] && tipo == "video" && s.corteTxt() == "" { // captions aren't cut along: they would be out of time
		c = append(append(c, flagsLegenda()...), "--embed-subs", "--compat-options", "no-keep-subs") // inside the video only
		if ext == "webm" {
			// the only kind it holds
			c = append(c, "--sub-format", "vtt/best")
		}
	}
	if m["+capa"] {
		c = append(c, "--embed-thumbnail", "--embed-metadata")
	}
	if m["+capitulos"] {
		c = append(c, "--embed-chapters", "--embed-metadata")
	}
	if m["capitulos"] {
		c = append(c, "--split-chapters")
	}
	if s.corteTxt() != "" { // the chapters are of the whole video
		c = append(c, "--no-embed-chapters")
	} else if m["sem-patrocinio"] {
		c = append(c, "--sponsorblock-remove", "default") // "all" would also cut jokes and side talk
	}
	if m["live"] {
		c = append(c, "--live-from-start")
	}
	if slices.Contains(c, "--write-subs") { // a refused caption is only a warning
		c = slices.DeleteFunc(c, func(x string) bool { return x == "--no-warnings" })
	}
	if info != "" {
		return append(c, "--load-info-json", info), conv
	}
	return append(c, url), conv
}

var reURL = regexp.MustCompile(`^[\w-]+(\.[\w-]+)+/`)

// ehURL: never something starting with "-", which yt-dlp would take as an option.
func ehURL(x string) bool {
	return !strings.HasPrefix(x, "-") && (strings.Contains(x, "://") || reURL.MatchString(x))
}
