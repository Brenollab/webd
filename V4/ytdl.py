import os
import sys
import subprocess
from pathlib import Path

R  = "\033[0m"
RD = "\033[91m"
GR = "\033[92m"
YL = "\033[93m"
MG = "\033[95m"
CY = "\033[96m"
WT = "\033[97m"
BD = "\033[1m"
DM = "\033[2m"

DOWNLOADS = str(Path.home() / "Downloads")
LINGUA    = "pt"

# ── Strings de interface ───────────────────────────────────────────────────────
UI = {
    "pt": {
        "pasta":           "Pasta de destino",
        "recomendados":    "★ Recomendados",
        "rec_sub":         "(os mais usados)",
        "ver_todos":       "Ver todos os formatos",
        "mudar_pasta":     "Mudar pasta de destino",
        "sair":            "Sair",
        "voltar_rec":      "Voltar aos Recomendados",
        "idioma":          "Idioma",
        "opcao":           "Opção",
        "urls_prompt":     "Cole as URLs (uma por linha, Enter em branco para iniciar):",
        "nenhuma_url":     "Nenhuma URL informada.",
        "baixando":        "Baixando",
        "concluido":       "Concluído!",
        "erro_url":        "Erro. Verifique a URL.",
        "ytdlp_missing":   "yt-dlp não encontrado. Rode: pip install yt-dlp",
        "enter_proximo":   "Enter para continuar para o próximo...",
        "enter_menu":      "Enter para voltar ao menu...",
        "finalizados":     "Todos os downloads finalizados!",
        "sucessos":        "Sucessos",
        "erros":           "Erros",
        "urls_erro":       "URLs com erro:",
        "arquivos_em":     "Arquivos em",
        "nova_pasta":      "Nova pasta (Enter para cancelar):",
        "pasta_alterada":  "Pasta alterada para",
        "pasta_nao_found": "Pasta não encontrada.",
        "invalido":        "Opção inválida.",
        "escolha_idioma":  "Escolha o idioma / Choose language:",
        "prefixos":        "Prefixos: v=qualidade  c=codec  k=container  e=especial  a=áudio  s=extra",
        "sec_v":           "  Vídeo — qualidade",
        "sec_c":           "  Vídeo — codec  (1080p)",
        "sec_k":           "  Vídeo — container",
        "sec_e":           "  Vídeo — especial",
        "sec_a":           "  Áudio",
        "sec_s":           "  Especial",
    },
    "en": {
        "pasta":           "Download folder",
        "recomendados":    "★ Recommended",
        "rec_sub":         "(most used)",
        "ver_todos":       "See all formats",
        "mudar_pasta":     "Change download folder",
        "sair":            "Quit",
        "voltar_rec":      "Back to Recommended",
        "idioma":          "Language",
        "opcao":           "Option",
        "urls_prompt":     "Paste URLs (one per line, blank Enter to start):",
        "nenhuma_url":     "No URL provided.",
        "baixando":        "Downloading",
        "concluido":       "Done!",
        "erro_url":        "Error. Check the URL.",
        "ytdlp_missing":   "yt-dlp not found. Run: pip install yt-dlp",
        "enter_proximo":   "Enter to continue to next...",
        "enter_menu":      "Enter to go back to menu...",
        "finalizados":     "All downloads finished!",
        "sucessos":        "Successes",
        "erros":           "Errors",
        "urls_erro":       "URLs with error:",
        "arquivos_em":     "Files saved to",
        "nova_pasta":      "New folder (Enter to cancel):",
        "pasta_alterada":  "Folder changed to",
        "pasta_nao_found": "Folder not found.",
        "invalido":        "Invalid option.",
        "escolha_idioma":  "Escolha o idioma / Choose language:",
        "prefixos":        "Prefixes: v=quality  c=codec  k=container  e=special  a=audio  s=extra",
        "sec_v":           "  Video — quality",
        "sec_c":           "  Video — codec  (1080p)",
        "sec_k":           "  Video — container",
        "sec_e":           "  Video — special",
        "sec_a":           "  Audio",
        "sec_s":           "  Special",
    },
}

