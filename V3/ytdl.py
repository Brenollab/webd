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

OPCOES = [
    # ── Vídeo — qualidade ─────────────────────────────────────────────────
    {"id":"v1","label":"Melhor qualidade (automático)",       "fmt":"bestvideo+bestaudio",                                                                  "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v2","label":"8K (4320p)",                          "fmt":"bestvideo[height<=4320]+bestaudio",                                                    "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v3","label":"4K (2160p)",                          "fmt":"bestvideo[height<=2160]+bestaudio",                                                    "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v4","label":"1080p",                               "fmt":"bestvideo[height<=1080]+bestaudio",                                                    "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v5","label":"720p",                                "fmt":"bestvideo[height<=720]+bestaudio",                                                     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v6","label":"480p",                                "fmt":"bestvideo[height<=480]+bestaudio",                                                     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v7","label":"360p",                                "fmt":"bestvideo[height<=360]+bestaudio",                                                     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v8","label":"240p",                                "fmt":"bestvideo[height<=240]+bestaudio",                                                     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v9","label":"144p  (menor resolução)",             "fmt":"bestvideo[height<=144]+bestaudio",                                                     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # ── Vídeo — codec (base 1080p) ────────────────────────────────────────
    {"id":"c1","label":"1080p  AV1  (compressão moderna)",   "fmt":"bestvideo[height<=1080][vcodec~=av01]+bestaudio/bestvideo[height<=1080]+bestaudio",     "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c2","label":"1080p  VP9",                          "fmt":"bestvideo[height<=1080][vcodec~=vp9]+bestaudio/bestvideo[height<=1080]+bestaudio",      "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c3","label":"1080p  H.264 / AVC  (mais compat.)", "fmt":"bestvideo[height<=1080][vcodec~=avc]+bestaudio/bestvideo[height<=1080]+bestaudio",      "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"c4","label":"1080p  HEVC / H.265",                "fmt":"bestvideo[height<=1080][vcodec~=hev]+bestaudio/bestvideo[height<=1080]+bestaudio",      "ext":"mp4", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # ── Vídeo — container ─────────────────────────────────────────────────
    {"id":"k1","label":"MKV  (sem reencoding, original)",    "fmt":"bestvideo+bestaudio",                                                                   "ext":"mkv", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"k2","label":"WebM  (nativo web)",                  "fmt":"bestvideo[ext=webm]+bestaudio[ext=webm]/bestvideo+bestaudio",                           "ext":"webm","audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"k3","label":"MOV  (padrão Apple / Final Cut)",    "fmt":"bestvideo+bestaudio",                                                                   "ext":"mov", "audio":False,"aq":None,  "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # ── Vídeo — especial ──────────────────────────────────────────────────
    {"id":"e1","label":"1080p + legendas embutidas",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--write-subs","--embed-subs","--sub-langs","pt,pt-BR,en","--convert-subs","srt"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e2","label":"1080p + corte de sponsors  (SponsorBlock)",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--sponsorblock-remove","sponsor,selfpromo,interaction"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e3","label":"1080p + metadados e thumbnail embutidos",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,
     "extra":["--embed-thumbnail","--add-metadata","--embed-chapters"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e4","label":"1080p dividido por capítulos",
     "fmt":"bestvideo[height<=1080]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":True,"playlist":False},
    {"id":"e5","label":"Somente vídeo (sem áudio)",
     "fmt":"bestvideo","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e6","label":"HDR  (se disponível, até 4K)",
     "fmt":"bestvideo[dynamic_range~=hdr][height<=2160]+bestaudio/bestvideo[height<=2160]+bestaudio",
     "ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"e7","label":"1080p 60fps  (se disponível)",
     "fmt":"bestvideo[height<=1080][fps>=60]+bestaudio/bestvideo[height<=1080]+bestaudio",
     "ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # ── Áudio ─────────────────────────────────────────────────────────────
    {"id":"a1","label":"MP3  máxima qualidade  (VBR 0)",     "fmt":None,"ext":"mp3", "audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a2","label":"MP3  320kbps",                        "fmt":None,"ext":"mp3", "audio":True,"aq":"320K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a3","label":"MP3  192kbps",                        "fmt":None,"ext":"mp3", "audio":True,"aq":"192K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a4","label":"MP3  128kbps",                        "fmt":None,"ext":"mp3", "audio":True,"aq":"128K","extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a5","label":"MP3  64kbps  (menor arquivo)",        "fmt":None,"ext":"mp3", "audio":True,"aq":"64K", "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a6","label":"FLAC  (lossless)",                    "fmt":None,"ext":"flac","audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a7","label":"WAV  (sem compressão)",               "fmt":None,"ext":"wav", "audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a8","label":"AAC / M4A",                           "fmt":None,"ext":"m4a", "audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a9","label":"OGG / Opus  (menor tamanho)",         "fmt":None,"ext":"opus","audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"a0","label":"AIFF  (lossless Apple)",              "fmt":None,"ext":"aiff","audio":True,"aq":"0",    "extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"ab","label":"MP3 + thumbnail  (album art)",        "fmt":None,"ext":"mp3", "audio":True,"aq":"0",
     "extra":["--embed-thumbnail","--add-metadata"],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"ac","label":"Melhor áudio original  (sem conversão)","fmt":"bestaudio","ext":None,"audio":False,"aq":None,"extra":[],
     "raw":True,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    # ── Especial ──────────────────────────────────────────────────────────
    {"id":"s1","label":"Somente thumbnail  (JPG)",            "fmt":None,"ext":"jpg", "audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":True, "subs":False,"chapters":False,"playlist":False},
    {"id":"s2","label":"Somente legendas  (todos os idiomas)","fmt":None,"ext":None,  "audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":True, "chapters":False,"playlist":False},
    {"id":"s3","label":"Playlist inteira — melhor vídeo",     "fmt":"bestvideo+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":True},
    {"id":"s4","label":"Playlist inteira — MP3",              "fmt":None,"ext":"mp3", "audio":True,"aq":"0","extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":True},
    {"id":"s5","label":"Pior qualidade  (menor arquivo)",     "fmt":"worstvideo+worstaudio/worst","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
]

# IDs exibidos na aba Recomendados: (tecla, id_opcao)
RECOMENDADOS = [
    ("1", "v4"),   # 1080p
    ("2", "a1"),   # MP3 máxima qualidade
    ("3", "a2"),   # MP3 320kbps
    ("4", "v3"),   # 4K
    ("5", "v1"),   # Melhor qualidade
    ("6", "v5"),   # 720p
    ("7", "a6"),   # FLAC lossless
    ("8", "s4"),   # Playlist MP3
]

SECOES = [
    ("  Vídeo — qualidade",         ["v1","v2","v3","v4","v5","v6","v7","v8","v9"]),
    ("  Vídeo — codec  (1080p)",    ["c1","c2","c3","c4"]),
    ("  Vídeo — container",         ["k1","k2","k3"]),
    ("  Vídeo — especial",          ["e1","e2","e3","e4","e5","e6","e7"]),
    ("  Áudio",                     ["a1","a2","a3","a4","a5","a6","a7","a8","a9","a0","ab","ac"]),
    ("  Especial",                  ["s1","s2","s3","s4","s5"]),
]


def limpar():
    os.system("cls" if os.name == "nt" else "clear")


def header():
    print(f"""
{RD}{BD}╔══════════════════════════════════════════╗
║        YT-DL  —  YouTube Downloader      ║
║                                {YL}бренолас{RD}  ║
╚══════════════════════════════════════════╝{R}
{YL}  Pasta de destino: {WT}{DOWNLOADS}{R}
""")


def menu_recomendados(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  ★ Recomendados{R}  {DM}(os mais usados){R}\n")
    for tecla, oid in RECOMENDADOS:
        op = mapa[oid]
        print(f"  {YL}{BD}[{tecla}]{R}  {WT}{op['label']}{R}")
    print(f"\n  {YL}{BD}[t]{R}  {WT}Ver todos os formatos{R}")
    print(f"  {YL}{BD}[p]{R}  {WT}Mudar pasta de destino{R}")
    print(f"  {YL}{BD}[q]{R}  {WT}Sair{R}\n")


def menu_todos(mapa):
    limpar()
    header()
    print(f"{DM}  Prefixos: v=qualidade  c=codec  k=container  e=especial  a=áudio  s=extra{R}\n")
    for titulo, ids in SECOES:
        print(f"{MG}{BD}{titulo}{R}")
        for oid in ids:
            op = mapa[oid]
            print(f"  {YL}{BD}[{op['id']:>2}]{R}  {WT}{op['label']}{R}")
        print()
    print(f"  {YL}{BD}[ r]{R}  {WT}Voltar aos Recomendados{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}Mudar pasta de destino{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}Sair{R}\n")


def pedir_urls():
    print(f"{CY}  Cole as URLs (uma por linha, Enter em branco para iniciar):{R}\n")
    urls = []
    while True:
        print(f"  {YL}{BD}[{len(urls) + 1}]{R} ", end="")
        linha = input().strip()
        if not linha:
            break
        urls.append(linha)
    if not urls:
        print(f"{RD}  Nenhuma URL informada.{R}")
    return urls


def mudar_pasta():
    global DOWNLOADS
    print(f"\n{CY}  Nova pasta (Enter para cancelar):{R} ", end="")
    nova = input().strip()
    if nova and os.path.isdir(nova):
        DOWNLOADS = nova
        print(f"{GR}  Pasta alterada para: {nova}{R}")
    elif nova:
        print(f"{RD}  Pasta não encontrada.{R}")
    input(f"\n{YL}  Enter para continuar...{R}")


def baixar_um(op, url):
    saida          = os.path.join(DOWNLOADS, "%(title)s.%(ext)s")
    saida_playlist = os.path.join(DOWNLOADS, "%(playlist_title)s", "%(playlist_index)02d - %(title)s.%(ext)s")
    saida_caps     = os.path.join(DOWNLOADS, "%(title)s", "%(section_number)02d - %(section_title)s.%(ext)s")
    plflag         = "--yes-playlist" if op["playlist"] else "--no-playlist"

    if op["thumb"]:
        cmd = [
            "yt-dlp",
            "--write-thumbnail", "--skip-download",
            "--convert-thumbnails", "jpg",
            plflag, "-o", saida, url,
        ]
    elif op["subs"]:
        cmd = [
            "yt-dlp",
            "--write-subs", "--write-auto-subs", "--skip-download",
            "--sub-langs", "all",
            plflag, "-o", saida, url,
        ]
    elif op["raw"]:
        cmd = ["yt-dlp", "-f", op["fmt"], plflag, "-o", saida] + op["extra"] + [url]
    elif op["audio"]:
        out = saida_playlist if op["playlist"] else saida
        cmd = [
            "yt-dlp", "-x",
            "--audio-format", op["ext"],
            "--audio-quality", op["aq"],
            plflag, "-o", out,
        ] + op["extra"] + [url]
    elif op["chapters"]:
        cmd = [
            "yt-dlp",
            "-f", op["fmt"],
            "--merge-output-format", op["ext"],
            "--split-chapters",
            plflag, "-o", saida_caps,
        ] + op["extra"] + [url]
    else:
        out = saida_playlist if op["playlist"] else saida
        cmd = [
            "yt-dlp",
            "-f", op["fmt"],
            "--merge-output-format", op["ext"],
            plflag, "-o", out,
        ] + op["extra"] + [url]

    try:
        subprocess.run(cmd, check=True)
        return True
    except subprocess.CalledProcessError:
        return False
    except FileNotFoundError:
        print(f"\n{RD}{BD}  ✘ yt-dlp não encontrado. Rode: pip install yt-dlp{R}")
        return None


def baixar(op, urls):
    total = len(urls)
    erros = []

    for i, url in enumerate(urls, 1):
        limpar()
        header()
        print(f"{GR}{BD}  Baixando {i}/{total}: {WT}{op['label']}{R}")
        print(f"{YL}  URL: {WT}{url}{R}\n")

        resultado = baixar_um(op, url)

        if resultado is None:
            input(f"\n{YL}  Enter para voltar ao menu...{R}")
            return
        elif resultado:
            print(f"\n{GR}{BD}  ✔ [{i}/{total}] Concluído!{R}")
        else:
            print(f"\n{RD}{BD}  ✘ [{i}/{total}] Erro. Verifique a URL.{R}")
            erros.append(url)

        if i < total:
            input(f"\n{YL}  Enter para continuar para o próximo...{R}")

    limpar()
    header()
    print(f"{GR}{BD}  Todos os downloads finalizados!{R}")
    print(f"  {WT}Sucessos: {GR}{total - len(erros)}{R}  |  Erros: {RD}{len(erros)}{R}")
    if erros:
        print(f"\n{RD}  URLs com erro:{R}")
        for url in erros:
            print(f"    {WT}{url}{R}")
    print(f"\n{YL}  Arquivos em: {WT}{DOWNLOADS}{R}")
    input(f"\n{YL}  Enter para voltar ao menu...{R}")


def main():
    mapa      = {op["id"]: op for op in OPCOES}
    mapa_rec  = {tecla: mapa[oid] for tecla, oid in RECOMENDADOS}
    tela      = "rec"   # começa nos recomendados

    while True:
        if tela == "rec":
            menu_recomendados(mapa)
            print(f"{CY}  Opção:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar(); print(f"{GR}  Até mais!{R}\n"); sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "t":
                tela = "todos"
            elif escolha in mapa_rec:
                urls = pedir_urls()
                if urls:
                    baixar(mapa_rec[escolha], urls)
            else:
                print(f"{RD}  Opção inválida.{R}")
                import time; time.sleep(1)

        else:
            menu_todos(mapa)
            print(f"{CY}  Opção:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar(); print(f"{GR}  Até mais!{R}\n"); sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "r":
                tela = "rec"
            elif escolha in mapa:
                urls = pedir_urls()
                if urls:
                    baixar(mapa[escolha], urls)
            else:
                print(f"{RD}  Opção inválida.{R}")
                import time; time.sleep(1)


if __name__ == "__main__":
    main()
