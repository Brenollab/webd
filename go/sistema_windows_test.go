package main

import "testing"

func TestEhSetup(t *testing.T) {
	for _, c := range []struct {
		exe  string
		args []string
		quer bool
	}{
		{`C:\d\webd-setup.exe`, nil, true},
		{`C:\d\webd-setup (1).exe`, nil, true}, // a second download
		{`C:\setup\webd.exe`, nil, false},
		{`C:\d\webd.exe`, []string{"setup"}, true},
		{`C:\d\webd.exe`, []string{"setup", "--remove"}, false},
		{`C:\d\webd-setup.exe`, []string{"--version"}, false},
	} {
		if ehSetup(c.exe, c.args) != c.quer {
			t.Error(c)
		}
	}
}

func TestAspaSolta(t *testing.T) {
	for path, quer := range map[string]string{
		`C:\a;C:\nodejs";C:\b`: `C:\nodejs"`,
		`C:\a;"C:\x;y";C:\b`:   "",
		`C:\a;"C:\x y";C:\b;`:  "",
		`C:\a;C:\b`:            "",
	} {
		if r := aspaSolta(path); r != quer {
			t.Errorf("%s: %q", path, r)
		}
	}
}
