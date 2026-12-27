package main

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// The release ships this same exe as webd-setup.exe: opened under that name (or run as
// "webd setup"), it installs webd for the current user, like any app that needs no admin.

const CHAVE_APP = `Software\Microsoft\Windows\CurrentVersion\Uninstall\webd`

func ehSetup(exe string, args []string) bool {
	return (len(args) == 0 && strings.Contains(strings.ToLower(filepath.Base(exe)), "setup")) || slices.Equal(args, []string{"setup"})
}

// pastaApp: always the same place, one nobody tidies up: a webd that moves leaves the PATH behind.
func pastaApp() string {
	casa, _ := os.UserHomeDir()
	nova := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "webd")
	trazerAntiga(filepath.Join(pastaDownloads(casa), "webd"), nova)
	return nova
}

// trazerAntiga moves what the first installer left in Downloads, only webd's own files.
func trazerAntiga(antiga, nova string) {
	if !existe(filepath.Join(antiga, "webd.exe")) || existe(filepath.Join(antiga, ".git")) || existe(filepath.Join(nova, "webd.exe")) {
		return
	}
	os.MkdirAll(nova, 0o755)
	for _, n := range []string{"bin", "cache", "config.json", "historico.json", "baixados.json", "spotify.login", "webd.log"} {
		if !existe(filepath.Join(nova, n)) {
			os.Rename(filepath.Join(antiga, n), filepath.Join(nova, n))
		}
	}
	for _, n := range []string{"webd.exe", "install.ps1"} {
		os.Remove(filepath.Join(antiga, n))
	}
	os.Remove(antiga) // only if now empty
}

// AVISO answers for webd when webd.exe is gone: Windows runs an .exe first and only then a .cmd.
const AVISO = `@echo off
if exist "%~dp0webd.exe" "%~dp0webd.exe" %* & exit /b
echo.
echo   webd.exe is gone from %~dp0
echo   Windows Defender probably removed it by mistake: see Windows Security, Protection history.
echo   To install it again: https://github.com/Brenollab/webd/releases/latest
echo.
echo   O webd.exe sumiu dessa pasta. Deve ter sido o Windows Defender, por engano: veja em
echo   Seguranca do Windows, Historico de protecao. Para instalar de novo, use o link acima.
exit /b 1
`

func copiarExe(de, para string) error {
	src, err := os.Open(de)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(para + ".novo")
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if e := dst.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(para+".novo", para)
	}
	if err != nil {
		os.Remove(para + ".novo")
	}
	return err
}

// instalarApp installs into ROOT, which main already pointed at pastaApp().
func instalarApp() int {
	exe, _ := os.Executable()
	switch v := versaoInstalada(); v {
	case "":
		println2(t("inst_em", "x", ROOT))
	case VERSAO:
		println2(t("inst_ja", "v", v, "x", ROOT))
	default:
		println2(t("inst_atu", "de", v, "v", VERSAO, "x", ROOT))
	}
	if alvo := filepath.Join(ROOT, "webd.exe"); !strings.EqualFold(exe, alvo) {
		if err := copiarExe(exe, alvo); err != nil {
			println2(RD + t("inst_aberto", "x", err) + R)
			return 1
		}
	}
	os.Remove(filepath.Join(ROOT, "install.ps1")) // the first installer's uninstaller: Windows' Apps list replaces it
	os.WriteFile(filepath.Join(ROOT, "webd.cmd"), []byte(strings.ReplaceAll(AVISO, "\n", "\r\n")), 0o644)
	ok := true
	for _, p := range PROGS {
		ok = (achar(p) != "" || instalar(p)) && ok
	}
	porNoPath(false)
	registrarApp()
	if !ok {
		println2(YL + t("inst_falta") + R)
	}
	println2(DM + t("inst_onde", "x", ROOT) + R)
	return 0
}

// versaoInstalada: the version already in ROOT, or "" when there is none.
func versaoInstalada() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, CHAVE_APP, registry.QUERY_VALUE)
	if err != nil || !existe(filepath.Join(ROOT, "webd.exe")) {
		return ""
	}
	defer k.Close()
	v, _, _ := k.GetStringValue("DisplayVersion")
	return v
}

// registrarApp lists webd in Windows' Settings > Apps, with its own uninstall button.
func registrarApp() {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, CHAVE_APP, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	exe := filepath.Join(ROOT, "webd.exe")
	kb := int64(0)
	for _, p := range PROGS {
		kb += peso(p) / 1024
	}
	k.SetStringValue("DisplayName", "webd")
	k.SetStringValue("DisplayVersion", VERSAO)
	k.SetStringValue("Publisher", "Brenollab")
	k.SetStringValue("DisplayIcon", exe)
	k.SetStringValue("InstallLocation", ROOT)
	// webd can't delete its own running exe: cmd removes the folder once webd said yes and left
	k.SetStringValue("UninstallString", `cmd /c ""`+exe+`" setup --remove && rd /s /q "`+ROOT+`""`)
	k.SetDWordValue("EstimatedSize", uint32(kb))
	k.SetDWordValue("NoModify", 1)
	k.SetDWordValue("NoRepair", 1)
}

// removerApp undoes PATH and the Apps entry; 0 lets the UninstallString delete the folder.
func removerApp() int {
	k, err := registry.OpenKey(registry.CURRENT_USER, CHAVE_APP, registry.QUERY_VALUE)
	if err != nil {
		println2(t("nada"))
		return 1
	}
	onde, _, _ := k.GetStringValue("InstallLocation")
	k.Close()
	if !strings.EqualFold(onde, ROOT) { // another copy of webd, such as a clone
		println2(t("nada"))
		return 1
	}
	if !contem([]string{"s", "y", "sim", "yes"}, perguntar("  "+YL+t("tirar_app", "x", ROOT)+R)) {
		println2(DM + t("cancelado") + R)
		return 1
	}
	porNoPath(true)
	registry.DeleteKey(registry.CURRENT_USER, CHAVE_APP)
	return 0
}
