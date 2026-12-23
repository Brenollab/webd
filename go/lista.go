package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// reItens: which videos of a playlist, as in "1-5" or "1,3,8-10".
var reItens = regexp.MustCompile(`^\d+(-\d+)?(,\d+(-\d+)?)*$`)

// itensDe writes the marked positions the way yt-dlp takes them: "1-3,7".
func itensDe(marc []bool) string {
	var out []string
	for i := 0; i < len(marc); i++ {
		if !marc[i] {
			continue
		}
		ini := i
		for i+1 < len(marc) && marc[i+1] {
			i++
		}
		p := strconv.Itoa(ini + 1)
		if i > ini {
			p += "-" + strconv.Itoa(i+1)
		}
		out = append(out, p)
	}
	return strings.Join(out, ",")
}

// baixados.json: what came from each playlist and where it was saved. A video is only skipped
// while its file is still there, so deleting the file is enough to download it again.
var travaBaixados sync.Mutex

func lerBaixados() map[string]map[string]string {
	m := map[string]map[string]string{}
	if b, err := os.ReadFile(BAIXADOS); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func chaveBaixados(s Spec, url, pasta string) string {
	return strings.Join([]string{url, s.Tipo, s.Ext, s.corteTxt(), pasta}, "|")
}

// jaBaixados writes the list yt-dlp must skip. It adds to it what it downloads, so a second try goes on from there.
func jaBaixados(chave string) (arq string, tem []string) {
	travaBaixados.Lock()
	defer travaBaixados.Unlock()
	var linhas []string
	for id, onde := range lerBaixados()[chave] {
		if existe(onde) {
			linhas, tem = append(linhas, id), append(tem, onde)
		}
	}
	os.MkdirAll(CACHE, 0o755)
	f, err := os.CreateTemp(CACHE, "webd-*.txt")
	if err != nil {
		return "", nil
	}
	defer f.Close()
	for _, l := range linhas {
		f.WriteString(l + "\n")
	}
	return f.Name(), tem
}

func guardarBaixados(chave string, ids, arqs []string) {
	travaBaixados.Lock()
	defer travaBaixados.Unlock()
	m := lerBaixados()
	if m[chave] == nil {
		m[chave] = map[string]string{}
	}
	for i, id := range ids {
		if i < len(arqs) && id != "" {
			m[chave][id] = arqs[i]
		}
	}
	if b, err := json.MarshalIndent(m, "", " "); err == nil && os.WriteFile(BAIXADOS+".tmp", b, 0o644) == nil {
		_ = os.Rename(BAIXADOS+".tmp", BAIXADOS)
	}
}

// login: the options that give yt-dlp and gallery-dl the user's sign-in, from a browser or a cookies.txt.
func login(nav string) []string {
	switch {
	case nav == "":
		return nil
	case contem(NAVS, nav):
		return []string{"--cookies-from-browser", nav}
	}
	// yt-dlp and gallery-dl write the file back when they end, and may drop logins from it: they get a copy
	b, err := os.ReadFile(nav)
	if err != nil {
		return nil
	}
	os.MkdirAll(CACHE, 0o755)
	f, err := os.CreateTemp(CACHE, "webd-*.cookies")
	if err != nil {
		return nil
	}
	defer f.Close()
	f.Write(b)
	travaBaixados.Lock()
	copias = append(copias, f.Name())
	travaBaixados.Unlock()
	return []string{"--cookies", f.Name()}
}

var copias []string // of the cookies.txt, deleted when webd closes

func apagarCopias() {
	travaBaixados.Lock()
	defer travaBaixados.Unlock()
	for _, c := range copias {
		os.Remove(c)
	}
	copias = nil
}

// loginPadrao: the sign-in picked in the settings; the file wins, it was given on purpose.
func loginPadrao() string {
	if CFG.ArquivoCookies != "" && existe(CFG.ArquivoCookies) {
		return CFG.ArquivoCookies
	}
	return CFG.NavegadorCookies
}

// ehCookies: a cookies.txt in the format browsers' extensions export (Netscape: 7 columns split by tabs).
func ehCookies(arq string) bool {
	if st, err := os.Stat(arq); err != nil || st.IsDir() || st.Size() > 10<<20 {
		return false
	}
	b, _ := os.ReadFile(arq)
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Count(l, "\t") == 6 {
			return true
		}
	}
	return false
}

var reLista = regexp.MustCompile(`list=((?:PL|OL|UU|FL)[\w-]+)`)

// soLista: the playlist a video link came from, "" when it can't be opened by itself (a YouTube mix).
func soLista(link string) string {
	if m := reLista.FindStringSubmatch(link); m != nil && plataforma(link) == "YouTube" {
		return "https://www.youtube.com/playlist?list=" + m[1]
	}
	return ""
}

// absoluto: a path typed by hand, as the programs webd runs need it.
func absoluto(p string) string {
	p = expandir(p)
	if abs, err := filepath.Abs(p); err == nil && p != "" {
		return abs
	}
	return p
}
