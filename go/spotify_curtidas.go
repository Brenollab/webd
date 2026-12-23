package main

import (
	"archive/zip"
	"context"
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

// Liked songs are private. Two ways in, one screen: the copy of your data Spotify gives you (YourLibrary.json,
// loose or inside the zip, free but takes days) or the login of spotify_conta.go (instant, Premium only).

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

// viaConta: which of the two ways the liked songs come from, the last one used. A login kept from
// webd 2.7 counts while no file was ever chosen.
func viaConta() bool { return CFG.CurtidasConta || CFG.ArquivoCurtidas == "" && existe(CONTA) }

// abrirCurtidas shows the two ways, file and login; depois is what to send once one of them works.
func (a *App) abrirCurtidas(depois string) {
	a.voltar(false)
	a.fase, a.curtidasDepois, a.abriuT = "curtidas", depois, time.Now()
	a.conectado = lerConta().Chave != ""
	a.trocarCurtidas(viaConta())
}

func (a *App) trocarCurtidas(conta bool) {
	a.curtConta, a.aviso, a.confirma = conta, "", ""
	if conta {
		a.texto = lerConta().ID
		return
	}
	if a.texto = CFG.ArquivoCurtidas; !existe(a.texto) {
		a.texto = ""
		if z, _ := filepath.Glob(filepath.Join(CFG.Pasta, "my_spotify_data*.zip")); len(z) > 0 { // already downloaded
			a.texto = z[len(z)-1]
		}
	}
}

// teclaCurtidas says whether the key was for this screen; the others go to the text box.
func (a *App) teclaCurtidas(k string) bool {
	switch {
	case k == "\x1b" && a.entrando != nil:
		a.entrando()
		a.entrando = nil
	case k == "\x1b":
		a.voltar(false)
	case a.entrando != nil: // waiting for the browser
	case k == "\t" || k == "stab":
		a.trocarCurtidas(!a.curtConta)
	case k == "\r":
		if time.Since(a.abriuT) > 400*time.Millisecond { // not the Enter that got here
			a.confirmarCurtidas()
		}
	case a.curtConta && a.conectado: // no text box
		if k != "x" && k != "X" {
			break
		}
		if a.confirma != "sair" || time.Since(a.confirmaT) > 5*time.Second {
			a.confirma, a.confirmaT = "sair", time.Now()
		} else if time.Since(a.confirmaT) > 500*time.Millisecond { // not a double click
			if err := sairSpotify(); err != nil {
				a.aviso = err.Error()
				break
			}
			CFG.CurtidasConta, a.conectado = false, false
			salvarConfig()
			a.trocarCurtidas(true)
		}
	default:
		return false
	}
	return true
}

func (a *App) confirmarCurtidas() {
	texto := strings.TrimSpace(a.texto)
	id := strings.ToLower(texto)
	switch {
	case a.curtConta && a.conectado:
		a.lerDe(true)
	case a.curtConta && id == "":
		copiar(RETORNO)
		abrirMidia(PAINEL)
	case a.curtConta && !reClientID.MatchString(id):
		a.aviso = t("sp_id")
	case a.curtConta:
		a.entrar(id, abrirMidia)
	case texto == "":
		abrirMidia(PRIVACIDADE)
	default:
		arq := absoluto(a.texto)
		if _, _, err := lerCurtidas(arq); err != nil {
			a.aviso = err.Error()
			if errors.Is(err, errSemArquivo{}) {
				a.aviso = t("sp_arquivo")
			}
			return
		}
		CFG.ArquivoCurtidas = arq
		a.lerDe(false)
	}
}

// lerDe remembers the way that worked and sends what was waiting for it.
func (a *App) lerDe(conta bool) {
	CFG.CurtidasConta = conta
	salvarConfig()
	depois := a.curtidasDepois
	a.voltar(false)
	a.texto = depois
	a.enviar()
}

func (a *App) entrar(id string, abre func(string)) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	a.entrando, a.aviso = cancel, ""
	go func() {
		err := entrarSpotify(ctx, id, abre)
		a.mu.Lock()
		defer a.mu.Unlock()
		if ctx.Err() == context.Canceled { // Esc
			return
		}
		cancel()
		a.entrando = nil
		if errors.Is(err, errEntrar{}) {
			err = errors.New(t("sp_id"))
		}
		if err != nil {
			a.aviso = err.Error()
			return
		}
		a.lerDe(true)
	}()
}

func (a *App) painelCurtidas(cols int, gira string) []linha {
	w := max(10, min(cols-6, 62))
	var out []linha
	por := func(s, est string) {
		for _, l := range quebra(simplificar(s), w) {
			out = append(out, linha{{padDir(l, w), est}})
		}
	}
	out = append(out, linha{{t("sp_tit"), BD}}, linha{})
	if a.entrando != nil {
		por(gira+" "+t("sp_espera"), "")
		por(t("sp_espera2", "x", RETORNO), DM)
		return out
	}
	estA, estC, passos, rot, priv := BD, DM, "sp_passo", "my_spotify_data.zip", "sp_priv"
	if a.curtConta {
		estA, estC, passos, rot, priv = DM, BD, "sp_login", "Client ID", "sp_termos"
	}
	arq, conta := seg{t("sp_aba_arq"), estA}, seg{t("sp_aba_conta"), estC}
	if larg(arq.t+conta.t)+3 > w {
		out = append(out, linha{arq}, linha{conta}, linha{})
	} else {
		out = append(out, linha{arq, {"   ", ""}, conta}, linha{})
	}
	bw := max(14, min(44, cols-larg(a.botaoCurtidas())-10))
	campo := a.campo(bw-6, "")
	if a.curtConta && a.conectado {
		rot, campo = "Spotify", linha{{padDir(corta(t("sp_dentro"), bw-6), bw-6), ""}}
	} else {
		for _, n := range []string{"1", "2", "3"} {
			por(t(passos+n, "x", RETORNO), DM)
		}
		out = append(out, linha{})
	}
	out = append(out, caixa(rot, campo, bw, a.botaoCurtidas(), false)...)
	if a.aviso != "" {
		por("✗ "+a.aviso, "")
	}
	por(t(priv), DM)
	return out
}

func (a *App) botaoCurtidas() string {
	switch {
	case a.curtConta && a.conectado:
		return t("sp_ler")
	case a.texto == "":
		return t("sp_site")
	case a.curtConta:
		return t("sp_entrar")
	}
	return t("sp_abrir")
}

func (a *App) atalhosCurtidas() []atalho {
	if a.entrando != nil {
		return []atalho{{"esc", tx("cancelar")}}
	}
	h := []atalho{{"↵", a.botaoCurtidas()}, {"⇥", t("sp_outro")}}
	if a.curtConta && a.conectado {
		sair := t("sp_sair")
		if a.confirma == "sair" && time.Since(a.confirmaT) < 5*time.Second {
			sair = t("sp_sair2")
		}
		h = append(h, atalho{"x", sair})
	}
	return append(h, atalho{"esc", tx("voltar")})
}
