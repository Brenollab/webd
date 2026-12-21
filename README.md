# webd

Baixador de vídeo, áudio, texto e imagem para o terminal, em Go. Um executável de
8 MB, sem Python e sem admin, para **Windows** e **Linux (Arch e Debian/Ubuntu)**: ele
mesmo baixa as ferramentas de que precisa (`yt-dlp`, `ffmpeg`, `gallery-dl`, `deno`).

```
                    █ █ █ █▀▀ █▀▄ █▀▄
                    █ █ █ █▀▀ █▀▄ █ █
                     ▀ ▀  ▀▀▀ ▀▀  ▀▀

                  cole. escolha. pronto.

                                      ╭─ vídeo áudio extras ─────────╮
Me at the zoo                         │    ♪ mp3    toca em tudo     │
                                      │    ♪ m4a    leve, celular    │
▸ YouTube · 0:19 · jawed              │  ❯ ♪ ogg    vorbis, livre    │
                                      │    ♪ opus   menor, ótimo     │
                                      │    ♪ flac   sem perda        │
                                      ╰──────────────────────────────╯

       ↑↓ escolher  ·  ←→ aba  ·  ↵ baixar  ·  esc voltar
```

Cole o link, escolha numa lista, pronto. Tem três abas:
- **vídeo**: resoluções, com tamanho; `⇥` troca o formato entre 13 opções (mp4, mkv, webm, mov, avi, gif…);
- **áudio**: 19 formatos, de mp3, ogg e flac a wma e amr;
- **extras**: legenda, transcrição, capa, info, comentários e galeria de imagens.

---

## Começando

Não precisa de nada instalado antes (nem Python).

**Instalar com uma linha** (PowerShell, sem admin), como o `npm install -g` do yoinks:

```powershell
irm https://raw.githubusercontent.com/Brenollab/webd/main/instalar.ps1 | iex
```

Cria a pasta `Downloads\webd` e põe **tudo** nela: o `webd.exe`, as ferramentas
(yt-dlp, ffmpeg, gallery-dl, deno), os ajustes, o histórico, o log e os caches. Nada vai
para o AppData. Põe `webd` no PATH: depois é só abrir um cmd ou PowerShell **novo** e
digitar `webd` (janelas que já estavam abertas não veem o PATH novo).
Nada fica rodando em segundo plano: o webd só existe enquanto a janela está aberta, e
fechar mata tudo o que ele abriu.

Desinstalar apaga a pasta `Downloads\webd` inteira e tira o `webd` do PATH. O que você
baixou (vídeos, músicas) continua em `Downloads`:

```powershell
powershell -ExecutionPolicy Bypass -File "$HOME\Downloads\webd\instalar.ps1" -Remover
```

