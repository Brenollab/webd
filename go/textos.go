package main

import (
	"fmt"
	"strings"
)

const (
	R  = "\033[0m"
	BD = "\033[1m"
	DM = "\033[2m"
	RD = "\033[91m"
	GR = "\033[92m"
	YL = "\033[93m"
	CY = "\033[96m"
)

var TXT = map[string]map[string]string{
	"pt": {
		"nao_conheco": "não conheço: {x}",
		"quis_dizer":  "quis dizer {x}?",
		"falhou":      "falhou",
		"convertendo": "convertendo para {x}…",
		"arquivos":    "{n} arquivos",
		"resumo":      "{ok} de {n} ok  ·  {pasta}",
		"pasta_nao":   "essa pasta não existe",
		"falta":       "Falta o {x}. Baixar agora para bin/ (sem admin)? [S/n] ",
		"falta_cli":   "Falta o {x}. Rode:  webd instalar",
		"baixando":    "baixando {x}",
		"pronto":      "{x} pronto",
		"extraindo":   "extraindo…",
		"exe_falhou":  "{x} baixou mas não rodou. Tente de novo.",
		"antivirus": "O {x} sumiu logo após baixar: quase sempre é o Windows Defender " +
			"apagando por engano. Adicione a pasta bin às exclusões e baixe de novo.",
		"sem_win":     "Aqui o webd não baixa o {x}: instale pelo gerenciador de pacotes.",
		"erro_rede":   "falha no download: {x}",
		"hash_errado": "o {x} baixado não bate com a impressão digital (SHA-256) publicada no GitHub: apagado, nada foi instalado",
		"sem_hash":    "não deu para pegar a impressão digital do {x} no GitHub: vai sem conferir",
		"consultando": "consultando versões…",
		"em_dia":      "em dia",
		"nova":        "nova: {x}",
		"ausente":     "não instalado",
		"sem_rede":    "sem resposta",
		"remover_q":   "Apagar a pasta bin ({x})? [s/N] ",
		"removido":    "bin removida",
		"nada":        "nada para fazer",
		"sites_n":     "{n} sites",
		"path_ok":     "pronto: abra um terminal novo e digite  webd",
		"path_ja":     "já está no PATH",
		"path_fora":   "tirado do PATH",
		"inst_em":     "instalando o webd em {x}",
		"inst_atu":    "atualizando o webd de {de} para {v} em {x}  ·  as ferramentas e os ajustes ficam",
		"inst_ja":     "o webd {v} já está instalado em {x}  ·  conferindo se falta alguma coisa",
		"inst_aberto": "não deu para copiar o webd: feche o webd aberto e abra o instalador de novo ({x})",
		"inst_falta":  "alguma ferramenta não baixou: abra um cmd e rode  webd instalar",
		"inst_onde":   "arquivos em {x}  ·  para desinstalar: Configurações do Windows, Aplicativos, webd",
		"enter_fecha": "Enter fecha esta janela",
		"tirar_app":   "Desinstalar o webd e apagar {x}? Seus downloads ficam. [s/N] ",
		"path_aspa": "atenção: há uma aspa sobrando no PATH do Windows, em  {x}  e o cmd ignora tudo depois dela. " +
			"Abra \"Editar as variáveis de ambiente do sistema\", edite o Path e apague a aspa.",
		"path_nix":     "Adicione {x} ao PATH no seu shell.",
		"cancelado":    "cancelado",
		"sem_legenda":  "o vídeo não tem legenda",
		"nao_tem":      "o site não oferece isso nesse link",
		"itens_fora":   "a playlist não tem vídeos com esses números",
		"sem_caps":     "o vídeo não tem capítulos: veio inteiro",
		"coments":      "{n} comentários",
		"so_galeria":   "{x} só vale com galeria",
		"tchau":        "até mais",
		"corte_ruim":   "{x}: o fim do trecho tem de vir depois do começo",
		"so_lista":     "{x} escolhe vídeos de playlist, não vale com galeria",
		"so_corte":     "o trecho {x} só vale com vídeo ou áudio",
		"live_parar":   "Ctrl+C para e guarda",
		"live_nada":    "a live parou antes de gravar alguma coisa",
		"ja_tem":       "você já tem todos. para baixar de novo, apague os arquivos",
		"cookies_nao":  "isso não é um cookies.txt: exporte pelo navegador no formato Netscape",
		"rd_texto":     "esse post do Reddit não tem vídeo nem foto",
		"e_internet":   "não achei esse site: confira a internet e o link",
		"yt_velho":     "o yt-dlp daqui tem mais de um mês: atualize em ajustes, ferramentas, ou com  webd atualizar",
		"e_muitos":     "o site recebeu pedidos demais desta internet: espere um pouco e tente de novo",
		"falta_leg":    "faltou alguma legenda: {x}",
		"e_disco":      "acabou o espaço no disco",
		"e_pais":       "o site bloqueia esse vídeo no seu país ou na sua internet",
		"e_privado":    "esse vídeo é privado: só baixa com o login de quem tem acesso",
		"e_membros":    "só para membros ou assinantes: precisa do seu login no site",
		"e_offline":    "esse canal não está ao vivo agora",
		"e_futuro":     "ainda não começou: tente de novo quando estiver no ar",
		"e_semvideo":   "esse post não tem vídeo: se tiver fotos, use galeria",
		"e_sumiu":      "esse link não existe mais ou foi removido",
		"e_site":       "o webd não sabe baixar desse site",
		"rd_curto":     "esse link curto do Reddit não mostra o post todo: abra no navegador e cole o link inteiro",
		"rd_fotos":     "esse post do Reddit só tem fotos: use galeria",
		"drm":          "esse site tranca os vídeos e músicas (DRM): o webd não baixa",
		"nav_trancado": "não deu para ler o login desse navegador. No Windows, Chrome, Edge, Brave e Opera trancam os cookies: entre no site pelo Firefox e escolha firefox em ajustes, rede. Ou use um arquivo cookies.txt",
		"log_fechou":   "webd fechado",
		"pede_login": "o site pediu login: repita com o nome do seu navegador, " +
			"ex.  LINK firefox  (usa os cookies dele), ou ligue o login em ajustes, rede",
		"robo": "o YouTube está limitando esta internet por enquanto: espere um pouco e tente de novo, " +
			"ou ligue o login pelo navegador em ajustes, rede",
		"sp_off":       "para usar links do Spotify, ligue \"links do Spotify\" em ajustes, áudio",
		"sp_audio":     "do Spotify só dá para baixar áudio",
		"sp_tipo":      "do Spotify valem links de música, álbum, playlist, artista e das suas curtidas",
		"sp_vazio":     "o Spotify não mostrou nenhuma música: a playlist é privada ou o link está errado",
		"sp_mudou":     "a página do Spotify mudou: o webd não conseguiu ler",
		"sp_nao_achei": "não achei a mesma gravação (nome, artista e tempo)",
		"sp_faixas":    "{n} músicas",
		"curtidas":     "Músicas Curtidas",
		"sp_curtidas":  "curtidas",
		"sp_falta":     "para baixar as suas curtidas, abra o webd e aperte ^s",
		"sp_tit":       "Baixar as suas curtidas do Spotify",
		"sp_passo1":    "1. ↵ abre o Spotify: peça uma cópia dos \"Dados da conta\"",
		"sp_passo2":    "2. espere o e-mail do Spotify (até 5 dias) e baixe o zip",
		"sp_passo3":    "3. arraste o zip para esta janela, ou cole o caminho dele",
		"sp_priv":      "não precisa de Premium nem de login. o arquivo fica só no seu PC. curtiu mais músicas? peça outro",
		"sp_site":      "abrir o site",
		"sp_abrir":     "ler o arquivo",
		"sp_arquivo":   "não achei as curtidas aí: escolha o my_spotify_data.zip ou o YourLibrary.json",
		"sp_aba_arq":   "arquivo (grátis, até 5 dias)",
		"sp_aba_conta": "login (na hora, só Premium)",
		"sp_outro":     "outro jeito",
		"sp_login1":    "1. ↵ abre o site: entre e clique em Create app (não o Soloist)",
		"sp_login2":    "2. em Redirect URIs cole {x} (↵ já copia), marque Web API e salve",
		"sp_login3":    "3. copie o Client ID do app e cole aqui (só na 1ª vez)",
		"sp_termos":    "a senha fica só no site do Spotify. o webd só lê as curtidas. criar o app é aceitar os termos deles, que podem não permitir este uso",
		"sp_entrar":    "entrar",
		"sp_ler":       "ver as curtidas",
		"sp_dentro":    "conta conectada",
		"sp_sair":      "sair da conta",
		"sp_sair2":     "sair? de novo confirma",
		"sp_espera":    "aceite no navegador que abriu, depois volte aqui",
		"sp_espera2":   "se o site reclamar do redirect, confira se o app tem exatamente {x}",
		"sp_volte":     "Pode fechar esta aba e voltar para o webd.",
		"sp_id":        "esse Client ID não vale: são 32 letras e números, na página do seu app",
		"sp_negou":     "o Spotify não deu a permissão: tente de novo",
		"sp_demorou":   "ninguém respondeu no navegador: tente de novo",
		"sp_salvar":    "não consegui guardar o login: {x}",
		"sp_403":       "o Spotify recusou: a conta dona do app precisa ser Premium, e a sua precisa estar nos usuários do app",
		"sp_429":       "o Spotify pediu para esperar: tente de novo daqui a pouco",
		"sp_http":      "o Spotify respondeu com erro {x}: tente de novo",
		"sp_sem":       "não tem nenhuma música curtida aí",
		"log_janela":   "janela fechada",
		"log_faltam":   "não terminaram:",
		"log_erros":    "deram erro:",
		"log_salvo":    "links pendentes ou com erro salvos em {x}",
		"sem_tela":     "sem terminal: passe um link, ex.  webd LINK mp3",
		"pasta_sist":   "pasta do sistema: escolha outra (ex. Downloads)",
	},
	"en": {
		"nao_conheco": "unknown: {x}",
		"quis_dizer":  "did you mean {x}?",
		"falhou":      "failed",
		"convertendo": "converting to {x}…",
		"arquivos":    "{n} files",
		"resumo":      "{ok} of {n} ok  ·  {pasta}",
		"pasta_nao":   "that folder does not exist",
		"falta":       "{x} is missing. Download it to bin/ now (no admin)? [Y/n] ",
		"falta_cli":   "{x} is missing. Run:  webd install",
		"baixando":    "downloading {x}",
		"pronto":      "{x} ready",
		"extraindo":   "extracting…",
		"exe_falhou":  "{x} downloaded but did not run. Try again.",
		"antivirus": "{x} vanished right after download: almost always Windows Defender " +
			"deleting it by mistake. Add the bin folder to exclusions and retry.",
		"sem_win":     "webd cannot download {x} here: install it with your package manager.",
		"erro_rede":   "download failed: {x}",
		"hash_errado": "the downloaded {x} doesn't match the SHA-256 published on GitHub: deleted, nothing installed",
		"sem_hash":    "couldn't get the SHA-256 of {x} from GitHub: installing unchecked",
		"consultando": "checking versions…",
		"em_dia":      "up to date",
		"nova":        "new: {x}",
		"ausente":     "not installed",
		"sem_rede":    "no answer",
		"remover_q":   "Delete the bin folder ({x})? [y/N] ",
		"removido":    "bin removed",
		"nada":        "nothing to do",
		"sites_n":     "{n} sites",
		"path_ok":     "done: open a new terminal and type  webd",
		"path_ja":     "already on PATH",
		"path_fora":   "removed from PATH",
		"inst_em":     "installing webd in {x}",
		"inst_atu":    "updating webd from {de} to {v} in {x}  ·  tools and settings stay",
		"inst_ja":     "webd {v} is already installed in {x}  ·  checking if anything is missing",
		"inst_aberto": "couldn't copy webd: close the open webd and run the setup again ({x})",
		"inst_falta":  "some tool didn't download: open cmd and run  webd install",
		"inst_onde":   "files in {x}  ·  to uninstall: Windows Settings, Apps, webd",
		"enter_fecha": "press Enter to close this window",
		"tirar_app":   "Uninstall webd and delete {x}? Your downloads stay. [y/N] ",
		"path_aspa": "warning: the Windows PATH has a stray quote in  {x}  and cmd ignores everything after it. " +
			"Open \"Edit the system environment variables\", edit Path and delete the quote.",
		"path_nix":     "Add {x} to PATH in your shell.",
		"cancelado":    "canceled",
		"sem_legenda":  "the video has no captions",
		"nao_tem":      "the site doesn't offer that for this link",
		"itens_fora":   "the playlist has no videos with those numbers",
		"sem_caps":     "the video has no chapters: it came whole",
		"coments":      "{n} comments",
		"so_galeria":   "{x} only works with gallery",
		"tchau":        "bye",
		"corte_ruim":   "{x}: the part must end after it starts",
		"so_lista":     "{x} picks videos of a playlist: it doesn't work with gallery",
		"so_corte":     "the part {x} only works with video or audio",
		"live_parar":   "Ctrl+C stops and keeps it",
		"live_nada":    "the live stopped before anything was recorded",
		"ja_tem":       "you already have them all. to download again, delete the files",
		"cookies_nao":  "that isn't a cookies.txt: export it from the browser in the Netscape format",
		"rd_texto":     "that Reddit post has no video or picture",
		"e_internet":   "couldn't find that site: check your internet and the link",
		"yt_velho":     "yt-dlp here is over a month old: update it in settings, tools, or with  webd update",
		"e_muitos":     "the site got too many requests from this connection: wait a while and try again",
		"falta_leg":    "some captions are missing: {x}",
		"e_disco":      "the disk is full",
		"e_pais":       "the site blocks that video in your country or on your connection",
		"e_privado":    "that video is private: it needs the sign-in of someone with access",
		"e_membros":    "members or subscribers only: it needs your sign-in",
		"e_offline":    "that channel isn't live right now",
		"e_futuro":     "it hasn't started yet: try again when it's on",
		"e_semvideo":   "that post has no video: if it has pictures, use gallery",
		"e_sumiu":      "that link doesn't exist anymore or was removed",
		"e_site":       "webd can't download from that site",
		"rd_curto":     "that short Reddit link hides part of the post: open it in the browser and paste the full link",
		"rd_fotos":     "that Reddit post only has pictures: use gallery",
		"drm":          "that site locks its videos and songs (DRM): webd doesn't download them",
		"nav_trancado": "couldn't read that browser's sign-in. On Windows, Chrome, Edge, Brave and Opera lock their cookies: sign in to the site on Firefox and pick firefox in settings, network. Or use a cookies.txt file",
		"log_fechou":   "webd closed",
		"pede_login": "the site asked to sign in: retry with your browser's name, " +
			"e.g.  LINK firefox  (uses its cookies), or turn it on in settings, network",
		"robo": "YouTube is limiting this connection for now: wait a while and try again, " +
			"or turn on sign in via browser in settings, network",
		"sp_off":       "to use Spotify links, turn on \"Spotify links\" in settings, audio",
		"sp_audio":     "only audio can be downloaded from Spotify links",
		"sp_tipo":      "Spotify links can be a song, an album, a playlist, an artist or your liked songs",
		"sp_vazio":     "Spotify showed no songs: the playlist is private or the link is wrong",
		"sp_mudou":     "Spotify's page changed: webd couldn't read it",
		"sp_nao_achei": "same recording not found (name, artist and length)",
		"sp_faixas":    "{n} songs",
		"curtidas":     "Liked Songs",
		"sp_curtidas":  "liked songs",
		"sp_falta":     "to download your liked songs, open webd and press ^s",
		"sp_tit":       "Download your Spotify liked songs",
		"sp_passo1":    "1. ↵ opens Spotify: ask for a copy of your \"Account data\"",
		"sp_passo2":    "2. wait for Spotify's email (up to 5 days) and get the zip",
		"sp_passo3":    "3. drag the zip into this window, or paste its path",
		"sp_priv":      "no Premium and no sign-in. the file stays on your PC. liked more songs? ask for a new one",
		"sp_site":      "open the site",
		"sp_abrir":     "read the file",
		"sp_arquivo":   "no liked songs there: pick my_spotify_data.zip or YourLibrary.json",
		"sp_aba_arq":   "file (free, up to 5 days)",
		"sp_aba_conta": "sign in (instant, Premium only)",
		"sp_outro":     "other way",
		"sp_login1":    "1. ↵ opens the site: sign in, click Create app (not Soloist)",
		"sp_login2":    "2. in Redirect URIs paste {x} (↵ copies it), check Web API and save",
		"sp_login3":    "3. copy the app's Client ID and paste it here (only once)",
		"sp_termos":    "your password stays on Spotify's site. webd only reads your liked songs. creating the app accepts their terms, which may not allow this use",
		"sp_entrar":    "sign in",
		"sp_ler":       "see the songs",
		"sp_dentro":    "account connected",
		"sp_sair":      "sign out",
		"sp_sair2":     "sign out? again confirms",
		"sp_espera":    "accept in the browser that opened, then come back here",
		"sp_espera2":   "if the site complains about the redirect, check that the app has exactly {x}",
		"sp_volte":     "You can close this tab and go back to webd.",
		"sp_id":        "that Client ID isn't valid: it is 32 letters and numbers, on your app's page",
		"sp_negou":     "Spotify didn't give permission: try again",
		"sp_demorou":   "nobody answered in the browser: try again",
		"sp_salvar":    "couldn't save the login: {x}",
		"sp_403":       "Spotify refused: the app owner needs Premium, and your account must be in the app's users",
		"sp_429":       "Spotify asked to wait: try again in a while",
		"sp_http":      "Spotify answered with error {x}: try again",
		"sp_sem":       "no liked songs there",
		"log_janela":   "window closed",
		"log_faltam":   "did not finish:",
		"log_erros":    "failed:",
		"log_salvo":    "pending or failed links saved to {x}",
		"sem_tela":     "no terminal: pass a link, e.g.  webd LINK mp3",
		"pasta_sist":   "system folder: pick another one (e.g. Downloads)",
	},
}

