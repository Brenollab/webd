import json
import os
import re
import sys
import subprocess
import textwrap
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

try:
    BASE_DIR = Path(__file__).resolve().parent
except NameError:
    BASE_DIR = Path.cwd()
BIN_DIR = BASE_DIR / "bin"

URL_YTDLP_WIN  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"
URL_YTDLP_NIX  = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp"
URL_FFMPEG_WIN = "https://github.com/yt-dlp/FFmpeg-Builds/releases/latest/download/ffmpeg-master-latest-win64-gpl.zip"

URL_GDL_API      = "https://api.github.com/repos/mikf/gallery-dl/releases?per_page=30"
URL_YTDLP_API    = "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest"
URL_FFMPEG_API   = "https://api.github.com/repos/yt-dlp/FFmpeg-Builds/releases/latest"
URL_GDL_RESERVA  = "https://github.com/mikf/gallery-dl/releases/download/v1.31.10/gallery-dl.exe"

YTDLP    = None
FFMPEG   = None
GALLERYDL = None

AUTOR = ""

def _paragrafo(texto, cor='', largura=74, recuo='  '):
    linhas = textwrap.wrap(str(texto), width=largura) or ['']
    return '\n'.join(f'{recuo}{cor}{linha}{R}' for linha in linhas)


def _assinatura():
    return (AUTOR or "").strip()[:8]

UI = {
    "pt": {
        "pasta":                 "Pasta de destino",
        "recomendados":          "★ Recomendados",
        "rec_sub":               "(os mais usados)",
        "ver_todos":             "Ver todos os formatos",
        "mudar_pasta":           "Mudar pasta de destino",
        "sair":                  "Sair",
        "voltar_rec":            "Voltar aos Recomendados",
        "voltar":                "Voltar",
        "idioma":                "Idioma",
        "opcao":                 "Opção",
        "urls_prompt":           "Cole as URLs (uma por linha, Enter em branco para iniciar):",
        "urls_verificar":        "c  verifica todas as URLs de uma vez",
        "urls_voltar":           "v  volta ao menu",
        "nenhuma_url":           "Nenhuma URL informada.",
        "baixando":              "Baixando",
        "concluido":             "Concluído!",
        "erro_url":              "Erro. Verifique a URL.",
        "ytdlp_missing":         "yt-dlp não encontrado. Use a opção [i] no menu para baixar (não precisa de pip).",
        "enter_proximo":         "Enter para continuar para o próximo...",
        "enter_menu":            "Enter para voltar ao menu...",
        "finalizados":           "Downloads finalizados!",
        "sucessos":              "Sucessos",
        "erros":                 "Erros",
        "urls_erro":             "URLs com erro:",
        "arquivos_em":           "Arquivos em",
        "nova_pasta":            "Nova pasta (Enter para cancelar):",
        "pasta_alterada":        "Pasta alterada para",
        "pasta_nao_found":       "Pasta não encontrada.",
        "invalido":              "Opção inválida.",
        "escolha_idioma":        "Escolha o idioma / Choose language:",
        "prefixos":              "Prefixos: v=qualidade  a=áudio  k=container  c=codec  s=especial  t=transcrição",
        "sec_v":                 "  Vídeo — qualidade",
        "sec_c":                 "  Vídeo — codec  (1080p)",
        "sec_k":                 "  Vídeo — container",
        "sec_a":                 "  Áudio",
        "sec_s":                 "  Especial",
        "sec_t":                 "  Transcrição  (YouTube)",
        "extras_menu":           "Pouco usados",
        "extras_sub":            "formatos que quase ninguém pede, mas estão aqui",
        "extras_prefixos":       "Digite o código igual ao da tela [t]:  e1, ea, v2, a5, k3, c2...",
        "voltar_todos":          "Voltar a todos os formatos",
        "sec_ev":                "  Vídeo — casos específicos",
        "sec_ek":                "  Containers legados",
        "sec_xv":                "  Vídeo — qualidades extremas",
        "sec_xk":                "  Container e codec",
        "sec_xa":                "  Áudio — pouco usados",
        "sec_et":                "  Capa e legendas",
        "sec_em":                "  Texto e metadados",
        "modo_titulo":           "Modo de download",
        "modo_solo":             "Solo   — baixa um por vez",
        "modo_multi":            "Multi  — baixa todos ao mesmo tempo",
        "pausa_titulo":          "Pausa entre downloads  (Solo)",
        "pausa_manual":          "Manual  — Enter para cada URL",
        "pausa_auto":            "Auto    — sem pausa, sequencial",
        "multi_lancando":        "Lançando downloads em paralelo",
        "multi_aguarde":         "Aguarde — cada ✔ aparece quando concluir...",
        "conf_formato":          "Formato",
        "conf_urls":             "URLs",
        "conf_enter":            "Solo · Manual  (padrão)",
        "conf_modo":             "Escolher modo",
        "conf_voltar":           "Voltar",
        "dicas":                 "Dicas",
        "multi_fallback":        "Multi com 1 URL — usando Solo automático",
        "checando":              "Verificando compatibilidade...",
        "compat_ok":             "Compatível — formato disponível para este vídeo",
        "compat_no":             "Incompatível — formato pode não existir, tentando mesmo assim",
        "cust_titulo_res":       "Resolução máxima",
        "cust_sem_limite":       "Sem limite — melhor disponível",
        "cust_titulo_codec":     "Codec de vídeo",
        "cust_codec_any":        "Qualquer (melhor)",
        "cust_titulo_cont":      "Container / formato",
        "cust_titulo_fps":       "FPS mínimo",
        "cust_resumo":           "Combinação escolhida",
        "cust_nota_queda":       "Se a combinação exata não existir no vídeo, cai para o melhor que houver naquela resolução.",
        "personalizado_menu":    "Combinar formato  (resolução · codec · fps · container)",
        "sites_menu":            "Sites suportados",
        "sites_carregando":      "Carregando lista de sites...",
        "sites_titulo":          "Sites suportados",
        "sites_total":           "sites",
        "sites_pagina":          "Página",
        "sites_nav":             "[Enter] próxima  ·  [p] anterior  ·  [/texto] filtrar  ·  [v] voltar",
        "transc_menu":           "Transcrição  (só o texto ou vídeo + texto)",
        "transc_oq":             "Transcrição — o que baixar?",
        "transc_so":             "Só a transcrição  (numa pasta)",
        "transc_video":          "Vídeo + transcrição  (na mesma pasta)",
        "transc_tipo":           "Tipo do arquivo de texto",
        "qual_titulo_fps":       "FPS do vídeo",
        "qual_fps60":            "60 fps  (fluido, arquivo maior)",
        "qual_fps30":            "Até 30 fps  (menor, bom para IA)",
        "transc_amostra":        "[00:00:00] texto",
        "cust_max":              "máx.",
        "leg_v":                 "vídeo",
        "leg_a":                 "áudio",
        "leg_o":                 "texto / imagem",
        "leg_m":                 "misto",
        "sites_ocultos":         "[o] ocultos",
        "sites_ocultos_volta":   "[o] lista normal",
        "sites_ocultos_titulo":  "ocultos",
        "sites_nenhum":          "Nenhum site encontrado para esse filtro.",
        "sites_filtro":          "Filtro",
        "sites_fonte_yt":        "lista lida do",
        "sites_fonte_emb":       "lista embutida ·",
        "dep_menu":              "Instalar dependências",
        "dep_titulo":            "Dependências  —  yt-dlp & ffmpeg",
        "dep_intro":             "Baixe os programas necessários direto por aqui (não precisa de pip):",
        "dep_instalado":         "instalado",
        "dep_nao_instalado":     "NÃO instalado",
        "dep_local":             "pasta local bin",
        "dep_no_path":           "no PATH do sistema",
        "dep_baixar_ffmpeg":     "Baixar ffmpeg   (converter/juntar vídeo e áudio)",
        "dep_baixar_ytdlp":      "Baixar yt-dlp   (motor dos downloads)",
        "dep_baixar_ambos":      "Baixar todos",
        "dep_baixar_gdl":        "Baixar gallery-dl  (imagens — opcional)",
        "dep_remover_gdl":       "Remover / limpar gallery-dl",
        "atu_menu":              "Verificar atualizações",
        "atu_titulo":            "Atualizações",
        "atu_consultando":       "Consultando as versões mais recentes...",
        "atu_col_prog":          "Programa",
        "atu_col_local":         "Instalado",
        "atu_col_remoto":        "Mais recente",
        "atu_em_dia":            "em dia",
        "atu_atrasado":          "saiu versão nova",
        "atu_ausente":           "não instalado",
        "atu_sem_rede":          "não deu para consultar",
        "atu_tudo_ok":           "Tudo em dia — nada para baixar.",
        "atu_acao":              "Baixar tudo que está pendente agora",
        "atu_nota_ffmpeg":       "O ffmpeg é build diário: o que se compara é a data.",
        "dep_opcional":          "opcional — não instalado",
        "dep_procurando":        "Procurando a versão mais nova com executável...",
        "gdl_missing":           "gallery-dl não encontrado. Use a opção [i] no menu para baixar (é opcional e não precisa de pip).",
        "galeria_menu":          "Imagens e galerias",
        "galeria_sub":           "fotos, álbuns e perfis",
        "galeria_titulo":        "Imagens e galerias",
        "galeria_prefixos":      "Todos começam com g.  Aqui uma URL vira uma PASTA, não um arquivo.",
        "galeria_pasta":         "Salva em: pasta de destino / site / galeria",
        "galeria_sites":         "Sites de imagem suportados",
        "galeria_cookies":       "Galeria logada  (cookies do navegador)",
        "sec_g":                 "  Galeria",
        "cookies_titulo":        "Ler cookies de qual navegador?",
        "cookies_nota":          "Instagram, Pixiv e afins só entregam a galeria se você estiver logado.",
        "dep_extraindo":         "Extraindo ffmpeg...",
        "dep_concluido":         "Instalado com sucesso!",
        "dep_erro":              "Falha no download. Verifique sua conexão e tente de novo.",
        "dep_ja_ok":             "✔ Tudo pronto! yt-dlp e ffmpeg já estão instalados.",
        "dep_sem_win":           "Download automático só no Windows. No Linux/Mac use o gerenciador de pacotes (ex: sudo apt install ffmpeg / brew install ffmpeg).",
        "dep_nota":              "Os arquivos ficam na pasta 'bin' ao lado deste programa.",
        "dep_verificando":       "Verificando se funciona...",
        "dep_exe_falhou":        "Baixou, mas o executável não rodou. Tente baixar de novo.",
        "dep_antivirus":         "O yt-dlp.exe sumiu logo após baixar. Quase sempre é o Windows Defender/antivírus apagando por engano (falso positivo — o yt-dlp é seguro). Solução: abra 'Segurança do Windows' > 'Proteção contra vírus e ameaças' > 'Gerenciar configurações' > 'Exclusões', adicione a pasta 'bin', e baixe de novo.",
        "dep_remover_ffmpeg":    "Remover / limpar ffmpeg",
        "dep_remover_ytdlp":     "Remover / limpar yt-dlp",
        "dep_removido":          "Arquivos removidos.",
        "dep_nada_remover":      "Nada para remover — já está limpo.",
        "dep_vai_remover":       "Serão apagados:",
        "dep_confirmar_remover": "Confirmar remoção? [s = sim / outra tecla = não]:",
        "dep_cancelado":         "Cancelado, nada foi removido.",
    },
    "en": {
        "pasta":                 "Download folder",
        "recomendados":          "★ Recommended",
        "rec_sub":               "(most used)",
        "ver_todos":             "See all formats",
        "mudar_pasta":           "Change download folder",
        "sair":                  "Quit",
        "voltar_rec":            "Back to Recommended",
        "voltar":                "Back",
        "idioma":                "Language",
        "opcao":                 "Option",
        "urls_prompt":           "Paste URLs (one per line, blank Enter to start):",
        "urls_verificar":        "c  checks all pasted URLs at once",
        "urls_voltar":           "v  goes back to the menu",
        "nenhuma_url":           "No URL provided.",
        "baixando":              "Downloading",
        "concluido":             "Done!",
        "erro_url":              "Error. Check the URL.",
        "ytdlp_missing":         "yt-dlp not found. Use option [i] in the menu to download it (no pip needed).",
        "enter_proximo":         "Enter to continue to next...",
        "enter_menu":            "Enter to go back to menu...",
        "finalizados":           "Downloads finished!",
        "sucessos":              "Successes",
        "erros":                 "Errors",
        "urls_erro":             "URLs with error:",
        "arquivos_em":           "Files saved to",
        "nova_pasta":            "New folder (Enter to cancel):",
        "pasta_alterada":        "Folder changed to",
        "pasta_nao_found":       "Folder not found.",
        "invalido":              "Invalid option.",
        "escolha_idioma":        "Escolha o idioma / Choose language:",
        "prefixos":              "Prefixes: v=quality  a=audio  k=container  c=codec  s=special  t=transcript",
        "sec_v":                 "  Video — quality",
        "sec_c":                 "  Video — codec  (1080p)",
        "sec_k":                 "  Video — container",
        "sec_a":                 "  Audio",
        "sec_s":                 "  Special",
        "sec_t":                 "  Transcript  (YouTube)",
        "extras_menu":           "Rarely used",
        "extras_sub":            "formats hardly anyone asks for, but they are here",
        "extras_prefixos":       "Type the same code as in [t]:  e1, ea, v2, a5, k3, c2...",
        "voltar_todos":          "Back to all formats",
        "sec_ev":                "  Video — specific cases",
        "sec_ek":                "  Legacy containers",
        "sec_xv":                "  Video — extreme qualities",
        "sec_xk":                "  Container and codec",
        "sec_xa":                "  Audio — rarely used",
        "sec_et":                "  Thumbnail and subtitles",
        "sec_em":                "  Text and metadata",
        "modo_titulo":           "Download mode",
        "modo_solo":             "Solo   — one at a time",
        "modo_multi":            "Multi  — all at once, in parallel",
        "pausa_titulo":          "Pause between downloads  (Solo)",
        "pausa_manual":          "Manual  — press Enter for each URL",
        "pausa_auto":            "Auto    — no pause, sequential",
        "multi_lancando":        "Launching parallel downloads",
        "multi_aguarde":         "Please wait — each ✔ appears when done...",
        "conf_formato":          "Format",
        "conf_urls":             "URLs",
        "conf_enter":            "Solo · Manual  (default)",
        "conf_modo":             "Choose mode",
        "conf_voltar":           "Back",
        "dicas":                 "Tips",
        "multi_fallback":        "Multi with 1 URL — switching to Auto solo",
        "checando":              "Checking compatibility...",
        "compat_ok":             "Compatible — format available for this video",
        "compat_no":             "Incompatible — format may not exist, trying anyway",
        "cust_titulo_res":       "Maximum resolution",
        "cust_sem_limite":       "No limit — best available",
        "cust_titulo_codec":     "Video codec",
        "cust_codec_any":        "Any (best)",
        "cust_titulo_cont":      "Container / format",
        "cust_titulo_fps":       "Minimum FPS",
        "cust_resumo":           "Chosen combination",
        "cust_nota_queda":       "If the exact combination is not in the video, it falls back to the best there is at that resolution.",
        "personalizado_menu":    "Combine format  (resolution · codec · fps · container)",
        "sites_menu":            "Supported sites",
        "sites_carregando":      "Loading site list...",
        "sites_titulo":          "Supported sites",
        "sites_total":           "sites",
        "sites_pagina":          "Page",
        "sites_nav":             "[Enter] next  ·  [p] prev  ·  [/text] filter  ·  [v] back",
        "transc_menu":           "Transcript  (text only or video + text)",
        "transc_oq":             "Transcript — what to download?",
        "transc_so":             "Transcript only  (in a folder)",
        "transc_video":          "Video + transcript  (same folder)",
        "transc_tipo":           "Text file type",
        "qual_titulo_fps":       "Video FPS",
        "qual_fps60":            "60 fps  (smooth, bigger file)",
        "qual_fps30":            "Up to 30 fps  (smaller, good for AI)",
        "transc_amostra":        "[00:00:00] text",
        "cust_max":              "max",
        "leg_v":                 "video",
        "leg_a":                 "audio",
        "leg_o":                 "text / image",
        "leg_m":                 "mixed",
        "sites_ocultos":         "[o] hidden",
        "sites_ocultos_volta":   "[o] main list",
        "sites_ocultos_titulo":  "hidden",
        "sites_nenhum":          "No site found for that filter.",
        "sites_filtro":          "Filter",
        "sites_fonte_yt":        "list read from",
        "sites_fonte_emb":       "built-in list ·",
        "dep_menu":              "Install dependencies",
        "dep_titulo":            "Dependencies  —  yt-dlp & ffmpeg",
        "dep_intro":             "Download the required programs right here (no pip needed):",
        "dep_instalado":         "installed",
        "dep_nao_instalado":     "NOT installed",
        "dep_local":             "local bin folder",
        "dep_no_path":           "on system PATH",
        "dep_baixar_ffmpeg":     "Download ffmpeg   (convert/merge video and audio)",
        "dep_baixar_ytdlp":      "Download yt-dlp   (the download engine)",
        "dep_baixar_ambos":      "Download all",
        "dep_baixar_gdl":        "Download gallery-dl  (images — optional)",
        "dep_remover_gdl":       "Remove / clean gallery-dl",
        "atu_menu":              "Check for updates",
        "atu_titulo":            "Updates",
        "atu_consultando":       "Checking the latest versions...",
        "atu_col_prog":          "Program",
        "atu_col_local":         "Installed",
        "atu_col_remoto":        "Latest",
        "atu_em_dia":            "up to date",
        "atu_atrasado":          "new version out",
        "atu_ausente":           "not installed",
        "atu_sem_rede":          "could not check",
        "atu_tudo_ok":           "All up to date — nothing to download.",
        "atu_acao":              "Download everything pending now",
        "atu_nota_ffmpeg":       "ffmpeg is a daily build: what gets compared is the date.",
        "dep_opcional":          "optional — not installed",
        "dep_procurando":        "Looking for the newest version with a binary...",
        "gdl_missing":           "gallery-dl not found. Use option [i] in the menu to download it (optional, no pip needed).",
        "galeria_menu":          "Images and galleries",
        "galeria_sub":           "photos, albums and profiles",
        "galeria_titulo":        "Images and galleries",
        "galeria_prefixos":      "They all start with g.  Here one URL becomes a FOLDER, not a file.",
        "galeria_pasta":         "Saved to: download folder / site / gallery",
        "galeria_sites":         "Supported image sites",
        "galeria_cookies":       "Logged-in gallery  (browser cookies)",
        "sec_g":                 "  Gallery",
        "cookies_titulo":        "Read cookies from which browser?",
        "cookies_nota":          "Instagram, Pixiv and friends only hand over the gallery if you are logged in.",
        "dep_extraindo":         "Extracting ffmpeg...",
        "dep_concluido":         "Installed successfully!",
        "dep_erro":              "Download failed. Check your connection and try again.",
        "dep_ja_ok":             "✔ All set! yt-dlp and ffmpeg are already installed.",
        "dep_sem_win":           "Automatic download is Windows-only. On Linux/Mac use your package manager (e.g. sudo apt install ffmpeg / brew install ffmpeg).",
        "dep_nota":              "Files are stored in the 'bin' folder next to this program.",
        "dep_verificando":       "Checking that it works...",
        "dep_exe_falhou":        "Downloaded, but the executable didn't run. Try downloading again.",
        "dep_antivirus":         "yt-dlp.exe vanished right after download. This is almost always Windows Defender/antivirus deleting it by mistake (false positive — yt-dlp is safe). Fix: open 'Windows Security' > 'Virus & threat protection' > 'Manage settings' > 'Exclusions', add the 'bin' folder, then download again.",
        "dep_remover_ffmpeg":    "Remove / clean ffmpeg",
        "dep_remover_ytdlp":     "Remove / clean yt-dlp",
        "dep_removido":          "Files removed.",
        "dep_nada_remover":      "Nothing to remove — already clean.",
        "dep_vai_remover":       "Will be deleted:",
        "dep_confirmar_remover": "Confirm removal? [y = yes / any other key = no]:",
        "dep_cancelado":         "Canceled, nothing was removed.",
    },
}

