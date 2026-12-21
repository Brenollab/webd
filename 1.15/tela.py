"""Full-screen UI for `webd` with no arguments: paste a link, pick, done.
Layout and flow inspired by yoinks (MIT, Pablo Stanley); the download engine is webd's."""
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
import unicodedata
from pathlib import Path
from urllib.parse import urlparse

W = None  # the running webd module, set by rodar()

TXT = {
    "pt": {
        "tagline": "cole. escolha. pronto.",
        "cole": "Cole um link", "botao": "baixar", "pasta_tit": "Pasta de destino",
        "ajustes": "ajustes", "mudar": "mudar", "editar": "editar arquivo", "ligado": "ligado",
        "desligado": "desligado", "nenhum": "nenhum", "salvo_em": "salvo em {x}  ·  dá para editar à mão",
        "clip": "tem um link copiado  ·  ⇥ cola", "clip_ok": "da área de transferência  ·  ↵ baixa",
        "nao_link": "isso não parece um link: cole o endereço completo",
        "abrindo": "abrindo o link…", "abas": ("vídeo", "áudio", "extras"),
        "escolher": "escolher", "aba": "aba", "baixar": "baixar", "voltar": "voltar",
        "sair": "sair", "cancelar": "cancelar", "historico": "histórico", "pasta": "pasta",
        "idioma": "english", "tentar": "tentar de novo", "abrir": "abrir pasta",
        "outro": "↵ baixar outro", "galeria": "baixar como galeria", "playlist": "playlist",
        "so_este": "só este", "inteira": "inteira", "comecando": "começando…",
        "processando": "processando…", "parte": "parte {n}", "resta": "{x} restante",
        "pronto": "✓ pronto! ", "onde": "seu arquivo está em:", "prontos": "✓ {ok} de {n} prontos ",
        "videos": "{n} vídeos", "original": "original (sem converter)",
        "cancelado": "cancelado",
        "desc": {"mp3": "toca em tudo", "m4a": "leve, celular", "ogg": "vorbis, livre",
                 "opus": "menor, ótimo", "flac": "sem perda", "wav": "sem compressão",
                 "alac": "sem perda, apple", "wma": "windows antigo", "aiff": "sem perda, mac"},
    },
    "en": {
        "tagline": "paste. pick. done.",
        "cole": "Paste a link", "botao": "download", "pasta_tit": "Save to folder",
        "ajustes": "settings", "mudar": "change", "editar": "edit file", "ligado": "on",
        "desligado": "off", "nenhum": "none", "salvo_em": "saved in {x}  ·  editable by hand",
        "clip": "link in your clipboard  ·  ⇥ paste", "clip_ok": "from your clipboard  ·  ↵ download",
        "nao_link": "that doesn't look like a link: paste the full address",
        "abrindo": "opening the link…", "abas": ("video", "audio", "extras"),
        "escolher": "choose", "aba": "tab", "baixar": "download", "voltar": "back",
        "sair": "quit", "cancelar": "cancel", "historico": "history", "pasta": "folder",
        "idioma": "português", "tentar": "try again", "abrir": "open folder",
        "outro": "↵ download another", "galeria": "download as gallery", "playlist": "playlist",
        "so_este": "this one", "inteira": "whole", "comecando": "starting…",
        "processando": "processing…", "parte": "part {n}", "resta": "{x} left",
        "pronto": "✓ done! ", "onde": "find your file in:", "prontos": "✓ {ok} of {n} done ",
        "videos": "{n} videos", "original": "original (no conversion)",
        "cancelado": "canceled",
        "desc": {"mp3": "plays anywhere", "m4a": "light, phones", "ogg": "vorbis, free",
                 "opus": "smallest, great", "flac": "lossless", "wav": "uncompressed",
                 "alac": "lossless, apple", "wma": "old windows", "aiff": "lossless, mac"},
    },
}

LOGO = ["█ █ █ █▀▀ █▀▄ █▀▄",
        "█ █ █ █▀▀ █▀▄ █ █",
        " ▀ ▀  ▀▀▀ ▀▀  ▀▀ "]
SITES = "youtube · x · instagram · tiktok · soundcloud · +1800"
VIDEOS = ("mp4", "mkv", "webm", "mov", "avi", "flv", "ts", "m4v", "3gp", "wmv", "mpg", "ogv", "gif")
AUDIOS = ("mp3", "m4a", "ogg", "opus", "flac", "wav", "alac", "aiff", "wma", "mka", "ac3",
          "eac3", "mp2", "amr", "wv", "tta", "caf", "au", "oga")