// t looks up a message in the current language; kv are pairs like "x", value.
func t(chave string, kv ...any) string {
	s := TXT[CFG.Lingua][chave]
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+fmt.Sprint(kv[i])+"}", fmt.Sprint(kv[i+1]))
	}
	return s
}

type grupoAjuda struct {
	cor, nome string
	linhas    []string
}

var AJUDA = map[string][]grupoAjuda{
	"pt": {
		{RD, "vídeo", []string{"melhor 8k 4k 2k 1080 720 480 360 240 144 pior",
			"mp4 mkv webm mov avi flv gif ts m4v 3gp wmv mpg ogv",
			"h264 av1 vp9 hevc  ·  60fps 30fps hdr"}},
		{GR, "áudio", []string{"mp3 m4a aac opus ogg flac wav alac",
			"aiff mka wma ac3 eac3 mp2 amr wv tta caf au oga",
			"320k 256k 192k 128k 64k  ·  audio = original, sem converter"}},
		{CY, "texto", []string{"tr [md|txt|json]  transcrição com [00:00:00]  (+ 720 etc. = com vídeo)",
			"legenda [srt|vtt|ass|lrc]  ·  info  ·  desc  ·  comentarios"}},
		{CY, "imagem", []string{"capa [jpg|png|webp]",
			"galeria [zip|cbz|10|50|meta|grandes|refazer]"}},
		{YL, "extras", []string{"playlist  ·  +legenda  +capa  +capitulos  ·  capitulos (divide)",
			"sem-patrocinio  ·  live  ·  chrome edge firefox brave opera (seu login)",
			"1:20-2:45 (só o trecho)  ·  1-5,8 (vídeos da playlist)"}},
	},
	"en": {
		{RD, "video", []string{"best 8k 4k 2k 1080 720 480 360 240 144 worst",
			"mp4 mkv webm mov avi flv gif ts m4v 3gp wmv mpg ogv",
			"h264 av1 vp9 hevc  ·  60fps 30fps hdr"}},
		{GR, "audio", []string{"mp3 m4a aac opus ogg flac wav alac",
			"aiff mka wma ac3 eac3 mp2 amr wv tta caf au oga",
			"320k 256k 192k 128k 64k  ·  audio = original, no conversion"}},
		{CY, "text", []string{"tr [md|txt|json]  transcript with [00:00:00]  (+ 720 etc. = with video)",
			"subs [srt|vtt|ass|lrc]  ·  info  ·  desc  ·  comments"}},
		{CY, "image", []string{"thumb [jpg|png|webp]",
			"gallery [zip|cbz|10|50|meta|big|redo]"}},
		{YL, "extras", []string{"playlist  ·  +subs  +thumb  +chapters  ·  chapters (split)",
			"nosponsor  ·  live  ·  chrome edge firefox brave opera (your login)",
			"1:20-2:45 (just that part)  ·  1-5,8 (videos of a playlist)"}},
	},
}