DICAS = {
    "pt": [
        ("Cores", [
            "vermelho = vídeo · verde = áudio · ciano = texto ou imagem",
            "(transcrição, legenda, capa, metadados, galeria)",
            "Duas cores na tecla = mistura duas coisas (ex.: vídeo + transcrição).",
        ]),
        ("Como baixar", [
            "1. Aperte a tecla do formato.",
            "2. Cole as URLs, uma por linha. Enter em branco começa.",
            "   [c] confere se as URLs servem · [v] volta.",
            "3. Enter baixa um por vez · [m] escolhe Solo ou Multi (juntos).",
        ]),
        ("Teclas", [
            "[t] todos os {formatos} formatos · [e] {extras} pouco usados · [g] galeria",
            "[x] montar formato (resolução, codec, fps, container)",
            "[c] transcrição · [w] sites · [i] instalar · [l] idioma · [p] pasta",
            "Prefixos do [t]: v qualidade · a áudio · k container · c codec",
            "s especial (playlist, capa, legenda) · t transcrição",
        ]),
        ("Transcrição  [c]", [
            "1ª pergunta: só a transcrição ou vídeo + transcrição.",
            "Com vídeo: escolhe resolução e fps (até 30 fps = menor, bom para IA).",
            "2ª pergunta: MD, TXT ou JSON. Tudo vai numa pasta com o nome do vídeo.",
            "Linha: [HH:MM:SS] texto. Um arquivo por idioma (PT/EN); iguais viram um.",
            "Só YouTube. Sem legenda dá ✘, sem criar arquivo vazio.",
        ]),
        ("Sites  [w]", [
            "{sites} sites. Se toca no navegador, o yt-dlp provavelmente baixa.",
            "Netflix, Spotify e DRM não funcionam.",
            "Na lista: Enter próxima · p anterior · /texto filtra.",
            "[o] abre os ocultos (conteúdo adulto), fora da lista normal.",
        ]),
        ("Ferramentas  [i]", [
            "yt-dlp obrigatório · ffmpeg converte e junta · gallery-dl só p/ [g].",
            "O [i] baixa tudo em bin/, sem pip e sem admin.",
        ]),
    ],
    "en": [
        ("Colors", [
            "red = video · green = audio · cyan = text or image",
            "(transcript, subtitles, thumbnail, metadata, gallery)",
            "Two colors on the key = it mixes two things (e.g. video + transcript).",
        ]),
        ("How to download", [
            "1. Press the format key.",
            "2. Paste the URLs, one per line. A blank Enter starts.",
            "   [c] checks the URLs fit · [v] goes back.",
            "3. Enter downloads one at a time · [m] picks Solo or Multi (together).",
        ]),
        ("Keys", [
            "[t] all {formatos} formats · [e] {extras} rarely used · [g] gallery",
            "[x] build a format (resolution, codec, fps, container)",
            "[c] transcript · [w] sites · [i] install · [l] language · [p] folder",
            "[t] prefixes: v quality · a audio · k container · c codec",
            "s special (playlist, thumbnail, subtitles) · t transcript",
        ]),
        ("Transcript  [c]", [
            "Question 1: transcript only, or video + transcript.",
            "With video: pick resolution and fps (up to 30 fps = smaller, good for AI).",
            "Question 2: MD, TXT or JSON. All goes in a folder named after the video.",
            "Line: [HH:MM:SS] text. One file per language (PT/EN); identical ones merge.",
            "YouTube only. No captions gives ✘, no empty file.",
        ]),
        ("Sites  [w]", [
            "{sites} sites. If it plays in the browser, yt-dlp can probably get it.",
            "Netflix, Spotify and DRM do not work.",
            "In the list: Enter next · p previous · /text filters.",
            "[o] opens the hidden ones (adult content), apart from the main list.",
        ]),
        ("Tools  [i]", [
            "yt-dlp required · ffmpeg converts and merges · gallery-dl only for [g].",
            "[i] downloads everything to bin/, no pip, no admin.",
        ]),
    ],
}

