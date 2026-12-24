// webd: video, audio, text and image downloader for the terminal, built on yt-dlp, ffmpeg
// and gallery-dl. One exe; it downloads the tools it needs next to itself.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func println2(s string) { fmt.Println("  " + s) }

func mostrarAjuda() {
	fmt.Println()
	for _, g := range AJUDA[CFG.Lingua] {
		for i, l := range g.linhas {
			nome := ""
			if i == 0 {
				nome = g.nome
			}
			fmt.Printf("  %s%s%s%s\n", g.cor, padDir(nome, 8), R, l)
		}
	}
	fmt.Printf("\n  %s%s%s\n\n", DM, EXEMPLOS[CFG.Lingua], R)
}

func cli(args []string) int {
	pasta, jobs, fmtID, listar, cookies := "", 1, "", false, ""
	var urls, palavras []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-o" && i+1 < len(args):
			pasta, i = expandir(args[i+1]), i+1
			if abs, err := filepath.Abs(pasta); err == nil { // "-o ." is the folder the user is in
				pasta = abs
			}
		case a == "-j" && i+1 < len(args) && reDig.MatchString(args[i+1]):
			jobs, i = max(1, atoi(args[i+1])), i+1
		case a == "-f" && i+1 < len(args):
			fmtID, i = args[i+1], i+1
		case (a == "-c" || a == "--cookies") && i+1 < len(args):
			cookies, i = absoluto(args[i+1]), i+1
			if !ehCookies(cookies) {
				fmt.Printf("  %s%s%s\n", RD, t("cookies_nao"), R)
				return 2
			}
		case a == "-F":
			listar = true
		case ehURL(a):
			if !slices.Contains(urls, a) { // the same link twice would fight over the same files
				urls = append(urls, a)
			}
		default:
			palavras = append(palavras, a)
		}
	}
	if len(urls) == 0 {
		fmt.Printf("  %s%s%s\n\n%s", RD, t("nao_conheco", "x", strings.Join(args, " ")), R, USO[CFG.Lingua])
		return 2
	}
	if pasta != "" && pastaProibida(pasta) {
		fmt.Printf("  %s%s%s\n", RD, t("pasta_sist"), R)
		return 2
	}
	s, erros := montar(palavras, fmtID)
	for _, e := range erros {
		fmt.Printf("  %s%s%s\n", RD, e, R)
	}
	if len(erros) > 0 {
		return 2
	}
	s.Nav = ou(cookies, s.Nav)
	if listar {
		cod := 0
		for _, u := range urls {
			if !listarFormatos(u, s.Nav) {
				cod = 1
			}
		}
		return cod
	}
	var spot []string
	urls = slices.DeleteFunc(urls, func(u string) bool {
		if ehSpotify(u) {
			spot = append(spot, u)
			return true
		}
		return false
	})
	certo := len(spot) == 0 || spotifyCLI(spot, s, pasta)
	if (len(urls) == 0 || baixar(urls, s, pasta, jobs)) && certo {
		return 0
	}
	return 1
}

// expandir: ~ and %VAR% / $VAR in a folder typed by hand.
func expandir(p string) string {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if casa, err := os.UserHomeDir(); err == nil && (p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`)) {
		p = filepath.Join(casa, p[1:])
	}
	for strings.Count(p, "%") >= 2 { // %USERPROFILE%
		i := strings.Index(p, "%")
		j := strings.Index(p[i+1:], "%") + i + 1
		v, ok := os.LookupEnv(p[i+1 : j])
		if !ok {
			break
		}
		p = p[:i] + v + p[j+1:]
	}
	return os.Expand(p, func(v string) string {
		if x, ok := os.LookupEnv(v); ok {
			return x
		}
		return "$" + v // a folder may have a $ in its name
	})
}

func principal(args []string) int {
	cmd := ""
	if len(args) > 0 {
		cmd = strings.ToLower(args[0])
	}
	switch {
	case len(args) == 0:
		if !ehTerminal() {
			fmt.Printf("  %s\n\n%s", t("sem_tela"), USO[CFG.Lingua])
			return 2
		}
		rodarTela()
	case contem([]string{"-h", "--help", "ajuda", "help", "?"}, cmd):
		fmt.Printf("\n  %swebd%s %s%s%s\n\n%s", BD, R, DM, VERSAO, R, USO[CFG.Lingua])
		mostrarAjuda()
	case contem([]string{"-v", "--version", "versao"}, cmd):
		fmt.Println("webd " + VERSAO)
	case contem([]string{"formatos", "formats", "-l"}, cmd):
		mostrarAjuda()
	case contem([]string{"instalar", "install"}, cmd):
		certo := true
		for _, p := range PROGS {
			certo = (achar(p) != "" || instalar(p)) && certo
		}
		ferramentas("-")
		if !certo {
			return 1
		}
	case contem([]string{"ferramentas", "tools"}, cmd):
		ferramentas("")
	case contem([]string{"atualizar", "update"}, cmd):
		if !ferramentas("a") {
			return 1
		}
	case contem([]string{"remover", "uninstall"}, cmd):
		remover()
	case cmd == "sites":
		var f []string
		for _, a := range args[1:] {
			if a != "--todos" {
				f = append(f, a)
			}
		}
		sites(strings.Join(f, " "), contem(args, "--todos"))
	case cmd == "path":
		porNoPath(contem(args, "--tirar"))
	case cmd == "setup" && contem(args, "--remove"):
		return removerApp()
	default:
		return cli(args)
	}
	return 0
}

func main() {
	exe, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	raiz, args := filepath.Dir(exe), os.Args[1:]
	setup := ehSetup(exe, args)
	if setup { // settings and tools go to the install folder, not next to the downloaded setup
		raiz = pastaApp()
		os.MkdirAll(raiz, 0o755)
	}
	definirRaiz(raiz)
	carregarConfig()
	ligarCores()
	prenderFilhos()
	limparVelhos()

	// Ctrl+C in the command line, or the window closing: log the links that did not finish.
	// Windows gives a closing console a few seconds; the job then kills the children.
	sinais := make(chan os.Signal, 1)
	signal.Notify(sinais, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		s := <-sinais
		if s == os.Interrupt && pararVivos() { // ends the recording, not webd: the file still has to be saved
			s = <-sinais
		}
		fechando.Store(true)
		matarTodos()
		esperarVivos(3 * time.Second)
		apagarCopias()
		modoCru(false)
		fmt.Print("\033[?25h\033[?2004l")
		motivo := t("log_fechou")
		if s != os.Interrupt {
			motivo = t("log_janela")
		}
		if arq := salvarLog(motivo); arq != "" && s == os.Interrupt {
			fmt.Printf("\n  %s%s%s", DM, t("log_salvo", "x", arq), R)
		}
		fmt.Printf("\n  %s%s%s\n", DM, t("tchau"), R)
		os.Exit(130)
	}()

	var cod int
	if setup {
		cod = instalarApp()
		if len(args) == 0 { // opened with a double click: keep the window up
			perguntar("\n  " + t("enter_fecha"))
		}
	} else {
		cod = principal(args)
	}
	matarTodos()
	apagarCopias()
	if arq := salvarLog(t("log_fechou")); arq != "" {
		fmt.Printf("  %s%s%s\n", DM, t("log_salvo", "x", arq), R)
	}
	os.Exit(cod)
}
