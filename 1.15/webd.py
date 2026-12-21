import json
import os
import re
import shutil
import subprocess
import sys
import threading
import time
import unicodedata
from pathlib import Path

VERSAO = "1.15"
BASE   = Path(__file__).resolve().parent
# bin/ and config.json live next to webd.cmd, shared by every version
ROOT   = BASE.parent if (BASE.parent / "webd.cmd").exists() else BASE
BIN    = ROOT / "bin"
CONFIG = ROOT / "config.json"
WIN    = os.name == "nt"

R, BD, DM = "\033[0m", "\033[1m", "\033[2m"
RD, GR, YL, CY = "\033[91m", "\033[92m", "\033[93m", "\033[96m"

# Windows: the unpacked build starts ~0.9 s faster than yt-dlp.exe, which unzips itself every run
URL_YTDLP  = ("https://github.com/yt-dlp/yt-dlp/releases/latest/download/"
              + ("yt-dlp_win.zip" if WIN else "yt-dlp"))
URL_DENO   = ("https://github.com/denoland/deno/releases/latest/download/"
              "deno-x86_64-pc-windows-msvc.zip")
API_DENO   = "https://api.github.com/repos/denoland/deno/releases/latest"
URL_FFMPEG = ("https://github.com/yt-dlp/FFmpeg-Builds/releases/latest/download/"
              "ffmpeg-master-latest-win64-gpl.zip")
API_YTDLP  = "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest"
API_FFMPEG = "https://api.github.com/repos/yt-dlp/FFmpeg-Builds/releases/latest"
API_GDL    = "https://api.github.com/repos/mikf/gallery-dl/releases?per_page=30"
GDL_RESERVA = "https://github.com/mikf/gallery-dl/releases/download/v1.31.10/gallery-dl.exe"


HIST   = ROOT / "historico.json"
CACHE  = ROOT / "cache"  # yt-dlp, deno and gallery-dl caches stay inside webd's folder

# Settings: config.json holds all of them (factory values = what webd always did), so it can
# be edited by hand; the full-screen UI has a screen for them too (^p).
PADRAO = {
    "pasta": str(Path.home() / "Downloads"),
    "lingua": "pt",
    "video_padrao": "mp4",
    "audio_capa_e_tags": True,
    "video_capitulos_e_tags": True,
    "modo_rapido": True,
    "partes_paralelas": 4,
    "navegador_cookies": "",
    "tirar_patrocinio": False,
    "legenda_embutida": False,
    "guardar_historico": True,
}


def _ler_config():
    try:
        dados = json.loads(CONFIG.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}
    return dados if isinstance(dados, dict) else {}


_LIDO = _ler_config()
CFG = {**PADRAO, **_LIDO}


