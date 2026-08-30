import os
import sys
import subprocess
import shutil
import time
import zipfile
import urllib.request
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

# ── Dependências (yt-dlp / ffmpeg) baixadas para uma pasta local "bin" ─────────
# Não precisa de pip nem de admin: os executáveis oficiais são baixados aqui e o
# programa passa a usá-los automaticamente.
try:
    BASE_DIR = Path(__file__).resolve().parent
except NameError:
    BASE_DIR = Path.cwd()
BIN_DIR = BASE_DIR / "bin"

URL_YTDLP_WIN  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"
URL_YTDLP_NIX  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp"
URL_FFMPEG_WIN = "https://github.com/yt-dlp/FFmpeg-Builds/releases/latest/download/ffmpeg-master-latest-win64-gpl.zip"

YTDLP  = None   # caminho do yt-dlp em uso (resolvido em runtime)
FFMPEG = None   # caminho do ffmpeg  em uso (resolvido em runtime)

# ── Nome que aparece no cabeçalho ──────────────────────────────────────────────
# Troque à vontade pelo seu nome. Máximo de 8 caracteres para caber na caixa
# (se digitar mais, o excesso é cortado automaticamente e não estoura a borda).
AUTOR = "бренолас"          # ← edite aqui (máx. 8 caracteres)

