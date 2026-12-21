# webd

Baixador de vídeo, áudio, texto e imagem para o terminal, em Python. Um arquivo,
sem instalar nada: ele mesmo baixa as ferramentas de que precisa (`yt-dlp`,
`ffmpeg`, `gallery-dl`).

```
  webd 1.14  ·  C:\Users\você\Downloads
  cole um link  ·  ? ajuda  ·  q sair

  link › https://youtu.be/…
  Enter = melhor vídeo  ·  ? formatos  ·  f formatos deste link  ·  v volta
  formato › mp3 320k

  Nome do vídeo
    ━━━━━━━━━━━━━━━━━━──────   74%  12.3 MB/s  0:04
    ✓ Nome do vídeo.mp3
```

---

## Começando

Precisa de **Python 3.8+**. Só isso.

- **Dois cliques** em `webd.cmd` (ou em `1.14/webd.py`) abre o modo interativo.
- **No cmd:** rode `webd path` uma vez e depois, em qualquer cmd novo, só `webd`.

Na primeira vez ele pergunta se pode baixar o `yt-dlp` e o `ffmpeg` para a pasta
`bin/` (na raiz, usada por todas as versões), **sem pip e sem admin**. Para desfazer: `webd remover`.

> Se o `yt-dlp.exe` sumir logo depois de baixar, é o Windows Defender apagando
> por engano (falso positivo conhecido). Adicione a pasta `bin` às exclusões e
> baixe de novo. O programa avisa isso na hora.

---

## Pelo cmd

```
webd                              modo interativo
webd LINK                         melhor vídeo (mp4, H.264 quando dá)
webd LINK mp3 320k                formato por palavras
webd LINK1 LINK2 LINK3 -j 3       três ao mesmo tempo
webd LINK -o D:\Musicas flac      outra pasta, só desta vez
webd LINK -F                      formatos que o site oferece
webd LINK -f 137+140              um id dessa lista
webd formatos                     todas as palavras de formato
webd instalar | atualizar | remover
webd sites tiktok                 sites suportados (filtro opcional)
```

---

## Formato = palavras que se combinam

| | palavras |
|---|---|
| vídeo | `melhor` `8k` `4k` `2k` `1080` `720` `480` `360` `240` `144` `pior` |
| container | `mp4` `mkv` `webm` `mov` `avi` `flv` `gif` `ts` `m4v` `3gp` `wmv` `mpg` `ogv` |
| codec / fps | `h264` `av1` `vp9` `hevc` · `60fps` `30fps` `hdr` |
| áudio | `mp3` `m4a` `aac` `opus` `ogg` `flac` `wav` `alac` `aiff` `mka` `wma` `ac3` `eac3` `mp2` `amr` `wv` `tta` `caf` `au` `oga` |
| bitrate | `320k` `256k` `192k` `128k` `64k` · `audio` = original, sem converter |
| texto | `tr [md\|txt\|json]` transcrição · `legenda [srt\|vtt\|ass\|lrc]` · `info` `desc` `comentarios` |
| imagem | `capa [jpg\|png\|webp]` · `galeria [zip\|cbz\|10\|50\|meta\|grandes\|refazer]` |
| extras | `playlist` `+legenda` `+capa` `+capitulos` `capitulos` `sem-patrocinio` `live` |
| login | `chrome` `edge` `firefox` `brave` `opera`: usa a sessão do navegador |

Exemplos: `1080 mkv` · `4k av1 60fps` · `mp3 320k +capa` · `tr txt 720` · `ogg playlist`.

Errou uma palavra? Ele sugere: `não conheço: mp33  quis dizer mp3?`. Também
aceita inglês (`best`, `thumb`, `subs`, `gallery`…) e acento (`transcrição`).

O que o `yt-dlp` converte sozinho vai por ele. O resto (wma, ac3, amr, ts, wmv,
ogv…) é baixado no melhor formato e convertido pelo `ffmpeg` logo em seguida.

---

## Transcrição

`tr` baixa só o texto; `tr 720` (ou qualquer resolução) baixa o vídeo junto.
Tudo cai numa pasta com o nome do vídeo, uma linha por trecho:

```
[00:00:00] Flow.
[00:00:03] >> Salve salve família, bem-vindos a mais
```

Um arquivo por idioma (PT/EN); se o texto for idêntico, fica um só. Usa a
legenda do YouTube. Vídeo sem legenda dá ✗ e não cria arquivo vazio.

---

## Imagens e galerias

O `yt-dlp` não baixa foto parada (um *reel* baixa, um post de foto não). Para
isso existe `galeria`, que usa o `gallery-dl`: **uma URL vira uma pasta**
(`pasta / site / galeria`). Perfis e álbuns logados: some `chrome` (ou outro
navegador).

---

## Sites que não funcionam

Netflix, Spotify, Prime Video e qualquer serviço com DRM. O conteúdo é
criptografado e o `yt-dlp` não quebra DRM.

---

## Estrutura

```
webd.cmd          atalho: dois cliques ou "webd" no cmd (roda a versão atual)
1.14/
  webd.py         o programa
  teste_webd.py   checagem do leitor de formatos (python teste_webd.py)
  NOTAS.md        como funciona por dentro e o que mudou da 1.13
bin/              ferramentas baixadas, uma cópia só para todas as versões (fora do git)
config.json       pasta e idioma salvos (fora do git)
1.13/             versão anterior (menus de tecla), ainda funciona, com o próprio bin/
1.1-1.12/         versões antigas, para histórico
outros/           colinha de comandos yt-dlp e requisitos
```

A pasta `bin/` **não** está no repositório: são ~300 MB de executáveis, o
`ffmpeg.exe` sozinho passa do limite de 100 MB por arquivo do GitHub.

---

## Licença e uso

Ferramenta pessoal. Baixe só o que você tem direito de baixar: conteúdo
próprio, material livre ou com permissão de quem publicou. Respeitar os termos
de cada site é responsabilidade de quem usa.
