package main

import (
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strings"
)

// Reddit asks for a sign-in everywhere but on the page it offers other sites to show a post
// (embed.reddit.com). That page says what the post has and where it is.

var REDDIT = "https://embed.reddit.com" // a variable so the tests can use a fake one

var reReddit = regexp.MustCompile(`(?i)^(?:https?://)?(?:(?:[\w-]+\.)?reddit\.com/(?:(r|u|user)/([^/?#]+)/)?(?:comments|gallery)/|redd\.it/)([a-z0-9]+)`)
var reRdCurto = regexp.MustCompile(`(?i)^(?:https?://)?(?:[\w-]+\.)?reddit\.com/(?:r|u|user)/[^/?#]+/s/`)
var reVReddit = regexp.MustCompile(`(?i)^(?:https?://)?v\.redd\.it/([a-z0-9]+)`)
var reRdDados = regexp.MustCompile(`<shreddit-screenview-data[^>]*\sdata="([^"]*)"`)
var reRdTitulo = regexp.MustCompile(`(?s)<a id="embed-title".*?</a>`)
var reRdFoto = regexp.MustCompile(`//(?:cf\.)?(?:preview|i)\.redd\.it/(?:[^?"/\s]*-v0-)?([a-z0-9]+\.[a-z]+)["?]`)
var reTag = regexp.MustCompile(`<[^>]*>`)

// post is what a Reddit post has: pictures, or url (its video, or the page it links to), or only text.
type post struct {
	titulo, url string // titulo is empty for a link to another site, which has its own
	fotos       []string
	erro        string // the text key that says why there is nothing to download
}

// lerReddit returns nil when the link isn't a post or its page doesn't help: then it goes on as any other link.
func lerReddit(link string) *post {
	if m := reVReddit.FindStringSubmatch(link); m != nil {
		return &post{url: mpdReddit(m[1]), titulo: "Reddit " + m[1]}
	}
	if reRdCurto.MatchString(link) {
		return &post{erro: "rd_curto"} // only a signed-in browser is told which post it is
	}
	m := reReddit.FindStringSubmatch(link)
	if m == nil {
		return nil
	}
	sub := m[2] // under another community the page still says what the post is, but not its title or gallery
	switch strings.ToLower(m[1]) {
	case "":
		sub = "x"
	case "u", "user":
		sub = "u_" + sub
	}
	pag, err := pagina(REDDIT + "/r/" + sub + "/comments/" + m[3] + "/")
	if err != nil {
		return nil
	}
	var d struct {
		Post struct {
			URL, Type string
			NSFW      bool
		}
	}
	dados := reRdDados.FindSubmatch(pag)
	if dados == nil || json.Unmarshal([]byte(html.UnescapeString(string(dados[1]))), &d) != nil || d.Post.NSFW {
		return nil // adult posts keep needing the user's own sign-in
	}
	p := &post{titulo: strings.Join(strings.Fields(html.UnescapeString(reTag.ReplaceAllString(string(reRdTitulo.Find(pag)), ""))), " ")}
	if p.titulo = strings.TrimRight(p.titulo, " ."); p.titulo == "" {
		p.titulo = "Reddit " + m[3]
	}
	u := d.Post.URL
	v := reVReddit.FindStringSubmatch(u)
	switch {
	case v != nil:
		p.url = mpdReddit(v[1])
	case d.Post.Type == "gallery":
		for _, f := range reRdFoto.FindAllSubmatch(pag, -1) {
			if x := "https://i.redd.it/" + string(f[1]); !slices.Contains(p.fotos, x) {
				p.fotos = append(p.fotos, x)
			}
		}
		if len(p.fotos) == 0 {
			p.erro = "rd_curto"
		}
	case strings.HasPrefix(u, "https://i.redd.it/"):
		p.fotos = []string{u}
	case u != "" && plataforma(u) != "Reddit":
		p.url, p.titulo = u, ""
	default:
		p.erro = "rd_texto"
	}
	return p
}

func mpdReddit(id string) string { return "https://v.redd.it/" + id + "/DASHPlaylist.mpd" }