def _assinatura():
    return (AUTOR or "").strip()[:8]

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
        "voltar":          "Voltar",
        "idioma":          "Idioma",
        "opcao":           "Opção",
        "urls_prompt":     "Cole as URLs (uma por linha, Enter em branco para iniciar):",
        "urls_voltar":     "v  para voltar",
        "nenhuma_url":     "Nenhuma URL informada.",
        "baixando":        "Baixando",
        "concluido":       "Concluído!",
        "erro_url":        "Erro. Verifique a URL.",
        "ytdlp_missing":   "yt-dlp não encontrado. Use a opção [i] no menu para baixar (não precisa de pip).",
        "enter_proximo":   "Enter para continuar para o próximo...",
        "enter_menu":      "Enter para voltar ao menu...",
        "finalizados":     "Downloads finalizados!",
        "sucessos":        "Sucessos",
        "erros":           "Erros",
        "urls_erro":       "URLs com erro:",
        "arquivos_em":     "Arquivos em",
        "nova_pasta":      "Nova pasta (Enter para cancelar):",
        "pasta_alterada":  "Pasta alterada para",
        "pasta_nao_found": "Pasta não encontrada.",
        "invalido":        "Opção inválida.",
        "escolha_idioma":  "Escolha o idioma / Choose language:",
        "prefixos":        "Prefixos: v=qualidade  c=codec  k=container  a=áudio  s=especial",
        "sec_v":           "  Vídeo — qualidade",
        "sec_c":           "  Vídeo — codec  (1080p)",
        "sec_k":           "  Vídeo — container",
        "sec_a":           "  Áudio",
        "sec_s":           "  Especial",
        "modo_titulo":     "Modo de download",
        "modo_solo":       "Solo   — baixa um por vez",
        "modo_multi":      "Multi  — baixa todos ao mesmo tempo",
        "pausa_titulo":    "Pausa entre downloads  (Solo)",
        "pausa_manual":    "Manual  — Enter para cada URL",
        "pausa_auto":      "Auto    — sem pausa, sequencial",
        "multi_lancando":  "Lançando downloads em paralelo",
        "multi_aguarde":   "Aguarde — cada ✔ aparece quando concluir...",
        "conf_formato":    "Formato",
        "conf_urls":       "URLs",
        "conf_enter":      "Solo · Manual  (padrão)",
        "conf_modo":       "Escolher modo",
        "conf_voltar":     "Voltar",
        "dicas":           "Dicas",
        "multi_fallback":  "Multi com 1 URL — usando Solo automático",
        "checando":        "Verificando compatibilidade...",
        "compat_ok":       "Compatível — formato disponível para este vídeo",
        "compat_no":       "Incompatível — formato pode não existir, tentando mesmo assim",
        "compat_titulo":   "Compatibilidade",
        "cust_titulo_res":    "Resolução do vídeo",
        "cust_sem_limite":    "Sem limite — melhor disponível",
        "cust_digitar":       "Personalizada — digitar altura (ex: 1280)",
        "cust_prompt_altura": "Altura em pixels (ex: 900):",
        "cust_invalido_num":  "Número inválido.",
        "cust_titulo_codec":  "Codec de vídeo",
        "cust_codec_any":     "Qualquer (melhor)",
        "cust_titulo_cont":   "Container / formato",
        "cust_titulo_fps":    "Taxa de quadros (FPS)",
        "cust_digitar_fps":   "Personalizado — digitar FPS (ex: 50)",
        "cust_prompt_fps":    "FPS (ex: 50):",
        "cust_reencode":      "Resolução exata → o vídeo será re-encodado (mais lento, requer ffmpeg)",
        "personalizado_menu": "Resolução personalizada  (res · codec · fps · formato)",
        "sites_menu":         "Sites suportados  (todos os 1800+)",
        "sites_carregando":   "Carregando lista de sites do yt-dlp...",
        "sites_titulo":       "Sites suportados",
        "sites_total":        "sites",
        "sites_pagina":       "Página",
        "sites_nav":          "[Enter] próxima  ·  [p] anterior  ·  [/texto] filtrar  ·  [v] voltar",
        "sites_nenhum":       "Nenhum site encontrado para esse filtro.",
        "sites_filtro":       "Filtro",
        "dep_menu":           "Instalar dependências (yt-dlp / ffmpeg)",
        "dep_titulo":         "Dependências  —  yt-dlp & ffmpeg",
        "dep_intro":          "Baixe os programas necessários direto por aqui (não precisa de pip):",
        "dep_instalado":      "instalado",
        "dep_nao_instalado":  "NÃO instalado",
        "dep_local":          "pasta local bin",
        "dep_no_path":        "no PATH do sistema",
        "dep_baixar_ffmpeg":  "Baixar ffmpeg   (converter/juntar vídeo e áudio)",
        "dep_baixar_ytdlp":   "Baixar yt-dlp   (motor dos downloads)",
        "dep_baixar_ambos":   "Baixar os dois",
        "dep_baixando":       "Baixando",
        "dep_extraindo":      "Extraindo ffmpeg...",
        "dep_concluido":      "Instalado com sucesso!",
        "dep_erro":           "Falha no download. Verifique sua conexão e tente de novo.",
        "dep_ja_ok":          "✔ Tudo pronto! yt-dlp e ffmpeg já estão instalados.",
        "dep_sem_win":        "Download automático só no Windows. No Linux/Mac use o gerenciador de pacotes (ex: sudo apt install ffmpeg / brew install ffmpeg).",
        "dep_nota":           "Os arquivos ficam na pasta 'bin' ao lado deste programa.",
        "dep_verificando":    "Verificando se funciona...",
        "dep_exe_falhou":     "Baixou, mas o executável não rodou. Tente baixar de novo.",
        "dep_antivirus":      "O yt-dlp.exe sumiu logo após baixar. Quase sempre é o Windows Defender/antivírus apagando por engano (falso positivo — o yt-dlp é seguro). Solução: abra 'Segurança do Windows' > 'Proteção contra vírus e ameaças' > 'Gerenciar configurações' > 'Exclusões', adicione a pasta 'bin', e baixe de novo.",
        "dep_remover_ffmpeg": "Remover / limpar ffmpeg",
        "dep_remover_ytdlp":  "Remover / limpar yt-dlp",
        "dep_removido":       "Arquivos removidos.",
        "dep_nada_remover":   "Nada para remover — já está limpo.",
        "dep_vai_remover":    "Serão apagados:",
        "dep_confirmar_remover": "Confirmar remoção? [s = sim / outra tecla = não]:",
        "dep_cancelado":      "Cancelado, nada foi removido.",
    },
    "en": {
        "pasta":           "Download folder",
        "recomendados":    "★ Recommended",
        "rec_sub":         "(most used)",
        "ver_todos":       "See all formats",
        "mudar_pasta":     "Change download folder",
        "sair":            "Quit",
        "voltar_rec":      "Back to Recommended",
        "voltar":          "Back",
        "idioma":          "Language",
        "opcao":           "Option",
        "urls_prompt":     "Paste URLs (one per line, blank Enter to start):",
        "urls_voltar":     "v  to go back",
        "nenhuma_url":     "No URL provided.",
        "baixando":        "Downloading",
        "concluido":       "Done!",
        "erro_url":        "Error. Check the URL.",
        "ytdlp_missing":   "yt-dlp not found. Use option [i] in the menu to download it (no pip needed).",
        "enter_proximo":   "Enter to continue to next...",
        "enter_menu":      "Enter to go back to menu...",
        "finalizados":     "Downloads finished!",
        "sucessos":        "Successes",
        "erros":           "Errors",
        "urls_erro":       "URLs with error:",
        "arquivos_em":     "Files saved to",
        "nova_pasta":      "New folder (Enter to cancel):",
        "pasta_alterada":  "Folder changed to",
        "pasta_nao_found": "Folder not found.",
        "invalido":        "Invalid option.",
        "escolha_idioma":  "Escolha o idioma / Choose language:",
        "prefixos":        "Prefixes: v=quality  c=codec  k=container  a=audio  s=special",
        "sec_v":           "  Video — quality",
        "sec_c":           "  Video — codec  (1080p)",
        "sec_k":           "  Video — container",
        "sec_a":           "  Audio",
        "sec_s":           "  Special",
        "modo_titulo":     "Download mode",
        "modo_solo":       "Solo   — one at a time",
        "modo_multi":      "Multi  — all at once, in parallel",
        "pausa_titulo":    "Pause between downloads  (Solo)",
        "pausa_manual":    "Manual  — press Enter for each URL",
        "pausa_auto":      "Auto    — no pause, sequential",
        "multi_lancando":  "Launching parallel downloads",
        "multi_aguarde":   "Please wait — each ✔ appears when done...",
        "conf_formato":    "Format",
        "conf_urls":       "URLs",
        "conf_enter":      "Solo · Manual  (default)",
        "conf_modo":       "Choose mode",
        "conf_voltar":     "Back",
        "dicas":           "Tips",
        "multi_fallback":  "Multi with 1 URL — switching to Auto solo",
        "checando":        "Checking compatibility...",
        "compat_ok":       "Compatible — format available for this video",
        "compat_no":       "Incompatible — format may not exist, trying anyway",
        "compat_titulo":   "Compatibility",
        "cust_titulo_res":    "Video resolution",
        "cust_sem_limite":    "No limit — best available",
        "cust_digitar":       "Custom — type height (e.g. 1280)",
        "cust_prompt_altura": "Height in pixels (e.g. 900):",
        "cust_invalido_num":  "Invalid number.",
        "cust_titulo_codec":  "Video codec",
        "cust_codec_any":     "Any (best)",
        "cust_titulo_cont":   "Container / format",
        "cust_titulo_fps":    "Frame rate (FPS)",
        "cust_digitar_fps":   "Custom — type FPS (e.g. 50)",
        "cust_prompt_fps":    "FPS (e.g. 50):",
        "cust_reencode":      "Exact resolution → video will be re-encoded (slower, needs ffmpeg)",
        "personalizado_menu": "Custom resolution  (res · codec · fps · format)",
        "sites_menu":         "Supported sites  (all 1800+)",
        "sites_carregando":   "Loading site list from yt-dlp...",
        "sites_titulo":       "Supported sites",
        "sites_total":        "sites",
        "sites_pagina":       "Page",
        "sites_nav":          "[Enter] next  ·  [p] prev  ·  [/text] filter  ·  [v] back",
        "sites_nenhum":       "No site found for that filter.",
        "sites_filtro":       "Filter",
        "dep_menu":           "Install dependencies (yt-dlp / ffmpeg)",
        "dep_titulo":         "Dependencies  —  yt-dlp & ffmpeg",
        "dep_intro":          "Download the required programs right here (no pip needed):",
        "dep_instalado":      "installed",
        "dep_nao_instalado":  "NOT installed",
        "dep_local":          "local bin folder",
        "dep_no_path":        "on system PATH",
        "dep_baixar_ffmpeg":  "Download ffmpeg   (convert/merge video and audio)",
        "dep_baixar_ytdlp":   "Download yt-dlp   (the download engine)",
        "dep_baixar_ambos":   "Download both",
        "dep_baixando":       "Downloading",
        "dep_extraindo":      "Extracting ffmpeg...",
        "dep_concluido":      "Installed successfully!",
        "dep_erro":           "Download failed. Check your connection and try again.",
        "dep_ja_ok":          "✔ All set! yt-dlp and ffmpeg are already installed.",
        "dep_sem_win":        "Automatic download is Windows-only. On Linux/Mac use your package manager (e.g. sudo apt install ffmpeg / brew install ffmpeg).",
        "dep_nota":           "Files are stored in the 'bin' folder next to this program.",
        "dep_verificando":    "Checking that it works...",
        "dep_exe_falhou":     "Downloaded, but the executable didn't run. Try downloading again.",
        "dep_antivirus":      "yt-dlp.exe vanished right after download. This is almost always Windows Defender/antivirus deleting it by mistake (false positive — yt-dlp is safe). Fix: open 'Windows Security' > 'Virus & threat protection' > 'Manage settings' > 'Exclusions', add the 'bin' folder, then download again.",
        "dep_remover_ffmpeg": "Remove / clean ffmpeg",
        "dep_remover_ytdlp":  "Remove / clean yt-dlp",
        "dep_removido":       "Files removed.",
        "dep_nada_remover":   "Nothing to remove — already clean.",
        "dep_vai_remover":    "Will be deleted:",
        "dep_confirmar_remover": "Confirm removal? [y = yes / any other key = no]:",
        "dep_cancelado":      "Canceled, nothing was removed.",
    },
}

