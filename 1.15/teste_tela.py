"""Scripted run of the full-screen UI with real downloads: fake keys in, frames out as text.
Usage: python teste_tela.py <empty output folder>"""
import os
import sys
import time
from pathlib import Path

os.environ["COLUMNS"], os.environ["LINES"] = "100", "40"
sys.path.insert(0, str(Path(__file__).parent))
import tela  # noqa: E402
import webd  # noqa: E402

VID = "https://www.youtube.com/watch?v=jNQXAC9IVRw"  # 19 s, "Me at the zoo"
GAL = "https://commons.wikimedia.org/wiki/File:Example.jpg"
GRANDE = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"  # 4k mkv takes a while: room to cancel
webd.CFG.update(webd.PADRAO)
webd.CFG.update(pasta=sys.argv[1])
webd.HIST, webd.CACHE = Path(sys.argv[1]) / "historico.json", Path(sys.argv[1]) / "cache"
webd.salvar_config()
# settings, history, log and caches all go to the test folder, never the real ones
webd.CONFIG = Path(sys.argv[1]) / "config.json"
webd.LOG = Path(sys.argv[1]) / "webd.log"
fase = lambda f: lambda a: a.fase == f
PASSOS = [  # (wait until, keys, frame name to save after the keys)
    (fase("input"), [], "1-inicio"),
    (fase("input"), list(VID), None),  # a burst = paste: goes straight to probing
    (fase("escolha"), [], "2-escolha-video"),
    (fase("escolha"), ["\t", "\t"], "3-escolha-webm"),
    (fase("escolha"), ["right", "down", "down"], "4-escolha-audio-ogg"),
    (fase("escolha"), ["\r"], None),
    (fase("baixando"), [], "5-baixando"),
    (fase("pronto"), [], "6-pronto"),
    (fase("pronto"), ["\r"], None),
    (fase("input"), list(VID + " wma\r"), None),  # link + format words skip the picker
    (fase("pronto"), [], "7-pronto-wma"),
    (fase("pronto"), ["\x1b"], None),
    (fase("input"), list(GAL), None),  # gallery-dl from the extras tab
    (fase("escolha"), ["right", "right"] + ["down"] * 10, "7b-extras-galeria"),
    (fase("escolha"), ["\r"], None),
    (fase("pronto"), [], "7c-pronto-galeria"),
    (fase("pronto"), ["\x1b"], None),
    (fase("input"), list(VID), None),
    (fase("probe"), ["\x1b"], "8-cancelou"),
    (fase("input"), ["\x1b"] + list("https://example.com/nada/aqui\r"), None),
    (fase("erro"), [], "9-erro"),
    (fase("erro"), ["\x1b"], None),
    (fase("input"), ["\x10"], "10-ajustes"),
    (fase("ajustes"), ["down", "down", "right"], "10b-ajustes-mkv"),  # default video → mkv
    (fase("ajustes"), ["left", "up", "up", "\r"], "10c-pasta"),
    (fase("pasta"), ["\x1b"], None),
    (fase("ajustes"), ["\x1b", "\x0c"], "11-english"),
    (fase("input"), ["\x0c"] + list(GRANDE + " 4k mkv\r"), None),
    (fase("baixando"), ["\x1b"], "12-esc-cancelou"),  # esc: on purpose, not logged
    (fase("input"), ["\x1b"] + list(GRANDE + " 4k mkv\r"), None),
    (fase("baixando"), [], None),
    (lambda a: a.prog.get("dados"), ["\x03"], None),  # quit mid-download: goes to webd.log
]
app, quadros, inicio = None, {}, time.time()
_init = tela.App.__init__


def init(self):
    global app
    _init(self)
    app = self


pendente = None


def teclas(espera):
    global pendente
    time.sleep(espera)
    assert time.time() - inicio < 240, f"travou em {app.fase} ({len(PASSOS)} passos): {app.erro or app.aviso}"
    if pendente:  # frame after the previous keys were handled
        quadros[pendente] = "\n".join(tela.pinta_plano(l).rstrip() for l in app.quadro(100, 40))
        pendente = None
    if not PASSOS or not PASSOS[0][0](app):
        return []
    _, ks, pendente = PASSOS.pop(0)
    return ks


tela.App.__init__, tela.teclas = init, teclas
tela.entrar = tela.sair_tela = lambda: None
sys.stdout.reconfigure(encoding="utf-8")
real = sys.stdout
sys.stdout = open(os.devnull, "w", encoding="utf-8")
try:
    tela.rodar(webd)
finally:
    sys.stdout = real
for nome, q in quadros.items():
    print(f"===== {nome}\n{q}")
arqs = sorted(p.name for p in Path(sys.argv[1]).iterdir())
print("===== arquivos:", arqs)
assert any(a.endswith(".ogg") for a in arqs) and any(a.endswith(".wma") for a in arqs), arqs
assert not any(a.endswith(".part") for a in arqs)
assert list(Path(sys.argv[1]).rglob("*.jpg")), "galeria não baixou"
log = webd.salvar_log("teste")
texto = log.read_text(encoding="utf-8")
print("===== webd.log\n" + texto)
assert texto.count(GRANDE) == 1 and "não terminaram" in texto and "deram erro" in texto, texto
assert "example.com/nada" in texto  # the link that failed earlier
import json  # noqa: E402
salvo = json.loads(webd.CONFIG.read_text(encoding="utf-8"))
assert salvo["video_padrao"] == "mp4" and salvo["pasta"] == sys.argv[1], salvo  # mkv and back
assert (Path(sys.argv[1]) / "historico.json").exists() and (Path(sys.argv[1]) / "cache").is_dir()
print("ok")