SITES_VERSAO = "2026.08.19"
SITES_RAW = """
    10play 10play:season 17live 17live:clip 17live:vod 1News 1tv 1tv:live 23video 24tv.ua 3qsdn
    3sat 4tube 56.com 7plus 9c9media 9gag 9News 9now.com.au abc.net.au abc.net.au:iview
    abc.net.au:iview:showseries abcnews abcnews:video abcotvs abcotvs:clips AbemaTV AbemaTVTitle
    AcademicEarth:Course acast acast:channel AcFunBangumi AcFunVideo ADN ADNSeason adobetv
    AdultSwim aenetworks aenetworks:collection aenetworks:show AeonCo agalega:videos
    AitubeKZVideo Alibaba AliExpressLive AlJazeera Allocine Allstar AllstarProfile AlphaPorno
    altcensored altcensored:channel Alura AluraCourse AmadeusTV Amara AmazonMiniTV
    amazonminitv:season amazonminitv:series AmazonReviews AmazonStore AMCNetworks
    AmericasTestKitchen AmericasTestKitchenSeason AmHistoryChannel anderetijden Angel
    AnimalPlanet ant1newsgr:article ant1newsgr:embed antenna:watch Anvato APA Aparat
    apple:music:connect apple:podcasts archive.org ArcPublishing ARDAudiothek
    ARDAudiothekPlaylist ARDMediathek ARDMediathekCollection Art19 Art19Show arte.sky.it ArteTV
    ArteTVCategory ArteTVEmbed ArteTVPlaylist asobichannel asobichannel:tag AsobiStage
    AtresPlayer AtScaleConfEvent AudiMedia AudioBoom Audiodraft:custom Audiodraft:generic
    audiomack audiomack:album Audius audius:artist audius:playlist audius:track AZMedien
    BaiduVideo BanBye BanByeChannel Bandcamp Bandcamp:album Bandcamp:user Bandcamp:weekly
    Bandlab BandlabPlaylist BannedVideo bbc bbc.co.uk bbc.co.uk:article
    bbc.co.uk:iplayer:episodes bbc.co.uk:iplayer:group bbc.co.uk:playlist BBVTV BBVTVLive
    BBVTVRecordings BeaconTv Beatport Beeg BerufeTV Bet bfmtv bfmtv:article bfmtv:live
    bibeltv:live bibeltv:series bibeltv:video Bigo Bild BiliBili Bilibili~category~extractor
    BilibiliAudio BilibiliAudioAlbum BiliBiliBangumi BiliBiliBangumiMedia BiliBiliBangumiSeason
    BilibiliCheese BilibiliCheeseSeason BilibiliCollectionList BiliBiliDynamic
    BilibiliFavoritesList BiliBiliPlayer BilibiliPlaylist BiliBiliSearch BilibiliSeriesList
    BilibiliSpaceAudio BilibiliSpaceVideo BilibiliWatchlater BiliIntl biliIntl:series BiliLive
    BioBioChileTV Biography BitChute BitChuteChannel Bitmovin BlackboardCollaborate
    BlackboardCollaborateLaunch blerp Blob blogger.com Bloomberg Bluesky BongaCams Boosty
    BostonGlobe Box BoxCastVideo Bpb BrainPOP BrainPOPELL BrainPOPEsp BrainPOPFr BrainPOPIl
    BrainPOPJr BravoTV BreitBart brightcove:legacy brightcove:new Brilliantpala:Classes
    Brilliantpala:Elearn bt:article bt:vestlendingen BTVPlus Bundesliga Bundestag BunnyCdn
    BusinessInsider BuzzFeed Caltrans CAM4 CamFMEpisode CamFMShow CamModels Camsoda
    CamtasiaEmbed Canal1 CanalAlpha canalc2.tv Canalplus Canalsurmas CaracolTvPlay cbc.ca
    cbc.ca:listen cbc.ca:player cbc.ca:player:playlist CBSLocal CBSLocalArticle CBSLocalLive
    cbsnews cbsnews:embed cbsnews:live cbsnews:livevideo CCMA CCTV CDA CDAFolder Cellebrite
    CeskaTelevize CGTN CharlieRose Chaturbate Chilloutzone chzzk:live chzzk:video cielotv.it
    CinetecaMilano Cineverse CineverseDetails CiscoLiveSearch CiscoLiveSession ciscowebex CJSW
    Clipchamp CloudflareStream CloudyCDN Clyp CNBCVideo CNN CNNIndonesia ComedyCentral
    CommonMistakes CondeNast CookingChannel Corus Coub CozyTV cp24 cpac cpac:playlist Cracked
    Craftsy croatian.film CrooksAndLiars CrowdBunker CrowdBunkerChannel Crtvg CSpan
    CSpanCongress CtsNews CTVNews cu.ntv.co.jp CultureUnplugged curiositystream
    curiositystream:collections curiositystream:series Cybrary CybraryCourse DacastPlaylist
    DacastVOD DagelijkseKost DailyMail dailymotion dailymotion:playlist dailymotion:search
    dailymotion:user DailyWire DailyWirePodcast damtomo:record damtomo:video dangalplay
    dangalplay:season daum.net daum.net:clip daum.net:playlist daum.net:user daystar:clip DBTV
    DctpTv democracynow DestinationAmerica DetikEmbed DeuxM DeuxMNews DigitalConcertHall
    Digiteka Digiview DiscogsReleasePlaylist DiscoveryLife DiscoveryNetworksDe DiscoveryPlus
    DiscoveryPlusIndia DiscoveryPlusIndiaShow DiscoveryPlusItaly DiscoveryPlusItalyShow Disney
    dlf dlf:corpus dlive:stream dlive:vod Douyin DouyuShow DouyuTV DPlay DRBonanza DRM Dropbox
    Dropout DropoutSeason DrTalks DrTuber drtv drtv:live drtv:season drtv:series Dumpert Duoplay
    dvtv dzen.ru dzen.ru:channel EbaumsWorld Ebay egghead:course egghead:lesson eggs:artist
    eggs:single EinsUndEinsTV EinsUndEinsTVLive EinsUndEinsTVRecordings ElementorEmbed Elonet
    ElPais ElTreceTV Embedly EMPFlix Epicon EpiconSeries EpidemicSound eplus Epoch Eporner
    Erocast EroProfile EroProfile:album ERRArhiiv ERRJupiter ertflix ertflix:codename
    ertwebtv:embed ESPN ESPNArticle ESPNCricInfo EttuTv EuroParlWebstream EuropeanTour Eurosport
    EUScreen EWETV EWETVLive EWETVRecordings Expressen facebook facebook:ads facebook:reel
    FacebookPluginsVideo FacebookRedirectURL Fathom Faulio FaulioLive faz.net fc2 fc2:embed
    fc2:live Fczenit Fifa FilmArchiv filmon filmon:channel Filmweb FiveThirtyEight FiveTV Flickr
    Floatplane FloatplaneChannel FoodNetwork FootyRoom Formula1 FOX FOX9 FOX9News foxnews
    foxnews:article FoxNewsVideo FoxSports fptplay FrancaisFacile FranceCulture franceinfo
    francetv francetv:site Freesound freespeech.org freetv:series FreeTvMovies FrontendMasters
    FrontendMastersCourse FrontendMastersLesson Funk Funker530 Fux FuyinTV Gab Gaia
    GameDevTVDashboard GameJolt GameJoltCommunity GameJoltGame GameJoltGameSoundtrack
    GameJoltSearch GameJoltUser GameSpot GameStar Gaskrank GBNews GediDigital gem.cbc.ca
    gem.cbc.ca:content gem.cbc.ca:live gem.cbc.ca:olympics gem.cbc.ca:playlist generic
    generic:quoted-html Genius GeniusLyrics Germanupa GetCourseRu GetCourseRuPlayer Gettr
    GettrStreaming GiantBomb GlattvisionTV GlattvisionTVLive GlattvisionTVRecordings Glide
    GlobalPlayerAudio GlobalPlayerAudioEpisode GlobalPlayerLive GlobalPlayerLivePlaylist
    GlobalPlayerVideo Globo GloboArticle glomex glomex:embed GMANetworkVideo Go GoDiscovery
    GodResource Golem goodgame:stream GoogleDrive GoogleDrive:Folder GoPro GoToStage Graspop
    Gronkh gronkh:feed gronkh:vods Groupon Harpodeon hbo HearThisAt Heise HellPorno hetklokhuis
    hgtv.com:show HGTVDe HGTVUsa HiDive HistoricFilms history:player history:topic HitRecord
    HollywoodReporter HollywoodReporterPlaylist Holodex hotstar hotstar:series HotStarPrefix
    href.li hrfernsehen HRTi HRTiPlaylist HSEProduct HSEShow html5 Huajiao HuffPost Hungama
    HungamaAlbumPlaylist HungamaSong huya:live huya:video Hypem Hytale Icareus IdagioAlbum
    IdagioPersonalPlaylist IdagioPlaylist IdagioRecording IdagioTrack iflix:episode IflixSeries
    ign.com IGNArticle IGNVideo iheartradio iheartradio:podcast IlPost Iltalehti imdb imdb:list
    Imgur imgur:album imgur:gallery Ina Inc IndavideoEmbed InfoQ Instagram instagram:story
    instagram:tag InstagramIOS Internazionale InvestigationDiscovery IPrima IPrimaCNN iq.com
    iq.com:album iqiyi IslamChannel IslamChannelSeries IsraelNationalNews ITProTV ITProTVCourse
    ITV ITVBTCC ivi ivi:compilation ivideon Ivoox iwara iwara:playlist iwara:user Ixigua Jamendo
    JamendoAlbum jiosaavn:album jiosaavn:artist jiosaavn:playlist jiosaavn:show
    jiosaavn:show:playlist jiosaavn:song Joj Jove JStream JTBC JTBC:program JWPlatform Kakao
    Kaltura Kenh14Playlist Kenh14Video khanacademy khanacademy:unit kick:clips kick:live
    kick:vod Kicker KickStarter Kika KikaPlaylist KinoPoisk Kommunetv KompasVideo KTH Ku6
    KukuluLive la7.it la7.it:pod:episode la7.it:podcast laracasts laracasts:series LastFM
    LastFMPlaylist LastFMUser LaXarxaMes lbry lbry:channel lbry:playlist LCI Le LearningOnScreen
    Lecturio LecturioCourse LecturioDeCourse LeFigaroVideoEmbed LeFigaroVideoSection LEGO
    Lemonde LePlaylist Liability Libsyn life life:embed likee likee:user LinkedIn
    linkedin:events linkedin:learning linkedin:learning:course Liputan6 ListenNotes LiTV
    Livestreamfails Lnk loc Locipo LocipoPlaylist Loco loom LoveHomePorn LRTRadio LRTStream
    LRTVOD LSMLREmbed LSMLTVEmbed LSMReplay Lumni maariv.co.il MagellanTV MagentaMusik mailru
    mailru:music mailru:music:search MainStreaming mangomolo:live mangomolo:video MangoTV
    ManyVids MaoriTV massengeschmack.tv Masters MatchiTV MatchTV mave mave:channel MBN MDR
    MedalTV media.ccc.de media.ccc.de:lists Mediaite MediaKlikk Medialaan Mediaset MediasetShow
    Mediasite MediasiteCatalog MediasiteNamedCatalog MediaStream MediaWorksNZVOD Medici
    megaphone.fm megatvcom megatvcom:embed Meipai mellowfan mellowfan:capture mellowfan:channel
    mellowfan:channel:search mellowfan:movie mellowfan:playlist MelonVOD Metacritic mewatch
    MicrosoftBuild MicrosoftEmbed MicrosoftLearnEpisode MicrosoftLearnPlaylist
    MicrosoftLearnSession MicrosoftMedius minds minds:channel minds:group mir24.tv mirrativ
    mirrativ:user MirrorCoUK mixch mixch:archive mixch:movie mixcloud mixcloud:playlist
    mixcloud:user Mixlr MixlrRecoring MLB MLBArticle MLBTV MLBVideo MLSSoccer MNetTV MNetTVLive
    MNetTVRecordings MochaVideo Mojevideo Monstercat monstersiren MovieFap moviepilot
    MovingImage MSN mtg mtv MujRozhlas Murrtube MuseAI MuseScore Mux Mx3 Mx3Neo Mx3Volksmusik
    mxplayer mxplayer:redirect mxplayer:season mxplayer:show MySpace MySpace:album MySpass
    MyVideoGe MyVidster Mzaalo n-tv.de N1Info:article N1InfoAsset NascarClassics Nate
    NateProgram NationalGeographicTV Naver Naver:live NBC NBCNews nbcolympics NBCStations ndr
    ndr:embed ndr:embed:base nebula:channel nebula:media nebula:season nebula:subscriptions
    nebula:video NekoHacker Nest NestClip NetAppCollection NetAppVideo netease:album
    netease:djradio netease:mv netease:playlist netease:program netease:singer netease:song
    NetPlusTV NetPlusTVLive NetPlusTVRecordings Netzkino Newgrounds Newgrounds:playlist
    Newgrounds:user NewsPicks Newsy Nexx NexxEmbed nfb nfb:series NFHSNetwork nfl.com
    nfl.com:article nfl.com:plus:episode nfl.com:plus:replay NhkForSchoolBangumi
    NhkForSchoolProgramList NhkForSchoolSubject NhkRadioNewsPage NhkRadiru NhkRadiruLive NhkVod
    NhkVodProgram nhl.com nick.com niconico niconico:history niconico:live niconico:playlist
    niconico:series niconico:tag NiconicoChannelPlus NiconicoChannelPlus:channel:lives
    NiconicoChannelPlus:channel:videos NiconicoUser nicovideo:search nicovideo:search:date
    nicovideo:search_url NinaProtocol Nintendo Nitter njoy njoy:embed NobelPrize NoicePodcast
    NonkTube NoodleMagazine NOSNLArticle Nova NovaEmbed NovaPlay NowCanal nowness
    nowness:playlist nowness:series npo npo.nl:live npo.nl:radio npo.nl:radio:fragment Npr NRK
    NRKPlaylist NRKRadioPodkast NRKSkole NRKTV NRKTVDirekte NRKTVEpisode NRKTVEpisodes
    NRKTVSeason NRKTVSeries nts.live ntv.ru NubilesPorn Nuvid NYTimes NYTimesArticle
    NYTimesCookingGuide NYTimesCookingRecipe nzherald NZOnScreen NZZ ocw.mit.edu Odnoklassniki
    OfTV OfTVPlaylist OlympicsReplay Omnyfm OmnyfmPlaylist OmnyfmShow on24 OnDemandChinaEpisode
    OnDemandKorea OnDemandKoreaProgram OneFootball OnePlacePodcast onet.pl onet.tv
    onet.tv:channel OnetMVP onsen Opencast OpencastPlaylist orf:fm4:story orf:iptv orf:on
    orf:podcast orf:radio OsnatelTV OsnatelTVLive OsnatelTVRecordings OutsideTV OwnCloud
    PacktPub PacktPubCourse PalcoMP3:artist PalcoMP3:song PalcoMP3:video PandaTv Panopto
    PanoptoList PanoptoPlaylist ParamountPressExpress Parler parliamentlive.tv Parlview
    parti:livestream parti:video patreon patreon:campaign pbs PBSKids PearVideo PeekVids peer.tv
    PeerTube PeerTube:Playlist peloton peloton:live PerformGroup periscope periscope:user
    PGATour PhilharmonieDeParis phoenix.de Photobucket PiaLive Piapro picarto picarto:vod Piksel
    Pinkbike Pinterest PinterestCollection Piracy Platzi PlatziCourse play.tv player.sky.it
    PlayerFm PlaySuisse PlayVids pluralsight pluralsight:course PlyrEmbed PodbayFM
    PodbayFMChannel Podchaser PokerGo PokerGoCollection PolsatGo PolskieRadio
    polskieradio:audition polskieradio:category polskieradio:legacy polskieradio:player
    polskieradio:podcast polskieradio:podcast:list Popcorntimes PopcornTV Pornbox PornerBros
    PornFlip PornHub PornHubPagedVideoList PornHubPlaylist PornHubUser PornHubUserVideosUpload
    Pornotube PornTop PornTube Pr0gramm PrankCast PrankCastPost PremiershipRugby PressTV
    PRXAccount PRXSeries prxseries:search prxstories:search PRXStory puhutv puhutv:serie Pyvideo
    QDance QingTing qqmusic qqmusic:album qqmusic:mv qqmusic:playlist qqmusic:singer
    qqmusic:toplist QuantumTV QuantumTVLive QuantumTVRecordings Radiko RadikoRadio Radio1Be
    radiocanada radiocanada:audiovideo radiofrance RadioFranceLive RadioFrancePodcast
    RadioFranceProfile RadioFranceProgramSchedule radiokapital radiokapital:show RadioRadicale
    RadioZetPodcast radlive radlive:channel radlive:season Rai RaiCultura RaiNews RaiPlay
    RaiPlayLive RaiPlayPlaylist RaiPlaySound RaiPlaySoundLive RaiPlaySoundPlaylist RaiSudtirol
    RayWenderlich RayWenderlichCourse RbgTum RbgTumCourse RbgTumNewCourse RCS RCSEmbeds
    RCSVarious RCTIPlus RCTIPlusSeries RCTIPlusTV RedBull RedBullEmbed RedBullTV
    RedBullTVRrnContent Reddit RedGifs RedGifsSearch RedGifsUser RedTube ReverbNation RideHome
    RinseFM RinseFMArtistPlaylist Rokfin rokfin:channel rokfin:search rokfin:stack RoosterTeeth
    RoosterTeethSeries RottenTomatoes RoyaLive Rozhlas RozhlasVltava RTDocumentry
    RTDocumentryPlaylist rte rte:radio rtl.lu:article rtl.lu:tele-vod rtl.nl RTLLuLive
    RTLLuRadio Rtmp RTNews RTP RTRFM RTVCKaltura RTVCPlay RTVCPlayEmbed rtve.es:alacarta
    rtve.es:audio rtve.es:live rtve.es:program rtve.es:television rtvslo.si rtvslo.si:show
    RudoVideo Rule34Video Rumble RumbleChannel RumbleEmbed Ruptly rutube rutube:channel
    rutube:embed rutube:movie rutube:person rutube:playlist rutube:tags Ruv ruv.is:spila S4C
    S4CSeries safari safari:api safari:course SAKTV SAKTVLive SAKTVRecordings SaltTV SaltTVLive
    SaltTVRecordings SampleFocus Sangiin SangiinInstruction Sapo SaucePlus SaucePlusChannel SBS
    sbs.co.kr sbs.co.kr:allvod_program sbs.co.kr:programs_vod schooltv ScienceChannel Screen9
    Screencast Screencastify ScreencastOMatic ScreenRec ScrippsNetworks scrippsnetworks:watch
    Scrolller Sen senate.gov senate.gov:isvp Servus SeznamZpravy SeznamZpravyArticle Shahid
    ShahidShow SharePoint ShemarooMe Shiey showroom:live showroom:vod ShugiinItvLive
    ShugiinItvLiveRoom ShugiinItvVod SibnetEmbed simplecast simplecast:episode
    simplecast:podcast Sina Skeb sky.it sky:news sky:news:story sky:sports sky:sports:news
    SkyNewsAU Slideshare SlidesLive Slutload smotrim smotrim:audio smotrim:live smotrim:playlist
    SnapchatSpotlight SoftWhiteUnderbelly Sohu SohuV SonyLIV SonyLIVSeries soop soop:catchstory
    soop:live soop:user soundcloud soundcloud:playlist soundcloud:related soundcloud:search
    soundcloud:set soundcloud:trackstation soundcloud:user soundcloud:user:permalink
    SoundcloudEmbed soundgasm soundgasm:profile southpark.cc.com southpark.cc.com:español
    southpark.de southpark.lat southparkstudios.co.uk southparkstudios.com.br
    southparkstudios.nu SovietsCloset SovietsClosetPlaylist SpankBang SpankBangPlaylist Spiegel
    Sport5 sporteurope Spreaker SpreakerShow SproutVideo sr:mediathek SRGSSR SRGSSRPlay
    StacommuLive StacommuVOD StagePlusVODConcert startrek startv Steam SteamCommunity
    SteamCommunityBroadcast StoryFire StoryFireSeries StoryFireUser Streaks Streamable StreamCZ
    StreetVoice Stripchat stv:player stvr Subsplash subsplash:playlist Substack SunPorno
    sverigesradio:episode sverigesradio:publication svt:page svt:play svt:play:series Syfy
    SztvHu TapTapApp TapTapAppIntl TapTapMoment TapTapPostIntl tarangplus:episodes
    tarangplus:playlist tarangplus:video TBS TBSJPEpisode TBSJPPlaylist TBSJPProgram
    TeachableCourse Teamcoco TeamTreeHouse techtv.mit.edu TedEmbed TedPlaylist TedSeries TedTalk
    Tele13 Tele5 TeleBruxelles TelecaribePlay Telecinco Telegraaf telegram:embed TeleQuebec
    TeleQuebecEmission TeleQuebecLive TeleQuebecSquat TeleQuebecVideo Telewebion TennisTV
    TestURL TF1 theatercomplextown:ppv theatercomplextown:vod TheChosen TheGuardianPodcast
    TheGuardianPodcastPlaylist TheHighWire TheIntercept ThePlatform ThePlatformFeed TheStar
    TheSun TheWeatherChannel ThisAmericanLife ThisOldHouse ThisVid ThisVidMember ThisVidPlaylist
    ThreeSpeak ThreeSpeakUser TikTok tiktok:collection tiktok:live tiktok:user TLC TMZ TNAFlix
    TNAFlixNetworkEmbed toggle toggo tokfm:audition tokfm:podcast ToonGoggles tou.tv toutiao
    TravelChannel TrtCocukVideo TrtWorld TrueID TruNews Truth ttinglive TubeTuGraz
    TubeTuGrazSeries tubitv tubitv:series Tumblr tunein:embed tunein:podcast
    tunein:podcast:program tunein:shortener tunein:station tv.dfb.de TV2 TV2Article TV2DK
    TV2DKBornholmPlay tv2play.hu tv2playseries.hu TV4 TV5MONDE tv5unis tv5unis:video tv8.it
    tv8.it:live tv8.it:playlist TVANouvelles TVANouvellesArticle tvaplus TVC TVCArticle TVer
    tver:olympic tvigle TVIPlayer tvnoe TVO tvopengr:embed tvopengr:watch tvp tvp:embed
    tvp:stream tvp:vod tvp:vod:series TVPlayHome tvw tvw:news tvw:tvchannels Tweakers
    TwitCasting TwitCastingLive TwitCastingUser twitch:clips twitch:collection twitch:stream
    twitch:videos twitch:videos:clips twitch:videos:collections twitch:vod twitter
    twitter:amplify twitter:broadcast twitter:card twitter:shortener twitter:spaces Txxx udemy
    udemy:course UDNEmbed UFCTV UlizaPlayer UlizaPortal umg:de UnicodeBOM Unistra
    UnitedNationsWebTv uol.com.br uplynk uplynk:preplay URPlay USANetwork USAToday ustream
    ustream:channel ustudio ustudio:embed Vbox7 Veo Vevo VevoPlaylist vh1.com vhx:embed Videa
    video.arnes.si video.google:search video.sky.it video.sky.it:live VideoKenPlayer VideoPress
    Vidflex Vidio VidioLive VidioPremier VidLii Vidly vids.io Vidyard viewlift viewlift:embed
    ViewSource Viidea vimeo vimeo:album vimeo:channel vimeo:event vimeo:group vimeo:likes
    vimeo:ondemand vimeo:pro vimeo:review vimeo:user vimeo:watchlater ViMP ViMP:Playlist Viously
    Visir Viu viu:ott viu:playlist ViuOTTIndonesia vk vk:uservideos vk:wallpost VKPlay
    VKPlayLive vm.tiktok Vocaroo VODPlatform volejtv:category volejtv:club volejtv:match
    VoxMedia VoxMediaVolume vpro vqq:series vqq:video vrsquare vrsquare:channel vrsquare:search
    vrsquare:section VRT vrtmax VTM VTV VTVGo VTXTV VTXTVLive VTXTVRecordings WalyTV WalyTVLive
    WalyTVRecordings washingtonpost washingtonpost:article wat.tv WatchESPN WDR WDRElefant
    WDRPage web.archive:youtube Webcamerapl Webcaster WebcasterFeed WebOfStories
    WebOfStoriesPlaylist Weibo WeiboUser WeiboVideo wetv:episode WeTvSeries Weverse WeverseLive
    WeverseLiveTab WeverseMedia WeverseMediaTab WeverseMoment WeVidi Whyp wikimedia.org
    Wimbledon WimTV WinSportsVideo Wistia WistiaChannel WistiaPlaylist wnl
    wordpress:mb.miniAudioPlayer wordpress:playlist WorldStarHipHop wppilot wppilot:channels
    wrestleuniverse:ppv wrestleuniverse:vod WSJ WSJArticle WWE wyborcza:video WyborczaPodcast
    wykop:dig wykop:dig:comment wykop:post wykop:post:comment XboxClips XHamster XHamsterEmbed
    XHamsterUser XiaoHongShu ximalaya ximalaya:album Xinpianchang XNXX XVideos xvideos:quickies
    XXXYMovies yahoo yahoo:japannews yahoo:search YandexDisk yandexmusic:album
    yandexmusic:artist:albums yandexmusic:artist:tracks yandexmusic:playlist yandexmusic:track
    YandexVideo YandexVideoPreview YappyProfile yfanefa YleAreena YouJizz youku youku:show
    YouNowChannel YouNowLive YouNowMoment YouPorn YouPornCategory YouPornChannel
    YouPornCollection YouPornStar YouPornTag YouPornVideos youtube youtube:clip youtube:consent
    youtube:favorites youtube:history youtube:music:search_url youtube:notif youtube:playlist
    youtube:recommended youtube:search youtube:search_url youtube:shorts:pivot:audio
    youtube:subscriptions youtube:tab youtube:truncated_id youtube:truncated_url youtube:user
    youtube:watchlater YoutubeLivestreamEmbed YoutubeYtBe Zaiko ZaikoETicket zan Zapiks Zattoo
    ZattooLive ZattooMovies ZattooRecordings zdf zdf:channel ZenPorn ZetlandDKArticle Zhihu
    zingmp3 zingmp3:album zingmp3:chart-home zingmp3:chart-music-video zingmp3:hub
    zingmp3:liveradio zingmp3:podcast zingmp3:podcast-episode zingmp3:user zingmp3:week-chart
    zoom zoom:clips Zype
"""