# ── Conteúdo das dicas ─────────────────────────────────────────────────────────
DICAS = {
    "pt": [
        ("Navegação", [
            "[t]   Ver todos os 34 formatos disponíveis",
            "[l]   Trocar idioma  PT ↔ EN",
            "[p]   Mudar a pasta de destino dos downloads",
            "[v]   Voltar em qualquer tela",
        ]),
        ("Downloads", [
            "Enter direto  →  Solo Manual (padrão, mais rápido de iniciar)",
            "[m]           →  Escolher modo Solo ou Multi antes de baixar",
            "Multi         →  Baixa todos os links ao mesmo tempo em paralelo",
            "Digitar 'v'   →  Cancela a entrada de URLs e volta ao menu",
        ]),
        ("Sites suportados", [
            "YouTube, TikTok, Instagram, Twitter/X, Twitch, Facebook,",
            "SoundCloud, Vimeo, Reddit, Dailymotion e +1.800 sites.",
            "Se toca no browser, o yt-dlp provavelmente baixa.",
            "Netflix, Spotify e serviços com DRM não funcionam.",
        ]),
        ("Formatos especiais", [
            "[s3]  Baixa playlist inteira no melhor formato de vídeo",
            "[s4]  Baixa playlist inteira em MP3",
            "[ab]  MP3 com capa do álbum (album art) embutida",
            "[ac]  Áudio original sem conversão (opus/m4a, menor tamanho)",
        ]),
        ("Dependências necessárias", [
            "[i]  Baixar yt-dlp e ffmpeg automático aqui  ← SEM precisar de pip!",
            "yt-dlp   → motor obrigatório para qualquer download",
            "ffmpeg   → necessário para converter/juntar formatos",
            "Alternativa manual: pip install -U yt-dlp / winget install ffmpeg",
        ]),
    ],
    "en": [
        ("Navigation", [
            "[t]   See all 34 available formats",
            "[l]   Switch language  PT ↔ EN",
            "[p]   Change the download destination folder",
            "[v]   Go back from any screen",
        ]),
        ("Downloads", [
            "Press Enter  →  Solo Manual (default, fastest to start)",
            "[m]          →  Choose Solo or Multi mode before downloading",
            "Multi        →  Downloads all links simultaneously in parallel",
            "Type 'v'     →  Cancel URL entry and go back to menu",
        ]),
        ("Supported sites", [
            "YouTube, TikTok, Instagram, Twitter/X, Twitch, Facebook,",
            "SoundCloud, Vimeo, Reddit, Dailymotion and 1,800+ more sites.",
            "If it plays in the browser, yt-dlp can probably download it.",
            "Netflix, Spotify and DRM-protected services do NOT work.",
        ]),
        ("Special formats", [
            "[s3]  Downloads entire playlist in best video format",
            "[s4]  Downloads entire playlist as MP3",
            "[ab]  MP3 with embedded album art thumbnail",
            "[ac]  Original audio without conversion (opus/m4a, smaller size)",
        ]),
        ("Requirements", [
            "[i]  Download yt-dlp and ffmpeg here automatically  ← NO pip needed!",
            "yt-dlp   → required engine for any download",
            "ffmpeg   → required to convert/merge formats",
            "Manual alternative: pip install -U yt-dlp / winget install ffmpeg",
        ]),
    ],
}

def t(key):
    return UI[LINGUA][key]


# ── Dependências: yt-dlp e ffmpeg (download automático, sem pip) ────────────────

def _bin_path(nome):
    """Caminho de um executável dentro da pasta bin local."""
    exe = nome + (".exe" if os.name == "nt" else "")
    return BIN_DIR / exe

def achar_ytdlp():
    """Caminho do yt-dlp: prioriza o bin local, depois o PATH do sistema."""
    local = _bin_path("yt-dlp")
    if local.exists():
        return str(local)
    return shutil.which("yt-dlp")

def achar_ffmpeg():
    """Caminho do ffmpeg: prioriza o bin local, depois o PATH do sistema."""
    local = _bin_path("ffmpeg")
    if local.exists():
        return str(local)
    return shutil.which("ffmpeg")

def resolver_binarios():
    """Atualiza YTDLP e FFMPEG com o que estiver disponível agora.
    (As funções abaixo resolvem AO VIVO, então isto é só para manter os
    globais sincronizados — nunca fica desatualizado.)"""
    global YTDLP, FFMPEG
    YTDLP  = achar_ytdlp()
    FFMPEG = achar_ffmpeg()

def _ytdlp_cmd():
    """Comando do yt-dlp (bin local ou PATH), resolvido na hora do uso."""
    return achar_ytdlp() or "yt-dlp"

def _ffmpeg_loc():
    """Flag --ffmpeg-location apontando para a pasta do ffmpeg, se houver."""
    ff = achar_ffmpeg()
    return ["--ffmpeg-location", str(Path(ff).parent)] if ff else []

def _verifica_exe(caminho, args):
    """Roda 'caminho args' e diz se o executável realmente funciona.
    Pega arquivo corrompido, download parcial ou antivírus que apagou."""
    try:
        r = subprocess.run([str(caminho), *args],
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                           timeout=25)
        return r.returncode == 0
    except Exception:
        return False

def _barra(atual, total):
    larg = 32
    if total:
        frac  = atual / total
        cheio = int(larg * frac)
        barra = "█" * cheio + "░" * (larg - cheio)
        print(f"\r  {GR}{barra}{R} {frac * 100:5.1f}%  "
              f"{atual / 1048576:6.1f}/{total / 1048576:.1f} MB", end="", flush=True)
    else:
        print(f"\r  {GR}{'█' * larg}{R}  {atual / 1048576:6.1f} MB", end="", flush=True)

def _download_com_progresso(url, destino):
    """Baixa 'url' para 'destino' (Path) mostrando barra de progresso.
    Retorna True em sucesso, False em erro."""
    tmp = None
    try:
        destino.parent.mkdir(parents=True, exist_ok=True)
        tmp = destino.with_name(destino.name + ".part")
        req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(req) as resp:
            total   = int(resp.headers.get("Content-Length", 0))
            baixado = 0
            with open(tmp, "wb") as f:
                while True:
                    chunk = resp.read(65536)
                    if not chunk:
                        break
                    f.write(chunk)
                    baixado += len(chunk)
                    _barra(baixado, total)
        tmp.replace(destino)
        print()
        return True
    except Exception as e:
        if tmp:
            try:
                tmp.unlink()
            except Exception:
                pass
        print(f"\n  {RD}{e}{R}")
        return False

