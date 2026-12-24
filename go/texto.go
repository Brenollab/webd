package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// MARCA_TR goes in the name of the captions a transcript is made from.
const MARCA_TR = "webd-tr"

const FORMATOS_TR = "json3/vtt/srt/best" // json3 is YouTube's; the other sites have vtt or srt

// reLinkLista: addresses that are always a list, never one video.
var reLinkLista = regexp.MustCompile(`(?i)youtube\.com/(?:playlist\?|(?:@|c/|channel/|user/)[^/?]+/(?:videos|shorts|streams)/?(?:\?|$))|soundcloud\.com/[^/]+/sets/|bandcamp\.com/album/`)

// achados: the files in pasta, or one folder down, that match.
func achados(pasta, padrao string) (arqs []string) {
	for _, p := range []string{padrao, "*/" + padrao} {
		m, _ := fs.Glob(os.DirFS(pasta), p) // the folder's own name may have [ ]
		for _, x := range m {
			arqs = append(arqs, filepath.Join(pasta, x))
		}
	}
	return
}

var reTempoLeg = regexp.MustCompile(`^(?:(\d+):)?(\d+):(\d+(?:[.,]\d+)?)\s+-->`)
var reTagLeg = regexp.MustCompile(`<[^>]*>|\{\\[^}]*\}`)

// lerTrechos: the lines of a caption file, json3, vtt or srt.
func lerTrechos(arq string) (out []trecho) {
	if strings.HasSuffix(arq, ".json3") {
		out, _ = trechosJSON3(arq)
		return
	}
	b, _ := os.ReadFile(arq)
	dentro := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if m := reTempoLeg.FindStringSubmatch(l); m != nil {
			out, dentro = append(out, trecho{ini: num(m[1])*3600 + num(m[2])*60 + num(strings.Replace(m[3], ",", ".", 1))}), true
		} else if l == "" {
			dentro = false
		} else if dentro {
			x := &out[len(out)-1]
			x.texto = strings.TrimSpace(x.texto + " " + html.UnescapeString(reTagLeg.ReplaceAllString(l, "")))
		}
	}
	com := out[:0]
	for _, x := range out {
		if x.texto != "" {
			com = append(com, x)
		}
	}
	return com
}

// paraTexto: yt-dlp saves the description as .description and the comments as json; both become .txt.
func paraTexto(tipo, pasta string, desde time.Time) (feitos []string) {
	fim := map[bool]string{true: ".description", false: ".info.json"}[tipo == "desc"]
	for _, arq := range achados(pasta, "*"+fim) {
		if st, err := os.Stat(arq); err != nil || st.ModTime().Before(desde) {
			continue
		}
		b, err := os.ReadFile(arq)
		novo := strings.TrimSuffix(arq, fim) + ".txt"
		if tipo != "desc" {
			novo = strings.TrimSuffix(arq, fim) + ".comments.txt"
			b = []byte(textoComentarios(b))
		}
		if err == nil && len(b) > 0 && os.WriteFile(novo, b, 0o644) == nil {
			feitos = append(feitos, novo)
			os.Remove(arq)
		} else if tipo != "desc" {
			os.Remove(arq)
		}
	}
	return
}

// textoComentarios: who, likes, day and text, with the replies under each one. "" when there are none.
func textoComentarios(b []byte) string {
	type comentario struct {
		ID    any     `json:"id"`
		Pai   any     `json:"parent"`
		Texto string  `json:"text"`
		Autor string  `json:"author"`
		Likes float64 `json:"like_count"`
		Hora  float64 `json:"timestamp"`
	}
	var d struct {
		Titulo string       `json:"title"`
		URL    string       `json:"webpage_url"`
		Lista  []comentario `json:"comments"`
	}
	json.Unmarshal(b, &d) // a field of another kind is skipped, the rest is kept
	if len(d.Lista) == 0 {
		return ""
	}
	tem, respostas := map[string]bool{}, map[string][]comentario{}
	for _, c := range d.Lista {
		tem[fmt.Sprint(c.ID)] = true
	}
	var raiz []comentario
	for _, c := range d.Lista {
		if p := fmt.Sprint(c.Pai); tem[p] && p != fmt.Sprint(c.ID) {
			respostas[p] = append(respostas[p], c)
		} else {
			raiz = append(raiz, c)
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n%s\n%s\n", d.Titulo, d.URL, t("coments", "n", len(d.Lista)))
	var por func(cs []comentario, recuo string)
	por = func(cs []comentario, recuo string) {
		for _, c := range cs {
			cab := []string{ou(c.Autor, "?")}
			if c.Likes > 0 {
				cab = append(cab, fmt.Sprintf("♥ %.0f", c.Likes))
			}
			if c.Hora > 0 {
				cab = append(cab, time.Unix(int64(c.Hora), 0).Format("2006-01-02"))
			}
			texto := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(c.Texto), "\r", ""), "\n", "\n"+recuo)
			fmt.Fprintf(&sb, "\n%s%s\n%s%s\n", recuo, strings.Join(cab, "  ·  "), recuo, texto)
			por(respostas[fmt.Sprint(c.ID)], recuo+"    ")
		}
	}
	por(raiz, "")
	return sb.String()
}

var rePedaco = regexp.MustCompile(`^(\d+) - (.+)\.\w+$`)

// arrumarCapitulos: each piece of a song file gets its own title and track, instead of the whole video's.
// A video without chapters leaves its folder; the note says so.
func arrumarCapitulos(pasta string, tags bool, cb evento) (nota string) {
	dirs, _ := os.ReadDir(pasta)
	for _, d := range dirs {
		dir := filepath.Join(pasta, d.Name())
		itens, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		if len(itens) == 1 {
			if mover(filepath.Join(dir, itens[0].Name()), filepath.Join(pasta, itens[0].Name())) == nil {
				os.Remove(dir)
			}
			nota = t("sem_caps")
			continue
		}
		if cb != nil {
			cb("galeria", len(itens))
		}
		for _, it := range itens {
			m := rePedaco.FindStringSubmatch(it.Name())
			if !tags || m == nil {
				continue
			}
			arq := filepath.Join(dir, it.Name())
			novo := filepath.Join(pasta, "tag"+filepath.Ext(arq))
			c := comando(achar("ffmpeg"), "-y", "-v", "error", "-i", arq, "-map", "0:a", "-map", "0:v?", "-c", "copy", "-map_chapters", "-1",
				"-metadata", "title="+m[2], "-metadata", "track="+m[1],
				"-metadata:s:a:0", "title="+m[2], "-metadata:s:a:0", "track="+m[1], novo) // ogg and opus keep them in the stream
			if rodarFilho(c, cb) != nil || os.Rename(novo, arq) != nil {
				os.Remove(novo)
			}
		}
	}
	return
}
