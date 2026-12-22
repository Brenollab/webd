package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ferramenta is one row of the tools screen; est is "" while its version is being checked.
type ferramenta struct {
	local, est string
	bytes      int64 // webd's copy in bin
	doPC       bool  // not webd's: found on the PATH
	gen        int
}

var reCor = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// passoInst turns what instalar prints into the short text of a row.
type passoInst func(string)

func (f passoInst) Write(b []byte) (int, error) {
	if s := strings.Trim(reCor.ReplaceAllString(string(b), ""), "━─ \r\n"); s != "" {
		f(s)
	}
	return len(b), nil
}

// All of these are called with a.mu held; their goroutines lock it themselves.

func (a *App) abrirFerramentas() {
	if a.ferrs == nil {
		a.ferrs = make([]ferramenta, len(PROGS))
	} else if time.Since(a.ferrT) < 5*time.Minute { // GitHub allows 60 version checks an hour
		return
	}
	a.ferrT = time.Now()
	for i := range PROGS {
		a.checar(i)
	}
}

func (a *App) checar(i int) {
	prog, exe := PROGS[i], achar(PROGS[i])
	gen := a.ferrs[i].gen + 1
	a.ferrs[i] = ferramenta{bytes: peso(prog), doPC: exe != "" && !strings.HasPrefix(exe, BIN+string(os.PathSeparator)), gen: gen}
	go func() {
		local, est := estado(prog)
		a.mu.Lock()
		defer a.mu.Unlock()
		if f := &a.ferrs[i]; f.gen == gen {
			f.local, f.est = local, est
		}
	}()
}

func (a *App) instalarFerramentas(quais []int) {
	if a.ferrs == nil { // the tools screen was never opened
		a.ferrs = make([]ferramenta, len(PROGS))
	}
	a.instalando = PROGS[quais[0]]
	a.fimT.Add(1)
	go func() {
		defer a.fimT.Done()
		SAIDA = passoInst(func(s string) {
			a.mu.Lock()
			a.passo = s
			a.mu.Unlock()
		})
		for _, i := range quais {
			a.mu.Lock()
			a.instalando, a.passo = PROGS[i], ""
			a.mu.Unlock()
			ok := instalar(PROGS[i])
			a.mu.Lock()
			if !ok && (a.fase == "ferramentas" || a.fase == "falta") {
				a.aviso = "✗ " + PROGS[i] + ": " + a.passo
			}
			a.checar(i)
			a.mu.Unlock()
		}
		SAIDA = os.Stdout
		a.mu.Lock()
		defer a.mu.Unlock()
		a.instalando = ""
		a.verProgs()
		if a.fase == "falta" && !a.saindo && !slices.Contains(a.semProg, a.falta) { // go on with what was asked
			a.fase = a.faltaDe
			a.depois()
		}
	}()
}

// tirarFerramentas asks for the same key twice before deleting. A double click, or a key held
// down, is not an answer: nobody read the question yet.
func (a *App) tirarFerramentas(tecla, nome string, quais []int) {
	var total int64
	for _, i := range quais {
		total += a.ferrs[i].bytes
	}
	switch {
	case total == 0:
		a.aviso = tx("nao_e_dele", "x", nome)
	case a.confirma != tecla || time.Since(a.confirmaT) < 500*time.Millisecond:
		a.confirmaT = time.Now()
		a.confirma, a.aviso = tecla, tx("confirma", "x", nome, "mb", tam(float64(total)), "k", tecla)
	default:
		a.confirma, a.aviso = "", tx("tirou", "x", nome)
		for _, i := range quais {
			if apagarFerramenta(PROGS[i]) != nil {
				a.aviso = tx("em_uso", "x", PROGS[i])
			}
			a.checar(i)
		}
	}
}

func (a *App) teclaFerramentas(k string) {
	k = strings.ToLower(k)
	if k != a.confirma {
		a.confirma = ""
	}
	a.aviso = ""
	ocupado := a.instalando != "" || a.ativas() > 0
	if ocupado && contem([]string{"\r", "a", "x", "r"}, k) {
		a.aviso = tx("ocupado")
		return
	}
	n, f := len(PROGS), &a.ferrs[a.selF]
	switch k {
	case "up":
		a.selF = (a.selF - 1 + n) % n
	case "down":
		a.selF = (a.selF + 1) % n
	case "\r":
		switch {
		case f.est == "": // still checking
			a.aviso = t("consultando")
		case f.est == "em_dia" && !f.doPC:
			a.aviso = PROGS[a.selF] + ": " + t("em_dia")
		default:
			a.instalarFerramentas([]int{a.selF})
		}
	case "a":
		var quais []int
		for i, f := range a.ferrs {
			if f.est == "" {
				a.aviso = t("consultando")
				return
			}
			if f.est != "em_dia" && f.est != "sem_rede" {
				quais = append(quais, i)
			}
		}
		if len(quais) == 0 {
			a.aviso = tx("tudo_dia")
			return
		}
		a.instalarFerramentas(quais)
	case "x":
		a.tirarFerramentas("x", PROGS[a.selF], []int{a.selF})
	case "r":
		a.tirarFerramentas("r", tx("todas"), []int{0, 1, 2, 3})
	}
}

func (a *App) painelFerramentas(cols int, gira string) []linha {
	var itens [][2]string
	for i, f := range a.ferrs {
		size := "—"
		if f.bytes > 0 {
			size = tam(float64(f.bytes))
		}
		est := f.est
		switch {
		case PROGS[i] == a.instalando:
			est = gira + " " + corta(a.passo, 24)
		case est == "":
			est = gira
		case est == "em_dia", est == "ausente", est == "sem_rede":
			est = t(est)
		default:
			est = t("nova", "x", est)
		}
		if f.doPC && PROGS[i] != a.instalando {
			size = tx("do_pc")
		}
		itens = append(itens, [2]string{padDir(PROGS[i], 11) + padDir(corta(ou(f.local, "—"), 11), 12) + size, est})
	}
	out := caixaLista(a.abaAj, itens, a.selF, cols)
	if a.aviso != "" {
		out = append(out, linha{})
		for _, l := range quebra(simplificar(a.aviso), max(10, min(cols-6, 62))) {
			out = append(out, linha{{l, ""}})
		}
	}
	return out
}