def baixar_ytdlp():
    """Baixa o executável do yt-dlp para a pasta bin local."""
    limpar()
    header()
    print(f"{CY}{BD}  {t('dep_baixar_ytdlp')}{R}\n")
    url     = URL_YTDLP_WIN if os.name == "nt" else URL_YTDLP_NIX
    destino = _bin_path("yt-dlp")
    print(f"  {DM}{url}{R}\n")
    ok = _download_com_progresso(url, destino)
    if not ok:
        print(f"\n  {RD}{BD}✘ {t('dep_erro')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    if os.name != "nt":
        try:
            os.chmod(destino, 0o755)
        except Exception:
            pass
    # Confere se o arquivo continua lá e realmente executa (antivírus/corrompido)
    print(f"  {DM}{t('dep_verificando')}{R}", flush=True)
    if not destino.exists():
        print(f"\n  {RD}{BD}✘ {t('dep_antivirus')}{R}")
    elif not _verifica_exe(destino, ["--version"]):
        print(f"\n  {RD}{BD}✘ {t('dep_exe_falhou')}{R}")
    else:
        resolver_binarios()
        print(f"\n  {GR}{BD}✔ yt-dlp — {t('dep_concluido')}{R}")
        print(f"  {DM}{destino}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

def baixar_ffmpeg():
    """Baixa e extrai ffmpeg.exe / ffprobe.exe para a pasta bin local (Windows)."""
    limpar()
    header()
    print(f"{CY}{BD}  {t('dep_baixar_ffmpeg')}{R}\n")
    if os.name != "nt":
        print(f"  {YL}{t('dep_sem_win')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    print(f"  {DM}{URL_FFMPEG_WIN}{R}\n")
    BIN_DIR.mkdir(parents=True, exist_ok=True)
    zip_tmp = BIN_DIR / "ffmpeg_download.zip"
    if not _download_com_progresso(URL_FFMPEG_WIN, zip_tmp):
        print(f"\n  {RD}{BD}✘ {t('dep_erro')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    print(f"\n  {YL}{t('dep_extraindo')}{R}", flush=True)
    try:
        alvos = ("ffmpeg.exe", "ffprobe.exe")
        with zipfile.ZipFile(zip_tmp) as z:
            for membro in z.namelist():
                base = os.path.basename(membro)
                if base in alvos:
                    with z.open(membro) as src, open(BIN_DIR / base, "wb") as dst:
                        shutil.copyfileobj(src, dst)
        zip_tmp.unlink()
        alvo = _bin_path("ffmpeg")
        print(f"  {DM}{t('dep_verificando')}{R}", flush=True)
        if alvo.exists() and _verifica_exe(alvo, ["-version"]):
            resolver_binarios()
            print(f"\n  {GR}{BD}✔ ffmpeg — {t('dep_concluido')}{R}")
            print(f"  {DM}{alvo}{R}")
        else:
            print(f"\n  {RD}{BD}✘ {t('dep_exe_falhou')}{R}")
    except Exception as e:
        try:
            zip_tmp.unlink()
        except Exception:
            pass
        print(f"\n  {RD}{e}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

def _alvos_ytdlp():
    """Todos os arquivos do yt-dlp na pasta bin (incl. sobras de download)."""
    nomes = ["yt-dlp.exe", "yt-dlp", "yt-dlp.exe.part", "yt-dlp.part"]
    return [BIN_DIR / n for n in nomes]

def _alvos_ffmpeg():
    """Todos os arquivos do ffmpeg na pasta bin (incl. zip/sobras de extração)."""
    nomes = ["ffmpeg.exe", "ffprobe.exe", "ffplay.exe", "ffmpeg", "ffprobe", "ffplay",
             "ffmpeg_download.zip", "ffmpeg_download.zip.part"]
    alvos = [BIN_DIR / n for n in nomes]
    if BIN_DIR.exists():
        for p in BIN_DIR.glob("ffmpeg-*"):   # pastas extraídas por versões antigas
            if p.is_dir():
                alvos.append(p)
    return alvos

def _remover_arquivos(caminhos):
    """Remove os arquivos/pastas que existirem. Retorna a lista do que foi removido."""
    removidos = []
    for c in caminhos:
        try:
            if c.is_dir():
                shutil.rmtree(c, ignore_errors=True)
                removidos.append(c)
            elif c.exists():
                c.unlink()
                removidos.append(c)
        except Exception as e:
            print(f"  {RD}{c.name}: {e}{R}")
    return removidos

def _desinstalar(titulo, alvos):
    """Tela genérica de remoção: mostra o que existe, confirma e apaga."""
    limpar()
    header()
    print(f"{CY}{BD}  {titulo}{R}\n")
    existentes = [c for c in alvos if c.exists()]
    if not existentes:
        print(f"  {GR}{t('dep_nada_remover')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    print(f"  {YL}{t('dep_vai_remover')}{R}")
    for c in existentes:
        tam = ""
        try:
            if c.is_file():
                tam = f"  {DM}({c.stat().st_size / 1048576:.1f} MB){R}"
        except Exception:
            pass
        print(f"    {WT}{c.name}{R}{tam}")
    print(f"\n  {CY}{t('dep_confirmar_remover')}{R} ", end="")
    resp = input().strip().lower()
    if resp not in ("s", "y", "sim", "yes"):
        print(f"\n  {YL}{t('dep_cancelado')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    removidos = _remover_arquivos(existentes)
    print(f"\n  {GR}{BD}✔ {t('dep_removido')}  ({len(removidos)}){R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

def desinstalar_ytdlp():
    _desinstalar(t("dep_remover_ytdlp"), _alvos_ytdlp())

def desinstalar_ffmpeg():
    _desinstalar(t("dep_remover_ffmpeg"), _alvos_ffmpeg())

def _linha_status(nome, caminho):
    """Uma linha de status: nome + ✔ instalado / ✘ não instalado."""
    if caminho:
        local  = str(BIN_DIR).lower() in str(caminho).lower()
        origem = t("dep_local") if local else t("dep_no_path")
        print(f"  {WT}{nome:<8}{R}: {GR}{BD}✔ {t('dep_instalado')}{R}  {DM}({origem}){R}")
        print(f"            {DM}{caminho}{R}")
    else:
        print(f"  {WT}{nome:<8}{R}: {RD}{BD}✘ {t('dep_nao_instalado')}{R}")

def _status_deps_curto():
    """Marcador compacto (yt-dlp ✔ · ffmpeg ✘) para os menus principais."""
    y  = f"{GR}yt-dlp ✔{R}" if achar_ytdlp()  else f"{RD}yt-dlp ✘{R}"
    ff = f"{GR}ffmpeg ✔{R}" if achar_ffmpeg() else f"{RD}ffmpeg ✘{R}"
    return f"{DM}({R}{y} {DM}·{R} {ff}{DM}){R}"

def menu_dependencias():
    """Seção para verificar e baixar yt-dlp e ffmpeg sem precisar de pip."""
    while True:
        yt, ff = achar_ytdlp(), achar_ffmpeg()
        resolver_binarios()
        limpar()
        header()
        print(f"{YL}{BD}  {t('dep_titulo')}{R}\n")
        print(f"  {DM}{t('dep_intro')}{R}\n")
        _linha_status("yt-dlp", yt)
        _linha_status("ffmpeg", ff)
        print()
        if yt and ff:
            print(f"  {GR}{BD}{t('dep_ja_ok')}{R}\n")
        print(f"  {GR}{BD}[1]{R}  {WT}{t('dep_baixar_ffmpeg')}{R}")
        print(f"  {GR}{BD}[2]{R}  {WT}{t('dep_baixar_ytdlp')}{R}")
        print(f"  {GR}{BD}[3]{R}  {WT}{t('dep_baixar_ambos')}{R}")
        print(f"\n  {RD}{BD}[4]{R}  {WT}{t('dep_remover_ffmpeg')}{R}")
        print(f"  {RD}{BD}[5]{R}  {WT}{t('dep_remover_ytdlp')}{R}")
        print(f"\n  {DM}{t('dep_nota')}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="")
        escolha = input().strip().lower()
        if escolha == "1":
            baixar_ffmpeg()
        elif escolha == "2":
            baixar_ytdlp()
        elif escolha == "3":
            baixar_ytdlp()
            baixar_ffmpeg()
        elif escolha == "4":
            desinstalar_ffmpeg()
        elif escolha == "5":
            desinstalar_ytdlp()
        elif escolha in ("v", ""):
            return

# ── Opções de download ─────────────────────────────────────────────────────────
OPCOES = [
    # Vídeo — qualidade
    {"id":"v1","label":"Melhor qualidade (automático)",            "label_en":"Best quality (automatic)",
     "fmt":"bestvideo+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v2","label":"8K (4320p)",                               "label_en":"8K (4320p)",
     "fmt":"bestvideo[height<=4320]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"v3","label":"4K (2160p)",                               "label_en":"4K (2160p)",
     "fmt":"bestvideo[height<=2160]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
    {"id":"vq","label":"2K (1440p)",                               "label_en":"2K (1440p)",
     "fmt":"bestvideo[height<=1440]+bestaudio","ext":"mp4","audio":False,"aq":None,"extra":[],"raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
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
     "fmt":"worst*[ext=mp4]/worst*","ext":"mp4","audio":False,"aq":None,"extra":[],
     "raw":False,"thumb":False,"subs":False,"chapters":False,"playlist":False},
]

# ── Fallback universal ────────────────────────────────────────────────────────
# Sites como TikTok, Instagram, Twitter/X e Reddit só têm UM formato combinado
# (vídeo+áudio juntos). Um seletor "bestvideo+bestaudio" sem alternativa falha
# nesses sites. Adiciona "/best" no fim para cair no melhor formato combinado.
def _com_fallback(fmt):
    if not fmt or fmt.startswith("worst") or "/best" in fmt:
        return fmt
    return fmt + "/best"

for _op in OPCOES:
    if not (_op["audio"] or _op["raw"] or _op["thumb"] or _op["subs"]) and _op.get("fmt"):
        _op["fmt"] = _com_fallback(_op["fmt"])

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
    ("sec_v", ["v1","v2","v3","vq","v4","v5","v6","v7","v8","v9"]),
    ("sec_c", ["c1","c2","c3","c4"]),
    ("sec_k", ["k1","k2","k3"]),
    ("sec_a", ["a1","a2","a3","a4","a5","a6","a7","a8","a9","a0","ab","ac"]),
    ("sec_s", ["s1","s2","s3","s4","s5"]),
]


def lbl(op):
    return op["label_en"] if LINGUA == "en" else op["label"]

def limpar():
    os.system("cls" if os.name == "nt" else "clear")

def _getch():
    """Lê uma única tecla sem precisar de Enter (Windows/Unix).
    Retorna '\\r' para Enter; setas viram '\\r' (próxima) ou 'p' (anterior)."""
    try:
        import msvcrt
        ch = msvcrt.getwch()
        if ch in ("\x00", "\xe0"):          # tecla especial (setas) → 2º código
            seg = msvcrt.getwch()
            return {"M": "\r", "P": "\r", "K": "p", "H": "p"}.get(seg, "")
        if ch == "\x03":                    # Ctrl+C
            raise KeyboardInterrupt
        return ch
    except ImportError:
        import termios, tty
        fd = sys.stdin.fileno()
        old = termios.tcgetattr(fd)
        try:
            tty.setraw(fd)
            ch = sys.stdin.read(1)
        finally:
            termios.tcsetattr(fd, termios.TCSADRAIN, old)
        if ch == "\x03":
            raise KeyboardInterrupt
        return ch

def header():
    lang  = "EN" if LINGUA == "en" else "PT"
    nome  = _assinatura()
    pad   = " " * (42 - 2 - len(f"[{lang}]") - len(nome) - 2)
    print(f"\n{RD}{BD}╔══════════════════════════════════════════╗")
    print(f"║        YT-DL  —  YouTube Downloader      ║")
    print(f"║  {DM}[{lang}]{R}{RD}{BD}{pad}{YL}{nome}{RD}  ║")
    print(f"╚══════════════════════════════════════════╝{R}")
    print(f"\n{YL}  {t('pasta')}: {WT}{DOWNLOADS}{R}\n")


# ── Menus principais ───────────────────────────────────────────────────────────

def menu_recomendados(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  {t('recomendados')}{R}  {DM}{t('rec_sub')}{R}\n")
    for tecla, oid in RECOMENDADOS:
        print(f"  {YL}{BD}[{tecla}]{R}  {WT}{lbl(mapa[oid])}{R}")
    print(f"\n  {YL}{BD}[t]{R}  {WT}{t('ver_todos')}{R}")
    print(f"  {YL}{BD}[x]{R}  {WT}{t('personalizado_menu')}{R}")
    print(f"  {YL}{BD}[w]{R}  {WT}{t('sites_menu')}{R}")
    print(f"  {YL}{BD}[i]{R}  {WT}{t('dep_menu')}{R}  {_status_deps_curto()}")
    print(f"  {YL}{BD}[d]{R}  {WT}{t('dicas')}{R}")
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
    print(f"  {YL}{BD}[ x]{R}  {WT}{t('personalizado_menu')}{R}")
    print(f"  {YL}{BD}[ w]{R}  {WT}{t('sites_menu')}{R}")
    print(f"  {YL}{BD}[ i]{R}  {WT}{t('dep_menu')}{R}  {_status_deps_curto()}")
    print(f"  {YL}{BD}[ d]{R}  {WT}{t('dicas')}{R}")
    print(f"  {YL}{BD}[ l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}{t('sair')}{R}\n")


def menu_dicas():
    while True:
        limpar()
        header()
        titulo = "  💡 Dicas de uso" if LINGUA == "pt" else "  💡 Tips & Help"
        print(f"{YL}{BD}{titulo}{R}\n")
        for secao, linhas in DICAS[LINGUA]:
            print(f"{MG}{BD}  {secao}{R}")
            print(f"  {DM}{'─' * 42}{R}")
            for linha in linhas:
                print(f"  {WT}{linha}{R}")
            print()
        print(f"  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="")
        if input().strip().lower() in ("v", ""):
            return


def menu_idioma():
    global LINGUA
    limpar()
    header()
    print(f"\n  {CY}{BD}{t('escolha_idioma')}{R}\n")
    print(f"  {YL}{BD}[1]{R}  {WT}Português (PT-BR){R}")
    print(f"  {YL}{BD}[2]{R}  {WT}English{R}")
    print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
    print(f"  {CY}{t('opcao')}:{R} ", end="")
    escolha = input().strip()
    if escolha == "1":
        LINGUA = "pt"
    elif escolha == "2":
        LINGUA = "en"
    # v ou qualquer outra coisa → só volta


def menu_sites():
    """Lista todos os sites suportados pelo yt-dlp, com paginação e filtro."""
    limpar()
    header()
    print(f"{DM}  {t('sites_carregando')}{R}")
    try:
        r = subprocess.run([_ytdlp_cmd(), "--list-extractors"],
                           capture_output=True, text=True,
                           encoding="utf-8", errors="replace")
    except OSError:
        limpar(); header()
        print(f"{RD}{BD}  ✘ {t('ytdlp_missing')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return

    sites = [s.strip() for s in r.stdout.splitlines() if s.strip()]
    if not sites:
        limpar(); header()
        print(f"{RD}{BD}  ✘ {t('ytdlp_missing')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return

    POR_PAG, COLS = 30, 3          # 3 colunas x 10 linhas
    filtro, pag = "", 0
    while True:
        base = [s for s in sites if filtro.lower() in s.lower()] if filtro else sites
        total   = len(base)
        paginas = max(1, (total + POR_PAG - 1) // POR_PAG)
        pag     = max(0, min(pag, paginas - 1))

        limpar()
        header()
        cab = f"{MG}{BD}  {t('sites_titulo')}{R}  {DM}({total} {t('sites_total')})"
        if filtro:
            cab += f"  ·  {t('sites_filtro')}: {WT}{filtro}{R}"
        print(cab + R + "\n")

        bloco = base[pag * POR_PAG:(pag + 1) * POR_PAG]
        if not bloco:
            print(f"  {RD}{t('sites_nenhum')}{R}\n")
        else:
            linhas = (len(bloco) + COLS - 1) // COLS
            for i in range(linhas):
                cels = []
                for col in range(COLS):
                    idx = i + col * linhas
                    if idx < len(bloco):
                        cels.append(f"{WT}{bloco[idx][:22]:<22}{R}")
                print("  " + "".join(cels))
            print()

        print(f"  {DM}{t('sites_pagina')} {pag + 1}/{paginas}{R}")
        print(f"  {YL}{t('sites_nav')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        ch = _getch()                       # 1 tecla, sem Enter
        if ch in ("v", "V"):
            print()
            return
        elif ch in ("\r", "\n", " "):       # Enter / Espaço / seta → próxima
            pag = (pag + 1) % paginas
        elif ch in ("p", "P"):              # 'p' / seta ← → anterior
            pag = (pag - 1) % paginas
        elif ch == "/":                     # filtro: aí sim digita o texto + Enter
            print("/", end="", flush=True)
            filtro, pag = input().strip(), 0
        # qualquer outra tecla → ignora


def seletor_modo():
    """Seletor Solo/Multi + Manual/Auto.
    Retorna {"tipo": "solo"|"multi", "pausa": "manual"|"auto"}
    ou None se o usuário pressionar [v] para voltar."""

    # ── Tela 1: Solo ou Multi ──────────────────────────────────────────────
    while True:
        limpar()
        header()
        print(f"\n  {CY}{BD}{t('modo_titulo')}{R}\n")
        print(f"  {YL}{BD}[1]{R}  {WT}{t('modo_solo')}{R}")
        print(f"  {YL}{BD}[2]{R}  {WT}{t('modo_multi')}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="")
        raw = input().strip().lower()

        if raw == "v":
            return None          # volta para confirmacao
        if raw in ("1", "2"):
            tipo = "multi" if raw == "2" else "solo"
            break
        # input inválido → repete

    # ── Tela 2: Manual ou Auto (só para Solo) ─────────────────────────────
    pausa = "manual"
    if tipo == "solo":
        while True:
            limpar()
            header()
            print(f"\n  {CY}{BD}{t('pausa_titulo')}{R}\n")
            print(f"  {YL}{BD}[1]{R}  {WT}{t('pausa_manual')}{R}")
            print(f"  {YL}{BD}[2]{R}  {WT}{t('pausa_auto')}{R}")
            print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
            print(f"  {CY}{t('opcao')}:{R} ", end="")
            raw2 = input().strip().lower()

            if raw2 == "v":
                return None      # volta para confirmacao
            if raw2 in ("1", "2"):
                pausa = "auto" if raw2 == "2" else "manual"
                break
            # input inválido → repete

    return {"tipo": tipo, "pausa": pausa}


def _menu_escolha(titulo, itens, extra=None):
    """Mostra um menu simples [tecla] texto e devolve o valor escolhido.
    'itens' = lista de (tecla, texto, valor). 'extra' = linhas avulsas iguais.
    Retorna o valor, a string 'voltar' se [v], ou None se inválido (repete)."""
    while True:
        limpar()
        header()
        print(f"\n  {CY}{BD}{titulo}{R}\n")
        for tecla, txt, _ in itens:
            print(f"  {YL}{BD}[{tecla}]{R}  {WT}{txt}{R}")
        for tecla, txt in (extra or []):
            print(f"  {YL}{BD}[{tecla}]{R}  {WT}{txt}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="")
        raw = input().strip().lower()
        if raw == "v":
            return "voltar"
        achados = [it for it in itens if it[0] == raw]
        if achados:
            return achados[0]
        if extra and raw in [e[0] for e in extra]:
            return ("__extra__", raw)
        # inválido → repete


def construir_personalizado():
    """Builder interativo: resolução → codec → container.
    Monta o seletor do yt-dlp na hora. Retorna um dict de opção pronto,
    ou None se o usuário voltar em qualquer etapa."""

    RES = [
        ("1", "8K  (4320p)", 4320), ("2", "4K  (2160p)", 2160),
        ("3", "2K  (1440p)", 1440), ("4", "1080p", 1080),
        ("5", "720p", 720),         ("6", "480p", 480),
        ("7", "360p", 360),         ("8", "240p", 240),
        ("9", "144p", 144),
    ]
    extra = [("0", t("cust_sem_limite")), ("c", t("cust_digitar"))]

    scale = False   # True = resolução exata digitada → re-encode com ffmpeg
    # ── Tela 1: Resolução ──────────────────────────────────────────────
    while True:
        r = _menu_escolha(t("cust_titulo_res"), RES, extra)
        if r == "voltar":
            return None
        if isinstance(r, tuple) and r[0] == "__extra__":
            if r[1] == "0":
                altura, res_txt = None, "best"
            else:  # 'c' → digitar (resolução exata → re-encode)
                print(f"\n  {CY}{t('cust_prompt_altura')}{R} ", end="")
                val = input().strip()
                if not (val.isdigit() and int(val) > 0):
                    print(f"\n  {RD}{t('cust_invalido_num')}{R}")
                    time.sleep(1)
                    continue
                alt = int(val)
                alt -= alt % 2          # força altura par (libx264/x265 exigem)
                if alt < 2:
                    print(f"\n  {RD}{t('cust_invalido_num')}{R}")
                    time.sleep(1)
                    continue
                altura, res_txt, scale = alt, f"{alt}p", True
        else:
            altura, res_txt = r[2], r[1].split()[0]
        break

    # ── Tela 2: Codec ──────────────────────────────────────────────────
    COD = [
        ("1", "AV1", "av01"), ("2", "VP9", "vp9"),
        ("3", "H.264 / AVC", "avc"), ("4", "HEVC / H.265", "hev"),
        ("5", t("cust_codec_any"), None),
    ]
    c = _menu_escolha(t("cust_titulo_codec"), COD)
    if c == "voltar":
        return None
    codec, cod_txt = c[2], c[1]

    # ── Tela 3: FPS ────────────────────────────────────────────────────
    FPS = [("1", "60 fps", 60), ("2", "30 fps", 30),
           ("3", "24 fps", 24), ("4", t("cust_codec_any"), None)]
    extra_fps = [("c", t("cust_digitar_fps"))]
    while True:
        fsel = _menu_escolha(t("cust_titulo_fps"), FPS, extra_fps)
        if fsel == "voltar":
            return None
        if isinstance(fsel, tuple) and fsel[0] == "__extra__":   # 'c' → digitar
            print(f"\n  {CY}{t('cust_prompt_fps')}{R} ", end="")
            valf = input().strip()
            if not (valf.isdigit() and int(valf) > 0):
                print(f"\n  {RD}{t('cust_invalido_num')}{R}")
                time.sleep(1)
                continue
            fps_val = int(valf)
        else:
            fps_val = fsel[2]
        break
    fps_txt = f"{fps_val}fps" if fps_val else ""

    # ── Tela 4: Container ──────────────────────────────────────────────
    CONT = [("1", "MP4", "mp4"), ("2", "MKV", "mkv"),
            ("3", "WebM", "webm"), ("4", "MOV", "mov")]
    k = _menu_escolha(t("cust_titulo_cont"), CONT)
    if k == "voltar":
        return None
    container = k[2]

    # ── Monta o seletor de formato ─────────────────────────────────────
    if scale:
        # Resolução exata → baixa a melhor fonte e re-encoda na altura pedida.
        # Só encoders que existem em qualquer build de ffmpeg (evita falha + lixo).
        if container == "webm":
            enc, enc_nome = "libvpx-vp9", "VP9"
        elif codec == "hev":
            enc, enc_nome = "libx265", "HEVC"
        else:
            enc, enc_nome = "libx264", "H.264"
        fmt    = f"bestvideo[height>={altura}]+bestaudio/bestvideo+bestaudio/best"
        partes = [p for p in (res_txt, enc_nome, fps_txt, container.upper()) if p]
        label  = " · ".join(partes) + "  ⚙ re-encode"
        print(f"\n  {YL}⚙ {t('cust_reencode')}{R}")
        time.sleep(2)
        return {
            "id": "cx", "label": label, "label_en": label,
            "fmt": fmt, "ext": container, "audio": False, "aq": None, "extra": [],
            "raw": False, "thumb": False, "subs": False, "chapters": False, "playlist": False,
            "scale": altura, "vcodec_enc": enc, "fps": fps_val,
        }

    h    = f"[height<={altura}]" if altura else ""
    vc   = f"[vcodec~={codec}]" if codec else ""
    fp   = ""
    if fps_val:
        fp = "[fps>=50]" if fps_val >= 50 else f"[fps<={fps_val}]"
    fmt    = f"bestvideo{h}{vc}{fp}+bestaudio/bestvideo{h}+bestaudio/best"
    partes = [p for p in (res_txt, cod_txt, fps_txt, container.upper()) if p]
    label  = " · ".join(partes)
    return {
        "id": "cx", "label": label, "label_en": label,
        "fmt": fmt, "ext": container, "audio": False, "aq": None, "extra": [],
        "raw": False, "thumb": False, "subs": False, "chapters": False, "playlist": False,
    }


# ── Helpers ────────────────────────────────────────────────────────────────────

def pedir_urls(op):
    """Pede URLs ao usuário.
    Retorna lista de URLs, ou None se o usuário digitar 'v' para voltar."""
    limpar()
    header()
    print(f"{CY}{BD}  {t('conf_formato')}: {WT}{lbl(op)}{R}\n")
    print(f"{CY}  {t('urls_prompt')}{R}")
    print(f"  {DM}({t('urls_voltar')}){R}\n")
    urls = []
    while True:
        print(f"  {YL}{BD}[{len(urls) + 1}]{R} ", end="")
        linha = input().strip()
        if linha.lower() == "v" and not urls:
            return None          # volta sem URLs
        if linha.lower() == "v":
            break                # encerra entrada como Enter em branco
        if not linha:
            break
        urls.append(linha)
        # ── Check de compatibilidade ao vivo ──────────────────────────────
        print(f"      {DM}⧗ {t('checando')}{R}", end="\r", flush=True)
        comp = checar_compativel(op, linha)
        if comp is None:
            print(f"      {RD}{BD}✘ {t('ytdlp_missing')}{R}    ")
        elif comp:
            print(f"      {GR}{BD}✔ {t('compat_ok')}{R}    ")
        else:
            print(f"      {YL}{BD}⚠ {t('compat_no')}{R}    ")
    if not urls:
        print(f"\n  {RD}{t('nenhuma_url')}{R}")
        time.sleep(1.2)
    return urls                  # pode ser [] se não digitou nada


def mudar_pasta():
    global DOWNLOADS
    limpar()
    header()
    print(f"\n{CY}  {t('nova_pasta')}{R} ", end="")
    nova = input().strip()
    if nova and os.path.isdir(nova):
        DOWNLOADS = nova
        print(f"{GR}  {t('pasta_alterada')}: {nova}{R}")
    elif nova:
        print(f"{RD}  {t('pasta_nao_found')}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")


# ── Construção do comando yt-dlp ───────────────────────────────────────────────

def _build_cmd(op, url):
    yt             = _ytdlp_cmd()
    ff             = _ffmpeg_loc()
    saida          = os.path.join(DOWNLOADS, "%(title)s.%(ext)s")
    saida_playlist = os.path.join(DOWNLOADS, "%(playlist_title)s",
                                  "%(playlist_index)02d - %(title)s.%(ext)s")
    plflag         = "--yes-playlist" if op["playlist"] else "--no-playlist"

    if op["thumb"]:
        return [yt,*ff,"--write-thumbnail","--skip-download",
                "--convert-thumbnails","jpg",plflag,"-o",saida,url]
    if op["subs"]:
        return [yt,"--write-subs","--write-auto-subs","--skip-download",
                "--sub-langs","all",plflag,"-o",saida,url]
    if op["raw"]:
        return [yt,*ff,"-f",op["fmt"],plflag,"-o",saida]+op["extra"]+[url]
    if op["audio"]:
        out = saida_playlist if op["playlist"] else saida
        return [yt,*ff,"-x","--audio-format",op["ext"],
                "--audio-quality",op["aq"],plflag,"-o",out]+op["extra"]+[url]
    out = saida_playlist if op["playlist"] else saida
    if op.get("scale"):
        # Resolução exata → re-encoda (redimensiona) com ffmpeg via yt-dlp
        vf = f"scale=-2:{op['scale']}"
        if op.get("fps"):
            vf += f",fps={op['fps']}"
        ppargs = f"VideoConvertor:-vf {vf}"
        if op.get("vcodec_enc"):
            ppargs += f" -c:v {op['vcodec_enc']}"
        return [yt,*ff,"-f",op["fmt"],"--recode-video",op["ext"],
                "--postprocessor-args",ppargs,plflag,"-o",out]+op["extra"]+[url]
    return [yt,*ff,"-f",op["fmt"],"--merge-output-format",op["ext"],
            plflag,"-o",out]+op["extra"]+[url]


def checar_compativel(op, url):
    """Verifica (sem baixar) se o formato escolhido está disponível para a URL.
    Retorna True (compatível), False (incompatível) ou None (yt-dlp ausente)."""
    if op["subs"] or op["thumb"]:
        sel = None                       # legendas/thumb: depende só da URL ser válida
    elif op["audio"] or op["raw"]:
        sel = op["fmt"] or "bestaudio"
    else:
        sel = op["fmt"]

    cmd = [_ytdlp_cmd(), "--simulate", "--quiet", "--no-warnings", "--no-playlist"]
    if sel:
        cmd += ["-f", sel]
    cmd.append(url)
    try:
        r = subprocess.run(cmd,
                           stdout=subprocess.DEVNULL,
                           stderr=subprocess.DEVNULL)
        return r.returncode == 0
    except OSError:            # yt-dlp ausente, corrompido ou apagado pelo antivírus
        return None


def baixar_um(op, url, silent=False):
    """Executa um download. silent=True suprime output (multi-download)."""
    cmd     = _build_cmd(op, url)
    devnull = subprocess.DEVNULL if silent else None
    try:
        subprocess.run(cmd, check=True, stdout=devnull, stderr=devnull)
        return True
    except subprocess.CalledProcessError:
        return False
    except OSError:            # yt-dlp ausente, corrompido ou apagado pelo antivírus
        return None


# ── Modos de download ──────────────────────────────────────────────────────────

def _resumo(erros, total):
    limpar()
    header()
    print(f"{GR}{BD}  {t('finalizados')}{R}")
    print(f"  {WT}{t('sucessos')}: {GR}{total - len(erros)}{R}"
          f"  |  {t('erros')}: {RD}{len(erros)}{R}")
    if erros:
        print(f"\n{RD}  {t('urls_erro')}{R}")
        for url in erros:
            print(f"    {WT}{url}{R}")
    print(f"\n{YL}  {t('arquivos_em')}: {WT}{DOWNLOADS}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")


def baixar_solo(op, urls, pausa):
    total = len(urls)
    erros = []

    for i, url in enumerate(urls, 1):
        limpar()
        header()
        print(f"{GR}{BD}  {t('baixando')} {i}/{total}: {WT}{lbl(op)}{R}")
        print(f"{YL}  URL: {WT}{url}{R}\n")

        resultado = baixar_um(op, url, silent=False)

        if resultado is None:
            print(f"\n{RD}{BD}  ✘ {t('ytdlp_missing')}{R}")
            input(f"\n{YL}  {t('enter_menu')}{R}")
            return
        elif resultado:
            print(f"\n{GR}{BD}  ✔ [{i}/{total}] {t('concluido')}{R}")
        else:
            print(f"\n{RD}{BD}  ✘ [{i}/{total}] {t('erro_url')}{R}")
            erros.append(url)

        if i < total:
            if pausa == "manual":
                input(f"\n{YL}  {t('enter_proximo')}{R}")
            else:
                time.sleep(1.5)   # auto: pausa breve para ler ✔/✘ antes de limpar

    _resumo(erros, total)


def baixar_multi(op, urls):
    # Com apenas 1 URL não faz sentido paralelo → cai no Solo automático
    if len(urls) == 1:
        limpar()
        header()
        print(f"{YL}  ⚠  {t('multi_fallback')}{R}\n")
        time.sleep(1.5)
        baixar_solo(op, urls, "auto")
        return

    total = len(urls)

    limpar()
    header()
    print(f"{CY}{BD}  {t('multi_lancando')}: {total} URLs{R}")
    print(f"  {DM}{t('multi_aguarde')}{R}\n")

    flags     = subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0
    pendentes = []

    for url in urls:
        cmd = _build_cmd(op, url)
        try:
            p = subprocess.Popen(cmd,
                                 stdout=subprocess.DEVNULL,
                                 stderr=subprocess.DEVNULL,
                                 creationflags=flags)
            pendentes.append((url, p))
        except OSError:            # yt-dlp ausente, corrompido ou apagado pelo antivírus
            # encerra quem já começou para não deixar processos órfãos
            for _u, _p in pendentes:
                try:
                    _p.terminate()
                except Exception:
                    pass
            print(f"\n{RD}{BD}  ✘ {t('ytdlp_missing')}{R}")
            input(f"\n{YL}  {t('enter_menu')}{R}")
            return

    erros      = []
    concluidos = 0

    while pendentes:
        ainda = []
        for url, p in pendentes:
            ret = p.poll()
            if ret is not None:
                concluidos += 1
                if ret == 0:
                    print(f"  {GR}{BD}[{concluidos}/{total}] ✔{R}  {WT}{url[:65]}{R}")
                else:
                    erros.append(url)
                    print(f"  {RD}{BD}[{concluidos}/{total}] ✘{R}  {WT}{url[:65]}{R}")
            else:
                ainda.append((url, p))
        pendentes = ainda
        if pendentes:
            time.sleep(0.5)

    _resumo(erros, total)


def confirmacao(op, urls):
    """Tela de confirmação antes de baixar.
    Enter = Solo Manual (padrão). [m] = escolher modo. [v] = voltar."""
    while True:
        limpar()
        header()
        print(f"{CY}{BD}  {t('conf_formato')}: {WT}{lbl(op)}{R}\n")
        print(f"{YL}  {t('conf_urls')} ({len(urls)}):{R}")
        MAX_SHOW = 10
        for i, url in enumerate(urls[:MAX_SHOW], 1):
            trunc = url if len(url) <= 62 else url[:59] + "..."
            print(f"  {DM}[{i}]{R}  {WT}{trunc}{R}")
        if len(urls) > MAX_SHOW:
            resto = len(urls) - MAX_SHOW
            mais = f"... e mais {resto} URLs" if LINGUA == "pt" else f"... and {resto} more URLs"
            print(f"  {DM}{mais}{R}")

        print(f"\n  {GR}{BD}[Enter]{R}  {WT}{t('conf_enter')}{R}")
        print(f"  {YL}{BD}[m]{R}     {WT}{t('conf_modo')}{R}")
        print(f"  {YL}{BD}[v]{R}     {WT}{t('conf_voltar')}{R}\n")
        print(f"{CY}  {t('opcao')}:{R} ", end="")
        escolha = input().strip().lower()

        if escolha == "":
            baixar_solo(op, urls, "manual")
            return
        elif escolha == "m":
            modo = seletor_modo()
            if modo is None:
                continue         # usuário voltou do seletor → mostra confirmacao de novo
            if modo["tipo"] == "multi":
                baixar_multi(op, urls)
            else:
                baixar_solo(op, urls, modo["pausa"])
            return
        elif escolha == "v":
            return               # volta ao menu
        else:
            print(f"\n  {RD}{t('invalido')}{R}")
            time.sleep(0.8)


# ── Loop principal ─────────────────────────────────────────────────────────────

def main():
    mapa     = {op["id"]: op for op in OPCOES}
    mapa_rec = {tecla: mapa[oid] for tecla, oid in RECOMENDADOS}
    tela     = "rec"

    while True:
        resolver_binarios()       # atualiza status de yt-dlp / ffmpeg a cada volta
        if tela == "rec":
            menu_recomendados(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar()
                print(f"{GR}  {t('sair')}!{R}\n")
                sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "d":
                menu_dicas()
            elif escolha == "t":
                tela = "todos"
            elif escolha == "w":
                menu_sites()
            elif escolha == "i":
                menu_dependencias()
            elif escolha == "x":
                op = construir_personalizado()
                if op:
                    urls = pedir_urls(op)
                    if urls:
                        confirmacao(op, urls)
            elif escolha in mapa_rec:
                urls = pedir_urls(mapa_rec[escolha])
                if urls:                          # None ou [] → volta ao menu
                    confirmacao(mapa_rec[escolha], urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                time.sleep(1)

        else:
            menu_todos(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="")
            escolha = input().strip().lower()

            if escolha == "q":
                limpar()
                print(f"{GR}  {t('sair')}!{R}\n")
                sys.exit(0)
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "d":
                menu_dicas()
            elif escolha == "r":
                tela = "rec"
            elif escolha == "w":
                menu_sites()
            elif escolha == "i":
                menu_dependencias()
            elif escolha == "x":
                op = construir_personalizado()
                if op:
                    urls = pedir_urls(op)
                    if urls:
                        confirmacao(op, urls)
            elif escolha in mapa:
                urls = pedir_urls(mapa[escolha])
                if urls:
                    confirmacao(mapa[escolha], urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                time.sleep(1)


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        limpar()
        print(f"{GR}  {t('sair')}!{R}\n")
        sys.exit(0)