EXTRAS = [  # (pt, en, format words)
    ("legenda · srt", "subtitles · srt", ["legenda", "srt"]),
    ("legenda · vtt", "subtitles · vtt", ["legenda", "vtt"]),
    ("transcrição · txt", "transcript · txt", ["tr", "txt"]),
    ("transcrição · md", "transcript · md", ["tr", "md"]),
    ("transcrição · json", "transcript · json", ["tr", "json"]),
    ("capa · jpg", "cover · jpg", ["capa", "jpg"]),
    ("capa · png", "cover · png", ["capa", "png"]),
    ("info · json", "info · json", ["info"]),
    ("descrição", "description", ["desc"]),
    ("comentários (1000)", "comments (1000)", ["comentarios"]),
    ("galeria · imagens", "gallery · images", ["galeria"]),
    ("galeria · zip", "gallery · zip", ["galeria", "zip"]),
]
AJUSTES = [  # (config.json key, pt, en)
    ("pasta", "pasta de download", "download folder"),
    ("lingua", "idioma", "language"),
    ("video_padrao", "formato de vídeo padrão", "default video format"),
    ("audio_capa_e_tags", "capa e tags no áudio", "cover and tags in audio"),
    ("video_capitulos_e_tags", "capítulos e tags no vídeo", "chapters and tags in video"),
    ("modo_rapido", "modo rápido (YouTube)", "fast mode (YouTube)"),
    ("partes_paralelas", "partes baixadas em paralelo", "parallel fragments"),
    ("navegador_cookies", "login pelo navegador", "sign in via browser"),
    ("tirar_patrocinio", "cortar patrocínio", "cut sponsor segments"),
    ("legenda_embutida", "legenda embutida no vídeo", "subtitles inside the video"),
    ("guardar_historico", "guardar histórico de links", "keep link history"),
]
PLATAFORMAS = {"youtube.com": "YouTube", "youtu.be": "YouTube", "x.com": "X / Twitter",
               "twitter.com": "X / Twitter", "instagram.com": "Instagram",
               "threads.net": "Threads", "threads.com": "Threads", "tiktok.com": "TikTok",
               "vimeo.com": "Vimeo", "twitch.tv": "Twitch", "reddit.com": "Reddit",
               "facebook.com": "Facebook", "soundcloud.com": "SoundCloud",
               "bandcamp.com": "Bandcamp", "pinterest.com": "Pinterest"}
GIRA = "╭╮╯╰"  # a rounded corner going around
# the classic console font (Consolas) lacks these; Windows Terminal falls back to other fonts
SIMPLES = {"❯": "›", "✓": "√", "✗": "×", "▶": "►", "◆": "♦", "↵": "enter", "⇥": "tab"}
DM, BD, INV = "\033[2m", "\033[1m", "\033[7m"


def tx(chave, **kw):
    v = TXT[W.CFG["lingua"]][chave]
    return v.format(**kw) if kw else v


# --- text helpers --------------------------------------------------------------

def larg(txt):
    return sum(0 if unicodedata.combining(c) else 2 if unicodedata.east_asian_width(c) in "WF"
               else 1 for c in txt)


def corta(txt, n):
    if larg(txt) <= n:
        return txt
    while txt and larg(txt) > n - 1:
        txt = txt[:-1]
    return txt + "…"


def corta_esq(txt, n):
    """Paths: keep the end, which is the part that matters."""
    return txt if len(txt) <= n else "…" + txt[-(n - 1):]


def quebra(txt, n):
    linhas, atual = [], ""
    for p in txt.split():
        if atual and larg(atual) + 1 + larg(p) > n:
            linhas.append(atual)
            atual = p
        else:
            atual = f"{atual} {p}" if atual else p
    return [corta(l, n) for l in linhas + [atual] if l]


def hms(seg):
    seg = int(seg or 0)
    h, m, s = seg // 3600, seg % 3600 // 60, seg % 60
    return f"{h}:{m:02d}:{s:02d}" if h else f"{m}:{s:02d}"


def plataforma(url):
    host = urlparse(url if "://" in url else "https://" + url).hostname or ""
    host = host.lower().removeprefix("www.").removeprefix("m.")
    return next((v for k, v in PLATAFORMAS.items() if host == k or host.endswith("." + k)), host)


def area_transf():
    """Clipboard text on Windows, '' elsewhere or on any failure."""
    if not W.WIN:
        return ""
    try:
        import ctypes
        u, k = ctypes.windll.user32, ctypes.windll.kernel32
        u.GetClipboardData.restype = ctypes.c_void_p
        k.GlobalLock.restype, k.GlobalLock.argtypes = ctypes.c_void_p, [ctypes.c_void_p]
        k.GlobalUnlock.argtypes = [ctypes.c_void_p]
        if not u.OpenClipboard(None):
            return ""
        try:
            h = u.GetClipboardData(13)  # CF_UNICODETEXT
            p = k.GlobalLock(h) if h else None
            txt = ctypes.wstring_at(p) if p else ""
            if p:
                k.GlobalUnlock(h)
            return txt.strip()
        finally:
            u.CloseClipboard()
    except Exception:
        return ""


# --- keyboard and screen ---------------------------------------------------------

if os.name == "nt":
    import msvcrt

    _ESP = {"H": "up", "P": "down", "K": "left", "M": "right"}

    def teclas(espera):
        fim = time.time() + espera
        while not msvcrt.kbhit() and time.time() < fim:
            time.sleep(0.01)
        out = []
        while msvcrt.kbhit():
            c = msvcrt.getwch()
            out.append(_ESP.get(msvcrt.getwch(), "") if c in ("\x00", "\xe0") else c)
        return out

    _modo = None

    def modo_cru(ligar):
        """Ctrl+C as a plain key: no SIGINT, so cmd never asks "Terminate batch job (Y/N)?"."""
        global _modo
        import ctypes
        k = ctypes.windll.kernel32
        h = k.GetStdHandle(-10)  # STD_INPUT_HANDLE
        if ligar:
            m = ctypes.c_uint32()
            if k.GetConsoleMode(h, ctypes.byref(m)):
                _modo = m.value
                k.SetConsoleMode(h, _modo & ~0x1)  # drop ENABLE_PROCESSED_INPUT
        elif _modo is not None:
            k.SetConsoleMode(h, _modo)
