//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/term"
)

func pastaDownloads(casa string) string {
	// the real Downloads folder, even when it was moved (another drive, OneDrive)
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil && p != "" {
		return p
	}
	return filepath.Join(casa, "Downloads")
}

// pastaProibida: Windows' own folders and drive roots never take downloads, so a typo or a
// hand edit cannot fill (or clean .part files in) a system folder.
func pastaProibida(p string) bool {
	p = strings.TrimRight(filepath.Clean(p), `\`)
	if p == "" || len(p) <= 2 || !filepath.IsAbs(p) { // "", "C:", relative
		return true
	}
	for _, v := range []string{"SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramData", "ProgramW6432"} {
		if base := strings.TrimRight(os.Getenv(v), `\`); base != "" &&
			(strings.EqualFold(p, base) || strings.HasPrefix(strings.ToLower(p), strings.ToLower(base)+`\`)) {
			return true
		}
	}
	return false
}

// prenderFilhos: yt-dlp, ffmpeg and gallery-dl die with webd, even when the window is closed.
func prenderFilhos() {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	// kill on job close | breakaway ok (explorer and notepad must outlive webd)
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err == nil {
		windows.AssignProcessToJobObject(job, windows.CurrentProcess())
	}
	// the handle stays open on purpose: Windows closes it when webd ends, killing the job
}

func ligarCores() {
	for _, h := range []windows.Handle{windows.Stdout, windows.Stderr} {
		var m uint32
		if windows.GetConsoleMode(h, &m) == nil {
			windows.SetConsoleMode(h, m|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
		}
	}
}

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

// modoCru: keys one by one, arrows as escape sequences, and Ctrl+C as a plain key (no
// "Terminate batch job?" and no signal).
func modoCru(ligar bool) {
	if ligar {
		estadoTerm, _ = term.MakeRaw(int(os.Stdin.Fd()))
		// the classic console keeps clicks for its own text selection (quick edit) unless told
		// otherwise; Restore puts the user's mode back
		var m uint32
		h := windows.Handle(os.Stdin.Fd())
		if windows.GetConsoleMode(h, &m) == nil {
			windows.SetConsoleMode(h, m&^windows.ENABLE_QUICK_EDIT_MODE|windows.ENABLE_EXTENDED_FLAGS|windows.ENABLE_MOUSE_INPUT)
		}
	} else if estadoTerm != nil {
		term.Restore(int(os.Stdin.Fd()), estadoTerm)
		estadoTerm = nil
	}
}

func prepararFilho(*exec.Cmd) {} // the job object already ties children to webd

// matarArvore: the whole tree, since yt-dlp also starts ffmpeg.
func matarArvore(p *os.Process) {
	c := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid))
	c.Run()
	p.Kill()
}

// abrirSolto starts a program that must outlive webd (webd's job kills everything else).
func abrirSolto(nome string, args ...string) {
	c := exec.Command(nome, args...)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x01000000} // CREATE_BREAKAWAY_FROM_JOB
	if c.Start() != nil {
		exec.Command(nome, args...).Start() // an outer job may forbid breakaway
	}
}

// explorer takes a comma as the end of a path unless it is quoted, which Go only does for spaces.
func explorer(antes, alvo string) {
	for _, fl := range []uint32{0x01000000, 0} { // CREATE_BREAKAWAY_FROM_JOB; an outer job may forbid it
		c := exec.Command("explorer")
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: fl, CmdLine: `explorer ` + antes + `"` + alvo + `"`}
		if c.Start() == nil {
			return
		}
	}
}

func abrirPasta(arq, pasta string) {
	if st, err := os.Stat(arq); err == nil && st.IsDir() {
		explorer("", arq)
	} else if err == nil {
		explorer("/select,", arq)
	} else {
		explorer("", pasta)
	}
}

func abrirMidia(arq string) { explorer("", arq) }

// copiar puts text in the clipboard.
func copiar(s string) {
	c := exec.Command("clip")
	c.Stdin = strings.NewReader(s)
	c.Run()
}

// cifrar and decifrar use DPAPI: only this Windows user can open the result.
func cifrar(b []byte) ([]byte, error) {
	return dpapi(b, func(de, para *windows.DataBlob) error {
		return windows.CryptProtectData(de, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, para)
	})
}

func decifrar(b []byte) ([]byte, error) {
	return dpapi(b, func(de, para *windows.DataBlob) error {
		return windows.CryptUnprotectData(de, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, para)
	})
}

func dpapi(b []byte, f func(de, para *windows.DataBlob) error) ([]byte, error) {
	if len(b) == 0 {
		return nil, os.ErrInvalid
	}
	var r windows.DataBlob
	if err := f(&windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}, &r); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(r.Data)))
	return slices.Clone(unsafe.Slice(r.Data, r.Size)), nil
}

func abrirArquivo(arq string) { abrirSolto("notepad", arq) }

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
)

// areaTransf: the clipboard text, or "" on any failure.
func areaTransf() string {
	// opened and closed by the same thread, or it stays locked for every other program
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if r, _, _ := user32.NewProc("OpenClipboard").Call(0); r == 0 {
		return ""
	}
	defer user32.NewProc("CloseClipboard").Call()
	h, _, _ := user32.NewProc("GetClipboardData").Call(13) // CF_UNICODETEXT
	if h == 0 {
		return ""
	}
	p, _, _ := kernel32.NewProc("GlobalLock").Call(h)
	if p == 0 {
		return ""
	}
	defer kernel32.NewProc("GlobalUnlock").Call(h)
	return strings.TrimSpace(windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&p))))
}

// simples: the classic console font (Consolas) lacks some glyphs; Windows Terminal has them.
func simples() bool { return os.Getenv("WT_SESSION") == "" }

// aspaSolta returns the PATH entry with an unmatched quote: cmd finds nothing in the folders after it.
func aspaSolta(path string) string {
	ruim := ""
	for _, p := range strings.Split(path, ";") {
		if strings.Count(p, `"`)%2 == 1 {
			if ruim == "" {
				ruim = p
			} else {
				ruim = "" // closed here
			}
		}
	}
	return ruim
}

