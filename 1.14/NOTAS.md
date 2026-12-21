# Notas da 1.14 (webd)

Só documentação: o programa não lê nada daqui.

## O que mudou da 1.13

- **Link primeiro, formato depois.** A 1.13 era menu de tecla em tela cheia
  (escolhe formato, depois cola link). A 1.14 é um prompt: `link ›`, `formato ›`.
  Enter no formato = melhor vídeo.
- **Formato por palavras combináveis** (`1080 mkv`, `mp3 320k +capa`). Substitui
  as telas `[t]`, `[e]`, `[x]` e `[c]` e os códigos `v5`, `a1`…
- **Mais formatos:** wma, ac3, eac3, mp2, amr, wv, tta, caf, au, oga, aiff, mka,
  ts, m4v, 3gp, wmv, mpg e ogv, convertidos pelo ffmpeg depois do download.
  O OGG (antes escondido como "Vorbis" no `[e]`) agora é só `ogg`.
- **Comando no cmd:** `webd LINK formato`, `webd instalar`, `webd sites`…
  `webd.cmd` na raiz chama a versão atual; `webd path` põe a raiz no PATH.
- **mp4 prefere H.264/AAC** quando há a mesma resolução (a 1.13 entregava AV1 ou
  VP9 com Opus, que player antigo não abre). 4K continua VP9/AV1, porque o
  YouTube não tem H.264 nessa resolução.
- **Progresso numa linha só** (barra, %, velocidade, tempo) no lugar do texto
  cru do yt-dlp.
- **Pasta e idioma ficam salvos** em `config.json` (fora do git).
- **`bin/` e `config.json` ficam na raiz**, ao lado do `webd.cmd`, e valem para
  todas as versões a partir da 1.14. Assim cada versão nova não copia mais
  ~370 MB de ferramentas (a pasta do projeto fica bem abaixo de 3 GB).
- `comentarios` pega os 1.000 primeiros (os mais relevantes): todos os de um
  vídeo grande levam horas.
- `f` no prompt de formato (ou `-F` no cmd) mostra os formatos reais do link e
  aceita o id (`137+140`).

### O que saiu

- Checagem `[c]` das URLs antes de baixar: agora o erro aparece por link, na hora.
- Modo Solo "manual" (Enter entre um link e outro): é sempre automático;
  `-j N` baixa N ao mesmo tempo.
- Lista de sites embutida (reserva sem yt-dlp): `webd sites` lê do yt-dlp e do
  gallery-dl. Sites adultos só com `webd sites --todos`.
- Remover cada ferramenta separado: `webd remover` apaga a `bin/` inteira.
- Campo `AUTOR` no cabeçalho.

## Como funciona por dentro

1. `montar(palavras)` transforma as palavras num dicionário `spec`: tipo (`video`,
   `audio`, `tr`, `capa`, `legenda`, `info`, `desc`, `comentarios`, `galeria`),
   extensão, altura, codec, fps, bitrate, modificadores e navegador. Palavra
   desconhecida vira erro com sugestão (`difflib`).
2. `cmd_ytdlp(spec, url, pasta)` monta a linha do yt-dlp e devolve também a
   conversão do ffmpeg a fazer depois (para formatos que o yt-dlp não gera).
3. `rodar_ytdlp` lê a saída marcada pelo próprio yt-dlp (`--print` e
   `--progress-template`): `@T` título, `@P` progresso, `@F` arquivo final.
4. `converter` roda o ffmpeg. Cada formato tem uma lista de tentativas: primeiro
   copiar sem perda (`-c copy`), depois re-encodar.
5. Transcrição: baixa a legenda em `json3` e `converter_transcricoes` escreve
   `[HH:MM:SS] texto` em md, txt ou json.

Seletor de vídeo: `bv[altura][codec][fps]+ba / bv[altura]+ba / b[altura] / b`.
Se a combinação exata não existe, cai na melhor daquela resolução; o `/b` final
cobre sites com um formato só (TikTok, Instagram, X).

## Para editar

- Palavras novas: `ALTURAS`, `CODECS`, `VID_FF`, `AUD_FF`, `MODS` e `ALIAS` no
  topo do `webd.py`. Mostre na ajuda (`AJUDA`) e no README.
- Formato só do ffmpeg: uma linha em `VID_FF` ou `AUD_FF` com os argumentos.
- Idiomas de legenda: `SUB_FLAGS` (`pt.*,en.*`). Não use `all`: o YouTube
  auto-traduz para ~276 idiomas e toma HTTP 429.
- Depois de mexer no leitor: `python teste_webd.py` tem que imprimir `ok`.