else:
    import select
    import termios
    import tty

    _SEQ = {"\x1b[A": "up", "\x1b[B": "down", "\x1b[C": "right", "\x1b[D": "left",
            "\x1bOA": "up", "\x1bOB": "down", "\x1bOC": "right", "\x1bOD": "left"}
    _antigo = None

    def teclas(espera):
        fd = sys.stdin.fileno()
        if not select.select([fd], [], [], espera)[0]:
            return []
        txt = os.read(fd, 4096).decode("utf-8", "replace")
        out, i = [], 0
        while i < len(txt):
            seq = next((s for s in _SEQ if txt.startswith(s, i)), None)
            if seq:
                out.append(_SEQ[seq])
                i += len(seq)
            else:
                out.append({"\x7f": "\x08", "\n": "\r"}.get(txt[i], txt[i]))
                i += 1
        return out

    def modo_cru(ligar):
        global _antigo
        fd = sys.stdin.fileno()
        if ligar:
            _antigo = termios.tcgetattr(fd)
            tty.setcbreak(fd)
        elif _antigo:
            termios.tcsetattr(fd, termios.TCSADRAIN, _antigo)


def entrar():
    modo_cru(True)
    sys.stdout.write("\033[?1049h\033[?25l")
    sys.stdout.flush()


def sair_tela():
    sys.stdout.write("\033[?25h\033[?1049l")
    sys.stdout.flush()
    modo_cru(False)


def pinta(segs):
    return "".join(f"{e}{t}\033[0m" if e else t for t, e in segs)


# --- the app ---------------------------------------------------------------------------