// arrumarPath puts alvo in the user PATH (or with tirar, takes it out). Folders webd was moved away from go,
// and another webd still there comes after this one.
func arrumarPath(partes []string, alvo string, tirar bool) (out []string) {
	onde := -1
	for _, p := range partes {
		limpo := strings.ToLower(strings.TrimRight(expandir(p), `\`))
		if strings.EqualFold(limpo, alvo) {
			if !tirar && onde < 0 {
				onde, out = len(out), append(out, p)
			}
			continue
		}
		if tirar {
			out = append(out, p)
			continue
		}
		if (strings.HasSuffix(limpo, `\webd`) || strings.HasSuffix(limpo, `\webd\go`)) && !strings.Contains(limpo, "%") {
			if _, err := os.Stat(limpo); os.IsNotExist(err) && existe(filepath.VolumeName(limpo)+`\`) { // not just an unplugged drive
				continue
			}
		}
		if onde < 0 && existe(filepath.Join(limpo, "webd.exe")) {
			onde, out = len(out), append(out, alvo)
		}
		out = append(out, p)
	}
	if !tirar && onde < 0 {
		out = append(out, alvo)
	}
	return
}

// porNoPath adds (or with tirar, removes) webd's folder to the user PATH.
func porNoPath(tirar bool) {
	alvo := ROOT
	k, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	atual, tipo, err := k.GetStringValue("Path")
	if err != nil && err != registry.ErrNotExist { // unreadable: writing would erase it
		println2(RD + err.Error() + R)
		return
	}
	if err != nil {
		atual, tipo = "", registry.EXPAND_SZ
	}
	var partes []string
	for _, p := range strings.Split(atual, ";") {
		if p != "" {
			partes = append(partes, p)
		}
	}
	maquina := ""
	if m, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.QUERY_VALUE); err == nil {
		maquina, _, _ = m.GetStringValue("Path")
		m.Close()
	}
	avisar := func(ate string) {
		if ruim := aspaSolta(maquina + ";" + ate); ruim != "" {
			println2(YL + t("path_aspa", "x", ruim) + R)
		}
	}
	mesmo := func(p string) bool { return strings.EqualFold(strings.TrimRight(p, `\`), alvo) }
	antes := partes
	if partes = arrumarPath(antes, alvo, tirar); slices.Equal(antes, partes) {
		if tirar {
			println2(DM + t("nada") + R)
		} else {
			println2(DM + t("path_ja") + R)
			avisar(strings.Join(partes[:slices.IndexFunc(partes, mesmo)+1], ";"))
		}
		return
	}
	novo := strings.Join(partes, ";")
	if tipo == registry.SZ {
		err = k.SetStringValue("Path", novo)
	} else {
		err = k.SetExpandStringValue("Path", novo)
	}
	if err != nil {
		return
	}
	// tell Explorer the environment changed so new terminals see it
	env, _ := windows.UTF16PtrFromString("Environment")
	user32.NewProc("SendMessageTimeoutW").Call(0xFFFF, 0x1A, 0, uintptr(unsafe.Pointer(env)), 2, 5000, 0)
	if tirar {
		println2(GR + "✓" + R + " " + t("path_fora"))
	} else {
		println2(GR + "✓" + R + " " + t("path_ok"))
		avisar(novo)
	}
}
