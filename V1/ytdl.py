import os
import sys
import subprocess
from pathlib import Path

# Cores ANSI
R  = "\033[0m"
RD = "\033[91m"
GR = "\033[92m"
YL = "\033[93m"
BL = "\033[94m"
MG = "\033[95m"
CY = "\033[96m"
WT = "\033[97m"
BD = "\033[1m"

DOWNLOADS = str(Path.home() / "Downloads")

OPCOES = [
    ("1", "Melhor qualidade (automático)", "bestvideo+bestaudio", "mp4", False),
    ("2", "4K (2160p)",                   "bestvideo[height<=2160]+bestaudio", "mp4", False),
    ("3", "1080p",                         "bestvideo[height<=1080]+bestaudio", "mp4", False),
    ("4", "720p",                          "bestvideo[height<=720]+bestaudio",  "mp4", False),
    ("5", "480p",                          "bestvideo[height<=480]+bestaudio",  "mp4", False),
    ("6", "MP3 máxima qualidade",          None, "mp3", True),
    ("7", "MP3 128kbps",                   None, "mp3", True),
]

def limpar():
    os.system("cls" if os.name == "nt" else "clear")

def header():
    print(f"""
{RD}{BD}╔══════════════════════════════════════════╗
║        YT-DL  —  YouTube Downloader      ║
╚══════════════════════════════════════════╝{R}
{YL}  Pasta de destino: {WT}{DOWNLOADS}{R}
""")

def menu():
    limpar()
    header()
    print(f"{CY}{BD}  Escolha o formato:{R}\n")
    for op in OPCOES:
        print(f"  {YL}{BD}[{op[0]}]{R}  {WT}{op[1]}{R}")
    print(f"\n  {YL}{BD}[p]{R}  {WT}Mudar pasta de destino{R}")
    print(f"  {YL}{BD}[q]{R}  {WT}Sair{R}\n")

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

def baixar_um(opcao, url):
    saida = os.path.join(DOWNLOADS, "%(title)s.%(ext)s")

    if opcao[4]:  # é áudio
        qualidade = "0" if "máxima" in opcao[1] else "5"
        cmd = [
            "yt-dlp",
            "-x",
            "--audio-format", "mp3",
            "--audio-quality", qualidade,
            "-o", saida,
            url
        ]
    else:
        cmd = [
            "yt-dlp",
            "-f", opcao[2],
            "--merge-output-format", "mp4",
            "-o", saida,
            url
        ]

    try:
        subprocess.run(cmd, check=True)
        return True
    except subprocess.CalledProcessError:
        return False
    except FileNotFoundError:
        print(f"\n{RD}{BD}  ✘ yt-dlp não encontrado. Rode: pip install yt-dlp{R}")
        return None

def baixar(opcao, urls):
    total = len(urls)
    erros = []

    for i, url in enumerate(urls, 1):
        limpar()
        header()
        print(f"{GR}{BD}  Baixando {i}/{total}: {WT}{opcao[1]}{R}")
        print(f"{YL}  URL: {WT}{url}{R}\n")

        resultado = baixar_um(opcao, url)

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
    mapa = {op[0]: op for op in OPCOES}

    while True:
        menu()
        print(f"{CY}  Opção:{R} ", end="")
        escolha = input().strip().lower()

        if escolha == "q":
            limpar()
            print(f"{GR}  Até mais!{R}\n")
            sys.exit(0)
        elif escolha == "p":
            mudar_pasta()
        elif escolha in mapa:
            urls = pedir_urls()
            if urls:
                baixar(mapa[escolha], urls)
        else:
            print(f"{RD}  Opção inválida.{R}")
            import time; time.sleep(1)

if __name__ == "__main__":
    main()
