package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var WIN = runtime.GOOS == "windows"

// Windows: the unpacked yt-dlp build starts ~0.9 s faster than yt-dlp.exe, which unzips itself
// every run. Linux (x86_64): standalone builds that need no Python or system packages.
var (
	URL_YTDLP = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/" +
		map[bool]string{true: "yt-dlp_win.zip", false: "yt-dlp_linux"}[WIN]
	URL_DENO = "https://github.com/denoland/deno/releases/latest/download/" +
		map[bool]string{true: "deno-x86_64-pc-windows-msvc.zip", false: "deno-x86_64-unknown-linux-gnu.zip"}[WIN]
	URL_FFMPEG = "https://github.com/yt-dlp/FFmpeg-Builds/releases/latest/download/" +
		map[bool]string{true: "ffmpeg-master-latest-win64-gpl.zip", false: "ffmpeg-master-latest-linux64-gpl.tar.xz"}[WIN]
	GDL_RESERVA = "https://github.com/mikf/gallery-dl/releases/download/v1.31.10/" +
		map[bool]string{true: "gallery-dl.exe", false: "gallery-dl.bin"}[WIN]
)

const (
	API_DENO   = "https://api.github.com/repos/denoland/deno/releases/latest"
	API_YTDLP  = "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest"
	API_FFMPEG = "https://api.github.com/repos/yt-dlp/FFmpeg-Builds/releases/latest"
	API_GDL    = "https://api.github.com/repos/mikf/gallery-dl/releases?per_page=30"
)

// deno solves YouTube's JavaScript challenges: only used when the fast path is refused
var PROGS = []string{"yt-dlp", "ffmpeg", "gallery-dl", "deno"}

// precisa: the tools a download can't do without.
func precisa(s Spec) []string {
	switch s.Tipo {
	case "galeria":
		return []string{"gallery-dl"}
	case "info", "desc", "comentarios": // plain text
		return []string{"yt-dlp"}
	case "tr":
		if !s.ComVideo {
			return []string{"yt-dlp"}
		}
	}
	return []string{"yt-dlp", "ffmpeg"}
}

// PESO_MB: rough size of each download, to say before asking.
var PESO_MB = map[string]int{"yt-dlp": 23, "ffmpeg": 200, "gallery-dl": 21, "deno": 42}

// SAIDA receives the install messages; the tools screen swaps it to show them in its own rows.
var SAIDA io.Writer = os.Stdout

// DELE: everything webd itself puts in bin for each tool. Only these are ever deleted:
// bin could be someone else's folder if webd.exe was moved.
var DELE = map[string][]string{
	"yt-dlp":     {"yt-dlp_win", "yt-dlp_win.novo", "yt-dlp.exe", "yt-dlp", "yt-dlp_download.zip"},
	"ffmpeg":     {"ffmpeg.exe", "ffmpeg", "ffprobe.exe", "ffprobe", "ffmpeg_download.zip", "ffmpeg_download.tar.xz", "tar.tmp"},
	"gallery-dl": {"gallery-dl.exe", "gallery-dl"},
	"deno":       {"deno.exe", "deno", "deno_download.zip"},
}

func init() {
	if !WIN {
		PESO_MB["yt-dlp"], PESO_MB["ffmpeg"] = 40, 62
	}
}

func exeDe(prog string) string {
	if WIN {
		return prog + ".exe"
	}
	return prog
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

func achar(prog string) string {
	exe := exeDe(prog)
	for _, local := range []string{filepath.Join(BIN, prog+"_win", exe), filepath.Join(BIN, exe)} {
		if existe(local) { // the unpacked yt-dlp has a folder of its own
			return local
		}
	}
	p, _ := exec.LookPath(prog)
	return p
}

func ambiente() []string {
	return append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1",
		"DENO_DIR="+filepath.Join(CACHE, "deno"))
}

// comando: a child process with webd's environment and no extra window.
func comando(nome string, args ...string) *exec.Cmd {
	c := exec.Command(nome, args...)
	c.Env = ambiente()
	prepararFilho(c)
	return c
}

