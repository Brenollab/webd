//go:build !windows

package main

import (
	"context"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

func prenderFilhos() {}
func ligarCores()    {}
func simples() bool  { return false }

// pastaDownloads: the desktop's Downloads folder (it has another name in other languages).
func pastaDownloads(casa string) string {
	if out, err := exec.Command("xdg-user-dir", "DOWNLOAD").Output(); err == nil {
		if p := strings.TrimSpace(string(out)); p != "" && p != casa {
			return p
		}
	}
	return filepath.Join(casa, "Downloads")
}

// areaTransf: the clipboard through whatever tool the desktop has (Wayland or X11), or "".
func areaTransf() string {
	for _, c := range [][]string{{"wl-paste", "--no-newline"}, {"xclip", "-o", "-selection", "clipboard"}, {"xsel", "-ob"}} {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		out, err := exec.CommandContext(ctx, c[0], c[1:]...).Output()
		cancel()
		if err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}

// prepararFilho: each child in a process group of its own, so cancel also ends the ffmpeg
// that yt-dlp started; webd ends them all when it closes (matarTodos).
func prepararFilho(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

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

func matarArvore(p *os.Process) {
	syscall.Kill(-p.Pid, syscall.SIGKILL) // the whole group
	p.Kill()
}

func abrir(alvo string) {
	prog := "xdg-open"
	if runtime.GOOS == "darwin" {
		prog = "open"
	}
	exec.Command(prog, alvo).Start()
}

func abrirPasta(_, pasta string) { abrir(pasta) }
func abrirArquivo(arq string)    { abrir(arq) }
func abrirMidia(arq string)      { abrir(arq) }

// copiar puts text in the clipboard, through the terminal.
func copiar(s string) {
	os.Stdout.WriteString("\033]52;c;" + base64.StdEncoding.EncodeToString([]byte(s)) + "\a")
}

// no system vault that is always there: the file is only readable by the user (0600)
func cifrar(b []byte) ([]byte, error)   { return b, nil }
func decifrar(b []byte) ([]byte, error) { return b, nil }

// Setup is Windows only: install.sh does it on Linux.
func ehSetup(string, []string) bool { return false }
func pastaApp() string              { return ROOT }
func instalarApp() int              { return 1 }
func removerApp() int               { return 1 }

// porNoPath links ~/.local/bin/webd to this webd (with tirar, removes that link if it is ours).
func porNoPath(tirar bool) {
	casa, _ := os.UserHomeDir()
	link := filepath.Join(casa, ".local", "bin", "webd")
	exe := filepath.Join(ROOT, "webd")
	atual, _ := os.Readlink(link)
	if tirar {
		if atual != exe {
			println2(DM + t("nada") + R)
			return
		}
		os.Remove(link)
		println2(GR + "✓" + R + " " + t("path_fora"))
		return
	}
	if atual == exe {
		println2(DM + t("path_ja") + R)
		return
	}
	if _, err := os.Lstat(link); err == nil && atual == "" {
		println2(t("path_nix", "x", ROOT)) // a real file of someone else's: leave it alone
		return
	}
	os.MkdirAll(filepath.Dir(link), 0o755)
	os.Remove(link)
	if err := os.Symlink(exe, link); err != nil {
		println2(t("path_nix", "x", ROOT))
		return
	}
	println2(GR + "✓" + R + " " + t("path_ok"))
}
