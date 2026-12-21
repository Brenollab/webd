package main

import "testing"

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