Sem instalar: dois cliques em `go\webd.exe` abre a tela de colar link. Na primeira
vez ele pergunta se pode baixar as ferramentas para `bin\`, ao lado dele.
Para desfazer só as ferramentas: `webd remover`.

> Se o `yt-dlp.exe` sumir logo depois de baixar, é o Windows Defender apagando
> por engano (falso positivo conhecido). Adicione a pasta `bin` às exclusões e
> baixe de novo. O programa avisa isso na hora.

### Linux (Arch e Debian/Ubuntu, 64 bits)

```sh
curl -fsSL https://raw.githubusercontent.com/Brenollab/webd/main/instalar.sh | sh
```

Mesma ideia do Windows: tudo em `~/Downloads/webd`, um link `~/.local/bin/webd` e,
se essa pasta não estiver no PATH, uma linha marcada no `.bashrc`/`.zshrc`. Sem sudo;
só pede para instalar `curl`, `tar` ou `xz` pelo `pacman`/`apt` se faltar algum. Para
colar da área de transferência na tela, tenha `wl-clipboard` (Wayland) ou `xclip`.
Outras distros e ARM não são suportadas.

Desinstalar (apaga `~/Downloads/webd`, o link e a linha do PATH; o que você baixou fica):

```sh
sh ~/Downloads/webd/instalar.sh --remover
```

---

## Ajustes

`^p` na tela abre os ajustes. `←→` ou `↵` mudam o valor e salvam na hora; `e` abre o
arquivo no Bloco de Notas. É tudo um `config.json` comum, que dá para editar à mão
sem abrir o webd. Chave faltando ou valor inválido volta para o padrão sozinho.

| chave | padrão | o que faz |
|---|---|---|
| `pasta` | Downloads | onde salvar |
| `lingua` | `pt` | `pt` ou `en` |
| `video_padrao` | `mp4` | formato de vídeo que já vem marcado |
| `audio_capa_e_tags` | `true` | capa, título e artista dentro do mp3/m4a/ogg/flac |
| `video_capitulos_e_tags` | `true` | capítulos e título dentro do vídeo |
| `modo_rapido` | `true` | pula o desafio de JavaScript do YouTube (~6 s a menos); se falhar, refaz com ele |
| `partes_paralelas` | `4` | pedaços baixados ao mesmo tempo (1, 2, 4, 8, 16) |
| `navegador_cookies` | vazio | usa o login de `chrome`, `edge`, `firefox`… em todo download |
| `tirar_patrocinio` | `false` | corta os trechos de patrocínio (SponsorBlock) |
| `legenda_embutida` | `false` | põe a legenda dentro do vídeo |
| `guardar_historico` | `true` | guarda os últimos 50 links (`↑` na tela) em `historico.json` |

---

## Pelo cmd

```
webd                              tela de colar link (^p ajustes, ^l idioma, ↑ histórico)
webd LINK                         melhor vídeo (mp4, H.264 quando dá)
webd LINK mp3 320k                formato por palavras
webd LINK1 LINK2 LINK3 -j 3       três ao mesmo tempo
webd LINK -o D:\Musicas flac      outra pasta, só desta vez
webd LINK -F                      formatos que o site oferece
webd LINK -f 137+140              um id dessa lista
webd formatos                     todas as palavras de formato
webd ferramentas                  versões do yt-dlp, ffmpeg, gallery-dl e deno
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
instalar.ps1      instalador do Windows (e -Remover para desinstalar)
instalar.sh       instalador do Linux (e --remover)
go/
  webd.exe        o programa pronto (Windows, 64 bits)
  webd-linux      o programa pronto (Linux, 64 bits)
  main.go         comandos do cmd
  formatos.go     palavras de formato → linha do yt-dlp
  baixar.go       downloads, conversão, transcrição, sites
  ferramentas.go  baixa e atualiza yt-dlp, ffmpeg, gallery-dl e deno
  config.go       ajustes, histórico e webd.log
  tela.go         a tela cheia de quando roda sem argumentos
  sistema_*.go    o que muda entre Windows e Linux/Mac
  *_test.go       testes (go test)
  NOTAS.md        como funciona por dentro e o que mudou
  bin/ config.json historico.json cache/ webd.log   criados ao usar (fora do git)
outros/           colinha de comandos yt-dlp e requisitos
```

A pasta `bin/` **não** está no repositório: são ~470 MB de executáveis, o
`ffmpeg.exe` sozinho passa do limite de 100 MB por arquivo do GitHub.

Para compilar: instale o Go (1.24+) e rode, na pasta `go`:

```powershell
go build -trimpath -ldflags "-s -w" -o webd.exe .
$env:CGO_ENABLED=0; $env:GOOS="linux"; go build -trimpath -ldflags "-s -w" -o webd-linux .
```

---

## Licença e uso

O visual da tela (logo de blocos, caixa com botão, painel de escolha, atalhos
no rodapé) foi inspirado no [yoinks](https://github.com/pablostanley/yoinks),
de Pablo Stanley, licença MIT. O código aqui é próprio, em Go.

Ferramenta pessoal. Baixe só o que você tem direito de baixar: conteúdo
próprio, material livre ou com permissão de quem publicou. Respeitar os termos
de cada site é responsabilidade de quem usa.