func get(url string, timeout time.Duration) (*http.Response, context.CancelFunc, error) {
	ctx, cancel := context.WithCancel(context.Background())
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), timeout)
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := http.DefaultClient.Do(req)
	if err == nil && resp.StatusCode != 200 {
		resp.Body.Close()
		err = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err != nil {
		cancel()
		return nil, nil, err
	}
	return resp, cancel, nil
}

var errHash = errors.New("sha256")

// baixarArquivo downloads url to destino; with sha (hex SHA-256), a file that doesn't match is thrown away.
func baixarArquivo(url, destino, sha string) bool {
	var err error
	for tentativa := range 3 {
		if tentativa > 0 {
			time.Sleep(3 * time.Second) // a fresh connection (DNS still warming up) often fails only once
		}
		if err = baixarUmaVez(url, destino, sha); err == nil {
			fmt.Fprint(SAIDA, "\r\033[K")
			return true
		}
		if err == errHash {
			fmt.Fprintf(SAIDA, "\r\033[K    %s%s%s\n", RD, t("hash_errado", "x", path.Base(url)), R)
			return false
		}
	}
	fmt.Fprintf(SAIDA, "\r\033[K    %s%s%s\n", RD, t("erro_rede", "x", err), R)
	return false
}

func baixarUmaVez(url, destino, sha string) error {
	tmp := destino + ".part"
	defer os.Remove(tmp)
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	resp, cancel, err := get(url, 0)
	if err != nil {
		return err
	}
	defer cancel()
	defer resp.Body.Close()
	parou := time.AfterFunc(time.Minute, cancel) // a dead connection would wait forever
	defer parou.Stop()
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	total, feito, buf, h := resp.ContentLength, int64(0), make([]byte, 256*1024), sha256.New()
	ultimo := time.Time{}
	for {
		n, errL := resp.Body.Read(buf)
		parou.Reset(time.Minute)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return err
			}
			h.Write(buf[:n])
			feito += int64(n)
			if time.Since(ultimo) > 100*time.Millisecond { // redraw ~10x a second, not per chunk
				barra(float64(feito), float64(max(total, 0)), 0, 0)
				ultimo = time.Now()
			}
		}
		if errL == io.EOF {
			break
		}
		if errL != nil {
			f.Close()
			return errL
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if sha != "" && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha) {
		return errHash
	}
	return os.Rename(tmp, destino)
}

func lerJSON(url string, v any) bool {
	resp, cancel, err := get(url, 20*time.Second)
	if err != nil {
		return false
	}
	defer cancel()
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(v) == nil
}

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Nome   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"` // "sha256:<hex>", computed by GitHub on upload
	} `json:"assets"`
}

// releaseGDL: url, tag and SHA-256 of the newest gallery-dl release that ships a standalone build.
func releaseGDL() (string, string, string) {
	alvo := map[bool]string{true: "gallery-dl.exe", false: "gallery-dl.bin"}[WIN]
	var rels []release
	lerJSON(API_GDL, &rels)
	for _, r := range rels {
		for _, a := range r.Assets {
			if a.Nome == alvo {
				return a.URL, r.Tag, strings.TrimPrefix(a.Digest, "sha256:")
			}
		}
	}
	return GDL_RESERVA, "", ""
}

// asset: download url of prog and its SHA-256 as GitHub lists it ("" when the API can't be reached).
func asset(prog string) (string, string) {
	if prog == "gallery-dl" {
		url, _, sha := releaseGDL()
		return url, sha
	}
	url := map[string]string{"ffmpeg": URL_FFMPEG, "deno": URL_DENO, "yt-dlp": URL_YTDLP}[prog]
	var rel release
	lerJSON(map[string]string{"ffmpeg": API_FFMPEG, "deno": API_DENO, "yt-dlp": API_YTDLP}[prog], &rel)
	for _, a := range rel.Assets {
		if a.Nome == path.Base(url) {
			return url, strings.TrimPrefix(a.Digest, "sha256:")
		}
	}
	return url, ""
}

func roda(exe string, args ...string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute) // the antivirus reads it all the first time
	defer cancel()
	c := exec.CommandContext(ctx, exe, args...)
	prepararFilho(c) // away from webd's console: the full-screen UI may be on it
	return c.Run() == nil
}