ADULTOS_RE = re.compile(
    "porn|xxx|hentai|xvideos|xnxx|xham|fap|rule34|nsfw|redtube|youporn|spankbang|"
    "(?<!s)sex|nuvid|slutload|tnaflix|naked|nude|lewd|beeg|nubiles|manyvids|chaturbate|"
    "stripchat|bongacams|camsoda|cam4|erome|eroprofile|erocast|eporner", re.I)
ADULTOS_EXTRA = frozenset(
    "drtuber empflix fux peekvids thisvid thisvidmember thisvidplaylist youjizz "
    "noodlemagazine e621 exhentai motherless luscious redgifs 8muses hitomi nozomi "
    "yiffverse yourlesbians wikifeet girlswithmuscle vipergirls xasiat leakgallery "
    "girlsreleased sizebooru realbooru".split())


def _adulto(nome):
    n = nome.lower().split(":")[0].replace(" ", "")
    return n in ADULTOS_EXTRA or bool(ADULTOS_RE.search(n))


TOTAL_SITES = sum(not _adulto(n.replace("~", " ")) for n in SITES_RAW.split())

SITES_GDL_VERSAO = "1.31.10"
SITES_GDL_RAW = """
    2ch 2chan 35photo 3dbooru 4archive 4chan 4chanarchives 500px 8chan 8muses acidimg
    adultempire agnph ahottie ao3 arcalive architizer arena artstation aryion audiochan bbc
    behance bellazon bilibili bluesky boosty booth bunkr catbox cfake cien civitai
    comedywildlifephoto comick comicvine cyberdrop cyberfile dandadan dankefuerslesen
    desktopography deviantart directlink discord dynastyscans e621 eporner erome everia exhentai
    facebook fanbox fansly fantia fapachi fapello fappic fikfap filester fitnakedgirls flickr
    foriio furaffinity furry34 fuskator gelbooru generic girlsreleased girlswithmuscle gofile
    hatenablog hdoujin hentai2read hentaifoundry hentaihand hentaihere hentainexus hiperdex
    hitomi hotleak idolcomplex imagebam imagechest imagefap imagetwist imagevenue imgadult imgbb
    imgbox imgclick imgdrive imgpile imgpv imgspice imgth imgur imxto inkbunny instagram issuu
    itaku itchio iwara kabeuchi kaliscan keenspot kemono khinsider komikcast koofr leakgallery
    lensdump lexica lightroom listal livedoor lofter luscious madokami mangadex mangafire
    mangafox mangafreak mangahere mangapark mangaread mangareader mangataro mangatown mangoxo
    mixdrop motherless myhentaigallery myportfolio naver-blog naver-chzzk naver-webtoon
    nekohouse newgrounds nhentai noop nozomi nsfwalbum nudostar oauth okporn paheal patreon
    pexels pholder photovogue picarto picazor picstate pictoa piczel pillowfort pinterest
    pixeldrain pixhost pixiv pixiv-novel pixnet plurk poipiku poringa pornhub pornpics
    pornstarstube postimg rawkuma readcomiconline realbooru recursive reddit redgifs rule34us
    rule34vault rule34xyz s3ndpics sankaku sankakucomplex schalenetwork scrolller seiga senmanga
    sexcom silverpic simplyhentai sizebooru skeb slickpic slideshare smugmug soundgasm
    speakerdeck steamgriddb subscribestar sxypix tapas tcbscans telegraph tenor thefap
    thehentaiworld tiktok tmohentai toyhouse tsumino tumblr tumblrgallery tungsten turbo
    turboimagehost twibooru twitter unsplash uploadir urlgalleries vanillarock vipergirls vipr
    vk vsco wallhaven wallpapercave warosu weasyl webmshare webtoons weebcentral weebdex weibo
    whyp wikiart wikifeet xasiat xfolio xhamster xvideos yiffverse yourlesbians ytdl zerochan
"""

TOTAL_SITES_GDL = sum(not _adulto(n) for n in SITES_GDL_RAW.split())


def t(key):
    return UI[LINGUA][key]


def _bin_path(nome):
    exe = nome + (".exe" if os.name == "nt" else "")
    return BIN_DIR / exe

def achar_ytdlp():
    local = _bin_path("yt-dlp")
    if local.exists():
        return str(local)
    return shutil.which("yt-dlp")

def achar_ffmpeg():
    local = _bin_path("ffmpeg")
    if local.exists():
        return str(local)
    return shutil.which("ffmpeg")

def achar_gallerydl():
    local = _bin_path("gallery-dl")
    if local.exists():
        return str(local)
    return shutil.which("gallery-dl")

def resolver_binarios():
    global YTDLP, FFMPEG, GALLERYDL
    YTDLP     = achar_ytdlp()
    FFMPEG    = achar_ffmpeg()
    GALLERYDL = achar_gallerydl()

def _ytdlp_cmd():
    return achar_ytdlp() or "yt-dlp"

def _gallerydl_cmd():
    return achar_gallerydl() or "gallery-dl"

def _ffmpeg_loc():
    ff = achar_ffmpeg()
    return ["--ffmpeg-location", str(Path(ff).parent)] if ff else []

