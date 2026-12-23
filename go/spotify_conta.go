package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Spotify account: Spotify's official login (OAuth with PKCE), only to read the liked songs.
// webd never sees the password. The key that renews the access stays in CONTA, encrypted on Windows.

const (
	CURTIDAS = "https://open.spotify.com/collection/tracks"
	PAINEL   = "https://developer.spotify.com/dashboard"
	PORTA    = "43821"
	RETORNO  = "http://127.0.0.1:" + PORTA + "/callback"
	ESCOPO   = "user-library-read"
)

// variables so the tests can use a fake Spotify
var CONTAS, API = "https://accounts.spotify.com", "https://api.spotify.com/v1"

var reCurtidas = regexp.MustCompile(`(?i)open\.spotify\.com/(?:[^/?#]+/)*collection/tracks`)
var reClientID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// errEntrar: there is no login, or it is no longer valid.
type errEntrar struct{}

func (errEntrar) Error() string { return t("sp_entre") }

// conta is what CONTA holds.
type conta struct{ ID, Chave string }

func lerConta() (c conta) {
	dados, err := os.ReadFile(CONTA)
	if err == nil {
		if dados, err = decifrar(dados); err == nil {
			json.Unmarshal(dados, &c)
		}
	}
	return c
}

func salvarConta(c conta) error {
	dados, _ := json.Marshal(c)
	dados, err := cifrar(dados)
	if err != nil {
		return err
	}
	tmp := CONTA + ".tmp"
	if err = os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, CONTA)
}

// acesso: the short-lived token, only in memory.
var acesso struct {
	sync.Mutex
	token string
	ate   time.Time
}

func sairSpotify() error {
	acesso.Lock()
	defer acesso.Unlock()
	acesso.token = ""
	if err := os.Remove(CONTA); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// a redirect would take the key to another address
var spotHTTP = &http.Client{Timeout: 20 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// pedirToken trades a login code, or the saved key, for an access token. Call it with acesso locked.
func pedirToken(ctx context.Context, id, chave string, form url.Values) error {
	form.Set("client_id", id)
	req, _ := http.NewRequestWithContext(ctx, "POST", CONTAS+"/api/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := spotHTTP.Do(req)
	if err != nil {
		return errors.New(t("erro_rede", "x", err))
	}
	defer resp.Body.Close()
	var r struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Dura    int    `json:"expires_in"`
		Error   string `json:"error"`
	}
	json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r)
	switch {
	case r.Error == "invalid_grant" || r.Error == "invalid_client":
		return errEntrar{}
	case resp.StatusCode != 200 || r.Access == "":
		return errors.New(t("sp_http", "x", resp.StatusCode))
	}
	if r.Refresh != "" && r.Refresh != chave { // Spotify may swap the key; the old one stops working
		if err := salvarConta(conta{id, r.Refresh}); err != nil {
			return errors.New(t("sp_salvar", "x", err))
		}
	}
	acesso.token, acesso.ate = r.Access, time.Now().Add(time.Duration(r.Dura)*time.Second-time.Minute)
	return nil
}

// tokenSpotify gives an access token, renewing it when it is over or was refused.
func tokenSpotify(recusado string) (string, error) {
	acesso.Lock()
	defer acesso.Unlock()
	if acesso.token != "" && acesso.token != recusado && time.Now().Before(acesso.ate) {
		return acesso.token, nil
	}
	c := lerConta()
	if c.Chave == "" {
		return "", errEntrar{}
	}
	err := pedirToken(context.Background(), c.ID, c.Chave, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {c.Chave}})
	return acesso.token, err
}

// entrarSpotify opens Spotify's login in the browser and waits for the answer on this PC only.
func entrarSpotify(ctx context.Context, id string, abre func(string)) error {
	ln, err := net.Listen("tcp", "127.0.0.1:"+PORTA)
	if err != nil { // taken: with PKCE Spotify accepts any port
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	volta := "http://" + ln.Addr().String() + "/callback"
	segredo, estado := rand.Text()+rand.Text(), rand.Text()
	veio := make(chan url.Values, 1)
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, ErrorLog: log.New(io.Discard, "", 0),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.URL.Path != "/callback" || q.Get("state") != estado { // not the login webd opened
				http.Error(w, "webd", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Security-Policy", "default-src 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Cache-Control", "no-store")
			fmt.Fprintf(w, "<!doctype html><title>webd</title><h1>webd</h1><p>%s</p>", t("sp_volte"))
			select {
			case veio <- q:
			default:
			}
		})}
	go srv.Serve(ln)
	defer srv.Close()

	soma := sha256.Sum256([]byte(segredo))
	abre(CONTAS + "/authorize?" + url.Values{"client_id": {id}, "response_type": {"code"}, "redirect_uri": {volta},
		"state": {estado}, "scope": {ESCOPO}, "code_challenge_method": {"S256"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(soma[:])}}.Encode())
	select {
	case <-ctx.Done():
		return errors.New(t("sp_demorou"))
	case q := <-veio:
		fim, cancel := context.WithTimeout(ctx, time.Second)
		srv.Shutdown(fim) // lets the page reach the browser
		cancel()
		if q.Get("code") == "" {
			return errors.New(t("sp_negou"))
		}
		acesso.Lock()
		defer acesso.Unlock()
		return pedirToken(ctx, id, "", url.Values{"grant_type": {"authorization_code"}, "code": {q.Get("code")},
			"redirect_uri": {volta}, "code_verifier": {segredo}})
	}
}