def salvar_config():
    try:
        CONFIG.write_text(json.dumps(CFG, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    except OSError:
        pass


def ler_historico():
    try:
        h = json.loads(HIST.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return []
    return [u for u in h if isinstance(u, str)] if isinstance(h, list) else []


def guardar_historico(url):
    if CFG["guardar_historico"]:
        h = [url] + [u for u in ler_historico() if u != url]
        try:
            HIST.write_text(json.dumps(h[:50], ensure_ascii=False, indent=2), encoding="utf-8")
        except OSError:
            pass


TXT = {
    "pt": {
        "dica":        "cole um link  ·  ? ajuda  ·  q sair",
        "dica_fmt":    "Enter = melhor vídeo  ·  ? formatos  ·  f formatos deste link  ·  v volta",
        "mais_link":   "+1 link  ({n} no total)",
        "id":          "id",
        "nao_conheco": "não conheço: {x}",
        "quis_dizer":  "quis dizer {x}?",
        "falhou":      "falhou",
        "convertendo": "convertendo para {x}…",
        "arquivos":    "{n} arquivos",
        "resumo":      "{ok} de {n} ok  ·  {pasta}",
        "nova_pasta":  "nova pasta (Enter mantém)",
        "pasta_nao":   "essa pasta não existe",
        "pasta_ok":    "salvando em {x}",
        "lingua_ok":   "idioma: português",
        "falta":       "Falta o {x}. Baixar agora para bin/ (sem admin, sem pip)? [S/n] ",
        "falta_cli":   "Falta o {x}. Rode:  webd instalar",
        "baixando":    "baixando {x}",
        "pronto":      "{x} pronto",
        "extraindo":   "extraindo…",
        "exe_falhou":  "{x} baixou mas não rodou. Tente de novo.",
        "antivirus":   "O {x} sumiu logo após baixar: quase sempre é o Windows Defender "
                       "apagando por engano. Adicione a pasta bin às exclusões e baixe de novo.",
        "sem_win":     "No Linux/Mac instale o {x} pelo gerenciador de pacotes.",
        "erro_rede":   "falha no download: {x}",
        "consultando": "consultando versões…",
        "em_dia":      "em dia",
        "nova":        "nova: {x}",
        "ausente":     "não instalado",
        "sem_rede":    "sem resposta",
        "ferr_acoes":  "a atualizar/instalar  ·  r remover tudo  ·  Enter volta",
        "remover_q":   "Apagar a pasta bin ({x})? [s/N] ",
        "removido":    "bin removida",
        "nada":        "nada para fazer",
        "sites_q":     "filtrar sites (Enter = todos)",
        "sites_n":     "{n} sites",
        "path_ok":     "pronto: abra um cmd novo e digite  webd",
        "path_ja":     "já está no PATH",
        "path_fora":   "tirado do PATH",
        "path_nix":    "Adicione {x} ao PATH no seu shell.",
        "cancelado":   "cancelado",
        "sem_legenda": "o vídeo não tem legenda",
        "so_galeria":  "{x} só vale com galeria",
        "tchau":       "até mais",
        "erro_fatal":  "Erro inesperado. Enter fecha.",
        "log_fechou":  "webd fechado",
        "pede_login":  "o site pediu login: repita com o nome do seu navegador, "
                       "ex.  LINK chrome  (usa os cookies dele)",
        "log_janela":  "janela fechada",
        "log_faltam":  "não terminaram:",
        "log_erros":   "deram erro:",
        "log_salvo":   "links pendentes ou com erro salvos em {x}",
    },
    "en": {
        "dica":        "paste a link  ·  ? help  ·  q quit",
        "dica_fmt":    "Enter = best video  ·  ? formats  ·  f this link's formats  ·  v back",
        "mais_link":   "+1 link  ({n} total)",
        "id":          "id",
        "nao_conheco": "unknown: {x}",
        "quis_dizer":  "did you mean {x}?",
        "falhou":      "failed",
        "convertendo": "converting to {x}…",
        "arquivos":    "{n} files",
        "resumo":      "{ok} of {n} ok  ·  {pasta}",
        "nova_pasta":  "new folder (Enter keeps)",
        "pasta_nao":   "that folder does not exist",
        "pasta_ok":    "saving to {x}",
        "lingua_ok":   "language: English",
        "falta":       "{x} is missing. Download it to bin/ now (no admin, no pip)? [Y/n] ",
        "falta_cli":   "{x} is missing. Run:  webd install",
        "baixando":    "downloading {x}",
        "pronto":      "{x} ready",
        "extraindo":   "extracting…",
        "exe_falhou":  "{x} downloaded but did not run. Try again.",
        "antivirus":   "{x} vanished right after download: almost always Windows Defender "
                       "deleting it by mistake. Add the bin folder to exclusions and retry.",
        "sem_win":     "On Linux/Mac install {x} with your package manager.",
        "erro_rede":   "download failed: {x}",
        "consultando": "checking versions…",
        "em_dia":      "up to date",
        "nova":        "new: {x}",
        "ausente":     "not installed",
        "sem_rede":    "no answer",
        "ferr_acoes":  "a update/install  ·  r remove all  ·  Enter back",
        "remover_q":   "Delete the bin folder ({x})? [y/N] ",
        "removido":    "bin removed",
        "nada":        "nothing to do",
        "sites_q":     "filter sites (Enter = all)",
        "sites_n":     "{n} sites",
        "path_ok":     "done: open a new cmd and type  webd",
        "path_ja":     "already on PATH",
        "path_fora":   "removed from PATH",
        "path_nix":    "Add {x} to PATH in your shell.",
        "cancelado":   "canceled",
        "sem_legenda": "the video has no captions",
        "so_galeria":  "{x} only works with gallery",
        "tchau":       "bye",
        "erro_fatal":  "Unexpected error. Enter closes.",
        "log_fechou":  "webd closed",
        "pede_login":  "the site asked to sign in: retry with your browser's name, "
                       "e.g.  LINK chrome  (uses its cookies)",
        "log_janela":  "window closed",
        "log_faltam":  "did not finish:",
        "log_erros":   "failed:",
        "log_salvo":   "pending or failed links saved to {x}",
    },
}


# --- session log: links that did not finish or failed go to webd.log on exit ---

LOG = ROOT / "webd.log"
SESSAO = {"fila": [], "erros": []}
_TRAVA_LOG = threading.Lock()


def marcar(url, estado, erro=""):
    """estado: fila (queued), ok, erro (failed) or tirar (canceled on purpose)."""
    with _TRAVA_LOG:
        if estado == "fila":
            SESSAO["fila"].append(url)
            return
        if url in SESSAO["fila"]:
            SESSAO["fila"].remove(url)
        SESSAO["erros"] = [e for e in SESSAO["erros"] if e[0] != url]
        if estado == "erro":
            SESSAO["erros"].append((url, erro or t("falhou")))


def salvar_log(motivo):
    """Append this run's unfinished and failed links to webd.log. Returns the path or None."""
    with _TRAVA_LOG:
        fila, erros = list(dict.fromkeys(SESSAO["fila"])), SESSAO["erros"][:]
        SESSAO["fila"], SESSAO["erros"] = [], []
    if not fila and not erros:
        return None
    linhas = [f"== {time.strftime('%Y-%m-%d %H:%M')}  ·  {motivo}"]
    if fila:
        linhas += [t("log_faltam")] + [f"  {u}" for u in fila]
    if erros:
        linhas += [t("log_erros")] + [f"  {u}  ({e})" for u, e in erros]
    try:
        with open(LOG, "a", encoding="utf-8") as f:
            f.write("\n".join(linhas) + "\n\n")
    except OSError:
        return None
    return LOG


def prender_filhos():
    """Windows: yt-dlp, ffmpeg and gallery-dl die with webd, even when the window is closed."""
    import ctypes
    from ctypes import wintypes as wt

    class Basico(ctypes.Structure):
        _fields_ = [("a", ctypes.c_int64), ("b", ctypes.c_int64), ("LimitFlags", wt.DWORD),
                    ("c", ctypes.c_size_t), ("d", ctypes.c_size_t), ("e", wt.DWORD),
                    ("f", ctypes.c_size_t), ("g", wt.DWORD), ("h", wt.DWORD)]

    class Estendido(ctypes.Structure):
        _fields_ = [("Basic", Basico), ("Io", ctypes.c_uint64 * 6), ("m", ctypes.c_size_t * 4)]

    k = ctypes.windll.kernel32
    k.CreateJobObjectW.restype = wt.HANDLE
    k.GetCurrentProcess.restype = wt.HANDLE
    k.SetInformationJobObject.argtypes = [wt.HANDLE, ctypes.c_int, ctypes.c_void_p, wt.DWORD]
    k.AssignProcessToJobObject.argtypes = [wt.HANDLE, wt.HANDLE]
    job = k.CreateJobObjectW(None, None)
    info = Estendido()
    info.Basic.LimitFlags = 0x2000 | 0x800  # kill on job close | breakaway ok (explorer)
    if job and k.SetInformationJobObject(job, 9, ctypes.byref(info), ctypes.sizeof(info)):
        k.AssignProcessToJobObject(job, k.GetCurrentProcess())
    # the handle stays open on purpose: Windows closes it when webd ends, killing the job


def ao_fechar_janela():
    """Closing the console window: write the log before Windows ends the process."""
    if WIN:
        import ctypes

        @ctypes.WINFUNCTYPE(ctypes.c_int, ctypes.c_uint)
        def tratar(evento):
            if evento in (2, 5, 6):  # close, logoff, shutdown
                salvar_log(t("log_janela"))
            return 0  # 0 = let the next handler run (Ctrl+C stays KeyboardInterrupt)

        ctypes.windll.kernel32.SetConsoleCtrlHandler(tratar, True)
        ao_fechar_janela.ref = tratar  # keep the callback alive
    else:
        import signal

        def hup(*_):
            salvar_log(t("log_janela"))
            raise SystemExit(129)

        signal.signal(signal.SIGHUP, hup)


def t(chave, **kw):
    return TXT[CFG["lingua"]][chave].format(**kw)


AJUDA = {
    "pt": [
        (RD, "vídeo",  ["melhor 8k 4k 2k 1080 720 480 360 240 144 pior",
                        "mp4 mkv webm mov avi flv gif ts m4v 3gp wmv mpg ogv",
                        "h264 av1 vp9 hevc  ·  60fps 30fps hdr"]),
        (GR, "áudio",  ["mp3 m4a aac opus ogg flac wav alac",
                        "aiff mka wma ac3 eac3 mp2 amr wv tta caf au oga",
                        "320k 256k 192k 128k 64k  ·  audio = original, sem converter"]),
        (CY, "texto",  ["tr [md|txt|json]  transcrição com [00:00:00]  (+ 720 etc. = com vídeo)",
                        "legenda [srt|vtt|ass|lrc]  ·  info  ·  desc  ·  comentarios"]),
        (CY, "imagem", ["capa [jpg|png|webp]",
                        "galeria [zip|cbz|10|50|meta|grandes|refazer]"]),
        (YL, "extras", ["playlist  ·  +legenda  +capa  +capitulos  ·  capitulos (divide)",
                        "sem-patrocinio  ·  live  ·  chrome edge firefox brave opera (seu login)"]),
    ],
    "en": [
        (RD, "video",  ["best 8k 4k 2k 1080 720 480 360 240 144 worst",
                        "mp4 mkv webm mov avi flv gif ts m4v 3gp wmv mpg ogv",
                        "h264 av1 vp9 hevc  ·  60fps 30fps hdr"]),
        (GR, "audio",  ["mp3 m4a aac opus ogg flac wav alac",
                        "aiff mka wma ac3 eac3 mp2 amr wv tta caf au oga",
                        "320k 256k 192k 128k 64k  ·  audio = original, no conversion"]),
        (CY, "text",   ["tr [md|txt|json]  transcript with [00:00:00]  (+ 720 etc. = with video)",
                        "subs [srt|vtt|ass|lrc]  ·  info  ·  desc  ·  comments"]),
        (CY, "image",  ["thumb [jpg|png|webp]",
                        "gallery [zip|cbz|10|50|meta|big|redo]"]),
        (YL, "extras", ["playlist  ·  +subs  +thumb  +chapters  ·  chapters (split)",
                        "nosponsor  ·  live  ·  chrome edge firefox brave opera (your login)"]),
    ],
}
EXEMPLOS = {
    "pt": "combine:  1080 mkv  ·  4k av1 60fps  ·  mp3 320k +capa  ·  tr txt 720  ·  ogg playlist",
    "en": "combine:  1080 mkv  ·  4k av1 60fps  ·  mp3 320k +thumb  ·  tr txt 720  ·  ogg playlist",
}
COMANDOS = {
    "pt": "p pasta  ·  i ferramentas  ·  s sites  ·  l language  ·  q sair",
    "en": "p folder  ·  i tools  ·  s sites  ·  l idioma  ·  q quit",
}
USO = {
    "pt": """\
  webd                        abre o modo interativo
  webd LINK [LINK…] [formato] baixa direto     ex.: webd https://… mp3 320k
  webd LINK -F                lista os formatos que o site oferece
  webd LINK -f 137+140        baixa um id da lista acima
      -o PASTA                salva em outra pasta (só desta vez)
      -j 3                    baixa 3 links ao mesmo tempo
  webd formatos               todas as palavras de formato
  webd instalar | atualizar | remover    yt-dlp, ffmpeg e gallery-dl em bin/
  webd sites [filtro]         sites suportados
  webd path                   coloca o webd no PATH (Windows)
""",
    "en": """\
  webd                        opens interactive mode
  webd LINK [LINK…] [format]  downloads right away   e.g.: webd https://… mp3 320k
  webd LINK -F                lists the formats the site offers
  webd LINK -f 137+140        downloads an id from that list
      -o FOLDER               saves to another folder (this time only)
      -j 3                    downloads 3 links at once
  webd formats                every format word
  webd install | update | uninstall    yt-dlp, ffmpeg and gallery-dl in bin/
  webd sites [filter]         supported sites
  webd path                   puts webd on PATH (Windows)
""",
}


# --- format vocabulary -----------------------------------------------------

ALTURAS = {"8k": 4320, "4320": 4320, "4k": 2160, "2160": 2160, "2k": 1440, "1440": 1440,
           "1080": 1080, "720": 720, "480": 480, "360": 360, "240": 240, "144": 144}
CODECS  = {"h264": "avc", "avc": "avc", "av1": "av01", "vp9": "vp9",
           "hevc": "hev", "h265": "hev"}
FPS     = {"60fps": "[fps>=50]", "30fps": "[fps<=30]"}
NAVS    = ("chrome", "edge", "firefox", "brave", "opera", "vivaldi", "chromium", "safari")

VID_YT  = ("mp4", "mkv", "webm", "mov", "avi", "flv", "gif")
# ffmpeg-only containers: list of attempts, the first that works wins (copy, then re-encode)
VID_FF  = {
    "ts":  [["-c", "copy"], ["-c:v", "libx264", "-c:a", "aac"]],
    "m4v": [["-c", "copy"], ["-c:v", "libx264", "-c:a", "aac"]],
    "3gp": [["-c", "copy"], ["-c:v", "libx264", "-c:a", "aac"]],
    "wmv": [["-c:v", "wmv2", "-q:v", "2", "-c:a", "wmav2", "-b:a", "192k"]],
    "mpg": [["-c:v", "mpeg2video", "-q:v", "2", "-c:a", "mp2", "-b:a", "192k"]],
    "ogv": [["-c:v", "libtheora", "-q:v", "7", "-c:a", "libvorbis", "-q:a", "5"]],
}
AUD_YT  = {"mp3": "mp3", "m4a": "m4a", "aac": "aac", "opus": "opus", "ogg": "vorbis",
           "vorbis": "vorbis", "flac": "flac", "wav": "wav", "alac": "alac"}
AUD_FF  = {
    "aiff": [["-vn", "-c:a", "pcm_s16be"]],
    "mka":  [["-vn", "-c:a", "copy"]],
    "wma":  [["-vn", "-c:a", "wmav2", "-b:a", "192k"]],
    "ac3":  [["-vn", "-c:a", "ac3"]],
    "eac3": [["-vn", "-c:a", "eac3"]],
    "mp2":  [["-vn", "-c:a", "mp2", "-b:a", "256k"]],
    "amr":  [["-vn", "-c:a", "libopencore_amrnb", "-ar", "8000", "-ac", "1"]],
    "wv":   [["-vn", "-c:a", "wavpack"]],
    "tta":  [["-vn", "-c:a", "tta"]],
    "caf":  [["-vn", "-c:a", "alac"]],
    "au":   [["-vn", "-c:a", "pcm_s16be"]],
    "oga":  [["-vn", "-c:a", "flac"]],
}
CAPA_EXT = ("jpg", "png", "webp")
SUB_EXT  = ("srt", "vtt", "ass", "lrc")
TR_EXT   = ("md", "txt", "json")
TIPOS    = ("tr", "capa", "legenda", "info", "desc", "comentarios", "galeria", "audio")
MODS     = ("playlist", "+legenda", "+capa", "+capitulos", "capitulos", "sem-patrocinio",
            "live", "hdr", "pior", "melhor", "zip", "cbz", "meta", "grandes", "refazer")
ALIAS = {
    "best": "melhor", "video": "melhor", "worst": "pior", "thumb": "capa", "thumbnail": "capa",
    "cover": "capa", "subs": "legenda", "subtitles": "legenda", "legendas": "legenda",
    "transcript": "tr", "transcricao": "tr", "gallery": "galeria", "comments": "comentarios",
    "description": "desc", "descricao": "desc", "chapters": "capitulos",
    "nosponsor": "sem-patrocinio", "sponsorblock": "sem-patrocinio", "redo": "refazer",
    "big": "grandes", "+subs": "+legenda", "+thumb": "+capa", "+chapters": "+capitulos",
    "jpeg": "jpg", "jpeg2": "jpg", "musica": "mp3", "music": "mp3",
}
VOCAB = sorted(set(ALTURAS) | set(CODECS) | set(FPS) | set(NAVS) | set(VID_YT) | set(VID_FF)
               | set(AUD_YT) | set(AUD_FF) | set(CAPA_EXT) | set(SUB_EXT) | set(TR_EXT)
               | set(TIPOS) | set(MODS) | set(ALIAS))

OPCOES = {"lingua": ("pt", "en"), "video_padrao": (*VID_YT, *VID_FF),
          "partes_paralelas": (1, 2, 4, 8, 16), "navegador_cookies": ("", *NAVS)}


def arrumar_config():
    """Fill in missing settings, undo hand edits that make no sense (back to the factory
    value), move the old history list out, and save when anything changed."""
    antes = dict(CFG)
    hist = CFG.pop("historico", None)
    if isinstance(hist, list) and not HIST.exists():
        HIST.write_text(json.dumps(hist, ensure_ascii=False, indent=2), encoding="utf-8")
    for k, v in PADRAO.items():
        atual = CFG.get(k)
        if type(atual) is not type(v) or (k in OPCOES and atual not in OPCOES[k]):
            CFG[k] = v
    if CFG != antes or not CONFIG.exists() or set(_LIDO) != set(CFG):
        salvar_config()


def recarregar_config():
    """Pick up hand edits made while webd is open."""
    CFG.update(_ler_config())
    arrumar_config()


arrumar_config()

SUB_FLAGS = ["--write-subs", "--write-auto-subs", "--sub-langs", "pt.*,en.*",
             "--sleep-subtitles", "1", "--ignore-errors"]


def _norm(tk):
    tk = unicodedata.normalize("NFKD", tk.lower()).encode("ascii", "ignore").decode()
    tk = ALIAS.get(tk, tk)
    if re.fullmatch(r"\d{3,4}p", tk):
        tk = tk[:-1]
    return tk


def montar(tokens, fmt_id=None):
    """Turn format words into a spec dict. Returns (spec, errors)."""
    s = {"tipo": "video", "ext": None, "altura": None, "codec": None, "fps": "", "abr": None,
         "mods": set(), "nav": CFG["navegador_cookies"] or None, "n": None, "fmt": fmt_id,
         "palavras": " ".join(tokens)}
    # settings that act like format words the user always types
    if CFG["tirar_patrocinio"]:
        s["mods"].add("sem-patrocinio")
    if CFG["legenda_embutida"]:
        s["mods"].add("+legenda")
    erros, exts, tipos = [], [], []
    for bruto in tokens:
        tk = _norm(bruto)
        if tk in ALTURAS:
            s["altura"] = ALTURAS[tk]
        elif tk in CODECS:
            s["codec"] = CODECS[tk]
        elif tk in FPS:
            s["fps"] = FPS[tk]
        elif re.fullmatch(r"\d{2,3}k", tk):
            s["abr"] = tk
        elif tk.isdigit() and int(tk) < 144:
            s["n"] = int(tk)
        elif tk in NAVS:
            s["nav"] = tk
        elif tk in TIPOS:
            tipos.append(tk)
        elif tk in MODS:
            s["mods"].add(tk)
        elif tk in VID_YT or tk in VID_FF or tk in AUD_YT or tk in AUD_FF \
                or tk in CAPA_EXT or tk in SUB_EXT or tk in TR_EXT:
            exts.append(tk)
        else:
            import difflib
            perto = difflib.get_close_matches(tk, VOCAB, n=1)
            erros.append(t("nao_conheco", x=bruto)
                         + (f"  {DM}{t('quis_dizer', x=perto[0])}{R}" if perto else ""))

    def ext_de(grupo, padrao=None):
        return next((e for e in reversed(exts) if e in grupo), padrao)

    if "galeria" in tipos:
        s["tipo"] = "galeria"
    elif "tr" in tipos:
        s["tipo"], s["trf"] = "tr", ext_de(TR_EXT, "md")
        s["com_video"] = bool(s["altura"] or ext_de(VID_YT) or s["mods"] & {"melhor"})
        s["ext"] = ext_de(VID_YT, "mp4")
    elif "capa" in tipos:
        s["tipo"], s["ext"] = "capa", ext_de(CAPA_EXT, "jpg")
    elif "legenda" in tipos or ext_de(SUB_EXT):
        s["tipo"], s["ext"] = "legenda", ext_de(SUB_EXT)
    elif tipos and tipos[-1] in ("info", "desc", "comentarios"):
        s["tipo"] = tipos[-1]
    elif "audio" in tipos or ext_de(AUD_YT) or ext_de(AUD_FF) or (s["abr"] and not exts):
        s["tipo"] = "audio"
        s["ext"] = ext_de(AUD_YT) or ext_de(AUD_FF) or ("mp3" if s["abr"] else None)
    else:
        s["ext"] = ext_de(VID_YT) or ext_de(VID_FF) or (CFG["video_padrao"] if not fmt_id else None)
    if s["tipo"] != "galeria":
        soltos = sorted(s["mods"] & {"zip", "cbz", "meta", "grandes", "refazer"})
        erros += [t("so_galeria", x=x) for x in soltos + ([str(s["n"])] if s["n"] else [])]
    return s, erros


# --- tools (yt-dlp, ffmpeg, gallery-dl) -------------------------------------

def achar(prog):
    exe = prog + (".exe" if WIN else "")
    for local in (BIN / f"{prog}_win" / exe, BIN / exe):  # the unpacked yt-dlp has a folder
        if local.exists():
            return str(local)
    return shutil.which(prog)


def _env():
    return {**os.environ, "PYTHONIOENCODING": "utf-8", "PYTHONUTF8": "1",
            "DENO_DIR": str(CACHE / "deno")}


def _curl(url, destino=None, timeout=None):
    """Fallback for a fresh Windows, where Python fails with CERTIFICATE_VERIFY_FAILED:
    curl.exe uses the system TLS stack, which fetches the missing root certificate itself."""
    if not (WIN and shutil.which("curl.exe")):
        return None
    cmd = ["curl.exe", "-fsSL", "-A", "Mozilla/5.0", url] + (["-o", str(destino)] if destino else [])
    try:
        r = subprocess.run(cmd, capture_output=True, timeout=timeout)
    except (OSError, subprocess.SubprocessError):
        return None
    return r.stdout if r.returncode == 0 else None


def _baixar_arquivo(url, destino, tentativa=0):
    tmp = destino.with_name(destino.name + ".part")
    try:
        destino.parent.mkdir(parents=True, exist_ok=True)
        import urllib.request
        req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(req) as resp, open(tmp, "wb") as f:
            total, feito = int(resp.headers.get("Content-Length", 0)), 0
            while chunk := resp.read(65536):
                f.write(chunk)
                feito += len(chunk)
                barra(feito, total, None, None)
        tmp.replace(destino)
        print("\r\033[K", end="")
        return True
    except Exception as e:
        tmp.unlink(missing_ok=True)
        if "CERTIFICATE_VERIFY_FAILED" in str(e) and _curl(url, tmp) is not None:
            tmp.replace(destino)
            print("\r\033[K", end="")
            return True
        tmp.unlink(missing_ok=True)
        if tentativa < 2 and "CERTIFICATE_VERIFY_FAILED" not in str(e):
            time.sleep(3)  # a fresh connection (DNS still warming up) often fails only once
            return _baixar_arquivo(url, destino, tentativa + 1)
        print(f"\r\033[K    {RD}{t('erro_rede', x=e)}{R}")
        return False


def _json(url):
    try:
        import urllib.request
        req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(req, timeout=20) as resp:
            return json.loads(resp.read().decode("utf-8"))
    except Exception as e:
        dados = _curl(url, timeout=30) if "CERTIFICATE_VERIFY_FAILED" in str(e) else None
        try:
            return json.loads(dados.decode("utf-8")) if dados else None
        except ValueError:
            return None


def _release_gdl():
    alvo = "gallery-dl.exe" if WIN else "gallery-dl.bin"
    for rel in _json(API_GDL) or []:
        for a in rel.get("assets", []):
            if a.get("name") == alvo:
                return a["browser_download_url"], rel.get("tag_name", "")
    return GDL_RESERVA, ""


def _roda(exe, args):
    try:
        return subprocess.run([exe, *args], stdout=subprocess.DEVNULL,
                              stderr=subprocess.DEVNULL, timeout=25).returncode == 0
    except (OSError, subprocess.SubprocessError):
        return False


def instalar(prog):
    print(f"  {DM}{t('baixando', x=prog)}{R}")
    exe = prog + (".exe" if WIN else "")
    destino = BIN / exe
    if prog in ("ffmpeg", "deno") or (prog == "yt-dlp" and WIN):
        if not WIN:
            print(f"    {YL}{t('sem_win', x=prog)}{R}")
            return False
        import zipfile
        zip_tmp = BIN / f"{prog}_download.zip"
        url = {"ffmpeg": URL_FFMPEG, "deno": URL_DENO, "yt-dlp": URL_YTDLP}[prog]
        if not _baixar_arquivo(url, zip_tmp):
            return False
        print(f"\r    {DM}{t('extraindo')}{R}", end="", flush=True)
        try:
            with zipfile.ZipFile(zip_tmp) as z:
                if prog == "yt-dlp":  # a whole folder, swapped in at once
                    novo, pasta = BIN / "yt-dlp_win.novo", BIN / "yt-dlp_win"
                    shutil.rmtree(novo, ignore_errors=True)
                    z.extractall(novo)
                    shutil.rmtree(pasta, ignore_errors=True)
                    novo.rename(pasta)
                    (BIN / "yt-dlp.exe").unlink(missing_ok=True)  # the old one-file build
                    destino = pasta / exe
                else:
                    for m in z.namelist():
                        if os.path.basename(m) in (exe, "ffprobe.exe"):
                            with z.open(m) as src, open(BIN / os.path.basename(m), "wb") as dst:
                                shutil.copyfileobj(src, dst)
        finally:
            zip_tmp.unlink(missing_ok=True)
        print("\r\033[K", end="")
    else:
        url = URL_YTDLP if prog == "yt-dlp" else _release_gdl()[0]
        if not _baixar_arquivo(url, destino):
            return False
        if not WIN:
            os.chmod(destino, 0o755)
    if not destino.exists():
        print(f"    {RD}{t('antivirus', x=destino.name)}{R}")
        return False
    if not _roda(destino, ["-version"] if prog == "ffmpeg" else ["--version"]):
        print(f"    {RD}{t('exe_falhou', x=prog)}{R}")
        return False
    print(f"    {GR}✓{R} {t('pronto', x=prog)}")
    return True


def garantir(*progs):
    """True when every program exists; offers to install the missing ones."""
    for prog in progs:
        if achar(prog):
            continue
        if not sys.stdin.isatty():
            print(f"  {RD}{t('falta_cli', x=prog)}{R}")
            return False
        resp = input(f"  {YL}{t('falta', x=prog)}{R}").strip().lower()
        if resp not in ("", "s", "y", "sim", "yes") or not instalar(prog):
            return False
    return True


def _versao_local(prog):
    exe = achar(prog)
    if not exe:
        return ""
    try:
        r = subprocess.run([exe, "-version" if prog == "ffmpeg" else "--version"],
                           capture_output=True, text=True, encoding="utf-8",
                           errors="replace", timeout=30)
    except (OSError, subprocess.SubprocessError):
        return ""
    linha = next((l for l in r.stdout.splitlines() if l.strip()), "")
    pos = {"ffmpeg": 2, "deno": 1}.get(prog)  # "ffmpeg version N-..." / "deno 2.9.6 (...)"
    if pos is None:
        return linha.strip()
    return linha.split()[pos] if len(linha.split()) > pos else ""


def _data(txt):
    m = re.search(r"(20\d{2})-?(\d{2})-?(\d{2})", txt or "")
    return "-".join(m.groups()) if m else ""


def estado(prog):
    local = _versao_local(prog)
    if not local:
        return prog, "", "ausente"
    if prog == "yt-dlp":
        remoto = (_json(API_YTDLP) or {}).get("tag_name", "")
    elif prog == "ffmpeg":
        d = _json(API_FFMPEG) or {}
        local, remoto = _data(local), _data(d.get("name") or d.get("published_at"))
    elif prog == "deno":
        remoto = (_json(API_DENO) or {}).get("tag_name", "")
    else:
        remoto = _release_gdl()[1]
    local, remoto = local.lstrip("v"), remoto.lstrip("v")
    if not remoto or not local:
        return prog, local, "sem_rede"
    nums = lambda v: [int(n) for n in re.findall(r"\d+", v)]
    return prog, local, ("em_dia" if nums(local) >= nums(remoto) else remoto)


# deno solves YouTube's JavaScript challenges: only used when the fast path is refused
PROGS = ("yt-dlp", "ffmpeg", "gallery-dl", "deno")


def ferramentas(acao=None):
    """Show versions; acao 'a' installs/updates what is pending, 'r' removes bin."""
    if acao is None:
        print(f"  {DM}{t('consultando')}{R}", end="", flush=True)
    linhas = [estado(p) for p in PROGS]
    print("\r\033[K", end="")
    for prog, local, est in linhas:
        if est == "em_dia":
            marca = f"{GR}✓ {t('em_dia')}{R}"
        elif est == "ausente":
            marca = f"{DM}○ {t('ausente')}{R}"
        elif est == "sem_rede":
            marca = f"{DM}? {t('sem_rede')}{R}"
        else:
            marca = f"{YL}↑ {t('nova', x=est)}{R}"
        print(f"  {prog:<12}{DM}{(local or '—'):<14}{R}{marca}")
    if acao is None and sys.stdin.isatty():
        print(f"\n  {DM}{t('ferr_acoes')}{R}")
        acao = input(f"  {CY}›{R} ").strip().lower()
    if acao == "a":
        pend = [p for p, _, e in linhas if e not in ("em_dia", "sem_rede")]
        for p in pend:
            instalar(p)
        if not pend:
            print(f"  {DM}{t('nada')}{R}")
    elif acao == "r":
        remover()


def remover():
    if not BIN.exists():
        print(f"  {DM}{t('nada')}{R}")
        return
    mb = sum(f.stat().st_size for f in BIN.rglob("*") if f.is_file()) / 1048576
    if input(f"  {YL}{t('remover_q', x=f'{mb:.0f} MB')}{R}").strip().lower() in ("s", "y", "sim", "yes"):
        shutil.rmtree(BIN, ignore_errors=True)
        print(f"  {GR}✓{R} {t('removido')}")
    else:
        print(f"  {DM}{t('cancelado')}{R}")


# --- download ---------------------------------------------------------------

def barra(feito, total, vel, eta):
    larg = 24
    if total:
        frac = min(feito / total, 1)
        k = int(larg * frac)
        txt = f"{CY}{'━' * k}{DM}{'─' * (larg - k)}{R}  {frac * 100:3.0f}%"
    else:
        txt = f"{DM}{'─' * larg}{R}  {_tam(feito)}"
    if vel:
        txt += f"  {DM}{_tam(vel)}/s{R}"
    if eta:
        txt += f"  {DM}{int(eta) // 60}:{int(eta) % 60:02d}{R}"
    print(f"\r    {txt}\033[K", end="", flush=True)


def _tam(n):
    for u in ("B", "KB", "MB", "GB"):
        if n < 1024:
            return f"{n:.0f} {u}" if u == "B" else f"{n:.1f} {u}"
        n /= 1024
    return f"{n:.1f} TB"


def _num(x):
    try:
        return float(x)
    except (TypeError, ValueError):
        return None


PROGRESSO = ("download:@P%(progress.downloaded_bytes)s|%(progress.total_bytes)s|"
             "%(progress.total_bytes_estimate)s|%(progress.speed)s|%(progress.eta)s")


def _seletor(s):
    if s["fmt"]:
        return s["fmt"]
    if "pior" in s["mods"]:
        return "worst*[ext=mp4]/worst*"
    alt = s["altura"] or (480 if s["ext"] == "gif" else None)
    h   = f"[height<={alt}]" if alt else ""
    vc  = f"[vcodec~={s['codec']}]" if s["codec"] else ""
    ex  = s["fps"] + ("[dynamic_range!=SDR]" if "hdr" in s["mods"] else "")
    degraus = [f"bv{h}{vc}{ex}+ba", f"bv{h}+ba", f"b{h}", "b"]
    if s["ext"] == "webm":
        degraus.insert(0, f"bv{h}{vc}{ex}[ext=webm]+ba[ext=webm]")
    return "/".join(dict.fromkeys(degraus))


# failures worth one more try with deno solving YouTube's JavaScript challenges
RETENTAR = re.compile(r"challenge|javascript|js runtime|signature|nsig|format is not available"
                      r"|403|forbidden|expired", re.I)
CAPA_OK = ("mp3", "m4a", "opus", "ogg", "vorbis", "flac", "alac")  # audio that can hold a cover


def cmd_ytdlp(s, url, pasta, info=None, rapido=None):
    """yt-dlp command line for a spec. Also returns the ffmpeg conversion to run after.
    info: probe JSON to reuse (skips a second extraction). rapido: skip the JavaScript
    challenge solver (~6 s less on YouTube); executar() retries with it when refused."""
    plist = "playlist" in s["mods"]
    if plist:
        saida = os.path.join(pasta, "%(playlist&{}|)s",
                             "%(playlist_index&{:02d} - |)s%(title)s.%(ext)s")
    elif s["tipo"] == "tr":
        saida = os.path.join(pasta, "%(title).80s", "%(title).80s.%(ext)s")
    else:
        saida = os.path.join(pasta, "%(title)s.%(ext)s")
    ff = achar("ffmpeg")
    c = [achar("yt-dlp") or "yt-dlp", "--no-warnings", "--color", "never",
         "--yes-playlist" if plist else "--no-playlist", "-o", saida,
         "--progress", "--newline", "--progress-template", PROGRESSO,
         "--print", "video:@T%(title)s", "--print", "after_move:@F%(filepath)s",
         "--no-simulate", "--concurrent-fragments", str(CFG["partes_paralelas"]),
         "--cache-dir", str(CACHE / "yt-dlp")]
    if rapido is None:
        rapido = CFG["modo_rapido"]
    if rapido:
        c += ["--no-js-runtimes"]
    elif achar("deno"):
        c += ["--js-runtimes", f"deno:{achar('deno')}"]
    if ff:
        c += ["--ffmpeg-location", str(Path(ff).parent)]
    if s["nav"]:
        c += ["--cookies-from-browser", s["nav"]]
    m, conv, tipo, ext = s["mods"], None, s["tipo"], s["ext"]

    if tipo == "capa":
        c += ["--write-thumbnail", "--skip-download", "--convert-thumbnails", ext]
    elif tipo == "legenda":
        c += ["--skip-download", *SUB_FLAGS] + (["--convert-subs", ext] if ext else [])
    elif tipo == "info":
        c += ["--skip-download", "--write-info-json"]
    elif tipo == "desc":
        c += ["--skip-download", "--write-description"]
    elif tipo == "comentarios":
        # all comments of a big video take hours: keep the first 1000 (top ones)
        c += ["--skip-download", "--write-comments", "--write-info-json",
              "--extractor-args", "youtube:max_comments=1000"]
    elif tipo == "tr" and not s["com_video"]:
        c += ["--skip-download", *SUB_FLAGS, "--sub-format", "json3"]
    elif tipo == "audio":
        if ext in AUD_YT:
            c += ["-f", s["fmt"] or "ba/b", "-x", "--audio-format", AUD_YT[ext],
                  "--audio-quality", (s["abr"] or "0").upper()]
        else:
            c += ["-f", s["fmt"] or "ba/b"]
            if ext:
                conv = (ext, AUD_FF[ext])
    else:
        c += ["-f", _seletor(s)]
        if ext in ("mp4", "mov", "flv", "avi") and not s["fmt"]:
            # same resolution: prefer H.264/AAC, which every player opens
            c += ["-S", "res,fps,vcodec:h264,acodec:aac"]
        if tipo == "tr":
            c += [*SUB_FLAGS, "--sub-format", "json3", "--merge-output-format", ext]
        elif ext in VID_FF:
            c += ["-S", "res,fps,vcodec:h264,acodec:aac", "--merge-output-format", "mkv"]
            conv = (ext, VID_FF[ext])
        elif ext == "gif":
            c += ["--recode-video", "gif", "--postprocessor-args", "VideoConvertor:-an"]
        elif ext:
            c += ["--merge-output-format", ext]
            if ext != "webm":
                c += ["--remux-video", ext]

    # free extras: tags and cover in audio, tags and chapters in video
    if tipo == "audio" and ext in CAPA_OK and CFG["audio_capa_e_tags"]:
        c += ["--embed-metadata", "--embed-thumbnail"]
    elif tipo == "video" and ext in ("mp4", "mkv", "mov", "webm") and "capitulos" not in m \
            and CFG["video_capitulos_e_tags"]:
        c += ["--embed-metadata", "--embed-chapters"]
    if "+legenda" in m and tipo == "video":
        c += [*SUB_FLAGS, "--embed-subs"]
    if "+capa" in m:
        c += ["--embed-thumbnail", "--embed-metadata"]
    if "+capitulos" in m:
        c += ["--embed-chapters", "--embed-metadata"]
    if "capitulos" in m:
        c += ["--split-chapters"]
    if "sem-patrocinio" in m:
        c += ["--sponsorblock-remove", "all"]
    if "live" in m:
        c += ["--live-from-start"]
    return c + (["--load-info-json", info] if info else [url]), conv


def converter(arq, ext, tentativas, abr, quieto=False):
    src = Path(arq)
    if src.suffix.lower() == "." + ext or not src.exists():
        return src
    dst = src.with_suffix("." + ext)
    if not quieto:
        print(f"\r    {DM}{t('convertendo', x=ext)}{R}\033[K", end="", flush=True)
    for args in tentativas:
        if abr and "-vn" in args:
            if "-b:a" in args:
                j = args.index("-b:a")
                args = args[:j] + args[j + 2:]
            args = args + ["-b:a", abr]
        r = subprocess.run([achar("ffmpeg"), "-y", "-v", "error", "-i", str(src), *args, str(dst)],
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        if r.returncode == 0:
            src.unlink(missing_ok=True)
            return dst
    dst.unlink(missing_ok=True)
    return None


def _hms(seg):
    seg = int(seg)
    return f"{seg // 3600:02d}:{seg % 3600 // 60:02d}:{seg % 60:02d}"


def _trechos_json3(arq):
    dados, trechos = json.loads(arq.read_text(encoding="utf-8")), []
    for ev in dados.get("events", []):
        texto = " ".join("".join(x.get("utf8", "") for x in ev.get("segs", [])).split())
        if texto:
            trechos.append((ev.get("tStartMs", 0) / 1000, texto))
    return trechos


TRAVA = threading.Lock()


def converter_transcricoes(trf, pasta, desde):
    """json3 captions → [HH:MM:SS] text in md/txt/json. Same-text languages collapse into one."""
    feitos, vistos = 0, set()
    with TRAVA:
        for arq in sorted(Path(pasta).glob("*/*.json3"), key=lambda a: (str(a.parent), len(a.name))):
            if arq.stat().st_mtime < desde:
                continue
            try:
                trechos = _trechos_json3(arq)
            except (OSError, ValueError):
                continue
            chave = (arq.parent, tuple(trechos))
            if chave in vistos:
                arq.unlink()
                continue
            vistos.add(chave)
            titulo, _, idioma = arq.stem.rpartition(".")
            if trf == "json":
                corpo = json.dumps({"titulo": titulo, "idioma": idioma, "trechos": [
                    {"inicio": round(s, 3), "tempo": _hms(s), "texto": x} for s, x in trechos]},
                    ensure_ascii=False, indent=2)
            elif trf == "md":
                corpo = f"# {titulo}\n\n" + "\n\n".join(
                    f"**[{_hms(s)}]** {x}" for s, x in trechos) + "\n"
            else:
                corpo = "\n".join(f"[{_hms(s)}] {x}" for s, x in trechos) + "\n"
            arq.with_suffix("." + trf).write_text(corpo, encoding="utf-8")
            arq.unlink()
            feitos += 1
    return feitos


def _ok(nome):
    print(f"\r    {GR}✓{R} {DM}{nome}{R}\033[K")


def _falha(msg):
    print(f"\r    {RD}✗ {msg}{R}\033[K")


def rodar_ytdlp(cmd, quieto, cb=None):
    """Run yt-dlp, draw one progress line. Returns (ok, title, files, error).
    cb(event, data) gets proc/titulo/progresso events instead (the full-screen UI)."""
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
                         encoding="utf-8", errors="replace", env=_env())
    if cb:
        cb("proc", p)
    titulo, arquivos, erro = None, [], None
    try:
        for linha in p.stdout:
            linha = linha.rstrip()
            if linha.startswith("@T"):
                if titulo and not quieto:
                    _ok(Path(arquivos[-1]).name if arquivos else titulo)
                titulo = linha[2:]
                if cb:
                    cb("titulo", titulo)
                elif not quieto:
                    print(f"  {BD}{titulo}{R}")
            elif linha.startswith("@P") and (cb or not quieto):
                f, tot, est, vel, eta = (_num(x) for x in linha[2:].split("|"))
                if cb:
                    cb("progresso", (f or 0, tot or est, vel, eta))
                else:
                    barra(f or 0, tot or est, vel, eta)
            elif linha.startswith("@F"):
                arquivos.append(linha[2:])
            elif "ERROR:" in linha:
                erro = linha.split("ERROR:", 1)[1].strip()
        p.wait()
    finally:
        if p.poll() is None:
            p.kill()
    return p.returncode == 0, titulo, arquivos, erro


def rodar_galeria(s, url, pasta, quieto, cb=None):
    cmd = [achar("gallery-dl") or "gallery-dl", "-d", pasta, "--sleep-request", "0.5"]
    try:  # its cache (logins, cookies) goes to webd's folder instead of AppData
        CACHE.mkdir(exist_ok=True)
        cfg = CACHE / "gallery-dl.json"
        cfg.write_text(json.dumps({"cache": {"file": str(CACHE / "gallery-dl.sqlite3")}}),
                       encoding="utf-8")
        cmd += ["-c", str(cfg)]
    except OSError:
        pass
    if s["n"]:
        cmd += ["--range", f"1-{s['n']}"]
    if s["nav"]:
        cmd += ["--cookies-from-browser", s["nav"]]
    extras = {"zip": ["--zip"], "cbz": ["--cbz"], "meta": ["--write-metadata"],
              "grandes": ["--filesize-min", "100k"], "refazer": ["--no-skip"]}
    for mod, flags in extras.items():
        if mod in s["mods"]:
            cmd += flags
    if not quieto:
        print(f"  {BD}{url}{R}")
    p = subprocess.Popen(cmd + [url], stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                         text=True, encoding="utf-8", errors="replace", env=_env())
    if cb:
        cb("proc", p)
    n, erro, ultimo = 0, None, None
    try:
        for linha in p.stdout:
            linha = linha.strip()
            if "][error]" in linha:
                erro = linha.split("]", 2)[-1].strip()
            elif linha and not linha.startswith(("#", "[")):
                n, ultimo = n + 1, linha
                if cb:
                    cb("galeria", n)
                elif not quieto:
                    print(f"\r    {DM}↓ {t('arquivos', n=n)}{R}\033[K", end="", flush=True)
        p.wait()
    finally:
        if p.poll() is None:
            p.kill()
    # last saved path lets the UI point at the folder; the CLI shows the count
    return p.returncode == 0, url, [ultimo if cb and ultimo else t("arquivos", n=n)], erro


def executar(s, url, pasta, quieto=False, cb=None, info=None, cancelado=lambda: False):
    """Download one link with a spec. Returns (ok, title, files, error).
    Tries the fastest way first: cached probe info, then a fresh run, then with deno."""
    inicio = time.time() - 2
    if s["tipo"] == "galeria":
        ok, titulo, arquivos, erro = rodar_galeria(s, url, pasta, quieto, cb)
    else:
        r = CFG["modo_rapido"]
        for inf, rapido in ([(info, r)] if info else []) + [(None, r)] + ([(None, False)] if r else []):
            cmd, conv = cmd_ytdlp(s, url, pasta, inf, rapido)
            ok, titulo, arquivos, erro = rodar_ytdlp(cmd, quieto, cb)
            # cached media links expire, so any failure there retries fresh
            if ok or cancelado() or (not inf and not RETENTAR.search(erro or "")):
                break
        if ok and conv:
            if cb:
                cb("convertendo", conv[0])
            arquivos = [converter(a, conv[0], conv[1], s["abr"], quieto or bool(cb))
                        for a in arquivos]
            if not all(arquivos):
                ok, erro = False, t("convertendo", x=conv[0]) + " " + t("falhou")
            arquivos = [str(a) for a in arquivos if a]
        if ok and s["tipo"] == "tr" and not converter_transcricoes(s["trf"], pasta, inicio):
            ok, erro = False, erro or t("sem_legenda")
    return ok, titulo, arquivos, explicar(erro)


def explicar(erro):
    """Swap yt-dlp's long sign-in error for what to do about it."""
    if erro and ("confirm you" in erro or "--cookies" in erro):
        return t("pede_login")
    return erro


def baixar_um(s, url, pasta, quieto=False):
    ok, titulo, arquivos, erro = executar(s, url, pasta, quieto)
    marcar(url, "ok" if ok else "erro", erro)
    nome = Path(arquivos[-1]).name if arquivos else (titulo or url)
    if quieto:
        print(f"  {GR + '✓' if ok else RD + '✗'}{R} {nome if ok else url}"
              + ("" if ok else f"  {DM}{erro or ''}{R}"))
    elif ok:
        _ok(nome)
    else:
        if not titulo:
            print(f"  {BD}{url}{R}")
        _falha(erro or t("falhou"))
    return ok


def baixar(urls, s, pasta=None, jobs=1):
    pasta = pasta or CFG["pasta"]
    progs = ("gallery-dl",) if s["tipo"] == "galeria" else ("yt-dlp", "ffmpeg")
    if not garantir(*progs):
        return False
    Path(pasta).mkdir(parents=True, exist_ok=True)
    for u in urls:
        marcar(u, "fila")
    print()
    if jobs > 1 and len(urls) > 1:
        from concurrent.futures import ThreadPoolExecutor
        with ThreadPoolExecutor(jobs) as ex:
            resultados = list(ex.map(lambda u: baixar_um(s, u, pasta, quieto=True), urls))
    else:
        resultados = [baixar_um(s, u, pasta) for u in urls]
    ok = sum(resultados)
    if len(urls) > 1:
        print(f"\n  {DM}{t('resumo', ok=ok, n=len(urls), pasta=pasta)}{R}")
    else:
        print(f"  {DM}{pasta}{R}")
    return ok == len(urls)


def listar_formatos(url):
    if garantir("yt-dlp"):
        subprocess.run([achar("yt-dlp"), "-F", "-q", "--no-playlist", "--no-warnings", url], env=_env())


# --- sites and PATH -----------------------------------------------------------

ADULTOS = re.compile(
    "porn|xxx|hentai|xvideos|xnxx|xham|fap|rule34|nsfw|redtube|youporn|spankbang|"
    "(?<!s)sex|nuvid|slutload|tnaflix|naked|nude|lewd|beeg|nubiles|manyvids|chaturbate|"
    "stripchat|bongacams|camsoda|cam4|erome|eroprofile|erocast|eporner|drtuber|empflix|"
    "youjizz|thisvid|redgifs|e621|exhentai|motherless|8muses|hitomi", re.I)


def sites(filtro="", todos=False):
    if not garantir("yt-dlp"):
        return
    r = subprocess.run([achar("yt-dlp"), "--list-extractors"], capture_output=True, text=True,
                       encoding="utf-8", errors="replace", env=_env())
    nomes = {l.strip() for l in r.stdout.splitlines()
             if l.strip() and not l.endswith("(CURRENTLY BROKEN)")}
    if achar("gallery-dl"):
        g = subprocess.run([achar("gallery-dl"), "--list-extractors"], capture_output=True,
                           text=True, encoding="utf-8", errors="replace", env=_env())
        nomes |= {l.split("Category: ", 1)[1].split()[0]
                  for l in g.stdout.splitlines() if "Category: " in l}
    nomes = sorted((n for n in nomes if (todos or not ADULTOS.search(n))
                    and filtro.lower() in n.lower()), key=str.lower)
    larg = 26
    cols = max(1, (shutil.get_terminal_size().columns - 2) // larg)
    for i in range(0, len(nomes), cols):
        print("  " + "".join(n[:larg - 2].ljust(larg) for n in nomes[i:i + cols]))
    print(f"\n  {DM}{t('sites_n', n=len(nomes))}{R}")


def por_no_path(tirar=False):
    """Add (or with tirar, remove) this folder to the user PATH."""
    alvo = ROOT
    if not WIN:
        print(f"  {t('path_nix', x=alvo)}")
        return
    import ctypes
    import winreg
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment", 0,
                        winreg.KEY_READ | winreg.KEY_WRITE) as k:
        try:
            atual, tipo = winreg.QueryValueEx(k, "Path")
        except FileNotFoundError:
            atual, tipo = "", winreg.REG_EXPAND_SZ
        partes = [p for p in atual.split(";") if p]
        mesmo = lambda p: p.rstrip("\\").lower() == str(alvo).lower()
        if any(map(mesmo, partes)) != tirar:
            print(f"  {DM}{t('path_ja' if not tirar else 'nada')}{R}")
            return
        partes = [p for p in partes if not mesmo(p)] if tirar else partes + [str(alvo)]
        winreg.SetValueEx(k, "Path", 0, tipo, ";".join(partes))
    # tell Explorer the environment changed so new cmd windows see it
    ctypes.windll.user32.SendMessageTimeoutW(0xFFFF, 0x1A, 0, "Environment", 2, 5000, None)
    print(f"  {GR}✓{R} {t('path_fora' if tirar else 'path_ok')}")


# --- screens ----------------------------------------------------------------------

def mostrar_ajuda(com_comandos=True):
    print()
    for cor, nome, linhas in AJUDA[CFG["lingua"]]:
        for i, linha in enumerate(linhas):
            print(f"  {cor}{(nome if i == 0 else ''):<8}{R}{linha}")
    print(f"\n  {DM}{EXEMPLOS[CFG['lingua']]}{R}")
    if com_comandos:
        print(f"  {DM}{COMANDOS[CFG['lingua']]}{R}")
    print()


def cabecalho():
    print(f"\n  {BD}webd{R} {DM}{VERSAO}  ·  {CFG['pasta']}{R}")
    print(f"  {DM}{t('dica')}{R}\n")


def _eh_url(x):
    return "://" in x or bool(re.match(r"[\w-]+(\.[\w-]+)+/", x))


def ler(rotulo):
    return input(f"  {CY}{rotulo} ›{R} ").strip()


def pedir_formato(urls):
    """Format prompt. Returns spec or None (back). Extra links pasted here join the list."""
    print(f"  {DM}{t('dica_fmt')}{R}")
    while True:
        linha = ler("formato" if CFG["lingua"] == "pt" else "format")
        partes = linha.split()
        novas = [p for p in partes if _eh_url(p)]
        if novas:
            urls += novas
            print(f"  {DM}{t('mais_link', n=len(urls))}{R}")
            partes = [p for p in partes if not _eh_url(p)]
            if not partes:
                continue
        if partes == ["v"]:
            return None
        if partes == ["?"]:
            mostrar_ajuda(com_comandos=False)
            continue
        fmt_id = None
        if partes == ["f"]:
            listar_formatos(urls[0])
            partes = ler(t("id")).split()
            if not partes:
                continue
            fmt_id, partes = partes[0], partes[1:]
        s, erros = montar(partes, fmt_id)
        for e in erros:
            print(f"  {RD}{e}{R}")
        if not erros:
            return s


def interativo():
    cabecalho()
    while True:
        linha = ler("link")
        if not linha:
            continue
        cmd = linha.lower()
        if cmd in ("q", "sair", "quit", "exit"):
            print(f"  {DM}{t('tchau')}{R}")
            return
        if cmd == "?":
            mostrar_ajuda()
        elif cmd == "p":
            nova = input(f"  {DM}{t('nova_pasta')}{R} {CY}›{R} ").strip().strip('"')
            nova = os.path.expandvars(os.path.expanduser(nova)) if nova else ""
            if nova and os.path.isdir(nova):
                CFG["pasta"] = nova
                salvar_config()
                print(f"  {GR}✓{R} {t('pasta_ok', x=nova)}\n")
            elif nova:
                print(f"  {RD}{t('pasta_nao')}{R}\n")
        elif cmd == "l":
            CFG["lingua"] = "en" if CFG["lingua"] == "pt" else "pt"
            salvar_config()
            print(f"  {GR}✓{R} {t('lingua_ok')}\n")
        elif cmd == "i":
            ferramentas()
            print()
        elif cmd == "s":
            sites(input(f"  {DM}{t('sites_q')}{R} {CY}›{R} ").strip())
            print()
        else:
            partes = linha.split()
            urls = [p for p in partes if _eh_url(p)]
            if not urls:
                print(f"  {RD}{t('nao_conheco', x=linha)}{R}  {DM}{t('dica')}{R}\n")
                continue
            resto = [p for p in partes if not _eh_url(p)]
            if resto:
                s, erros = montar(resto)
                for e in erros:
                    print(f"  {RD}{e}{R}")
                if erros:
                    s = pedir_formato(urls)
            else:
                s = pedir_formato(urls)
            if s:
                try:
                    baixar(urls, s)
                except KeyboardInterrupt:
                    print(f"\n  {DM}{t('cancelado')}{R}")
            print()


def cli(args):
    pasta, jobs, fmt_id, listar, urls, palavras = None, 1, None, False, [], []
    i = 0
    while i < len(args):
        a = args[i]
        if a == "-o" and i + 1 < len(args):
            pasta, i = os.path.expanduser(args[i + 1]), i + 1
        elif a == "-j" and i + 1 < len(args) and args[i + 1].isdigit():
            jobs, i = max(1, int(args[i + 1])), i + 1
        elif a == "-f" and i + 1 < len(args):
            fmt_id, i = args[i + 1], i + 1
        elif a == "-F":
            listar = True
        elif _eh_url(a):
            urls.append(a)
        else:
            palavras.append(a)
        i += 1
    if not urls:
        print(f"  {RD}{t('nao_conheco', x=' '.join(args))}{R}\n\n{USO[CFG['lingua']]}")
        return 2
    if listar:
        for u in urls:
            listar_formatos(u)
        return 0
    s, erros = montar(palavras, fmt_id)
    for e in erros:
        print(f"  {RD}{e}{R}")
    if erros:
        return 2
    return 0 if baixar(urls, s, pasta, jobs) else 1


def main(args):
    cmd = args[0].lower() if args else ""
    if not args:
        if sys.stdin.isatty() and sys.stdout.isatty():
            import tela  # full-screen UI; the line prompt stays for pipes
            tela.rodar(sys.modules[__name__])
        else:
            interativo()
    elif cmd in ("-h", "--help", "ajuda", "help", "?"):
        print(f"\n  {BD}webd{R} {DM}{VERSAO}{R}\n\n{USO[CFG['lingua']]}")
        mostrar_ajuda(com_comandos=False)
    elif cmd in ("-v", "--version", "versao"):
        print(f"webd {VERSAO}")
    elif cmd in ("formatos", "formats", "-l"):
        mostrar_ajuda(com_comandos=False)
    elif cmd in ("instalar", "install"):
        for p in PROGS:
            if not achar(p):
                instalar(p)
        ferramentas("-")
    elif cmd in ("atualizar", "update"):
        ferramentas("a")
    elif cmd in ("remover", "uninstall"):
        remover()
    elif cmd == "sites":
        sites(" ".join(a for a in args[1:] if a != "--todos"), "--todos" in args)
    elif cmd == "path":
        por_no_path("--tirar" in args)
    else:
        return cli(args)
    return 0


if __name__ == "__main__":
    os.system("")  # turns on ANSI colors in the Windows console
    try:
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    except AttributeError:
        pass
    if WIN:
        try:
            prender_filhos()
        except (OSError, AttributeError):
            pass
    ao_fechar_janela()
    try:
        sys.exit(main(sys.argv[1:]))
    except (KeyboardInterrupt, EOFError):
        print(f"\n  {DM}{t('tchau')}{R}")
    except Exception:
        import traceback
        traceback.print_exc()
        if len(sys.argv) == 1:
            input(f"\n  {t('erro_fatal')}")
        sys.exit(1)
    finally:
        arq = salvar_log(t("log_fechou"))
        if arq:
            print(f"  {DM}{t('log_salvo', x=arq)}{R}")