def _verifica_exe(caminho, args):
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
    print(f"  {DM}{t('dep_verificando')}{R}", flush=True)
    if not destino.exists():
        print()
        print(_paragrafo(t("dep_antivirus"), RD + BD))
    elif not _verifica_exe(destino, ["--version"]):
        print(f"\n  {RD}{BD}✘ {t('dep_exe_falhou')}{R}")
    else:
        resolver_binarios()
        print(f"\n  {GR}{BD}✔ yt-dlp — {t('dep_concluido')}{R}")
        print(f"  {DM}{destino}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

def baixar_ffmpeg():
    limpar()
    header()
    print(f"{CY}{BD}  {t('dep_baixar_ffmpeg')}{R}\n")
    if os.name != "nt":
        print(_paragrafo(t("dep_sem_win"), YL))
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

def _json_github(url):
    try:
        req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
        with urllib.request.urlopen(req, timeout=20) as resp:
            return json.loads(resp.read().decode("utf-8"))
    except Exception:
        return None

def _release_gallerydl():
    alvo = "gallery-dl.exe" if os.name == "nt" else "gallery-dl.bin"
    releases = _json_github(URL_GDL_API) or []
    for release in releases:
        for asset in release.get("assets", []):
            if asset.get("name") == alvo:
                return asset["browser_download_url"], release.get("tag_name", "")
    return URL_GDL_RESERVA, ""

def _url_gallerydl():
    return _release_gallerydl()[0]

def _data_build(texto):
    achado = re.search(r"(20\d{2})-?(\d{2})-?(\d{2})", texto or "")
    return "".join(achado.groups()) if achado else ""

def _data_legivel(aaaammdd):
    if len(aaaammdd or "") != 8:
        return ""
    return f"{aaaammdd[:4]}-{aaaammdd[4:6]}-{aaaammdd[6:]}"

PROGRAMAS = ("yt-dlp", "ffmpeg", "gallery-dl")

def _caminho_de(programa):
    if programa == "yt-dlp":
        return achar_ytdlp()
    if programa == "ffmpeg":
        return achar_ffmpeg()
    return achar_gallerydl()

def _versao_local(programa):
    caminho = _caminho_de(programa)
    if not caminho:
        return ""
    args = ["-version"] if programa == "ffmpeg" else ["--version"]
    try:
        r = subprocess.run([caminho, *args], capture_output=True, text=True,
                           encoding="utf-8", errors="replace", timeout=30)
    except (OSError, subprocess.SubprocessError):
        return ""
    linhas = [l for l in (r.stdout or "").splitlines() if l.strip()]
    if not linhas:
        return ""
    if programa == "ffmpeg":
        partes = linhas[0].split()
        return partes[2] if len(partes) > 2 else ""
    return linhas[0].strip()

def _versao_remota(programa):
    if programa == "yt-dlp":
        return (_json_github(URL_YTDLP_API) or {}).get("tag_name", "")
    if programa == "ffmpeg":
        dados = _json_github(URL_FFMPEG_API) or {}
        return dados.get("name") or dados.get("published_at") or ""
    return _release_gallerydl()[1]

def _estado_versao(programa):
    local = _versao_local(programa)
    if not local:
        return {"prog": programa, "local": "", "remoto": "", "estado": "ausente"}
    remoto = _versao_remota(programa)
    if not remoto:
        return {"prog": programa, "local": local, "remoto": "", "estado": "sem_rede"}
    if programa == "ffmpeg":
        dl, dr = _data_build(local), _data_build(remoto)
        if not dl or not dr:
            estado = "sem_rede"
        else:
            estado = "em_dia" if dl >= dr else "atrasado"
        local  = _data_legivel(dl) or local
        remoto = _data_legivel(dr) or remoto
    else:
        local, remoto = local.lstrip("v"), remoto.lstrip("v")
        estado = "em_dia" if local == remoto else "atrasado"
    return {"prog": programa, "local": local, "remoto": remoto, "estado": estado}

def _baixar_programa(programa):
    if programa == "yt-dlp":
        baixar_ytdlp()
    elif programa == "ffmpeg":
        baixar_ffmpeg()
    else:
        baixar_gallerydl()

def menu_atualizacoes():
    while True:
        limpar()
        header()
        print(f"{YL}{BD}  {t('atu_titulo')}{R}\n")
        print(f"  {DM}{t('atu_consultando')}{R}", flush=True)
        linhas = [_estado_versao(p) for p in PROGRAMAS]

        limpar()
        header()
        print(f"{YL}{BD}  {t('atu_titulo')}{R}\n")
        print(f"  {DM}{t('atu_col_prog'):<12}{t('atu_col_local'):<22}"
              f"{t('atu_col_remoto'):<22}{R}")
        marcas = {"em_dia":   (GR, "\u2714", "atu_em_dia"),
                  "atrasado": (YL, "\u2191", "atu_atrasado"),
                  "ausente":  (DM, "\u25cb", "atu_ausente"),
                  "sem_rede": (DM, "?", "atu_sem_rede")}
        for info in linhas:
            cor, simbolo, chave = marcas[info["estado"]]
            print(f"  {WT}{info['prog']:<12}{R}{DM}{(info['local'] or '-'):<22}"
                  f"{(info['remoto'] or '-'):<22}{R}{cor}{simbolo} {t(chave)}{R}")
        print(f"\n  {DM}{t('atu_nota_ffmpeg')}{R}")

        pendentes = [i["prog"] for i in linhas if i["estado"] in ("atrasado", "ausente")]
        if pendentes:
            print(f"\n  {GR}{BD}[a]{R}  {WT}{t('atu_acao')}{R}  {DM}({', '.join(pendentes)}){R}")
        else:
            print(f"\n  {GR}{BD}{t('atu_tudo_ok')}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        escolha = tecla_menu()
        if escolha in ("v", ""):
            return
        if escolha == "a" and pendentes:
            for programa in pendentes:
                _baixar_programa(programa)
            resolver_binarios()

def baixar_gallerydl():
    limpar()
    header()
    print(f"{CY}{BD}  {t('dep_baixar_gdl')}{R}\n")
    print(f"  {DM}{t('dep_procurando')}{R}", flush=True)
    url     = _url_gallerydl()
    destino = _bin_path("gallery-dl")
    print(f"  {DM}{url}{R}\n")
    if not _download_com_progresso(url, destino):
        print(f"\n  {RD}{BD}✘ {t('dep_erro')}{R}")
        input(f"\n{YL}  {t('enter_menu')}{R}")
        return
    if os.name != "nt":
        try:
            os.chmod(destino, 0o755)
        except Exception:
            pass
    print(f"  {DM}{t('dep_verificando')}{R}", flush=True)
    if not destino.exists():
        print()
        print(_paragrafo(t("dep_antivirus"), RD + BD))
    elif not _verifica_exe(destino, ["--version"]):
        print(f"\n  {RD}{BD}✘ {t('dep_exe_falhou')}{R}")
    else:
        resolver_binarios()
        print(f"\n  {GR}{BD}✔ gallery-dl — {t('dep_concluido')}{R}")
        print(f"  {DM}{destino}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

def _alvos_gallerydl():
    nomes = ["gallery-dl.exe", "gallery-dl", "gallery-dl.bin",
             "gallery-dl.exe.part", "gallery-dl.part", "gallery-dl.bin.part"]
    return [BIN_DIR / n for n in nomes]

def _alvos_ytdlp():
    nomes = ["yt-dlp.exe", "yt-dlp", "yt-dlp.exe.part", "yt-dlp.part"]
    return [BIN_DIR / n for n in nomes]

def _alvos_ffmpeg():
    nomes = ["ffmpeg.exe", "ffprobe.exe", "ffplay.exe", "ffmpeg", "ffprobe", "ffplay",
             "ffmpeg_download.zip", "ffmpeg_download.zip.part"]
    alvos = [BIN_DIR / n for n in nomes]
    if BIN_DIR.exists():
        for p in BIN_DIR.glob("ffmpeg-*"):
            if p.is_dir():
                alvos.append(p)
    return alvos

def _remover_arquivos(caminhos):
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

def desinstalar_gallerydl():
    _desinstalar(t("dep_remover_gdl"), _alvos_gallerydl())

def _linha_status(nome, caminho, opcional=False):
    if caminho:
        local  = str(BIN_DIR).lower() in str(caminho).lower()
        origem = t("dep_local") if local else t("dep_no_path")
        print(f"  {WT}{nome:<11}{R}: {GR}{BD}✔ {t('dep_instalado')}{R}  {DM}({origem}){R}")
        print(f"               {DM}{caminho}{R}")
    else:
        marca = f"{YL}{BD}○ {t('dep_opcional')}{R}" if opcional \
                else f"{RD}{BD}✘ {t('dep_nao_instalado')}{R}"
        print(f"  {WT}{nome:<11}{R}: {marca}")

def _status_deps_curto():
    y  = f"{GR}✔ yt-dlp{R}" if achar_ytdlp()  else f"{RD}✘ yt-dlp{R}"
    ff = f"{GR}✔ ffmpeg{R}" if achar_ffmpeg() else f"{RD}✘ ffmpeg{R}"
    gd = f"{GR}✔ gallery-dl{R}" if achar_gallerydl() else f"{DM}○ gallery-dl{R}"
    return f"{DM}({R}{y} {DM}·{R} {ff} {DM}·{R} {gd}{DM}){R}"

def menu_dependencias():
    while True:
        yt, ff, gd = achar_ytdlp(), achar_ffmpeg(), achar_gallerydl()
        resolver_binarios()
        limpar()
        header()
        print(f"{YL}{BD}  {t('dep_titulo')}{R}\n")
        print(f"  {DM}{t('dep_intro')}{R}\n")
        _linha_status("yt-dlp", yt)
        _linha_status("ffmpeg", ff)
        _linha_status("gallery-dl", gd, opcional=True)
        print()
        if yt and ff:
            print(f"  {GR}{BD}{t('dep_ja_ok')}{R}\n")
        print(f"  {GR}{BD}[1]{R}  {WT}{t('dep_baixar_ffmpeg')}{R}")
        print(f"  {GR}{BD}[2]{R}  {WT}{t('dep_baixar_ytdlp')}{R}")
        print(f"  {GR}{BD}[3]{R}  {WT}{t('dep_baixar_gdl')}{R}")
        print(f"  {GR}{BD}[4]{R}  {WT}{t('dep_baixar_ambos')}{R}")
        print(f"\n  {CY}{BD}[5]{R}  {WT}{t('atu_menu')}{R}")
        print(f"\n  {RD}{BD}[6]{R}  {WT}{t('dep_remover_ffmpeg')}{R}")
        print(f"  {RD}{BD}[7]{R}  {WT}{t('dep_remover_ytdlp')}{R}")
        print(f"  {RD}{BD}[8]{R}  {WT}{t('dep_remover_gdl')}{R}")
        print(f"\n  {DM}{t('dep_nota')}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        escolha = tecla_menu()
        if escolha == "1":
            baixar_ffmpeg()
        elif escolha == "2":
            baixar_ytdlp()
        elif escolha == "3":
            baixar_gallerydl()
        elif escolha == "4":
            baixar_ytdlp()
            baixar_ffmpeg()
            baixar_gallerydl()
        elif escolha == "5":
            menu_atualizacoes()
        elif escolha == "6":
            desinstalar_ffmpeg()
        elif escolha == "7":
            desinstalar_ytdlp()
        elif escolha == "8":
            desinstalar_gallerydl()
        elif escolha in ("v", ""):
            return


def _op(oid, label, label_en, **kw):
    base = {"id": oid, "label": label, "label_en": label_en,
            "fmt": None, "ext": None, "audio": False, "aq": None, "extra": [],
            "raw": False, "thumb": False, "subs": False, "meta": False,
            "recode": False, "remux": False, "playlist": False, "transcr": None,
            "motor": "ytdlp", "faixa": None, "cookies": None}
    base.update(kw)
    return base


V = "bestvideo{}+bestaudio"

SUB_LANGS = "pt.*,en.*"
SUB_FLAGS = ["--write-subs", "--write-auto-subs", "--sub-langs", SUB_LANGS,
             "--sleep-subtitles", "1", "--ignore-errors"]
TR_FLAGS = ["--sub-format", "json3"]

OPCOES = [
    _op("v1", "Melhor qualidade (automático)", "Best quality (automatic)",
        fmt="bestvideo+bestaudio", ext="mp4"),
    _op("v2", "8K  (4320p)", "8K  (4320p)",
        fmt=V.format("[height<=4320]"), ext="mp4"),
    _op("v3", "4K  (2160p)", "4K  (2160p)",
        fmt=V.format("[height<=2160]"), ext="mp4"),
    _op("v4", "2K  (1440p)", "2K  (1440p)",
        fmt=V.format("[height<=1440]"), ext="mp4"),
    _op("v5", "1080p  (Full HD)", "1080p  (Full HD)",
        fmt=V.format("[height<=1080]"), ext="mp4"),
    _op("v6", "720p  (HD)", "720p  (HD)",
        fmt=V.format("[height<=720]"), ext="mp4"),
    _op("v7", "480p", "480p",
        fmt=V.format("[height<=480]"), ext="mp4"),
    _op("v8", "360p", "360p",
        fmt=V.format("[height<=360]"), ext="mp4"),
    _op("v9", "240p", "240p",
        fmt=V.format("[height<=240]"), ext="mp4"),
    _op("v0", "144p  (menor resolução)", "144p  (lowest resolution)",
        fmt=V.format("[height<=144]"), ext="mp4"),

    _op("a1", "MP3  máxima qualidade  (VBR 0)", "MP3  max quality  (VBR 0)",
        ext="mp3", audio=True, aq="0"),
    _op("a2", "MP3  320kbps", "MP3  320kbps", ext="mp3", audio=True, aq="320K"),
    _op("a3", "MP3  192kbps", "MP3  192kbps", ext="mp3", audio=True, aq="192K"),
    _op("a4", "MP3  128kbps", "MP3  128kbps", ext="mp3", audio=True, aq="128K"),
    _op("a5", "MP3  64kbps  (menor arquivo)", "MP3  64kbps  (smallest file)",
        ext="mp3", audio=True, aq="64K"),
    _op("a6", "M4A / AAC  (padrão Apple)", "M4A / AAC  (Apple standard)",
        ext="m4a", audio=True, aq="0"),
    _op("a7", "Opus  (menor tamanho)", "Opus  (smallest size)",
        ext="opus", audio=True, aq="0"),
    _op("a8", "FLAC  (lossless)", "FLAC  (lossless)", ext="flac", audio=True, aq="0"),
    _op("a9", "WAV  (sem compressão)", "WAV  (uncompressed)", ext="wav", audio=True, aq="0"),
    _op("a0", "ALAC  (lossless Apple)", "ALAC  (Apple lossless)",
        ext="alac", audio=True, aq="0"),
    _op("ab", "MP3 + capa do álbum", "MP3 + album art",
        ext="mp3", audio=True, aq="0",
        extra=["--embed-thumbnail", "--embed-metadata"]),
    _op("ac", "Melhor áudio original  (sem conversão)", "Best original audio  (no conversion)",
        fmt="bestaudio/best", raw=True),
    _op("ad", "Vorbis / OGG", "Vorbis / OGG", ext="vorbis", audio=True, aq="0"),

    _op("k1", "MKV  (sem reencode, original)", "MKV  (no reencoding)",
        fmt="bestvideo+bestaudio", ext="mkv", remux=True),
    _op("k2", "WebM  (nativo web)", "WebM  (web native)",
        fmt="bestvideo[ext=webm]+bestaudio[ext=webm]/bestvideo+bestaudio", ext="webm"),
    _op("k3", "MOV  (Apple / Final Cut)", "MOV  (Apple / Final Cut)",
        fmt="bestvideo+bestaudio", ext="mov", remux=True),

    _op("c1", "H.264 / AVC  (mais compatível)", "H.264 / AVC  (most compatible)",
        fmt="bestvideo[height<=1080][vcodec~=avc]+bestaudio/" + V.format("[height<=1080]"),
        ext="mp4"),
    _op("c2", "AV1  (compressão moderna)", "AV1  (modern compression)",
        fmt="bestvideo[height<=1080][vcodec~=av01]+bestaudio/" + V.format("[height<=1080]"),
        ext="mp4"),
    _op("c3", "VP9", "VP9",
        fmt="bestvideo[height<=1080][vcodec~=vp9]+bestaudio/" + V.format("[height<=1080]"),
        ext="mp4"),
    _op("c4", "HEVC / H.265", "HEVC / H.265",
        fmt="bestvideo[height<=1080][vcodec~=hev]+bestaudio/" + V.format("[height<=1080]"),
        ext="mp4"),

    _op("s1", "Playlist inteira — melhor vídeo", "Full playlist — best video",
        fmt="bestvideo+bestaudio", ext="mp4", playlist=True),
    _op("s2", "Playlist inteira — MP3", "Full playlist — MP3",
        ext="mp3", audio=True, aq="0", playlist=True),
    _op("s3", "Vídeo + legendas embutidas  (PT/EN)", "Video + embedded subtitles  (PT/EN)",
        fmt="bestvideo+bestaudio", ext="mkv", remux=True,
        extra=SUB_FLAGS + ["--embed-subs"]),
    _op("s4", "Vídeo + capítulos e metadados", "Video + chapters and metadata",
        fmt="bestvideo+bestaudio", ext="mkv", remux=True,
        extra=["--embed-chapters", "--embed-metadata"]),
    _op("s5", "Somente a capa / thumbnail  (JPG)", "Thumbnail only  (JPG)",
        ext="jpg", thumb=True),
    _op("s6", "Somente legendas  (PT/EN)", "Subtitles only  (PT/EN)",
        subs=True),
    _op("s7", "Pior qualidade  (menor arquivo)", "Worst quality  (smallest file)",
        fmt="worst*[ext=mp4]/worst*", ext="mp4"),

    _op("t1", "Transcrição em MD  [00:00:00]", "Transcript as MD  [00:00:00]",
        subs=True, extra=TR_FLAGS, transcr="md"),
    _op("t2", "Transcrição em TXT  [00:00:00]", "Transcript as TXT  [00:00:00]",
        subs=True, extra=TR_FLAGS, transcr="txt"),
    _op("t3", "Transcrição em JSON", "Transcript as JSON",
        subs=True, extra=TR_FLAGS, transcr="json"),
    _op("t4", "Vídeo + transcrição MD", "Video + transcript MD",
        fmt="bestvideo+bestaudio", ext="mp4",
        extra=SUB_FLAGS + TR_FLAGS, transcr="md"),
    _op("t5", "Vídeo + transcrição TXT", "Video + transcript TXT",
        fmt="bestvideo+bestaudio", ext="mp4",
        extra=SUB_FLAGS + TR_FLAGS, transcr="txt"),
    _op("t6", "Vídeo + transcrição JSON", "Video + transcript JSON",
        fmt="bestvideo+bestaudio", ext="mp4",
        extra=SUB_FLAGS + TR_FLAGS, transcr="json"),
]

EXTRAS = [
    _op("e1", "60fps garantido  (1080p)", "Guaranteed 60fps  (1080p)",
        fmt="bestvideo[height<=1080][fps>=50]+bestaudio/" + V.format("[height<=1080]"),
        ext="mp4"),
    _op("e2", "HDR  (quando existir)", "HDR  (when available)",
        fmt="bestvideo[dynamic_range!=SDR]+bestaudio/bestvideo+bestaudio", ext="mkv"),
    _op("e3", "Sem patrocínio  (SponsorBlock)", "No sponsors  (SponsorBlock)",
        fmt="bestvideo+bestaudio", ext="mp4",
        extra=["--sponsorblock-remove", "all"]),
    _op("e4", "Dividir por capítulos", "Split by chapters",
        fmt="bestvideo+bestaudio", ext="mp4", extra=["--split-chapters"]),
    _op("e5", "Live desde o início", "Live from the start",
        fmt="bestvideo+bestaudio", ext="mp4", extra=["--live-from-start"]),
    _op("e6", "GIF animado", "Animated GIF",
        fmt="bestvideo[height<=480]+bestaudio/best", ext="gif", recode=True,
        extra=["--postprocessor-args", "VideoConvertor:-an"]),
    _op("e7", "AIFF  (lossless)", "AIFF  (lossless)",
        fmt="bestaudio/best", ext="aiff", recode=True),
    _op("e8", "MKA  (áudio em Matroska)", "MKA  (Matroska audio)",
        fmt="bestaudio/best", ext="mka", recode=True,
        extra=["--postprocessor-args", "VideoConvertor:-vn"]),
    _op("e9", "AVI  (legado)", "AVI  (legacy)",
        fmt="bestvideo+bestaudio", ext="avi", remux=True),
    _op("e0", "FLV  (legado)", "FLV  (legacy)",
        fmt="bestvideo+bestaudio", ext="flv", remux=True),
    _op("ea", "Capa / thumbnail em PNG", "Thumbnail as PNG", ext="png", thumb=True),
    _op("eb", "Capa / thumbnail em WebP", "Thumbnail as WebP", ext="webp", thumb=True),
    _op("ec", "Legendas em SRT", "Subtitles as SRT", ext="srt", subs=True),
    _op("ed", "Legendas em VTT", "Subtitles as VTT", ext="vtt", subs=True),
    _op("ee", "Legendas em ASS", "Subtitles as ASS", ext="ass", subs=True),
    _op("ef", "Legendas em LRC  (letra)", "Subtitles as LRC  (lyrics)",
        ext="lrc", subs=True),
    _op("eg", "Só os metadados  (.info.json)", "Metadata only  (.info.json)",
        meta=True, extra=["--write-info-json"]),
    _op("eh", "Só a descrição  (.description)", "Description only  (.description)",
        meta=True, extra=["--write-description"]),
    _op("ei", "Comentários  (.info.json)", "Comments  (.info.json)",
        meta=True, extra=["--write-comments", "--write-info-json"]),
    _op("ej", "Playlist — áudio original", "Playlist — original audio",
        fmt="bestaudio/best", raw=True, playlist=True),
]

GALERIA = [
    _op("g1", "Galeria completa", "Full gallery", motor="gallery"),
    _op("g2", "Só as 10 primeiras", "First 10 only", motor="gallery", faixa="1-10"),
    _op("g3", "Só as 50 primeiras", "First 50 only", motor="gallery", faixa="1-50"),
    _op("g4", "Galeria + metadados  (.json)", "Gallery + metadata  (.json)",
        motor="gallery", extra=["--write-metadata"]),
    _op("g5", "Galeria em ZIP", "Gallery as ZIP", motor="gallery", extra=["--zip"]),
    _op("g6", "Galeria em CBZ  (mangá / HQ)", "Gallery as CBZ  (manga / comics)",
        motor="gallery", extra=["--cbz"]),
    _op("g7", "Ignorar arquivos pequenos  (< 100 KB)", "Skip small files  (< 100 KB)",
        motor="gallery", extra=["--filesize-min", "100k"]),
    _op("g8", "Refazer, sobrescrevendo o que já baixou", "Redo, overwriting what is there",
        motor="gallery", extra=["--no-skip"]),
]

SECOES_GALERIA = [("sec_g", [op["id"] for op in GALERIA])]


def _tem_combinado(fmt):
    return any(alt == "best" or alt.startswith(("best[", "best*"))
               for alt in fmt.split("/"))


def _com_fallback(fmt):
    if not fmt or fmt.startswith("worst") or _tem_combinado(fmt):
        return fmt
    return fmt + "/best"

for _op_ in OPCOES + EXTRAS:
    if not (_op_["audio"] or _op_["raw"] or _op_["thumb"] or _op_["subs"]
            or _op_["meta"]) and _op_.get("fmt"):
        _op_["fmt"] = _com_fallback(_op_["fmt"])

TODAS = OPCOES + EXTRAS + GALERIA

RECOMENDADOS = [
    ("1", "v5"),
    ("2", "a1"),
    ("3", "a2"),
    ("4", "v3"),
    ("5", "v1"),
    ("6", "v6"),
    ("7", "a8"),
    ("8", "s2"),
]

SECOES = [
    ("sec_v", ["v1","v3","v4","v5","v6","v7","v8"]),
    ("sec_a", ["a1","a2","a6","a8","a9","ab","ac"]),
    ("sec_k", ["k1","k2"]),
    ("sec_c", ["c1"]),
    ("sec_s", ["s1","s2","s3","s4","s5","s6"]),
    ("sec_t", ["t1","t2","t3","t4","t5","t6"]),
]

SECOES_EXTRA = [
    ("sec_ev", ["e1","e2","e3","e4","e5"]),
    ("sec_ek", ["e6","e7","e8","e9","e0"]),
    ("sec_et", ["ea","eb","ec","ed","ee","ef"]),
    ("sec_em", ["eg","eh","ei","ej"]),
    ("sec_xv", ["v2","v9","v0","s7"]),
    ("sec_xk", ["k3","c2","c3","c4"]),
    ("sec_xa", ["a3","a4","a5","a7","a0","ad"]),
]

N_FORMATOS = sum(len(ids) for _, ids in SECOES)
N_EXTRAS   = sum(len(ids) for _, ids in SECOES_EXTRA)


def lbl(op):
    return op["label_en"] if LINGUA == "en" else op["label"]


def _cor_op(op):
    if op["motor"] == "gallery" or op["thumb"] or op["subs"] or op["meta"]:
        return CY
    if op["audio"] or (op["fmt"] or "").startswith("bestaudio"):
        return GR
    return RD


def _rotulo(txt):
    nome, _, resto = txt.partition("  (")
    return f"{WT}{nome}{R}" + (f"  {DM}({resto}{R}" if resto else "")


MISTOS = ("--embed-subs", "--embed-chapters", "--embed-thumbnail")


def _chave(op, rotulo):
    cor = _cor_op(op)
    misto = cor != CY and (op["transcr"] or any(f in op["extra"] for f in MISTOS))
    if not misto:
        return f"{cor}{BD}{rotulo}{R}"
    meio = len(rotulo) // 2
    return f"{cor}{BD}{rotulo[:meio]}{CY}{rotulo[meio:]}{R}"


def _legenda():
    return (f"  {RD}■ {t('leg_v')}   {GR}■ {t('leg_a')}   {CY}■ {t('leg_o')}"
            f"   {RD}■{CY}■ {t('leg_m')}{R}")

def limpar():
    os.system("cls" if os.name == "nt" else "clear")

def _getch(setas=False):
    try:
        import msvcrt
        ch = msvcrt.getwch()
        if ch in ("\x00", "\xe0"):
            seg = msvcrt.getwch()
            if not setas:
                return ""
            return {"M": "\r", "P": "\r", "K": "p", "H": "p"}.get(seg, "")
        if ch == "\x03":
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

def tecla_menu(prefixos=""):
    ch = _getch()
    if ch in ("\r", "\n"):
        print()
        return ""
    if not ch or not ch.isprintable():
        return None
    ch = ch.lower()
    if ch in prefixos:
        print(ch, end="", flush=True)
        ch2 = _getch()
        if not ch2 or not ch2.isprintable():
            print()
            return None
        print(ch2)
        return ch + ch2.lower()
    print(ch)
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


def menu_recomendados(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  {t('recomendados')}{R}  {DM}{t('rec_sub')}{R}")
    print(_legenda() + "\n")
    for tecla, oid in RECOMENDADOS:
        print(f"  {_chave(mapa[oid], f'[{tecla}]')}  {WT}{lbl(mapa[oid])}{R}")
    print(f"\n  {YL}{BD}[t]{R}  {WT}{t('ver_todos')}{R}  {DM}({N_FORMATOS}){R}")
    print(f"  {YL}{BD}[g]{R}  {WT}{t('galeria_menu')}{R}  {DM}({len(GALERIA)}) {t('galeria_sub')}{R}")
    print(f"  {YL}{BD}[x]{R}  {_rotulo(t('personalizado_menu'))}")
    print(f"  {YL}{BD}[c]{R}  {_rotulo(t('transc_menu'))}")
    print(f"  {YL}{BD}[w]{R}  {WT}{t('sites_menu')}{R}  {DM}({TOTAL_SITES}){R}")
    print(f"  {YL}{BD}[i]{R}  {WT}{t('dep_menu')}{R}  {_status_deps_curto()}")
    print(f"  {YL}{BD}[d]{R}  {WT}{t('dicas')}{R}")
    print(f"  {YL}{BD}[l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[q]{R}  {WT}{t('sair')}{R}\n")


ANSI = re.compile(r"\x1b\[[0-9;]*m")
MAX_LADO_A_LADO = 8


def _visivel(txt):
    return len(ANSI.sub("", txt))


def _bloco_secao(mapa, sec_key, ids):
    linhas = [f"{MG}{BD}{t(sec_key)}{R}"]
    for oid in ids:
        op = mapa[oid]
        rotulo = "[" + op["id"].rjust(2) + "]"
        linhas.append(f"  {_chave(op, rotulo)}  {WT}{lbl(op)}{R}")
    return linhas


def _imprime_secoes(mapa, secoes):
    blocos = [_bloco_secao(mapa, k, ids) for k, ids in secoes]
    i = 0
    while i < len(blocos):
        atual = blocos[i]
        prox  = blocos[i + 1] if i + 1 < len(blocos) else None
        if prox and len(atual) <= MAX_LADO_A_LADO and len(prox) <= MAX_LADO_A_LADO:
            larg = max(_visivel(l) for l in atual) + 4
            for j in range(max(len(atual), len(prox))):
                esq = atual[j] if j < len(atual) else ""
                dir = prox[j]  if j < len(prox)  else ""
                print(esq + " " * (larg - _visivel(esq)) + dir)
            i += 2
        else:
            for linha in atual:
                print(linha)
            i += 1
        print()


def menu_todos(mapa):
    limpar()
    header()
    print(f"{DM}  {t('prefixos')}{R}")
    print(_legenda() + "\n")
    _imprime_secoes(mapa, SECOES)
    print(f"  {YL}{BD}[ e]{R}  {WT}{t('extras_menu')}{R}  {DM}({N_EXTRAS})  {t('extras_sub')}{R}")
    print(f"  {YL}{BD}[ g]{R}  {WT}{t('galeria_menu')}{R}  {DM}({len(GALERIA)})  {t('galeria_sub')}{R}")
    print(f"  {YL}{BD}[ r]{R}  {WT}{t('voltar_rec')}{R}")
    print(f"  {YL}{BD}[ x]{R}  {_rotulo(t('personalizado_menu'))}")
    print(f"  {YL}{BD}[ w]{R}  {WT}{t('sites_menu')}{R}  {DM}({TOTAL_SITES}){R}")
    print(f"  {YL}{BD}[ i]{R}  {WT}{t('dep_menu')}{R}  {_status_deps_curto()}")
    print(f"  {YL}{BD}[ d]{R}  {WT}{t('dicas')}{R}")
    print(f"  {YL}{BD}[ l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}{t('sair')}{R}\n")


def menu_extras(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  {t('extras_menu')}{R}  {DM}{t('extras_sub')}{R}")
    print(f"{DM}  {t('extras_prefixos')}{R}")
    print(_legenda() + "\n")
    _imprime_secoes(mapa, SECOES_EXTRA)
    print(f"  {YL}{BD}[ t]{R}  {WT}{t('voltar_todos')}{R}")
    print(f"  {YL}{BD}[ r]{R}  {WT}{t('voltar_rec')}{R}")
    print(f"  {YL}{BD}[ d]{R}  {WT}{t('dicas')}{R}")
    print(f"  {YL}{BD}[ l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}{t('sair')}{R}\n")


def menu_galeria(mapa):
    limpar()
    header()
    print(f"{YL}{BD}  {t('galeria_titulo')}{R}  {DM}{t('galeria_sub')}{R}")
    print(f"{DM}  {t('galeria_prefixos')}{R}")
    print(f"{DM}  {t('galeria_pasta')}{R}\n")
    if not achar_gallerydl():
        print(_paragrafo("✘ " + t("gdl_missing"), RD + BD) + "\n")
    _imprime_secoes(mapa, SECOES_GALERIA)
    print(f"  {YL}{BD}[ c]{R}  {WT}{t('galeria_cookies')}{R}")
    print(f"  {YL}{BD}[ w]{R}  {WT}{t('galeria_sites')}{R}  {DM}({TOTAL_SITES_GDL}){R}")
    print(f"  {YL}{BD}[ i]{R}  {WT}{t('dep_menu')}{R}  {_status_deps_curto()}")
    print(f"  {YL}{BD}[ t]{R}  {WT}{t('voltar_todos')}{R}")
    print(f"  {YL}{BD}[ r]{R}  {WT}{t('voltar_rec')}{R}")
    print(f"  {YL}{BD}[ d]{R}  {WT}{t('dicas')}{R}")
    print(f"  {YL}{BD}[ l]{R}  {WT}{t('idioma')}{R}")
    print(f"  {YL}{BD}[ p]{R}  {WT}{t('mudar_pasta')}{R}")
    print(f"  {YL}{BD}[ q]{R}  {WT}{t('sair')}{R}\n")


def construir_galeria_cookies():
    NAVS = [("1", "Chrome", "chrome"), ("2", "Edge", "edge"),
            ("3", "Firefox", "firefox"), ("4", "Brave", "brave")]
    print()
    print(_paragrafo(t("cookies_nota"), DM))
    time.sleep(1.5)
    escolha = _menu_escolha(t("cookies_titulo"), NAVS)
    if not isinstance(escolha, tuple) or escolha[0] == "__extra__":
        return None
    tecla, rotulo, navegador = escolha
    return _op("gc", f"Galeria completa · logado ({rotulo})",
               f"Full gallery · logged in ({rotulo})",
               motor="gallery", cookies=navegador)


def menu_dicas():
    while True:
        limpar()
        header()
        titulo = "  💡 Dicas de uso" if LINGUA == "pt" else "  💡 Tips & Help"
        print(f"{YL}{BD}{titulo}{R}\n")
        numeros = {"formatos": N_FORMATOS, "extras": N_EXTRAS,
                   "galeria": len(GALERIA), "sites": TOTAL_SITES,
                   "sites_img": TOTAL_SITES_GDL}
        for secao, linhas in DICAS[LINGUA]:
            print(f"{MG}{BD}  {secao}{R}")
            for linha in linhas:
                if "{" in linha:
                    try:
                        linha = linha.format(**numeros)
                    except (KeyError, IndexError, ValueError):
                        pass
                print(f"  {WT}{linha}{R}")
            print()
        print(f"  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        if tecla_menu() in ("v", ""):
            return


def menu_idioma():
    global LINGUA
    limpar()
    header()
    print(f"\n  {CY}{BD}{t('escolha_idioma')}{R}\n")
    print(f"  {YL}{BD}[1]{R}  {WT}Português (PT-BR){R}")
    print(f"  {YL}{BD}[2]{R}  {WT}English{R}")
    print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
    print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
    escolha = tecla_menu()
    if escolha == "1":
        LINGUA = "pt"
    elif escolha == "2":
        LINGUA = "en"


MARCA_QUEBRADO = "(CURRENTLY BROKEN)"

_SITES_CACHE = {}


def _sites_embutidos():
    return [tok.replace("~", " ") for tok in SITES_RAW.split()]


def _sites_do_ytdlp():
    try:
        r = subprocess.run([_ytdlp_cmd(), "--list-extractors"],
                           capture_output=True, text=True,
                           encoding="utf-8", errors="replace", timeout=90)
    except (OSError, subprocess.SubprocessError):
        return []
    saida, vistos = [], set()
    for linha in r.stdout.splitlines():
        linha = linha.strip()
        if not linha or linha.endswith(MARCA_QUEBRADO) or linha in vistos:
            continue
        vistos.add(linha)
        saida.append(linha)
    return saida


def _sites_do_gallerydl():
    try:
        r = subprocess.run([_gallerydl_cmd(), "--list-extractors"],
                           capture_output=True, text=True,
                           encoding="utf-8", errors="replace", timeout=90)
    except (OSError, subprocess.SubprocessError):
        return []
    achados = set()
    for linha in r.stdout.splitlines():
        if "Category: " in linha:
            cat = linha.split("Category: ", 1)[1].split(" ")[0].strip()
            if cat:
                achados.add(cat)
    return sorted(achados, key=str.lower)


def carregar_sites(motor="ytdlp"):
    if motor not in _SITES_CACHE:
        if motor == "gallery":
            ao_vivo, embutida = _sites_do_gallerydl(), SITES_GDL_RAW.split()
        else:
            ao_vivo, embutida = _sites_do_ytdlp(), _sites_embutidos()
        _SITES_CACHE[motor] = (ao_vivo, True) if ao_vivo else (embutida, False)
    return _SITES_CACHE[motor]


def menu_sites(motor="ytdlp"):
    limpar()
    header()
    print(f"{DM}  {t('sites_carregando')}{R}", flush=True)
    sites, ao_vivo = carregar_sites(motor)
    if motor == "gallery":
        prog, versao, titulo = "gallery-dl", SITES_GDL_VERSAO, t("galeria_sites")
    else:
        prog, versao, titulo = "yt-dlp", SITES_VERSAO, t("sites_titulo")
    fonte = (f"{t('sites_fonte_yt')} {prog}" if ao_vivo
             else f"{t('sites_fonte_emb')} {prog} {versao}")

    normais = [s for s in sites if not _adulto(s)]
    ocultos = [s for s in sites if _adulto(s)]
    oculto  = False
    POR_PAG, COLS, LARG = 30, 3, 25
    filtro, pag = "", 0
    while True:
        lista = ocultos if oculto else normais
        base = [s for s in lista if filtro.lower() in s.lower()] if filtro else lista
        total   = len(base)
        paginas = max(1, (total + POR_PAG - 1) // POR_PAG)
        pag     = max(0, min(pag, paginas - 1))

        limpar()
        header()
        cab = f"{MG}{BD}  {titulo}{R}"
        if oculto:
            cab += f"  {DM}· {t('sites_ocultos_titulo')}{R}"
        cab += f"  {DM}({total} {t('sites_total')}){R}"
        if filtro:
            cab += f"  {DM}·{R}  {DM}{t('sites_filtro')}: {WT}{filtro}{R}"
        print(cab)
        print(f"  {DM}{fonte}{R}\n")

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
                        nome = bloco[idx]
                        if len(nome) > LARG - 1:
                            nome = nome[:LARG - 2] + "…"
                        cels.append(f"{WT}{nome:<{LARG}}{R}")
                print("  " + "".join(cels))
            print()

        print(f"  {DM}{t('sites_pagina')} {pag + 1}/{paginas}{R}")
        print(f"  {YL}{t('sites_nav')}{R}")
        print(f"  {DM}{t('sites_ocultos_volta' if oculto else 'sites_ocultos')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        ch = _getch(setas=True)
        if ch in ("v", "V"):
            print()
            return
        elif ch in ("\r", "\n", " "):
            pag = (pag + 1) % paginas
        elif ch in ("p", "P"):
            pag = (pag - 1) % paginas
        elif ch in ("o", "O"):
            oculto, filtro, pag = not oculto, "", 0
        elif ch == "/":
            print("/", end="", flush=True)
            filtro, pag = input().strip(), 0


def seletor_modo():

    while True:
        limpar()
        header()
        print(f"\n  {CY}{BD}{t('modo_titulo')}{R}\n")
        print(f"  {YL}{BD}[1]{R}  {WT}{t('modo_solo')}{R}")
        print(f"  {YL}{BD}[2]{R}  {WT}{t('modo_multi')}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        raw = tecla_menu()

        if raw == "v":
            return None
        if raw in ("1", "2"):
            tipo = "multi" if raw == "2" else "solo"
            break

    pausa = "manual"
    if tipo == "solo":
        while True:
            limpar()
            header()
            print(f"\n  {CY}{BD}{t('pausa_titulo')}{R}\n")
            print(f"  {YL}{BD}[1]{R}  {WT}{t('pausa_manual')}{R}")
            print(f"  {YL}{BD}[2]{R}  {WT}{t('pausa_auto')}{R}")
            print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
            print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
            raw2 = tecla_menu()

            if raw2 == "v":
                return None
            if raw2 in ("1", "2"):
                pausa = "auto" if raw2 == "2" else "manual"
                break

    return {"tipo": tipo, "pausa": pausa}


def _menu_escolha(titulo, itens, extra=None):
    while True:
        limpar()
        header()
        print(f"\n  {CY}{BD}{titulo}{R}\n")
        for tecla, txt, _ in itens:
            print(f"  {YL}{BD}[{tecla}]{R}  {WT}{txt}{R}")
        for tecla, txt in (extra or []):
            print(f"  {YL}{BD}[{tecla}]{R}  {WT}{txt}{R}")
        print(f"\n  {YL}{BD}[v]{R}  {WT}{t('voltar')}{R}\n")
        print(f"  {CY}{t('opcao')}:{R} ", end="", flush=True)
        raw = tecla_menu()
        if raw == "v":
            return "voltar"
        achados = [it for it in itens if it[0] == raw]
        if achados:
            return achados[0]
        if extra and raw in [e[0] for e in extra]:
            return ("__extra__", raw)


def construir_transcricao(mapa):
    MODOS = [("1", t("transc_so"), "so"), ("2", t("transc_video"), "video")]
    escolha = _menu_escolha(t("transc_oq"), MODOS)
    if not isinstance(escolha, tuple):
        return None
    modo = escolha[2]
    amostra = t("transc_amostra")
    TIPOS = [("1", f"MD   {amostra}", "md"),
             ("2", f"TXT  {amostra}", "txt"),
             ("3", "JSON", "json")]
    escolha = _menu_escolha(t("transc_tipo"), TIPOS)
    if not isinstance(escolha, tuple):
        return None
    ids = {"so": ("t1", "t2", "t3"), "video": ("t4", "t5", "t6")}[modo]
    op = mapa[ids[int(escolha[0]) - 1]]
    return escolher_qualidade(op) if modo == "video" else op


def escolher_qualidade(op):
    RES = [("1", "4K  (2160p)", 2160), ("2", "2K  (1440p)", 1440),
           ("3", "1080p", 1080), ("4", "720p", 720),
           ("5", "480p", 480), ("6", "360p", 360),
           ("7", t("cust_sem_limite"), None)]
    escolha = _menu_escolha(t("cust_titulo_res"), RES)
    if not isinstance(escolha, tuple):
        return None
    altura, res_txt = escolha[2], (escolha[1].split()[0] if escolha[2] else "")
    FPS = [("1", t("qual_fps60"), "[fps>=50]"), ("2", t("qual_fps30"), "[fps<=30]"),
           ("3", t("cust_codec_any"), "")]
    escolha = _menu_escolha(t("qual_titulo_fps"), FPS)
    if not isinstance(escolha, tuple):
        return None
    fp, fps_txt = escolha[2], ("60fps" if escolha[0] == "1" else "30fps" if escolha[0] == "2" else "")
    h = f"[height<={altura}]" if altura else ""
    degraus = [f"bestvideo{h}{fp}+bestaudio", f"bestvideo{h}+bestaudio", "best"]
    extra = " · ".join(x for x in (res_txt, fps_txt) if x)
    novo = dict(op, fmt="/".join(dict.fromkeys(degraus)))
    if extra:
        novo["label"]    = f"{op['label']} · {extra}"
        novo["label_en"] = f"{op['label_en']} · {extra}"
    return novo


def construir_personalizado():
    RES = [
        ("1", "8K  (4320p)", 4320), ("2", "4K  (2160p)", 2160),
        ("3", "2K  (1440p)", 1440), ("4", "1080p", 1080),
        ("5", "720p", 720),         ("6", "480p", 480),
        ("7", "360p", 360),         ("8", "240p", 240),
        ("9", "144p", 144),
    ]
    escolha = _menu_escolha(t("cust_titulo_res"), RES, [("0", t("cust_sem_limite"))])
    if not isinstance(escolha, tuple):
        return None
    if escolha[0] == "__extra__":
        altura, res_txt = None, ""
    else:
        altura, res_txt = escolha[2], escolha[1].split()[0] + " " + t("cust_max")

    COD = [
        ("1", "H.264 / AVC", "avc"), ("2", "AV1", "av01"),
        ("3", "VP9", "vp9"),         ("4", "HEVC / H.265", "hev"),
        ("5", t("cust_codec_any"), None),
    ]
    escolha = _menu_escolha(t("cust_titulo_codec"), COD)
    if not isinstance(escolha, tuple) or escolha[0] == "__extra__":
        return None
    codec, cod_txt = escolha[2], (escolha[1] if escolha[2] else "")

    FPS = [("1", "60 fps+", 50), ("2", "30 fps+", 30),
           ("3", t("cust_codec_any"), None)]
    escolha = _menu_escolha(t("cust_titulo_fps"), FPS)
    if not isinstance(escolha, tuple) or escolha[0] == "__extra__":
        return None
    fps_val = escolha[2]
    fps_txt = escolha[1] if fps_val else ""

    CONT = [("1", "MP4", "mp4"), ("2", "MKV", "mkv"),
            ("3", "WebM", "webm"), ("4", "MOV", "mov")]
    escolha = _menu_escolha(t("cust_titulo_cont"), CONT)
    if not isinstance(escolha, tuple) or escolha[0] == "__extra__":
        return None
    container = escolha[2]

    h   = f"[height<={altura}]" if altura else ""
    vc  = f"[vcodec~={codec}]" if codec else ""
    fp  = f"[fps>={fps_val}]" if fps_val else ""
    degraus = [f"bestvideo{h}{vc}{fp}+bestaudio", f"bestvideo{h}+bestaudio", "best"]
    fmt = "/".join(dict.fromkeys(degraus))

    partes = [p for p in (res_txt, cod_txt, fps_txt, container.upper()) if p]
    label  = " · ".join(partes)

    limpar()
    header()
    print(f"\n  {CY}{BD}{t('cust_resumo')}:{R}  {WT}{label}{R}\n")
    print(_paragrafo(t("cust_nota_queda"), DM))
    print(f"\n  {DM}-f {fmt}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")

    return _op("cx", label, label, fmt=fmt, ext=container,
               remux=container in ("mkv", "mov"))


def _msg_falta(op):
    return t("gdl_missing") if op["motor"] == "gallery" else t("ytdlp_missing")


def _rotulo_compat(estado, op):
    if estado is None:
        return f"{RD}{BD}✘ {_msg_falta(op)}{R}"
    if estado:
        return f"{GR}{BD}✔ {t('compat_ok')}{R}"
    return f"{YL}{BD}⚠ {t('compat_no')}{R}"


def pedir_urls(op):
    urls    = []
    estados = {}
    while True:
        limpar()
        header()
        print(f"{CY}{BD}  {t('conf_formato')}: {WT}{lbl(op)}{R}\n")
        print(f"{CY}  {t('urls_prompt')}{R}")
        print(f"  {DM}\033[32m({t('urls_verificar')}){R}")
        print(f"  {DM}({t('urls_voltar')}){R}\n")
        for i, u in enumerate(urls, 1):
            print(f"  {YL}{BD}[{i}]{R} {WT}{u}{R}")
            if i in estados:
                print(f"      {_rotulo_compat(estados[i], op)}")
        print(f"  {YL}{BD}[{len(urls) + 1}]{R} ", end="")
        linha = input().strip()

        if linha.lower() == "v":
            return None
        if linha.lower() == "c":
            if urls:
                verificar_urls(op, urls, estados)
            continue
        if not linha:
            break
        urls.append(linha)

    if not urls:
        print(f"\n  {RD}{t('nenhuma_url')}{R}")
        time.sleep(1.2)
    return urls


def mudar_pasta():
    global DOWNLOADS
    limpar()
    header()
    print(f"\n{CY}  {t('nova_pasta')}{R} ", end="")
    nova = input().strip().strip('"').strip("\'").strip()
    if nova:
        nova = os.path.expandvars(os.path.expanduser(nova))
    if nova and os.path.isdir(nova):
        DOWNLOADS = nova
        print(f"{GR}  {t('pasta_alterada')}: {nova}{R}")
    elif nova:
        print(f"{RD}  {t('pasta_nao_found')}{R}")
    input(f"\n{YL}  {t('enter_menu')}{R}")


def _build_cmd_galeria(op, url):
    cmd = [_gallerydl_cmd(), "-d", DOWNLOADS, "--sleep-request", "0.5"]
    if op["faixa"]:
        cmd += ["--range", op["faixa"]]
    if op["cookies"]:
        cmd += ["--cookies-from-browser", op["cookies"]]
    return cmd + op["extra"] + [url]


def _build_cmd(op, url):
    if op["motor"] == "gallery":
        return _build_cmd_galeria(op, url)
    yt             = _ytdlp_cmd()
    ff             = _ffmpeg_loc()
    saida          = os.path.join(DOWNLOADS, "%(title)s.%(ext)s")
    saida_playlist = os.path.join(
        DOWNLOADS,
        "%(playlist&{}|)s/%(playlist_index&{:02d} - |)s%(title)s.%(ext)s")
    plflag         = "--yes-playlist" if op["playlist"] else "--no-playlist"
    if op["transcr"]:
        saida = os.path.join(DOWNLOADS, "%(title).80s", "%(title).80s.%(ext)s")
    out            = saida_playlist if op["playlist"] else saida

    if op["meta"]:
        return [yt,"--skip-download",plflag,"-o",saida]+op["extra"]+[url]
    if op["thumb"]:
        return [yt,*ff,"--write-thumbnail","--skip-download",
                "--convert-thumbnails",op["ext"],plflag,"-o",saida,url]
    if op["subs"]:
        cmd = [yt,*ff,"--skip-download",*SUB_FLAGS]
        if op["ext"]:
            cmd += ["--convert-subs",op["ext"]]
        return cmd+[plflag,"-o",saida]+op["extra"]+[url]
    if op["raw"]:
        return [yt,*ff,"-f",op["fmt"],plflag,"-o",out]+op["extra"]+[url]
    if op["audio"]:
        return [yt,*ff,"-x","--audio-format",op["ext"],
                "--audio-quality",op["aq"],plflag,"-o",out]+op["extra"]+[url]
    if op["recode"]:
        return [yt,*ff,"-f",op["fmt"],"--recode-video",op["ext"],
                plflag,"-o",out]+op["extra"]+[url]
    cmd = [yt,*ff,"-f",op["fmt"],"--merge-output-format",op["ext"]]
    if op["remux"]:
        cmd += ["--remux-video",op["ext"]]
    return cmd+[plflag,"-o",out]+op["extra"]+[url]


MAX_CHECAGENS = 4


def _cmd_checar(op, url):
    if op["motor"] == "gallery":
        return [_gallerydl_cmd(), "--simulate", "--range", "1", url]
    if op["subs"] or op["thumb"]:
        sel = None
    elif op["audio"] or op["raw"]:
        sel = op["fmt"] or "bestaudio"
    else:
        sel = op["fmt"]

    cmd = [_ytdlp_cmd(), "--simulate", "--quiet", "--no-warnings", "--no-playlist"]
    if sel:
        cmd += ["-f", sel]
    cmd.append(url)
    return cmd


def verificar_urls(op, urls, estados):
    total  = len(urls)
    flags  = subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0
    fila   = list(enumerate(urls, 1))
    ativos = []
    feitos = 0

    print()
    while fila or ativos:
        while fila and len(ativos) < MAX_CHECAGENS:
            i, url = fila.pop(0)
            try:
                p = subprocess.Popen(_cmd_checar(op, url),
                                     stdout=subprocess.DEVNULL,
                                     stderr=subprocess.DEVNULL,
                                     creationflags=flags)
            except OSError:
                for _i, _p in ativos:
                    try:
                        _p.terminate()
                    except Exception:
                        pass
                for j in range(1, total + 1):
                    estados[j] = None
                return
            ativos.append((i, p))

        for i, p in list(ativos):
            if p.poll() is not None:
                estados[i] = (p.returncode == 0)
                ativos.remove((i, p))
                feitos += 1

        print(f"\r  {DM}⧗ {t('checando')}  {feitos}/{total}{R}   ", end="", flush=True)
        if ativos:
            time.sleep(0.2)
    print()


def _hms(seg):
    seg = int(seg)
    return f"{seg // 3600:02d}:{seg % 3600 // 60:02d}:{seg % 60:02d}"


def _trechos_json3(arq):
    dados  = json.loads(arq.read_text(encoding="utf-8"))
    trechos = []
    for ev in dados.get("events", []):
        texto = "".join(s.get("utf8", "") for s in ev.get("segs", []))
        texto = " ".join(texto.split())
        if texto:
            trechos.append((ev.get("tStartMs", 0) / 1000, texto))
    return trechos


def _converter_transcricoes(op, desde):
    feitos = 0
    if not op["transcr"]:
        return feitos
    vistos = set()
    for arq in sorted(Path(DOWNLOADS).glob("*/*.json3"), key=lambda a: (str(a.parent), len(a.name))):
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
        if op["transcr"] == "json":
            corpo = json.dumps(
                {"titulo": titulo, "idioma": idioma,
                 "trechos": [{"inicio": round(s, 3), "tempo": _hms(s), "texto": x}
                             for s, x in trechos]},
                ensure_ascii=False, indent=2)
        elif op["transcr"] == "md":
            corpo = f"# {titulo}\n\n" + "\n\n".join(
                f"**[{_hms(s)}]** {x}" for s, x in trechos) + "\n"
        else:
            corpo = "\n".join(f"[{_hms(s)}] {x}" for s, x in trechos) + "\n"
        destino = arq.with_suffix("." + op["transcr"])
        destino.write_text(corpo, encoding="utf-8")
        arq.unlink()
        feitos += 1
    return feitos


def baixar_um(op, url, silent=False):
    cmd     = _build_cmd(op, url)
    devnull = subprocess.DEVNULL if silent else None
    inicio  = time.time() - 2
    try:
        subprocess.run(cmd, check=True, stdout=devnull, stderr=devnull)
        if op["transcr"] and not _converter_transcricoes(op, inicio):
            return False
        return True
    except subprocess.CalledProcessError:
        return False
    except OSError:
        return None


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
            print()
            print(_paragrafo("✘ " + _msg_falta(op), RD + BD))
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
                time.sleep(1.5)

    _resumo(erros, total)


def baixar_multi(op, urls):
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
    inicio    = time.time() - 2

    for url in urls:
        cmd = _build_cmd(op, url)
        try:
            p = subprocess.Popen(cmd,
                                 stdout=subprocess.DEVNULL,
                                 stderr=subprocess.DEVNULL,
                                 creationflags=flags)
            pendentes.append((url, p))
        except OSError:
            for _u, _p in pendentes:
                try:
                    _p.terminate()
                except Exception:
                    pass
            print()
            print(_paragrafo("✘ " + _msg_falta(op), RD + BD))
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

    _converter_transcricoes(op, inicio)
    _resumo(erros, total)


def confirmacao(op, urls):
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
        print(f"{CY}  {t('opcao')}:{R} ", end="", flush=True)
        escolha = tecla_menu()

        if escolha is None:
            continue
        if escolha == "":
            baixar_solo(op, urls, "manual")
            return
        elif escolha == "m":
            modo = seletor_modo()
            if modo is None:
                continue
            if modo["tipo"] == "multi":
                baixar_multi(op, urls)
            else:
                baixar_solo(op, urls, modo["pausa"])
            return
        elif escolha == "v":
            return
        else:
            print(f"\n  {RD}{t('invalido')}{R}")
            time.sleep(0.8)


def main():
    mapa     = {op["id"]: op for op in TODAS}
    mapa_rec = {tecla: mapa[oid] for tecla, oid in RECOMENDADOS}
    tela     = "rec"

    while True:
        resolver_binarios()
        if tela == "rec":
            menu_recomendados(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="", flush=True)
            escolha = tecla_menu()

            if not escolha:
                continue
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
            elif escolha == "g":
                tela = "galeria"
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
            elif escolha == "c":
                op = construir_transcricao(mapa)
                if op:
                    urls = pedir_urls(op)
                    if urls:
                        confirmacao(op, urls)
            elif escolha in mapa_rec:
                urls = pedir_urls(mapa_rec[escolha])
                if urls:
                    confirmacao(mapa_rec[escolha], urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                time.sleep(1)

        elif tela == "todos":
            menu_todos(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="", flush=True)
            escolha = tecla_menu(prefixos="vcksat")

            if not escolha:
                continue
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
            elif escolha == "e":
                tela = "extras"
            elif escolha == "g":
                tela = "galeria"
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
                op = mapa[escolha]
                if op["transcr"] and op["fmt"]:
                    op = escolher_qualidade(op)
                if op:
                    urls = pedir_urls(op)
                    if urls:
                        confirmacao(op, urls)
            else:
                print(f"{RD}  {t('invalido')}{R}")
                time.sleep(1)

        elif tela == "galeria":
            menu_galeria(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="", flush=True)
            escolha = tecla_menu(prefixos="g")

            if not escolha:
                continue
            if escolha == "q":
                limpar()
                print(f"{GR}  {t('sair')}!{R}\n")
                sys.exit(0)
            elif escolha == "t":
                tela = "todos"
            elif escolha == "r":
                tela = "rec"
            elif escolha == "w":
                menu_sites("gallery")
            elif escolha == "i":
                menu_dependencias()
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "d":
                menu_dicas()
            elif escolha == "c":
                op = construir_galeria_cookies()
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

        else:
            menu_extras(mapa)
            print(f"{CY}  {t('opcao')}:{R} ", end="", flush=True)
            escolha = tecla_menu(prefixos="evcksa")

            if not escolha:
                continue
            if escolha == "q":
                limpar()
                print(f"{GR}  {t('sair')}!{R}\n")
                sys.exit(0)
            elif escolha == "t":
                tela = "todos"
            elif escolha == "r":
                tela = "rec"
            elif escolha == "p":
                mudar_pasta()
            elif escolha == "l":
                menu_idioma()
            elif escolha == "d":
                menu_dicas()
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
