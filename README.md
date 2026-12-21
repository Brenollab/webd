# webd

Baixa vídeo, áudio, legenda e imagem pelo terminal. Cole o link, escolha, pronto.
Um executável em Go, sem Python e sem admin, para **Windows** e **Linux (Arch e Debian/Ubuntu)**.
Ele mesmo baixa o que precisa: `yt-dlp`, `ffmpeg`, `gallery-dl` e `deno`.

![tela inicial](docs/inicio.png)

| escolher o formato | extras |
|---|---|
| ![áudio](docs/audio.png) | ![extras](docs/extras.png) |
| **baixando** | **pronto** |
| ![baixando](docs/baixando.png) | ![pronto](docs/pronto.png) |

---

## Instalar

**Windows** (PowerShell):

```powershell
irm https://raw.githubusercontent.com/Brenollab/webd/main/instalar.ps1 | iex
```

**Linux** (Arch, Debian, Ubuntu e derivados, 64 bits):

```sh
curl -fsSL https://raw.githubusercontent.com/Brenollab/webd/main/instalar.sh | sh
```

Tudo fica em uma pasta só, `Downloads/webd`: o programa, as ferramentas, os ajustes, o
histórico e os caches. Depois é só abrir um terminal **novo** e digitar `webd`. Nada roda em
segundo plano, e fechar a janela encerra tudo o que ele abriu.

Desinstalar apaga a pasta e tira o `webd` do PATH. O que você baixou continua em `Downloads`:

```powershell
powershell -ExecutionPolicy Bypass -File "$HOME\Downloads\webd\instalar.ps1" -Remover
```

```sh
sh ~/Downloads/webd/instalar.sh --remover
```

No Linux, para colar o link direto da área de transferência, tenha o `wl-clipboard` ou o `xclip`.

---

## Usar

`webd` sozinho abre a tela. Os atalhos são `^p` ajustes, `^l` idioma e `↑` histórico.

```
webd LINK                     melhor vídeo (mp4)
webd LINK mp3 320k            formato por palavras
webd LINK1 LINK2 -j 2         dois ao mesmo tempo
webd LINK -o D:\Musicas flac  outra pasta, só desta vez
webd LINK -F                  formatos que o site oferece
webd formatos                 todas as palavras
webd ferramentas              versões das ferramentas
webd atualizar | remover
```

| tipo | palavras |
|---|---|
| vídeo | `4k` `1080` `720` … · `mp4` `mkv` `webm` `mov` `gif` … · `av1` `h264` `60fps` |
| áudio | `mp3` `m4a` `opus` `ogg` `flac` `wav` … · `320k` `128k` · `audio` (original) |
| texto | `tr [txt\|md\|json]` transcrição · `legenda [srt\|vtt]` · `info` `desc` `comentarios` |
| imagem | `capa [jpg\|png]` · `galeria [zip\|cbz]` (fotos e álbuns, via gallery-dl) |
| extras | `playlist` `+legenda` `+capa` `sem-patrocinio` · `chrome` `firefox`… usa o seu login |

As palavras se combinam (`4k av1 60fps`, `mp3 320k +capa`, `tr txt 720`), e um erro de
digitação ganha uma sugestão (`mp33` → `mp3`).

![ajustes](docs/ajustes.png)

Os ajustes (`^p`) ficam em um `config.json` comum, que também dá para editar à mão. Um valor
inválido volta sozinho para o padrão.

---

## Bom saber

- **Não funciona com DRM** (Netflix, Spotify, Prime Video): o conteúdo vem criptografado.
- Se o `yt-dlp.exe` sumir logo depois de baixar, é o Windows Defender (um falso positivo
  conhecido). Ponha a pasta `bin` nas exclusões.
- Os links que falharam ou não terminaram vão para o `webd.log`, na pasta do webd.

## Compilar

Com o Go 1.27 ou mais novo, na pasta `go`:

```powershell
go build -trimpath -ldflags "-s -w" -o webd.exe .
$env:CGO_ENABLED=0; $env:GOOS="linux"; go build -trimpath -ldflags "-s -w" -o webd-linux .
```

Para os testes, rode `go test .`. Com `-tags rede`, o teste abre a tela de verdade e baixa
arquivos reais. Como o código funciona por dentro está em [go/NOTAS.md](go/NOTAS.md).

## Licença e uso

O visual foi inspirado no [yoinks](https://github.com/pablostanley/yoinks) (MIT); o código é próprio.
Baixe só o que você tem direito de baixar: conteúdo seu, livre ou com permissão de quem publicou.
