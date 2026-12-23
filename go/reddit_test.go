package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLerReddit(t *testing.T) {
	preparar(t)
	pag := func(url, tipo, nsfw string) string {
		return `<shreddit-screenview-data class="x" data="{&quot;post&quot;:{&quot;url&quot;:&quot;` + url + `&quot;,&quot;nsfw&quot;:` + nsfw + `,&quot;type&quot;:&quot;` + tipo + `&quot;}}">` +
			`#<a id="embed-title" href="x"><b> Tom &amp; Jerry. </b></a><img src="https://preview.redd.it/tom-v0-aa1.jpeg?width=1"><img src="https://preview.redd.it/tom-v0-aa1.jpeg?width=2"><img src="https://i.redd.it/bb2.gif">`
	}
	posts := map[string]string{
		"vid": pag("https://v.redd.it/abc1", "video", "false"), "gal": pag("https://www.reddit.com/gallery/gal", "gallery", "false"),
		"foto": pag("https://i.redd.it/cc3.png", "image", "false"), "link": pag("https://youtu.be/x", "link", "false"),
		"texto": pag("https://www.reddit.com/r/a/comments/texto/", "text", "false"), "adulto": pag("https://v.redd.it/abc1", "video", "true"), "mudou": "<html>"}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.Split(r.URL.Path, "/")
		dados, resto, _ := strings.Cut(posts[p[4]], "#")
		fmt.Fprint(w, dados)
		if p[2] == "cats" || p[2] == "u_ann" { // the real page is bare under any other community
			fmt.Fprint(w, resto)
		}
	}))
	defer s.Close()
	antes := REDDIT
	REDDIT = s.URL
	defer func() { REDDIT = antes }()

	p := lerReddit("https://www.reddit.com/r/cats/comments/vid/some_title/?utm=1")
	if p == nil || p.url != "https://v.redd.it/abc1/DASHPlaylist.mpd" || p.titulo != "Tom & Jerry" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("reddit.com/r/cats/comments/gal"); p == nil || !slices.Equal(p.fotos, []string{"https://i.redd.it/aa1.jpeg", "https://i.redd.it/bb2.gif"}) {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("https://old.reddit.com/user/ann/comments/foto/"); p == nil || p.titulo != "Tom & Jerry" || len(p.fotos) != 1 || p.url != "" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("https://reddit.com/comments/link"); p == nil || p.url != "https://youtu.be/x" || p.titulo != "" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("https://reddit.com/r/a/comments/texto/b"); p == nil || p.erro != "rd_texto" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("redd.it/gal"); p == nil || p.erro != "rd_curto" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("https://www.reddit.com/r/cats/s/AbC123"); p == nil || p.erro != "rd_curto" {
		t.Fatalf("%+v", p)
	}
	if p = lerReddit("redd.it/vid"); p == nil || p.url == "" || p.titulo != "Reddit vid" {
		t.Fatalf("%+v", p)
	}
	for _, l := range []string{"https://reddit.com/r/a/comments/adulto/", "https://reddit.com/r/a/comments/mudou/", "https://a.com/comments/vid", "https://notreddit.com/comments/vid"} {
		if p = lerReddit(l); p != nil {
			t.Fatalf("%s %+v", l, p)
		}
	}
}

func TestErrosClaros(t *testing.T) {
	preparar(t)
	for url, drm := range map[string]bool{"https://www.netflix.com/watch/1": true, "https://tv.apple.com/us/x": true, "https://foo-max.com/1": false, "https://max.com/1": true, "https://youtube.com/netflix.com/": false} {
		if reDRM.MatchString(url) != drm {
			t.Fatal(url)
		}
	}
	if explicar("Failed to decrypt with DPAPI. See x") != TXT["en"]["nav_trancado"] || explicar("[DRM] The requested") != TXT["en"]["drm"] {
		t.Fatal("explicar")
	}
	for erro, chave := range map[string]string{
		"[youtube] a: This video is unavailable":                                                         "e_sumiu",
		"[youtube] a: Private video. Sign in if you've been granted access to this video. Use --cookies": "e_privado",
		"[youtube] a: The uploader has not made this video available in your country":                    "e_pais",
		"[generic] v: Unable to download webpage: ([Errno 11001] getaddrinfo failed)":                    "e_internet",
		"[twitch:stream] a: The channel is not currently live":                                           "e_offline",
		"Unsupported URL: https://a.com/":                                                                "e_site",
		"[instagram] a: login required. Use --cookies":                                                   "pede_login",
	} {
		if explicar(erro) != TXT["en"][chave] || TXT["pt"][chave] == "" {
			t.Fatal(erro, explicar(erro))
		}
	}
	if explicar("something else") != "something else" {
		t.Fatal("unknown errors stay as they are")
	}
	if casa, _ := os.UserHomeDir(); semCasa(casa+"2") != casa+"2" || semCasa(filepath.Join(casa, "a")) != "~"+string(os.PathSeparator)+"a" {
		t.Fatal("semCasa")
	}
	arq := filepath.Join(t.TempDir(), "f")
	os.WriteFile(arq, nil, 0o644)
	if r := executar(spec(t, "mp3"), "https://a.com/1", filepath.Join(arq, "x"), true, nil, "", nil); r.ok || !strings.Contains(r.erro, TXT["en"]["pasta_nao"]) {
		t.Fatal(r)
	}
}