def t(key):
    return UI[LINGUA][key]

# ── Opções de download ─────────────────────────────────────────────────────────
OPCOES = [
    # Vídeo — qualidade
    {"id":"v1","label":"Melhor qualidade (automático)",            "label_en":"Best quality (automatic)",
     "fmt":"bestvideo+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v2","label":"8K (4320p)",                               "label_en":"8K (4320p)",
     "fmt":"bestvideo[height<=4320]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v3","label":"4K (2160p)",                               "label_en":"4K (2160p)",
     "fmt":"bestvideo[height<=2160]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v4","label":"1080p",                                    "label_en":"1080p",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v5","label":"720p",                                     "label_en":"720p",
     "fmt":"bestvideo[height<=720]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v6","label":"480p",                                     "label_en":"480p",
     "fmt":"bestvideo[height<=480]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v7","label":"360p",                                     "label_en":"360p",
     "fmt":"bestvideo[height<=360]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v8","label":"240p",                                     "label_en":"240p",
     "fmt":"bestvideo[height<=240]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v9","label":"144p  (menor resolução)",                  "label_en":"144p  (lowest resolution)",
     "fmt":"bestvideo[height<=144]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # Vídeo — codec
    {"id":"c1","label":"1080p  AV1  (compressão moderna)",        "label_en":"1080p  AV1  (modern compression)",
     "fmt":"bestvideo[height<=1080][vcodec~=av01]+bestaudio/bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c2","label":"1080p  VP9",                               "label_en":"1080p  VP9",
     "fmt":"bestvideo[height<=1080][vcodec~=vp9]+bestaudio/bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c3","label":"1080p  H.264 / AVC  (mais compat.)",      "label_en":"1080p  H.264 / AVC  (most compat.)",
     "fmt":"bestvideo[height<=1080][vcodec~=avc]+bestaudio/bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c4","label":"1080p  HEVC / H.265",                     "label_en":"1080p  HEVC / H.265",
     "fmt":"bestvideo[height<=1080][vcodec~=hev]+bestaudio/bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # Vídeo — container
    {"id":"k1","label":"MKV  (sem reencoding, original)",         "label_en":"MKV  (no reencoding, original)",
     "fmt":"bestvideo+bestaudio","ext":"mkv","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"k2","label":"WebM  (nativo web)",                       "label_en":"WebM  (web native)",
     "fmt":"bestvideo[ext=webm]+bestaudio[ext=webm]/bestvideo+bestaudio","ext":"webm","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"k3","label":"MOV  (padrão Apple / Final Cut)",          "label_en":"MOV  (Apple / Final Cut standard)",
     "fmt":"bestvideo+bestaudio","ext":"mov","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # Vídeo — especial
    {"id":"e1","label":"1080p + legendas embutidas",               "label_en":"1080p + embedded subtitles",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--write-subs","--embed-subs","--sub-langs","pt,pt-BR,en","--convert-subs","srt"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e2","label":"1080p + corte de sponsors  (SponsorBlock)","label_en":"1080p + sponsor cut  (SponsorBlock)",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--sponsorblock-remove","sponsor,selfpromo,interaction"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e3","label":"1080p + metadados e thumbnail embutidos",  "label_en":"1080p + embedded metadata & thumbnail",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--embed-thumbnail","--add-metadata","--embed-chapters"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e4","label":"1080p dividido por capítulos",             "label_en":"1080p split by chapters",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":True,"playlist":False},
    {"id":"e5","label":"Somente vídeo (sem áudio)",                "label_en":"Video only (no audio)",
     "fmt":"bestvideo","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e6","label":"HDR  (se disponível, até 4K)",             "label_en":"HDR  (if available, up to 4K)",
     "fmt":"bestvideo[dynamic_range~=hdr][height<=2160]+bestaudio/bestvideo[height<=2160]+bestaudio",
     "ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e7","label":"1080p 60fps  (se disponível)",             "label_en":"1080p 60fps  (if available)",
     "fmt":"bestvideo[height<=1080][fps>=60]+bestaudio/bestvideo[height<=1080]+bestaudio",
     "ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # Áudio
    {"id":"a1","label":"MP3  máxima qualidade  (VBR 0)",           "label_en":"MP3  max quality  (VBR 0)",
     "fmt":None,"ext":"mp3","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a2","label":"MP3  320kbps",                             "label_en":"MP3  320kbps",
     "fmt":None,"ext":"mp3","audio":True,"aq":"320K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a3","label":"MP3  192kbps",                             "label_en":"MP3  192kbps",
     "fmt":None,"ext":"mp3","audio":True,"aq":"192K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a4","label":"MP3  128kbps",                             "label_en":"MP3  128kbps",
     "fmt":None,"ext":"mp3","audio":True,"aq":"128K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a5","label":"MP3  64kbps  (menor arquivo)",             "label_en":"MP3  64kbps  (smallest file)",
     "fmt":None,"ext":"mp3","audio":True,"aq":"64K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a6","label":"FLAC  (lossless)",                         "label_en":"FLAC  (lossless)",
     "fmt":None,"ext":"flac","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a7","label":"WAV  (sem compressão)",                    "label_en":"WAV  (uncompressed)",
     "fmt":None,"ext":"wav","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a8","label":"AAC / M4A",                                "label_en":"AAC / M4A",
     "fmt":None,"ext":"m4a","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a9","label":"OGG / Opus  (menor tamanho)",              "label_en":"OGG / Opus  (smallest size)",
     "fmt":None,"ext":"opus","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a0","label":"AIFF  (lossless Apple)",                   "label_en":"AIFF  (lossless Apple)",
     "fmt":None,"ext":"aiff","audio":True,"aq":"0","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"ab","label":"MP3 + thumbnail  (album art)",             "label_en":"MP3 + thumbnail  (album art)",
     "fmt":None,"ext":"mp3","audio":True,"aq":"0",
     "extra":["--embed-thumbnail","--add-metadata"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"ac","label":"Melhor áudio original  (sem conversão)",   "label_en":"Best original audio  (no conversion)",
     "fmt":"bestaudio","ext":None,"audio":False,"aq":None,"extra":[],
     "raw":True,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # Especial
    {"id":"s1","label":"Somente thumbnail  (JPG)",                 "label_en":"Thumbnail only  (JPG)",
     "fmt":None,"ext":"jpg","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":True,"subs":False,"chapters":False,"playlist":False},
    {"id":"s2","label":"Somente legendas  (todos os idiomas)",     "label_en":"Subtitles only  (all languages)",
     "fmt":None,"ext":None,"audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":True,"chapters":False,"playlist":False},
    {"id":"s3","label":"Playlist inteira — melhor vídeo",          "label_en":"Full playlist — best video",
     "fmt":"bestvideo+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":True},
    {"id":"s4","label":"Playlist inteira — MP3",                   "label_en":"Full playlist — MP3",
     "fmt":None,"ext":"mp3","audio":True,"aq":"0","extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":True},
    {"id":"s5","label":"Pior qualidade  (menor arquivo)",          "label_en":"Worst quality  (smallest file)",
     "fmt":"worstvideo+worstaudio/worst","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
]

RECOMENDADOS = [
    ("1", "v4"),
    ("2", "a1"),
    ("3", "a2"),
    ("4", "v3"),
    ("5", "v1"),
    ("6", "v5"),
    ("7", "a6"),
    ("8", "s4"),
]

SECOES = [
    ("sec_v", ["v1","v2","v3","v4","v5","v6","v7","v8","v9"]),
    ("sec_c", ["c1","c2","c3","c4"]),
    ("sec_k", ["k1","k2","k3"]),
    ("sec_e", ["e1","e2","e3","e4","e5","e6","e7"]),
    ("sec_a", ["a1","a2","a3","a4","a5","a6","a7","a8","a9","a0","ab","ac"]),
    ("sec_s", ["s1","s2","s3","s4","s5"]),
]


def lbl(op):
    return op["label_en"] if LINGUA == "en" else op["label"]

def limpar():
    os.system("cls" if os.name == "nt" else "clear")

def header():
    # caixa: ╔ + 42×═ + ╗  →  largura interna = 42
    # linha nome:  "  " + "[PT]" + pad + "бренолас" + "  "
    #               2  +   4   +  26  +     8     +   2   = 42
    lang   = "EN" if LINGUA == "en" else "PT"
    nome   = "бренолас"
    pad    = " " * (42 - 2 - len(f"[{lang}]") - len(nome) - 2)
    print(f"\n{RD}{BD}╔══════════════════════════════════════════╗")
    print(f"║        YT-DL  —  YouTube Downloader      ║")
    print(f"║  {DM}[{lang}]{R}{RD}{BD}{pad}{YL}{nome}{RD}  ║")
    print(f"╚══════════════════════════════════════════╝{R}")
    print(f"\n{YL}  {t('pasta')}: {WT}{DOWNLOADS}{R}\n")


def menu_recomendados(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  {t('recomendados')}{R}  {DM}{t('rec_sub')}{R}\n")
    for tecla, oid in RECOMENDADOS:
        print(f"  {YL}{BD}[{tecla}]{R}  {WT}{lbl(mapa[oid])}{R}")
    print(f"\n  {YL}{BD}[t]{R}  {WT}{t('ver_todos')}{R}")
    print(f"  {YL}{BD}[l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[q]{R}  {WT}{t('sair')}{R}\n")


def menu_todos(mapa):
    limpar()
    header()
    print(f"{DM}  {t('prefixos')}{R}\n")
    for sec_key, ids in SECOES:
        print(f"{MG}{BD}{t(sec_key)}{R}")
        for oid in ids:
            op = mapa[oid]
            print(f"  {YL}{BD}[{op['id']:>2}]{R}  {WT}{lbl(op)}{R}")
        print()
    print(f"  {YL}{BD}[ r]{R}  {WT}{t('voltar_rec')}{R}")
    print(f"  {YL}{BD}[ l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}{t('sair')}{R}\n")


def menu_idioma():
    global LINGUA
    limpar()
    header()
    print(f"\n  {CY}{BD}{t('escolha_idioma')}{R}\n")
    print(f"  {YL}{BD}[1]{R}  {WT}Português (PT-BR){R}")
    print(f"  {YL}{BD}[2]{R}  {WT}English{R}\n")
    print(f"  {CY}{t('opcao')}:{R} ", end="")
    escolha = input().strip()
    if escolha == "1":
        LINGUA = "pt"
    elif escolha == "2":
        LINGUA = "en"


def pedir_urls():
    print(f"{CY}  {t('urls_prompt')}{R}\n")
    urls = []
    while True:
        print(f"  {YL}{BD}[{len(urls) + 1}]{R} ", end="")
        linha = input().strip()
        if not linha:
            break
        urls.append(linha)
    if not urls:
        print(f"{RD}  {t('nenhuma_url')}{R}")
    return urls


def mudar_pasta():
    global DOWNLOADS
    print(f"\n{CY}  {t('nova_pasta')}{R} ", end="")
    nova = input().strip()
    if nova and os.path.isdir(nova):
        DOWNLOADS = nova
        print(f"{GR}  {t('pasta_alterada')}: {nova}{R}")
    elif nova:
        print(f"{RD}  {t('pasta_nao_found')}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")


def baixar_um(op, url):
    saida          = os.path.join(DOWNLOADS, "%(title)s.%(ext)s")
    saida_playlist = os.path.join(DOWNLOADS, "%(playlist_title)s", "%(playlist_index)02d - %(title)s.%(ext)s")
    saida_caps     = os.path.join(DOWNLOADS, "%(title)s", "%(section_number)02d - %(section_title)s.%(ext)s")
    plflag         = "--yes-playlist" if op["playlist"] else "--no-playlist"

    if op["thumb"]:
        cmd = ["yt-dlp","--write-thumbnail","--skip-download","--convert-thumbnails","jpg",
               plflag,"-o",saida,url]
    elif op["subs"]:
        cmd = ["yt-dlp","--write-subs","--write-auto-subs","--skip-download",
               "--sub-langs","all",plflag,"-o",saida,url]
    elif op["raw"]:
        cmd = ["yt-dlp","-f",op["fmt"],plflag,"-o",saida]+op["extra"]+[url]
    elif op["audio"]:
        out = saida_playlist if op["playlist"] else saida
        cmd = ["yt-dlp","-x","--audio-format",op["ext"],"--audio-quality",op["aq"],
               plflag,"-o",out]+op["extra"]+[url]
    elif op["chapters"]:
        cmd = ["yt-dlp","-f",op["fmt"],"--merge-output-format",op["ext"],
               "--split-chapters",plflag,"-o",saida_caps]+op["extra"]+[url]
    else:
        out = saida_playlist if op["playlist"] else saida
        cmd = ["yt-dlp","-f",op["fmt"],"--merge-output-format",op["ext"],
               plflag,"-o",out]+op["extra"]+[url]

    try:
        subprocess.run(cmd, check=True)
        return True
    except subprocess.CalledProcessError:
        return False
    except FileNotFoundError:
        print(f"\n{RD}{BD}  ✘ {t('ytdlp_missing')}{R}")
        return None


def baixar(op, urls):
    total = len(urls)
    erros = []

    for i, url in enumerate(urls, 1):
        limpar()
        header()
        print(f"{GR}{BD}  {t('baixando')} {i}/{total}: {WT}{lbl(op)}{R}")
        print(f"{YL}  URL: {WT}{url}{R}\n")

        resultado = baixar_um(op, url)

        if resultado is None:
            input(f"\n{YL}  {t('enter_menu')}{R}")
            return
        elif resultado:
            print(f"\n{GR}{BD}  ✔ [{i}/{total}] {t('concluido')}{R}")
        else:
            print(f"\n{RD}{BD}  ✘ [{i}/{total}] {t('erro_url')}{R}")
            erros.append(url)

        if i < total:
            input(f"\n{YL}  {t('enter_proximo')}{R}")

    limpar()
    header()
    print(f"{GR}{BD}  {t('finalizados')}{R}")
    print(f"  {WT}{t('sucessos')}: {GR}{total - len(erros)}{R}  |  {t('erros')}: {RD}{len(erros)}{R}")
    if erros:
        print(f"\n{RD}  {t('urls_erro')}{R}")
        for url in erros:
            print(f"    {WT}{url}{R}")
    print(f"\n{YL}  {t('arquivos_em')}: {WT}{DOWNLOADS}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")


def main():
    mapa     = {op["id"]: op for op in OPCOES}
    mapa_rec = {tecla: mapa[oid] for tecla, oid in RECOMENDADOS}
    tela     = "rec"

    while True:
        if tela == "rec":
            menu_recomendados(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar(); print(f"{GR}  {t('sair')}!{R}\n"); sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "t":
                tela = "todos"
            elif escolha in mapa_rec:
                urls = pedir_urls()
                if urls:
                    baixar(mapa_rec[escolha], urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                import time; time.sleep(1)

        else:
            menu_todos(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar(); print(f"{GR}  {t('sair')}!{R}\n"); sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "r":
                tela = "rec"
            elif escolha in mapa:
                urls = pedir_urls()
                if urls:
                    baixar(mapa[escolha], urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                import time; time.sleep(1)


if __name__ == "__main__":
    main()
