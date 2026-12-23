//go:build windows && console

// Drives the real webd.exe in a new console window: real key events in, the screen read back.
// go build -o webd.exe . && go test -tags console -run TestConsole -v   (needs internet)
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pAttach      = kernel32.NewProc("AttachConsole")
	pFree        = kernel32.NewProc("FreeConsole")
	pWriteInput  = kernel32.NewProc("WriteConsoleInputW")
	pReadChars   = kernel32.NewProc("ReadConsoleOutputCharacterW")
	pConsoleWin  = kernel32.NewProc("GetConsoleWindow")
	pPostMessage = user32.NewProc("PostMessageW")
)

type registro struct { // INPUT_RECORD holding a KEY_EVENT_RECORD
	tipo, _     uint16
	desce       int32
	repete, vk  uint16
	scan, letra uint16
	controle    uint32
}

func abrirConsole(t *testing.T, nome string, acesso uint32) windows.Handle {
	n, _ := windows.UTF16PtrFromString(nome)
	h, err := windows.CreateFile(n, acesso, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(nome, err)
	}
	return h
}

func teclar(t *testing.T, teclas ...any) {
	h := abrirConsole(t, "CONIN$", windows.GENERIC_READ|windows.GENERIC_WRITE)
	defer windows.CloseHandle(h)
	var rs []registro
	for _, k := range teclas {
		switch x := k.(type) {
		case string:
			for _, r := range x {
				rs = append(rs, registro{tipo: 1, desce: 1, repete: 1, letra: uint16(r)}, registro{tipo: 1, repete: 1, letra: uint16(r)})
			}
		case uint16: // a virtual key: arrows, esc, enter
			l := uint16(0)
			if x == 0x0D || x == 0x1B {
				l = x
			}
			rs = append(rs, registro{tipo: 1, desce: 1, repete: 1, vk: x, letra: l}, registro{tipo: 1, repete: 1, vk: x, letra: l})
		}
	}
	var n uint32
	if r, _, err := pWriteInput.Call(uintptr(h), uintptr(unsafe.Pointer(&rs[0])), uintptr(len(rs)), uintptr(unsafe.Pointer(&n))); r == 0 {
		t.Fatal("WriteConsoleInput", err)
	}
}

func telaAtual(t *testing.T) string {
	h := abrirConsole(t, "CONOUT$", windows.GENERIC_READ|windows.GENERIC_WRITE)
	defer windows.CloseHandle(h)
	var info windows.ConsoleScreenBufferInfo
	windows.GetConsoleScreenBufferInfo(h, &info)
	w, a := int(info.Size.X), int(info.Size.Y)
	buf := make([]uint16, w*a)
	var n uint32
	pReadChars.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, uintptr(unsafe.Pointer(&n)))
	var ls []string
	for y := range a {
		if l := strings.TrimRight(string(windows.UTF16ToString(buf[y*w:(y+1)*w])), " "); l != "" {
			ls = append(ls, l)
		}
	}
	return strings.Join(ls, "\n")
}