class App:
    def __init__(self):
        self.fase, self.texto, self.aviso, self.urls = "input", "", "", []
        self.info, self.aba, self.sel, self.ext_v, self.playlist = None, 0, [0, 0, 0], 0, False
        self.proc, self.gen, self.prog, self.resultado, self.erro = None, 0, {}, None, ""
        self.erro_galeria, self.saindo, self.info_arq, self.sel_aj = False, False, None, 0
        self.hist_i, self.fim, self.inicio = -1, False, time.time()
        self.delays = [[(hash((r, c)) % 450) / 1000 for c in range(len(LOGO[0]))] for r in range(3)]
        self.clip = area_transf()

    # ----- options for the picker
    def opcoes(self):
        info = self.info or {}
        if self.aba == 0:
            ext = VIDEOS[self.ext_v]
            fmts = info.get("formats") or []
            nada = (None, "none")
            auds = [f for f in fmts if f.get("acodec") not in nada and f.get("vcodec") in nada]
            ba = max(auds, key=lambda f: f.get("abr") or f.get("tbr") or 0, default={})
            tam_a = ba.get("filesize") or ba.get("filesize_approx") or 0
            vids = [f for f in fmts if f.get("vcodec") not in nada and f.get("height")]
            ops = []
            for h in sorted({f["height"] for f in vids}, reverse=True)[:8]:
                b = max((f for f in vids if f["height"] == h), key=lambda f: (
                    (f.get("ext") == "mp4") * 10000 + str(f.get("vcodec")).startswith("avc") * 5000
                    + (f.get("tbr") or 0)))
                tam = (b.get("filesize") or b.get("filesize_approx") or 0) \
                    + (0 if b.get("acodec") not in nada else tam_a)
                rot = f"{h}p · {ext}" + (f" · ~{W._tam(tam)}" if tam and ext != "gif" else "")
                ops.append(("▶", rot, [ext], h))
            if not ops:  # playlists and sites without a format list
                melhor = "melhor" if W.CFG["lingua"] == "pt" else "best"
                ops = [("▶", f"{melhor} · {ext}", [ext], None)] + \
                      [("▶", f"{h}p · {ext}", [ext], h) for h in (1080, 720, 480, 360)]
            return ops
        if self.aba == 1:
            desc = tx("desc")
            ops = [("♪", f"{a:<5}" + (f"{DM}{desc[a]}" if a in desc else ""), [a], None) for a in AUDIOS]
            return ops + [("♪", tx("original"), ["audio"], None)]
        i = 0 if W.CFG["lingua"] == "pt" else 1
        return [("◆", e[i], e[2], None) for e in EXTRAS]

    # ----- workers
    def sondar(self):
        gen, url = self.gen, self.urls[0]
        self.fase, self.aviso = "probe", ""
        self.apagar_info()
        base = [W.achar("yt-dlp") or "yt-dlp", "-J", "--flat-playlist", "--no-playlist",
                "--no-warnings", "--cache-dir", str(W.CACHE / "yt-dlp")]
        if W.CFG["navegador_cookies"]:
            base += ["--cookies-from-browser", W.CFG["navegador_cookies"]]
        deno = W.achar("deno")
        # fast path first (no JavaScript challenge solver, ~6 s less on YouTube), deno if refused
        com_js = ["--js-runtimes", f"deno:{deno}"] if deno else []
        jeitos = [["--no-js-runtimes"], com_js] if W.CFG["modo_rapido"] else [com_js]

        def tarefa():
            for extra in jeitos:
                try:
                    p = subprocess.Popen(base + extra + [url], stdout=subprocess.PIPE,
                                         stderr=subprocess.PIPE, text=True, encoding="utf-8",
                                         errors="replace", env=W._env())
                    self.proc = p
                    out, err = p.communicate()
                except OSError as e:
                    out, err, p = "", str(e), None
                if gen != self.gen or (p and p.returncode == 0) or not W.RETENTAR.search(err):
                    break
            if gen != self.gen:
                return
            try:
                if p and p.returncode == 0:
                    self.info = json.loads(out)
                    # saved so the download skips a second extraction (yt-dlp --load-info-json)
                    W.CACHE.mkdir(exist_ok=True)
                    fd, self.info_arq = tempfile.mkstemp(prefix="webd-", suffix=".json",
                                                         dir=W.CACHE)
                    with os.fdopen(fd, "w", encoding="utf-8") as f:
                        f.write(out)
                    self.aba, self.sel, self.fase = 0, [0, 0, 0], "escolha"
                    if W.CFG["video_padrao"] in VIDEOS:
                        self.ext_v = VIDEOS.index(W.CFG["video_padrao"])
                    return
            except ValueError:
                pass
            linhas = [l for l in err.splitlines() if "ERROR:" in l] or err.splitlines() or ["?"]
            self.mostrar_erro(W.explicar(linhas[-1].split("ERROR:", 1)[-1].strip()), galeria=True)
            W.marcar(url, "erro", self.erro)

        threading.Thread(target=tarefa, daemon=True).start()

    def baixar(self, spec, rotulo):
        if spec["tipo"] == "galeria" and not W.achar("gallery-dl"):
            sair_tela()
            ok = W.garantir("gallery-dl")
            entrar()
            if not ok:
                return
        if self.playlist or (self.info or {}).get("_type") == "playlist":
            spec["mods"].add("playlist")
        gen, pasta = self.gen, W.CFG["pasta"]
        self.fase, self.inicio = "baixando", time.time()
        self.prog = {"rot": rotulo, "titulo": (self.info or {}).get("title") or self.urls[0]}

        def cb(ev, dado):
            if gen != self.gen:
                return
            pr = self.prog
            if ev == "proc":
                self.proc = dado
            elif ev == "titulo":
                pr.update(titulo=dado, n=pr.get("n", 0) + 1, parte=0, ult=0, dados=None, conv=None)
            elif ev == "progresso":
                if dado[0] < pr.get("ult", 0):
                    pr["parte"] = pr.get("parte", 0) + 1
                pr["ult"], pr["dados"] = dado[0], dado
            elif ev == "convertendo":
                pr["conv"] = dado
            elif ev == "galeria":
                pr["arqs"] = dado

        urls = list(self.urls)
        for u in urls:
            W.marcar(u, "fila")
        # reuse the probe only where it is safe: one plain video or audio download
        info = self.info_arq if (len(urls) == 1 and spec["tipo"] in ("video", "audio")
                                 and "playlist" not in spec["mods"] and self.info) else None

        def tarefa():
            res = []
            try:
                Path(pasta).mkdir(parents=True, exist_ok=True)
                for i, u in enumerate(urls):
                    self.prog.update(i=i, dados=None, conv=None)
                    res.append(W.executar(spec, u, pasta, quieto=True, cb=cb, info=info,
                                          cancelado=lambda: gen != self.gen))
                    if gen != self.gen:
                        if not self.saindo:  # esc: canceled on purpose, nothing to log
                            for x in urls[i:]:
                                W.marcar(x, "tirar")
                        return  # quitting: the links stay queued and go to webd.log
                    W.marcar(u, "ok" if res[-1][0] else "erro", res[-1][3])
            except Exception as e:  # keep the UI alive, show what broke
                res.append((False, None, [], str(e)))
                W.marcar(urls[len(res) - 1], "erro", str(e))
            if gen != self.gen:
                return
            ok = [r for r in res if r[0]]
            if not ok:
                self.mostrar_erro(res[-1][3] or W.t("falhou"))
                return
            arqs = [a for r in ok for a in r[2]]
            self.resultado = {"ok": len(ok), "n": len(res), "arq": arqs[-1] if arqs else pasta,
                              "erro": next((r[3] for r in res if not r[0]), "")}
            self.adicionar_hist(self.urls[0])
            self.fase = "pronto"

        threading.Thread(target=tarefa, daemon=True).start()

    def mostrar_erro(self, msg, galeria=False):
        msg = re.sub(r"\s*\(caused by .*", "", re.sub(r"^\[[\w:]+\] [^ ]+: ", "", msg))
        self.erro, self.erro_galeria, self.fase = msg, galeria, "erro"

    def cancelar(self):
        self.gen += 1
        if self.proc and self.proc.poll() is None:
            if W.WIN:  # the whole tree: yt-dlp also starts ffmpeg
                subprocess.run(["taskkill", "/T", "/F", "/PID", str(self.proc.pid)],
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            self.proc.kill()
        if self.fase == "baixando":  # drop the half-written files of this run
            raiz = Path(W.CFG["pasta"])  # playlists and transcripts write one folder down
            for f in [*raiz.glob("*.part"), *raiz.glob("*/*.part")]:
                try:
                    if f.stat().st_mtime >= self.inicio - 1:
                        f.unlink()
                except OSError:
                    pass

    def apagar_info(self):
        if self.info_arq:
            try:
                os.unlink(self.info_arq)
            except OSError:
                pass
            self.info_arq = None

    def adicionar_hist(self, url):
        W.guardar_historico(url)

    # ----- settings
    def valor(self, k):
        v = W.CFG[k]
        if isinstance(v, bool):
            return tx("ligado" if v else "desligado")
        if k == "pasta":
            return corta_esq(v.replace(str(Path.home()), "~"), 24)
        if k == "lingua":
            return "português" if v == "pt" else "english"
        return str(v) if v != "" else tx("nenhum")

    def mudar(self, k, passo):
        v = W.CFG[k]
        if k == "pasta":
            self.fase, self.texto, self.aviso = "pasta", v, ""
            return
        if isinstance(v, bool):
            W.CFG[k] = not v
            if k == "guardar_historico" and v:  # turned off: forget what was kept
                W.HIST.unlink(missing_ok=True)
        else:
            ops = W.OPCOES[k]
            W.CFG[k] = ops[(ops.index(v) + passo) % len(ops)]
        W.salvar_config()

    def abrir_config(self):
        try:
            if W.WIN:  # breakaway: the editor must outlive webd (it kills its own job)
                try:
                    subprocess.Popen(["notepad", str(W.CONFIG)], creationflags=0x01000000)
                except OSError:
                    subprocess.Popen(["notepad", str(W.CONFIG)])
            else:
                subprocess.Popen(["open" if sys.platform == "darwin" else "xdg-open",
                                  str(W.CONFIG)], stderr=subprocess.DEVNULL)
        except OSError:
            pass

    def painel_ajustes(self, cols):
        pw = max(40, min(cols - 4, 62))
        iw, tit = pw - 6, tx("ajustes")
        out = [[("╭─ ", DM), (tit, BD), (" " + "─" * (pw - 5 - larg(tit)) + "╮", DM)]]
        pt = W.CFG["lingua"] == "pt"
        for j, (k, rot_pt, rot_en) in enumerate(AJUSTES):
            sel, val = j == self.sel_aj, self.valor(k)
            esq = corta(("❯ " if sel else "  ") + (rot_pt if pt else rot_en), iw - larg(val) - 2)
            out.append([("│  ", DM), (esq, BD if sel else ""), (" " * (iw - larg(esq) - larg(val)), ""),
                        (val, "" if sel else DM), ("  │", DM)])
        out.append([("╰" + "─" * (pw - 2) + "╯", DM)])
        arq = str(W.CONFIG).replace(str(Path.home()), "~")
        return out + [[], [(corta_esq(tx("salvo_em", x=arq), cols - 4), DM)]]

    def voltar(self, manter=True):
        self.fase, self.aviso, self.hist_i = "input", "", -1
        self.texto = " ".join(self.urls) if manter else ""
        self.info, self.playlist = None, False
        self.apagar_info()
        self.clip = area_transf()

    # ----- input
    def enviar(self):
        partes = self.texto.split()
        urls = [p for p in partes if W._eh_url(p)]
        if not urls:
            self.aviso = tx("nao_link") if partes else ""
            return
        self.urls, palavras = urls, [p for p in partes if not W._eh_url(p)]
        self.gen += 1
        if palavras:  # "link mp3" skips the picker, like the CLI
            spec, erros = W.montar(palavras)
            if erros:
                self.aviso = erros[0].split("\033")[0].strip()
                return
            self.info = None
            self.baixar(spec, " ".join(palavras))
        else:
            self.sondar()

    def tecla(self, k):
        if k == "\x03":
            raise KeyboardInterrupt
        f = self.fase
        if f == "ajustes":
            if k in ("up", "down"):
                self.sel_aj = (self.sel_aj + (1 if k == "down" else -1)) % len(AJUSTES)
            elif k in ("left", "right", "\r", " "):
                self.mudar(AJUSTES[self.sel_aj][0], -1 if k == "left" else 1)
            elif k in ("e", "E"):
                self.abrir_config()
            elif k == "\x1b":
                W.recarregar_config()  # hand edits made meanwhile count too
                self.voltar(manter=False)
            return
        if f in ("input", "pasta"):
            hist = W.ler_historico()
            if k == "\r":
                if f == "pasta":
                    nova = os.path.expandvars(os.path.expanduser(self.texto.strip().strip('"')))
                    if os.path.isdir(nova):
                        W.CFG["pasta"] = nova
                        W.salvar_config()
                        self.fase, self.aviso = "ajustes", ""
                    else:
                        self.aviso = W.t("pasta_nao")
                else:
                    self.enviar()
            elif k == "\x1b":
                if f == "pasta":
                    self.fase, self.aviso = "ajustes", ""
                else:
                    self.texto, self.aviso = "", ""
            elif k == "\x08":
                self.texto = self.texto[:-1]
            elif k == "\x15":  # ^u clears the line
                self.texto = ""
            elif k == "\t" and f == "input" and not self.texto:
                self.clip = area_transf()  # what is copied now, not when the screen opened
                if W._eh_url(self.clip):
                    self.texto = self.clip
            elif k in ("up", "down") and f == "input" and hist:
                self.hist_i = max(-1, min(len(hist) - 1, self.hist_i + (1 if k == "up" else -1)))
                self.texto = hist[self.hist_i] if self.hist_i >= 0 else ""
            elif k == "\x10" and f == "input":  # ^p
                W.recarregar_config()
                self.fase, self.aviso = "ajustes", ""
            elif k == "\x0c" and f == "input":  # ^l
                W.CFG["lingua"] = "en" if W.CFG["lingua"] == "pt" else "pt"
                W.salvar_config()
            elif len(k) == 1 and k.isprintable():
                self.texto += k
                self.aviso = ""
        elif f == "probe" or f == "baixando":
            if k == "\x1b":
                self.cancelar()
                self.voltar()
        elif f == "escolha":
            ops = self.opcoes()
            s = self.sel
            if k == "up":
                s[self.aba] = (s[self.aba] - 1) % len(ops)
            elif k == "down":
                s[self.aba] = (s[self.aba] + 1) % len(ops)
            elif k in ("left", "right"):
                self.aba = (self.aba + (1 if k == "right" else -1)) % 3
            elif k == "\t" and self.aba == 0:
                self.ext_v = (self.ext_v + 1) % len(VIDEOS)
            elif k in ("p", "P") and self.tem_lista():
                self.playlist = not self.playlist
            elif k == "\r":
                ico, rot, palavras, alt = ops[s[self.aba]]
                spec, _ = W.montar(palavras)
                if alt:
                    spec["altura"] = alt
                self.baixar(spec, rot.split(DM)[0].strip())
            elif k == "\x1b":
                self.voltar()
        elif f == "pronto":
            if k == "\r" or k == "\x1b":
                self.voltar(manter=False)
            elif k in ("o", "O"):
                self.abrir_pasta()
        elif f == "erro":
            if k == "\r":
                self.gen += 1
                self.sondar()
            elif k in ("g", "G") and self.erro_galeria:
                self.gen += 1
                self.baixar(W.montar(["galeria"])[0], tx("galeria"))
            elif k == "\x1b":
                self.voltar()

    def tem_lista(self):
        return "list=" in self.urls[0] and (self.info or {}).get("_type") != "playlist"

    def abrir_pasta(self):
        arq = self.resultado["arq"]
        try:
            if W.WIN:  # breakaway: the window must outlive webd (it kills its own job)
                alvo = ["/select,", arq] if os.path.isfile(arq) else [W.CFG["pasta"]]
                try:
                    subprocess.Popen(["explorer", *alvo], creationflags=0x01000000)
                except OSError:  # an outer job may forbid breakaway
                    subprocess.Popen(["explorer", *alvo])
            else:
                subprocess.Popen(["open" if sys.platform == "darwin" else "xdg-open",
                                  W.CFG["pasta"]], stderr=subprocess.DEVNULL)
        except OSError:
            pass

    # ----- drawing
    def atalhos(self):
        f = self.fase
        if f == "input":
            h = [("↵", tx("baixar"))]
            if W.ler_historico():
                h.append(("↑", tx("historico")))
            return h + [("^p", tx("ajustes")), ("^l", tx("idioma")), ("^c", tx("sair"))]
        if f == "ajustes":
            return [("↑↓", tx("escolher")), ("←→", tx("mudar")), ("e", tx("editar")),
                    ("esc", tx("voltar"))]
        if f == "pasta":
            return [("↵", "ok"), ("esc", tx("voltar"))]
        if f in ("probe", "baixando"):
            return [("esc", tx("cancelar")), ("^c", tx("sair"))]
        if f == "escolha":
            h = [("↑↓", tx("escolher")), ("←→", tx("aba"))]
            if self.aba == 0:
                h.append(("⇥", VIDEOS[self.ext_v]))
            if self.tem_lista():
                h.append(("p", f"{tx('playlist')}: {tx('inteira' if self.playlist else 'so_este')}"))
            return h + [("↵", tx("baixar")), ("esc", tx("voltar"))]
        if f == "pronto":
            return [("o", tx("abrir")), ("^c", tx("sair"))]
        h = [("↵", tx("tentar"))]
        if self.erro_galeria:
            h.append(("g", tx("galeria")))
        return h + [("esc", tx("voltar"))]

    def caixa(self, titulo, conteudo, largura, botao=None, apagado=False):
        """Rounded input frame, title on the border; the button is a rounded cell glued to its right."""
        cauda = max(0, largura - 5 - larg(titulo))
        fim = ("┬", "│", "┴") if botao else ("╮", "│", "╯")
        topo = [("╭─ ", DM), (titulo, ""), (" " + "─" * cauda + fim[0], DM)]
        meio = [("│ ", DM), ("❯ ", "")] + conteudo + [(" " + fim[1], DM)]
        base = [("╰" + "─" * (largura - 2) + fim[2], DM)]
        if botao:
            bw, cor = larg(botao) + 4, DM if apagado else ""
            topo.append(("─" * bw + "╮", cor))
            meio += [(f"  {botao}  ", DM if apagado else BD), ("│", cor)]
            base.append(("─" * bw + "╯", cor))
        return [topo, meio, base]

    def campo(self, n, placeholder):
        txt = self.texto
        if not txt:
            return [("█", ""), (corta(placeholder, n - 1).ljust(n - 1), DM)]
        while larg(txt) > n - 1:
            txt = txt[1:]
        return [(txt, ""), (" ", INV), (" " * (n - 1 - larg(txt)), "")]

    def quadro(self, cols, rows):
        t = time.time()
        gira = GIRA[int(t * 8) % len(GIRA)]
        linhas = []
        # logo: each glyph flickers in ░ → ▒ → solid on start
        dt = t - self.t0
        for r, lin in enumerate(LOGO):
            segs = []
            for c, ch in enumerate(lin):
                d = dt - self.delays[r][c]
                if ch == " " or d > 0.2:
                    segs.append((ch, BD if ch != " " else ""))
                elif d < 0:
                    segs.append((" ", ""))
                else:
                    segs.append((ch if ch in "▀▄" else "░▒"[d > 0.1], DM))
            linhas.append(segs)
        linhas += [[], [(tx("tagline"), "")], [(SITES, DM)], []]

        bw = max(14, min(64, cols - 14))
        f = self.fase
        if f in ("input", "pasta"):
            tit = tx("pasta_tit") if f == "pasta" else tx("cole")
            ph = "https://youtube.com/watch?v=…" if f == "input" else ""
            linhas += self.caixa(tit, self.campo(bw - 6, ph), bw,
                                 None if f == "pasta" else tx("botao"))
            if self.aviso:
                linhas.append([("✗ " + self.aviso, DM)])
            elif f == "input" and self.clip and W._eh_url(self.clip):
                linhas.append([(tx("clip_ok") if self.texto == self.clip else tx("clip"), DM)]
                              if self.texto in ("", self.clip) else [])
        elif f == "probe":
            url = corta(" ".join(self.urls), bw - 6)
            linhas += self.caixa(plataforma(self.urls[0]), [(url + " " * (bw - 6 - larg(url)), DM)], bw,
                                 tx("botao"), apagado=True)
        elif f == "ajustes":
            linhas += self.painel_ajustes(cols)
        elif f == "escolha":
            linhas += self.painel_escolha(cols, rows)
        elif f == "baixando":
            linhas += self.painel_baixando(gira)
        elif f == "pronto":
            r = self.resultado
            topo = tx("pronto") if r["n"] == 1 else tx("prontos", ok=r["ok"], n=r["n"])
            arq = r["arq"].replace(str(Path.home()), "~")
            linhas += [[(topo, BD), (tx("onde"), "")], [(corta_esq(arq, min(cols - 4, 70)), DM)]]
            if r["erro"]:
                linhas.append([("✗ " + corta(r["erro"], min(cols - 6, 70)), DM)])
            b = tx("outro")
            linhas += [[], [("╭" + "─" * (larg(b) + 6) + "╮", DM)],
                       [("│   ", DM), (b, BD), ("   │", DM)],
                       [("╰" + "─" * (larg(b) + 6) + "╯", DM)]]
        else:
            for l in quebra("✗ " + self.erro, max(10, min(cols - 6, 72))):
                linhas.append([(l, BD)])

        # shortcuts, wrapped to the screen width
        linhas += [[], []]
        sep, atual = ("  ·  ", DM), []
        if f == "probe":
            atual = [(gira + " ", ""), (tx("abrindo"), DM)]
        for k, rot in self.atalhos():
            item = [(k, ""), (" " + rot, DM)]
            if atual and larg(pinta_plano(atual + [sep] + item)) > cols - 4:
                linhas.append(atual)
                atual = []
            atual += ([sep] if atual else []) + item
        linhas.append(atual)
        return linhas

    def painel_escolha(self, cols, rows):
        info, ops = self.info or {}, self.opcoes()
        cw, pw = min(cols - 4, 80), 42
        lado = cw >= pw + 24
        lw = cw - pw - 3 if lado else pw
        esq = [[(l, BD)] for l in quebra(info.get("title") or self.urls[0], lw)[:4]] + [[]]
        if info.get("_type") == "playlist":
            n = info.get("playlist_count") or len(info.get("entries") or [])
            meta = f"▸ {plataforma(self.urls[0])} · {tx('videos', n=n)}"
        else:
            meta = "▸ " + " · ".join(x for x in (plataforma(self.urls[0]),
                                                  hms(info["duration"]) if info.get("duration") else "",
                                                  info.get("uploader") or "") if x)
        esq += [[(l, DM)] for l in quebra(meta, lw)]
        if len(self.urls) > 1:
            n = len(self.urls) - 1
            esq.append([(f"+{n} link" + "s" * (n > 1), DM)])

        # panel: the tabs sit on the top border
        abas = []
        for i, nome in enumerate(tx("abas")):
            abas += [(" " if i else "", ""), (nome, BD if i == self.aba else DM)]
        usado = 3 + sum(larg(t) for t, _ in abas) + 1
        dir_ = [[("╭─ ", DM)] + abas + [(" " + "─" * max(0, pw - usado - 1) + "╮", DM)]]
        vis = max(3, min(10, rows - 18))
        sel = self.sel[self.aba]
        ini = max(0, min(sel - vis // 2, len(ops) - vis))
        iw = pw - 6
        for j in range(ini, min(len(ops), ini + vis)):
            ico, rot, _, _ = ops[j]
            marca = "❯ " if j == sel else "  "
            base, _, desc = rot.partition(DM)
            txt = corta(f"{marca}{ico} {base.rstrip() if not desc else base}", iw)
            desc = corta(desc.strip(), max(0, iw - larg(txt) - 2)) if desc else ""
            fim = " " * (iw - larg(txt) - (larg(desc) + 2 if desc else 0))
            seta = "↑" if j == ini and ini > 0 else "↓" if j == ini + vis - 1 and j < len(ops) - 1 else " "
            dir_.append([("│  ", DM), (txt, BD if j == sel else "")]
                        + ([("  " + desc, DM)] if desc else []) + [(fim + " " + seta + "│", DM)])
        dir_.append([("╰" + "─" * (pw - 2) + "╯", DM)])

        if not lado:
            return esq + [[]] + dir_
        out = []
        for i in range(max(len(esq) + 1, len(dir_))):
            e = esq[i - 1] if 0 < i <= len(esq) else []  # title starts one row down, like yoinks
            out.append(e + [(" " * (lw - larg(pinta_plano(e)) + 3), "")]
                       + (dir_[i] if i < len(dir_) else [(" " * pw, "")]))
        return out

    def painel_baixando(self, gira):
        pr = self.prog
        tit = corta(pr.get("titulo") or "", 42)
        pre = f"{pr.get('i', 0) + 1}/{len(self.urls)}  " if len(self.urls) > 1 else ""
        out = [[(f"{pre}{tit} · {pr['rot']}", DM)], []]
        d = pr.get("dados")
        if pr.get("conv") or (d and d[1] and d[0] >= d[1] and pr.get("parte", 0) >= 1):
            msg = W.t("convertendo", x=pr["conv"]) if pr.get("conv") else tx("processando")
            out += [[("━" * 30, BD), (" 100%", "")], [], [(gira + " ", ""), (msg, DM)]]
        elif "arqs" in pr:
            out += [[(gira + " ", ""), (W.t("arquivos", n=pr["arqs"]), DM)], [], []]
        elif d and d[1]:
            frac = min(1, d[0] / d[1])
            k = round(frac * 30)
            meta = [tx("parte", n=pr["parte"] + 1) if pr.get("parte") else "",
                    f"{W._tam(d[2])}/s" if d[2] else "", tx("resta", x=hms(d[3])) if d[3] else ""]
            out += [[("━" * k, BD), ("─" * (30 - k), DM), (f" {round(frac * 100):>3}%", "")], [],
                    [("  ·  ".join(x for x in meta if x) or " ", DM)]]
        elif d:
            out += [[(gira + " ", ""), (W._tam(d[0]), DM)], [], []]
        else:
            out += [[("─" * 30, DM), ("   0%", "")], [], [(gira + " ", ""), (tx("comecando"), DM)]]
        return out

    def desenhar(self):
        cols, rows = shutil.get_terminal_size()
        linhas = self.quadro(cols, rows)
        topo = max(0, (rows - len(linhas)) // 2)
        out = []
        for r in range(rows):
            i = r - topo
            segs = linhas[i] if 0 <= i < len(linhas) else []
            pad = max(0, (cols - larg(pinta_plano(segs))) // 2)
            out.append(f"\033[{r + 1};1H\033[2K" + " " * pad + pinta(segs))
        quadro = "".join(out)
        if W.WIN and not os.environ.get("WT_SESSION"):
            for a, b in SIMPLES.items():
                quadro = quadro.replace(a, b)
        if quadro != self.ultimo:
            sys.stdout.write(quadro)
            sys.stdout.flush()
            self.ultimo = quadro


def pinta_plano(segs):
    return "".join(t for t, _ in segs)


def rodar(webd):
    global W
    W = webd
    if not W.garantir("yt-dlp", "ffmpeg"):
        return
    app = App()
    app.t0, app.ultimo = time.time(), None
    entrar()
    try:
        while not app.fim:
            app.desenhar()
            ks = teclas(0.08)
            # a burst of keys into an empty box is a paste: a link goes straight to download
            colou = app.fase == "input" and not app.texto and len(ks) > 8
            for k in ks:
                if colou and k in ("\r", "\n"):  # one link per line: keep them apart
                    app.texto += " "
                    continue
                app.tecla(k)
            if colou and W._eh_url(app.texto.strip()):
                app.texto = app.texto.strip()
                app.enviar()
    except KeyboardInterrupt:
        pass
    finally:
        app.saindo = True
        app.cancelar()
        app.apagar_info()
        sair_tela()
    print(f"  {DM}{W.t('tchau')}\033[0m")
