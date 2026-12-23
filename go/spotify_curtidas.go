package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Liked songs are private. They come from the copy of your data Spotify gives you: YourLibrary.json,
// loose or inside the zip. No API and no sign-in in webd.

const (
	CURTIDAS    = "https://open.spotify.com/collection/tracks"
	PRIVACIDADE = "https://www.spotify.com/account/privacy/"
)

var reCurtidas = regexp.MustCompile(`(?i)open\.spotify\.com/(?:[^/?#]+/)*collection/tracks`)

// errSemArquivo: the file was not chosen yet, or it is gone.
type errSemArquivo struct{}

func (errSemArquivo) Error() string { return t("sp_falta") }

func lerBiblioteca(arq string) ([]byte, error) {
	var r io.ReadCloser
	r, err := os.Open(arq)
	if err == nil && strings.EqualFold(filepath.Ext(arq), ".zip") {
		r.Close()
		z, e := zip.OpenReader(arq)
		if e != nil {
			return nil, e
		}
		defer z.Close()
		i := slices.IndexFunc(z.File, func(f *zip.File) bool { return path.Base(f.Name) == "YourLibrary.json" })
		if i < 0 {
			return nil, errors.New("no YourLibrary.json")
		}
		r, err = z.File[i].Open()
	}
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, 64<<20))
}

func lerCurtidas(arq string) (Info, []faixa, error) {
	dados, err := lerBiblioteca(arq)
	if os.IsNotExist(err) {
		return Info{}, nil, errSemArquivo{}
	}
	var d struct {
		Tracks *[]struct{ Artist, Album, Track, URI string }
	}
	if err != nil || json.Unmarshal(dados, &d) != nil || d.Tracks == nil {
		return Info{}, nil, errors.New(t("sp_arquivo"))
	}
	info := Info{Title: t("curtidas"), Uploader: "Spotify", Type: "playlist"}
	var fs []faixa
	for _, x := range *d.Tracks {
		id, ok := strings.CutPrefix(x.URI, "spotify:track:")
		if !ok || x.Track == "" { // a file from someone's computer
			continue
		}
		// no number: the order changes with each new like
		fs = append(fs, faixa{titulo: x.Track, artistas: x.Artist, album: x.Album, de: CURTIDAS,
			url: "https://open.spotify.com/track/" + id, pasta: nomeArq(info.Title)})
	}
	if len(fs) == 0 {
		return Info{}, nil, errors.New(t("sp_sem"))
	}
	info.PlaylistCount = len(fs)
	return info, fs, nil
}

// abrirCurtidas shows the steps to get the file; depois is what to send once it is read.
func (a *App) abrirCurtidas(depois string) {
	a.voltar(false)
	a.fase, a.texto, a.curtidasDepois, a.abriuT = "curtidas", CFG.ArquivoCurtidas, depois, time.Now()
	if !existe(a.texto) {
		a.texto = ""
		if z, _ := filepath.Glob(filepath.Join(CFG.Pasta, "my_spotify_data*.zip")); len(z) > 0 { // already downloaded
			a.texto = z[len(z)-1]
		}
	}
}

func (a *App) teclaCurtidas() {
	if time.Since(a.abriuT) < 400*time.Millisecond { // not the Enter that got here
		return
	}
	if strings.TrimSpace(a.texto) == "" {
		abrirMidia(PRIVACIDADE)
		return
	}
	arq := absoluto(a.texto)
	if _, _, err := lerCurtidas(arq); err != nil {
		a.aviso = err.Error()
		if errors.Is(err, errSemArquivo{}) {
			a.aviso = t("sp_arquivo")
		}
		return
	}
	CFG.ArquivoCurtidas = arq
	salvarConfig()
	depois := a.curtidasDepois
	a.voltar(false)
	a.texto = depois
	a.enviar()
}

func (a *App) painelCurtidas(cols int) []linha {
	w := max(10, min(cols-6, 62))
	var out []linha
	por := func(s, est string) {
		for _, l := range quebra(simplificar(s), w) {
			out = append(out, linha{{padDir(l, w), est}})
		}
	}
	out = append(out, linha{{t("sp_tit"), BD}}, linha{})
	for _, k := range []string{"sp_passo1", "sp_passo2", "sp_passo3"} {
		por(t(k), DM)
	}
	bw := max(14, min(44, cols-larg(a.botaoCurtidas())-10))
	out = append(append(out, linha{}), caixa("my_spotify_data.zip", a.campo(bw-6, ""), bw, a.botaoCurtidas(), false)...)
	if a.aviso != "" {
		por("✗ "+a.aviso, "")
	}
	por(t("sp_priv"), DM)
	return out
}

func (a *App) botaoCurtidas() string {
	if a.texto == "" {
		return t("sp_site")
	}
	return t("sp_abrir")
}
