package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

const idFalso = "0123456789abcdef0123456789abcdef"

// spotFalso checks each step of the login the way Spotify does.
type spotFalso struct {
	desafio, volta, chave, token string
	n                            int // tokens given
	total                        int
	respostas                    []int // statuses to give before a normal answer
	gira                         bool  // swaps the key on each renewal
}

func (s *spotFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	f := r.PostForm
	switch r.URL.Path {
	case "/api/token":
		soma := sha256.Sum256([]byte(f.Get("code_verifier")))
		certo := f.Get("client_id") == idFalso && r.URL.RawQuery == ""
		if f.Get("grant_type") == "authorization_code" {
			certo = certo && f.Get("code") == "codigo" && f.Get("redirect_uri") == s.volta && len(f.Get("code_verifier")) >= 43 &&
				base64.RawURLEncoding.EncodeToString(soma[:]) == s.desafio
		} else {
			certo = certo && f.Get("refresh_token") == s.chave
		}
		if !certo {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		s.n++
		s.token = fmt.Sprint("acesso", s.n)
		out := map[string]any{"access_token": s.token, "expires_in": 3600}
		if s.gira || f.Get("code") != "" {
			s.chave = fmt.Sprint("chave-secreta", s.n)
			out["refresh_token"] = s.chave
		}
		json.NewEncoder(w).Encode(out)
	case "/me/tracks":
		if len(s.respostas) > 0 {
			c := s.respostas[0]
			s.respostas = s.respostas[1:]
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(c)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+s.token {
			w.WriteHeader(401)
			return
		}
		itens := []string{}
		for i := atoi(r.FormValue("offset")); i < min(s.total, atoi(r.FormValue("offset"))+50); i++ {
			id := fmt.Sprintf(`"id%d"`, i)
			if i == 3 {
				id = "null" // a file from someone's computer
			}
			itens = append(itens, fmt.Sprintf(`{"track":{"id":%s,"name":"Song %d","duration_ms":200000,"album":{"name":"Al"},"artists":[{"name":"A"},{"name":"B"}]}}`, id, i))
		}
		fmt.Fprintf(w, `{"total":%d,"items":[%s]}`, s.total, strings.Join(itens, ","))
	default:
		w.WriteHeader(404)
	}
}

func fingirSpotify(t *testing.T) *spotFalso {
	preparar(t)
	s := &spotFalso{total: 120}
	srv := httptest.NewServer(s)
	c, a := CONTAS, API
	CONTAS, API, acesso.token = srv.URL, srv.URL, ""
	t.Cleanup(func() { srv.Close(); CONTAS, API, acesso.token = c, a, "" })
	return s
}

// navegador stands for the person accepting (or not) on Spotify's page.
func (s *spotFalso) navegador(t *testing.T, resposta string) func(string) {
	return func(u string) {
		p, _ := url.Parse(u)
		q := p.Query()
		s.desafio, s.volta = q.Get("code_challenge"), q.Get("redirect_uri")
		if q.Get("scope") != "user-library-read" || q.Get("code_challenge_method") != "S256" || q.Get("client_id") != idFalso ||
			!strings.HasPrefix(s.volta, "http://127.0.0.1:") || !strings.HasSuffix(s.volta, "/callback") {
			t.Error("authorize", u)
		}
		go func() {
			for _, ruim := range []string{"/callback?code=x&state=other", "/callback?code=x", "/?state=" + q.Get("state")} { // another page guessing
				if r, err := http.Get(strings.TrimSuffix(s.volta, "/callback") + ruim); err != nil || r.StatusCode != 404 {
					t.Error("accepted", ruim, err)
				}
			}
			r, err := http.Get(s.volta + "?" + resposta + "&state=" + q.Get("state"))
			if err != nil {
				t.Error(err)
				return
			}
			b, _ := io.ReadAll(r.Body)
			if r.StatusCode != 200 || strings.Contains(string(b), "codigo") {
				t.Error(r.StatusCode, string(b))
			}
		}()
	}
}

func TestLoginSpotify(t *testing.T) {
	s := fingirSpotify(t)
	if _, _, err := lerSpotify(CURTIDAS); !errors.Is(err, errSemArquivo{}) { // no login: the free way
		t.Fatal(err)
	}
	CFG.CurtidasConta = true
	if _, _, err := lerSpotify(CURTIDAS); !errors.Is(err, errEntrar{}) {
		t.Fatal(err)
	}
	if err := entrarSpotify(context.Background(), idFalso, s.navegador(t, "error=access_denied")); err == nil || existe(CONTA) {
		t.Fatal("refused", err)
	}
	if err := entrarSpotify(context.Background(), idFalso, s.navegador(t, "code=errado")); err == nil || existe(CONTA) {
		t.Fatal("bad code", err)
	}
	if err := entrarSpotify(context.Background(), idFalso, s.navegador(t, "code=codigo")); err != nil {
		t.Fatal(err)
	}
	dados, _ := os.ReadFile(CONTA)
	if c := lerConta(); c.ID != idFalso || c.Chave != s.chave {
		t.Fatal(c)
	}
	if st, _ := os.Stat(CONTA); runtime.GOOS == "windows" && bytes.Contains(dados, []byte("secreta")) || runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Fatal("the key is readable")
	}
	itens, _ := os.ReadDir(ROOT)
	for _, it := range itens { // the key and the token are nowhere else
		b, _ := os.ReadFile(ROOT + "/" + it.Name())
		if it.Name() != "spotify.login" && (bytes.Contains(b, []byte("secreta")) || bytes.Contains(b, []byte("acesso1"))) {
			t.Fatal(it.Name())
		}
	}

	info, fs, err := lerSpotify(CURTIDAS)
	if err != nil || len(fs) != 119 || info.PlaylistCount != 120 || fs[0].nome() != "A, B - Song 0" || fs[0].pasta != "Liked Songs" || s.n != 1 {
		t.Fatal(info, len(fs), err, s.n)
	}
	acesso.token, s.gira = "", true // webd opened again, and Spotify swaps the key
	s.respostas = []int{401, 429}
	if _, fs, err = lerSpotify(CURTIDAS); err != nil || len(fs) != 119 || s.n != 3 || lerConta().Chave != "chave-secreta3" {
		t.Fatal(len(fs), err, s.n)
	}
	for _, c := range []struct {
		respostas []int
		quer      string
	}{{[]int{403}, "sp_403"}, {[]int{429, 429}, "sp_429"}, {[]int{401, 401}, "sp_falta"}} {
		s.respostas = c.respostas
		if _, _, err = lerSpotify(CURTIDAS); err == nil || err.Error() != TXT["en"][c.quer] {
			t.Fatal(c.quer, err)
		}
	}
	s.total = 0
	if _, _, err = lerSpotify(CURTIDAS); err == nil || err.Error() != TXT["en"]["sp_sem"] {
		t.Fatal(err)
	}
	s.chave, acesso.token = "revoked", "" // the person removed the app on Spotify's site
	if _, _, err = lerSpotify(CURTIDAS); !errors.Is(err, errEntrar{}) {
		t.Fatal(err)
	}
	if sairSpotify() != nil || existe(CONTA) || sairSpotify() != nil {
		t.Fatal("sign out")
	}
}

func TestTelaConta(t *testing.T) {
	s := fingirSpotify(t)
	fingirFerramentas()
	CFG.Spotify, CFG.Pasta = true, t.TempDir()
	a := novoApp()
	espera := func(o string, f func() bool) {
		t.Helper()
		for range 200 {
			a.mu.Lock()
			ok := f()
			a.mu.Unlock()
			if ok {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal(o, a.fase, a.aviso, a.erro)
	}
	tecla := func(ks ...string) {
		a.mu.Lock()
		defer a.mu.Unlock()
		for _, k := range ks {
			a.tecla(k)
			for _, c := range []int{40, 60, 80, 120} {
				for _, l := range a.quadro(c, 30) {
					if larg(plano(l)) > max(c, 60) {
						t.Errorf("%s at %d: %q", a.fase, c, plano(l))
					}
				}
			}
		}
	}
	tecla("\x13") // ^s with no login
	if a.fase != "curtidas" || a.curtConta {
		t.Fatal(a.fase, "the free way comes first")
	}
	tecla("\t")
	a.mu.Lock()
	tela := ""
	for _, l := range a.quadro(80, 24) {
		tela += plano(l) + "\n"
	}
	a.mu.Unlock()
	for _, s := range []string{"file (free", "Premium only", "Client ID", "accepts their"} {
		if !strings.Contains(tela, s) {
			t.Errorf("%q is not on an 80x24 screen:\n%s", s, tela)
		}
	}
	a.abriuT = time.Time{}
	tecla("colar:not an id", "\r")
	if a.aviso != TXT["en"]["sp_id"] || a.entrando != nil {
		t.Fatal(a.aviso)
	}
	if tecla("colar:" + idFalso); a.texto != idFalso {
		t.Fatal(a.texto)
	}
	a.mu.Lock()
	a.entrar(idFalso, func(string) {}) // nobody answers
	a.mu.Unlock()
	tecla("x", "\x1b")
	if a.fase != "curtidas" || !a.curtConta || a.entrando != nil {
		t.Fatal("esc must stop waiting")
	}
	a.mu.Lock()
	a.entrar(idFalso, s.navegador(t, "code=codigo"))
	a.mu.Unlock()
	espera("picker", func() bool { return a.fase == "escolha" && len(a.info.faixas) == 119 && a.aba == 1 })

	acesso.token, s.chave = "", "revoked" // the login ran out: back to the form, with the Client ID there
	tecla("\x1b", "\x13")
	if !a.curtConta || !a.conectado {
		t.Fatal("the last way used opens first")
	}
	a.abriuT = time.Time{}
	tecla("\r")
	espera("form", func() bool { return a.fase == "curtidas" && !a.conectado && a.texto == idFalso })

	tecla("\x1b", "\x13", "x", "x") // sign out asks first
	if !existe(CONTA) || a.confirma == "" {
		t.Fatal("a double press must not sign out")
	}
	a.confirmaT = time.Now().Add(-time.Second)
	tecla("x")
	if existe(CONTA) || a.conectado || a.texto != "" || viaConta() {
		t.Fatal("still signed in", a.aviso)
	}
	if tecla("x"); a.texto != "x" { // the box is back
		t.Fatal(a.texto)
	}
	if tecla("\t"); a.curtConta || a.texto != "" {
		t.Fatal(a.texto)
	}
}