// pedirAPI reads one page of Spotify's API into v.
func pedirAPI(caminho string, v any) error {
	recusado, esperou := "", false
	for {
		tok, err := tokenSpotify(recusado)
		if err != nil {
			return err
		}
		req, _ := http.NewRequest("GET", API+caminho, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := spotHTTP.Do(req)
		if err != nil {
			return errors.New(t("erro_rede", "x", err))
		}
		if resp.StatusCode == 200 {
			err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(v)
			resp.Body.Close()
			if err != nil {
				return errors.New(t("sp_mudou"))
			}
			return nil
		}
		resp.Body.Close()
		switch resp.StatusCode {
		case 401:
			if recusado != "" {
				return errEntrar{}
			}
			recusado = tok
		case 403:
			return errors.New(t("sp_403"))
		case 429:
			n := atoi(resp.Header.Get("Retry-After"))
			if esperou || n > 30 {
				return errors.New(t("sp_429"))
			}
			esperou = true
			time.Sleep(time.Duration(max(1, n)) * time.Second)
		default:
			return errors.New(t("sp_http", "x", resp.StatusCode))
		}
	}
}

// lerCurtidas reads every liked song, the newest first.
func lerCurtidas() (Info, []faixa, error) {
	info := Info{Title: t("curtidas"), Uploader: "Spotify", Type: "playlist"}
	var fs []faixa
	for n := 0; ; n += 50 {
		var p struct {
			Total int
			Items []struct {
				Track struct {
					ID, Name string
					Ms       float64 `json:"duration_ms"`
					Album    struct{ Name string }
					Artists  []struct{ Name string }
				}
			}
		}
		if err := pedirAPI(fmt.Sprintf("/me/tracks?limit=50&offset=%d", n), &p); err != nil {
			return Info{}, nil, err
		}
		for _, it := range p.Items {
			x := it.Track
			if x.ID == "" || x.Ms <= 0 { // a file from someone's computer
				continue
			}
			var nomes []string
			for _, a := range x.Artists {
				nomes = append(nomes, a.Name)
			}
			// no number: the order changes with each new like
			f := faixa{titulo: x.Name, artistas: strings.Join(nomes, ", "), album: x.Album.Name, seg: x.Ms / 1000,
				de: CURTIDAS, url: "https://open.spotify.com/track/" + x.ID, pasta: nomeArq(info.Title)}
			info.Duration += f.seg
			fs = append(fs, f)
		}
		info.PlaylistCount = p.Total
		if len(p.Items) == 0 || n+50 >= p.Total {
			break
		}
	}
	if len(fs) == 0 {
		return Info{}, nil, errors.New(t("sp_sem"))
	}
	return info, fs, nil
}

// abrirConta shows the login screen; depois is what to send once signed in.
func (a *App) abrirConta(depois string) {
	a.voltar(false)
	a.fase, a.texto, a.contaDepois, a.abriuT = "conta", lerConta().ID, depois, time.Now()
}

func (a *App) teclaConta() {
	id := strings.ToLower(strings.TrimSpace(a.texto))
	switch {
	case a.entrando != nil || time.Since(a.abriuT) < 400*time.Millisecond: // not the Enter that got here
	case id == "":
		copiar(RETORNO)
		abrirMidia(PAINEL)
	case !reClientID.MatchString(id):
		a.aviso = t("sp_id")
	default:
		a.entrar(id, abrirMidia)
	}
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
		if !CFG.Spotify {
			CFG.Spotify = true
			salvarConfig()
		}
		depois := a.contaDepois
		a.voltar(false)
		a.texto = depois
		a.enviar()
	}()
}

func (a *App) painelConta(cols int, gira string) []linha {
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
	por(t("sp_premium"), BD)
	out = append(out, linha{})
	for _, k := range []string{"sp_passo1", "sp_passo2", "sp_passo3"} {
		por(t(k, "x", RETORNO), DM)
	}
	bw := max(14, min(44, cols-larg(a.botaoConta())-10)) // a Client ID and the button
	out = append(append(out, linha{}), caixa("Client ID", a.campo(bw-6, ""), bw, a.botaoConta(), false)...)
	if a.aviso != "" {
		por("✗ "+a.aviso, "")
	}
	por(t("sp_priv"), DM)
	return out
}

func (a *App) botaoConta() string {
	if a.texto == "" {
		return t("sp_site")
	}
	return t("sp_entrar")
}