var EXEMPLOS = map[string]string{
	"pt": "combine:  1080 mkv  ·  4k av1 60fps  ·  mp3 320k +capa  ·  tr txt 720  ·  ogg playlist",
	"en": "combine:  1080 mkv  ·  4k av1 60fps  ·  mp3 320k +thumb  ·  tr txt 720  ·  ogg playlist",
}

var USO = map[string]string{
	"pt": `  webd                        abre a tela de colar link
  webd LINK [LINK…] [formato] baixa direto     ex.: webd https://… mp3 320k
  webd LINK -F                lista os formatos que o site oferece
  webd LINK -f 137+140        baixa um id da lista acima
      -o PASTA                salva em outra pasta (só desta vez)
      -j 3                    baixa 3 links ao mesmo tempo
      -c cookies.txt          usa o login exportado do navegador
  webd formatos               todas as palavras de formato
  webd ferramentas            versões do yt-dlp, ffmpeg, gallery-dl e deno
  webd instalar | atualizar | remover    essas ferramentas, em bin/
  webd sites [filtro]         sites suportados
  webd path                   coloca o webd no PATH (Windows)
`,
	"en": `  webd                        opens the paste-a-link screen
  webd LINK [LINK…] [format]  downloads right away   e.g.: webd https://… mp3 320k
  webd LINK -F                lists the formats the site offers
  webd LINK -f 137+140        downloads an id from that list
      -o FOLDER               saves to another folder (this time only)
      -j 3                    downloads 3 links at once
      -c cookies.txt          uses a sign-in exported from the browser
  webd formats                every format word
  webd tools                  versions of yt-dlp, ffmpeg, gallery-dl and deno
  webd install | update | uninstall    those tools, in bin/
  webd sites [filter]         supported sites
  webd path                   puts webd on PATH (Windows)
`,
}
