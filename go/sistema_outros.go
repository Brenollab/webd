//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/term"
)

func pastaDownloads(casa string) string { return filepath.Join(casa, "Downloads") }
func prenderFilhos()                    {}
func ligarCores()                       {}
func simples() bool                     { return false }
func areaTransf() string                { return "" }

func ehTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

type tela struct{ cols, rows int }

func tamanhoTela() tela {
	c, r, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || c <= 0 {
		return tela{100, 30}
	}
	return tela{c, r}
}

var estadoTerm *term.State

func modoCru(ligar bool) {
	if ligar {
		estadoTerm, _ = term.MakeRaw(int(os.Stdin.Fd()))
	} else if estadoTerm != nil {
		term.Restore(int(os.Stdin.Fd()), estadoTerm)
		estadoTerm = nil
	}
}

// pastaProibida: system folders never take downloads.
func pastaProibida(p string) bool {
	p = filepath.Clean(p)
	if !filepath.IsAbs(p) || p == "/" {
		return true
	}
	for _, s := range []string{"/bin", "/boot", "/dev", "/etc", "/lib", "/proc", "/sbin", "/sys", "/usr", "/var", "/System", "/Library", "/Applications"} {
		if p == s || strings.HasPrefix(p, s+"/") {
			return true
		}
	}
	return false
}

func matarArvore(p *os.Process) { p.Kill() }

func abrir(alvo string) {
	prog := "xdg-open"
	if runtime.GOOS == "darwin" {
		prog = "open"
	}
	exec.Command(prog, alvo).Start()
}

func abrirPasta(_, pasta string) { abrir(pasta) }
func abrirArquivo(arq string)    { abrir(arq) }

func porNoPath(bool) { println2(t("path_nix", "x", ROOT)) }