func instalar(prog string) bool {
	fmt.Fprintf(SAIDA, "  %s%s%s\n", DM, t("baixando", "x", prog), R)
	if !WIN && runtime.GOARCH != "amd64" {
		fmt.Fprintf(SAIDA, "    %s%s%s\n", YL, t("sem_win", "x", prog), R)
		return false
	}
	exe := exeDe(prog)
	destino := filepath.Join(BIN, exe)
	url, sha := asset(prog)
	if sha == "" { // shortcut: unchecked when the API is down or rate-limited; refuse instead if that matters
		fmt.Fprintf(SAIDA, "    %s%s%s\n", YL, t("sem_hash", "x", prog), R)
	}
	if prog == "gallery-dl" || (prog == "yt-dlp" && !WIN) { // one file, ready to run
		if !baixarArquivo(url, destino, sha) {
			return false
		}
	} else { // an archive: yt-dlp (Windows), ffmpeg, deno
		arq := filepath.Join(BIN, prog+"_download"+map[bool]string{true: ".tar.xz", false: ".zip"}[strings.HasSuffix(url, ".tar.xz")])
		if !baixarArquivo(url, arq, sha) {
			return false
		}
		fmt.Fprintf(SAIDA, "\r    %s%s%s", DM, t("extraindo"), R)
		var err error
		switch {
		case prog == "yt-dlp": // a whole folder, swapped in at once
			novo, pasta := filepath.Join(BIN, "yt-dlp_win.novo"), filepath.Join(BIN, "yt-dlp_win")
			os.RemoveAll(novo)
			if err = extrair(arq, novo, nil); err == nil {
				os.RemoveAll(pasta)
				err = os.Rename(novo, pasta)
				os.Remove(filepath.Join(BIN, "yt-dlp.exe")) // the old one-file build
				destino = filepath.Join(pasta, exe)
			}
		case strings.HasSuffix(arq, ".tar.xz"):
			err = extrairTar(arq, []string{exe, "ffprobe"})
		default:
			err = extrair(arq, BIN, []string{exe, exeDe("ffprobe")})
		}
		os.Remove(arq)
		fmt.Fprint(SAIDA, "\r\033[K")
		if err != nil {
			fmt.Fprintf(SAIDA, "    %s%s%s\n", RD, t("erro_rede", "x", err), R)
			return false
		}
	}
	if !WIN {
		for _, n := range []string{destino, filepath.Join(BIN, "ffprobe")} {
			if existe(n) {
				os.Chmod(n, 0o755)
			}
		}
	}
	if !existe(destino) {
		fmt.Fprintf(SAIDA, "    %s%s%s\n", RD, t("antivirus", "x", filepath.Base(destino)), R)
		return false
	}
	arg := "--version"
	if prog == "ffmpeg" {
		arg = "-version"
	}
	if !roda(destino, arg) {
		fmt.Fprintf(SAIDA, "    %s%s%s\n", RD, t("exe_falhou", "x", prog), R)
		return false
	}
	fmt.Fprintf(SAIDA, "    %s✓%s %s\n", GR, R, t("pronto", "x", prog))
	return true
}