func esperarTexto(t *testing.T, txt string, ate time.Duration) string {
	fim := time.Now().Add(ate)
	for {
		tela := telaAtual(t)
		if strings.Contains(tela, txt) {
			return tela
		}
		if time.Now().After(fim) {
			t.Fatalf("não apareceu %q:\n%s", txt, tela)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestConsole(t *testing.T) {
	raiz := t.TempDir()
	saida := filepath.Join(raiz, "baixados")
	os.MkdirAll(saida, 0o755)
	exe, _ := os.ReadFile("webd.exe")
	os.WriteFile(filepath.Join(raiz, "webd.exe"), exe, 0o755)
	cfg := strings.ReplaceAll(`{"pasta": "PASTA"}`, "PASTA", strings.ReplaceAll(saida, `\`, `\\`))
	os.WriteFile(filepath.Join(raiz, "config.json"), []byte(cfg), 0o644)
	bin, _ := filepath.Abs("bin")

	// CreateProcess without redirected handles, so webd gets the new console (exec.Cmd would pass NUL)
	os.Setenv("PATH", bin+";"+filepath.Join(bin, "yt-dlp_win")+";"+os.Getenv("PATH"))
	// conhost on purpose: Windows 11 may open new consoles in Windows Terminal, which ignores WM_CLOSE
	linhaCmd, _ := windows.UTF16PtrFromString(`conhost.exe "` + filepath.Join(raiz, "webd.exe") + `"`)
	var si windows.StartupInfo
	var pi windows.ProcessInformation
	si.Cb = uint32(unsafe.Sizeof(si))
	if err := windows.CreateProcess(nil, linhaCmd, nil, nil, false, 0x10, nil, nil, &si, &pi); err != nil {
		t.Fatal(err)
	}
	var pid uint32
	for range 50 { // webd's pid: the child of that conhost
		snap, _ := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
		var e windows.ProcessEntry32
		e.Size = uint32(unsafe.Sizeof(e))
		for err := windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
			if e.ParentProcessID == pi.ProcessId && windows.UTF16ToString(e.ExeFile[:]) == "webd.exe" {
				pid = e.ProcessID
			}
		}
		windows.CloseHandle(snap)
		if pid != 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	proc, err := os.FindProcess(int(pid))
	if pid == 0 || err != nil {
		t.Fatal("webd.exe did not start")
	}
	defer exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(pid)).Run()
	c := struct{ Process *os.Process }{proc}
	fim := make(chan error, 1)
	go func() { _, err := proc.Wait(); fim <- err }()
	time.Sleep(1500 * time.Millisecond)
	select {
	case err := <-fim:
		t.Fatal("webd ended right away:", err)
	default:
	}
	pFree.Call()
	if r, _, err := pAttach.Call(uintptr(c.Process.Pid)); r == 0 {
		c.Process.Kill()
		t.Fatal("AttachConsole", err)
	}

	esperarTexto(t, "Paste a link", 5*time.Second)
	teclar(t, "https://www.youtube.com/watch?v=jNQXAC9IVRw") // typed fast = a paste
	tela := esperarTexto(t, "Me at the zoo", 30*time.Second)
	t.Log("escolha:\n" + tela)
	teclar(t, uint16(0x27), uint16(0x28), uint16(0x28)) // right, down, down: audio tab, ogg
	tela = esperarTexto(t, "› ♪ ogg", 3*time.Second)
	teclar(t, uint16(0x0D))
	tela = esperarTexto(t, "Me at the zoo.ogg", 60*time.Second)
	t.Log("pronto:\n" + tela)
	teclar(t, uint16(0x1B), "\x10") // esc, ^p
	tela = esperarTexto(t, "file with the same name", 3*time.Second)
	teclar(t, uint16(0x1B), "\x13") // ^s, no file yet
	tela = esperarTexto(t, "my_spotify_data.zip", 5*time.Second)
	teclar(t, uint16(0x1B), strings.Repeat("k", 40))
	esperarTexto(t, "kkkk", 3*time.Second)
	for range 8 { // backspace held down, at the keyboard's repeat rate
		teclar(t, "\x08")
		time.Sleep(33 * time.Millisecond)
	}
	esperarTexto(t, "https://youtube.com/watch", 3*time.Second) // empty again
	teclar(t, "https://www.youtube.com/watch?v=dQw4w9WgXcQ 4k mkv", uint16(0x0D))
	esperarTexto(t, "%", 60*time.Second)

	// closing the window mid-download: the link goes to webd.log and nothing stays running
	hwnd, _, _ := pConsoleWin.Call()
	pFree.Call()                          // detach first, or closing the window would end this test too
	pPostMessage.Call(hwnd, 0x0010, 0, 0) // WM_CLOSE
	select {
	case <-fim:
	case <-time.After(15 * time.Second):
		t.Fatal("webd não fechou")
	}
	pFree.Call()
	time.Sleep(time.Second)
	log, _ := os.ReadFile(filepath.Join(raiz, "webd.log"))
	t.Log("webd.log:\n" + string(log))
	if !strings.Contains(string(log), "dQw4w9WgXcQ") || !strings.Contains(string(log), TXT["en"]["log_janela"]) || !strings.Contains(string(log), TXT["en"]["log_faltam"]) {
		t.Fatal("log")
	}
	if ogg, _ := filepath.Glob(filepath.Join(saida, "*.ogg")); len(ogg) != 1 {
		t.Fatal("ogg", ogg)
	}
	out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq yt-dlp.exe", "/FO", "CSV", "/NH").Output()
	vivos := 0
	for _, l := range strings.Split(string(out), "\n") {
		if strings.Contains(l, "yt-dlp.exe") {
			vivos++
		}
	}
	if vivos > 0 {
		t.Fatalf("yt-dlp still running after the window closed: %s", out)
	}
}