// extrair unpacks a zip into dir: everything, or only the files named in so (flattened).
func extrair(arq, dir string, so []string) error {
	z, err := zip.OpenReader(arq)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		alvo := filepath.Join(dir, filepath.FromSlash(f.Name))
		if so != nil {
			nome := filepath.Base(filepath.FromSlash(f.Name))
			if f.FileInfo().IsDir() || !contem(so, nome) {
				continue
			}
			alvo = filepath.Join(dir, nome)
		} else if !strings.HasPrefix(alvo, filepath.Clean(dir)+string(os.PathSeparator)) {
			continue // zip slip: never write outside dir
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(alvo, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.Create(alvo)
		if err == nil {
			_, err = io.Copy(dst, src)
			if e := dst.Close(); err == nil {
				err = e
			}
		}
		src.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// extrairTar: Linux's ffmpeg comes as .tar.xz; the system tar unpacks it into a temporary
// folder inside bin, and only the files named in so are kept.
func extrairTar(arq string, so []string) error {
	tmp := filepath.Join(BIN, "tar.tmp")
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	if out, err := exec.Command("tar", "-xJf", arq, "-C", tmp).CombinedOutput(); err != nil {
		return fmt.Errorf("tar: %s", strings.TrimSpace(string(out)))
	}
	achados := 0
	err := filepath.Walk(tmp, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && contem(so, i.Name()) {
			achados++
			return os.Rename(p, filepath.Join(BIN, i.Name()))
		}
		return err
	})
	if err == nil && achados == 0 {
		err = fmt.Errorf("%v not in %s", so, filepath.Base(arq))
	}
	return err
}

func contem(l []string, x string) bool {
	for _, y := range l {
		if y == x {
			return true
		}
	}
	return false
}

var entrada = bufio.NewReader(os.Stdin)

func perguntar(txt string) string {
	fmt.Print(txt)
	l, err := entrada.ReadString('\n')
	if err != nil { // Ctrl+C or a closed input: never a yes
		return "\x00"
	}
	return strings.ToLower(strings.TrimSpace(l))
}

// garantir: true when every program exists; offers to install the missing ones.
func garantir(progs ...string) bool {
	for _, prog := range progs {
		if achar(prog) != "" {
			continue
		}
		if !ehTerminal() {
			fmt.Printf("  %s%s%s\n", RD, t("falta_cli", "x", prog), R)
			return false
		}
		r := perguntar("  " + YL + t("falta", "x", prog) + R)
		if !contem([]string{"", "s", "y", "sim", "yes"}, r) || !instalar(prog) {
			return false
		}
	}
	return true
}

func versaoLocal(prog string) string {
	exe := achar(prog)
	if exe == "" {
		return ""
	}
	arg := "--version"
	if prog == "ffmpeg" {
		arg = "-version"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, exe, arg)
	prepararFilho(c)
	out, _ := c.Output()
	linha := ""
	for _, l := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(l) != "" {
			linha = l
			break
		}
	}
	pos := map[string]int{"ffmpeg": 2, "deno": 1} // "ffmpeg version N-..." / "deno 2.9.6 (...)"
	p, ok := pos[prog]
	if !ok {
		return strings.TrimSpace(linha)
	}
	if partes := strings.Fields(linha); len(partes) > p {
		return partes[p]
	}
	return ""
}

var reData = regexp.MustCompile(`(20\d{2})-?(\d{2})-?(\d{2})`)
var reNum = regexp.MustCompile(`\d+`)

func data(txt string) string {
	if m := reData.FindStringSubmatch(txt); m != nil {
		return m[1] + "-" + m[2] + "-" + m[3]
	}
	return ""
}

// novaOuIgual: a >= b, comparing the numbers inside the version strings in order.
func novaOuIgual(a, b string) bool {
	na, nb := reNum.FindAllString(a, -1), reNum.FindAllString(b, -1)
	for i := range min(len(na), len(nb)) {
		if x, y := atoi(na[i]), atoi(nb[i]); x != y {
			return x > y
		}
	}
	return len(na) >= len(nb)
}

// estado: local version, plus up to date, missing, offline or the newer version.
func estado(prog string) (string, string) {
	local := versaoLocal(prog)
	if local == "" {
		return "", "ausente"
	}
	var rel struct {
		Tag  string `json:"tag_name"`
		Nome string `json:"name"`
		Data string `json:"published_at"`
	}
	remoto := ""
	switch prog {
	case "yt-dlp":
		lerJSON(API_YTDLP, &rel)
		remoto = rel.Tag
	case "ffmpeg":
		lerJSON(API_FFMPEG, &rel)
		if data(local) == "" { // a numbered release, from the PC: nothing to compare
			return local, "sem_rede"
		}
		local, remoto = data(local), data(ou(rel.Nome, rel.Data))
	case "deno":
		lerJSON(API_DENO, &rel)
		remoto = rel.Tag
	default:
		_, remoto, _ = releaseGDL()
	}
	local, remoto = strings.TrimPrefix(local, "v"), strings.TrimPrefix(remoto, "v")
	if remoto == "" || local == "" {
		return local, "sem_rede"
	}
	if novaOuIgual(local, remoto) {
		return local, "em_dia"
	}
	return local, remoto
}

// ferramentas shows the versions; acao "a" installs/updates what is pending. False when something didn't install.
func ferramentas(acao string) bool {
	if acao == "" {
		fmt.Printf("  %s%s%s", DM, t("consultando"), R)
	}
	type linha struct{ prog, local, est string }
	linhas := make([]linha, len(PROGS))
	feito, nova := make(chan bool), make(chan string, 1)
	go func() { nova <- versaoNova(API_WEBD) }()
	for i, p := range PROGS { // the four version checks at once
		go func() {
			l, e := estado(p)
			linhas[i] = linha{p, l, e}
			feito <- true
		}()
	}
	for range PROGS {
		<-feito
	}
	fmt.Print("\r\033[K")
	for _, l := range linhas {
		var marca string
		switch l.est {
		case "em_dia":
			marca = GR + "✓ " + t("em_dia") + R
		case "ausente":
			marca = DM + "○ " + t("ausente") + R
		case "sem_rede":
			marca = DM + "? " + t("sem_rede") + R
		default:
			marca = YL + "↑ " + t("nova", "x", l.est) + R
		}
		fmt.Printf("  %-12s%s%-14s%s%s\n", l.prog, DM, ou(l.local, "—"), R, marca)
	}
	certo := true
	if acao == "a" {
		pend := 0
		for _, l := range linhas {
			if l.est == "sem_rede" {
				pend++ // not known to be up to date
			} else if l.est != "em_dia" {
				certo = instalar(l.prog) && certo
				pend++
			}
		}
		if pend == 0 {
			fmt.Printf("  %s%s%s\n", DM, t("nada"), R)
		}
	}
	if v := <-nova; v != "" {
		fmt.Printf("  %s%s%s  %s\n", YL, tx("versao", "x", v), R, SITE_VERSOES)
	}
	return certo
}

// peso: bytes webd's copy of prog takes in bin.
func peso(prog string) (total int64) {
	for _, n := range DELE[prog] {
		filepath.Walk(filepath.Join(BIN, n), func(_ string, i os.FileInfo, err error) error {
			if err == nil && !i.IsDir() {
				total += i.Size()
			}
			return nil
		})
	}
	return total
}

func apagarFerramenta(prog string) (err error) {
	for _, n := range DELE[prog] {
		for _, p := range []string{n, n + ".part"} {
			if e := os.RemoveAll(filepath.Join(BIN, p)); e != nil {
				err = e
			}
		}
	}
	os.Remove(BIN) // only if now empty
	return err
}

func remover() {
	if !existe(BIN) {
		fmt.Printf("  %s%s%s\n", DM, t("nada"), R)
		return
	}
	var total int64
	for _, p := range PROGS {
		total += peso(p)
	}
	r := perguntar("  " + YL + t("remover_q", "x", fmt.Sprintf("%.0f MB", float64(total)/1048576)) + R)
	if contem([]string{"s", "y", "sim", "yes"}, r) {
		certo := true
		for _, p := range PROGS {
			if apagarFerramenta(p) != nil {
				certo = false
				fmt.Printf("  %s%s%s\n", RD, tx("em_uso", "x", p), R)
			}
		}
		if certo {
			fmt.Printf("  %s✓%s %s\n", GR, R, t("removido"))
		}
	} else {
		fmt.Printf("  %s%s%s\n", DM, t("cancelado"), R)
	}
}

func barra(feito, total, vel, eta float64) {
	const larg = 24
	var txt string
	if total > 0 {
		frac := min(feito/total, 1)
		k := int(larg * frac)
		txt = fmt.Sprintf("%s%s%s%s%s  %3.0f%%", CY, strings.Repeat("━", k), DM, strings.Repeat("─", larg-k), R, frac*100)
	} else {
		txt = DM + strings.Repeat("─", larg) + R + "  " + tam(feito)
	}
	if vel > 0 {
		txt += "  " + DM + tam(vel) + "/s" + R
	}
	if eta > 0 {
		txt += fmt.Sprintf("  %s%d:%02d%s", DM, int(eta)/60, int(eta)%60, R)
	}
	fmt.Fprintf(SAIDA, "\r    %s\033[K", txt)
}

func tam(n float64) string {
	for _, u := range []string{"B", "KB", "MB", "GB"} {
		if n < 1024 {
			if u == "B" {
				return fmt.Sprintf("%.0f %s", n, u)
			}
			return fmt.Sprintf("%.1f %s", n, u)
		}
		n /= 1024
	}
	return fmt.Sprintf("%.1f TB", n)
}
