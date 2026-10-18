# Baixar WEB

Baixador de vídeo, áudio e imagem para o terminal, em Python. Um arquivo, sem
instalar nada: ele mesmo baixa as ferramentas de que precisa.

```
╔══════════════════════════════════════════╗
║        YT-DL  —  YouTube Downloader      ║
║  [PT]                                    ║
╚══════════════════════════════════════════╝

  Pasta de destino: C:\Users\você\Downloads

  ★ Recomendados  (os mais usados)

  [1]  1080p
  [2]  MP3  máxima qualidade  (VBR 0)
  [3]  MP3  320kbps
  [4]  4K (2160p)
  ...
```

- **1.615 sites** de vídeo e áudio (YouTube, TikTok, Instagram, X, Twitch…)
- **244 sites** de imagem e galeria (Imgur, Pixiv, DeviantArt, ArtStation…)
- **65 formatos** prontos + um combinador para o que não está na lista
- Português e inglês, trocando na hora
- Menus de uma tecla só, sem Enter

---

## Começando

Precisa de **Python 3.8+**. Só isso.

```bash
python "V13 PRO/downloader.py"
```

Na primeira vez, aperte **`[i]`** e depois **`[4]`**. Ele baixa sozinho o
`yt-dlp`, o `ffmpeg` e o `gallery-dl` para uma pasta `bin/` ao lado do
programa — **sem pip e sem admin**. Nada é instalado no sistema; para desfazer,
apague a pasta `bin/`.

> Se o `yt-dlp.exe` sumir logo depois de baixar, é o Windows Defender apagando
> por engano (falso positivo conhecido). Adicione a pasta `bin` às exclusões e
> baixe de novo — o programa avisa isso na hora.

---

## As telas

| tecla | tela |
|---|---|
| `1`–`8` | Recomendados: o que se usa todo dia, em uma tecla |
| `t` | Todos os 37 formatos, por seção |
| `e` | 20 formatos raros (GIF, SponsorBlock, legenda em ASS, `.info.json`…) |
| `g` | Imagens e galerias — 8 modos, via gallery-dl |
| `x` | Combinar formato na hora: resolução × codec × fps × container |
| `w` | Lista de sites suportados, com busca |
| `i` | Baixar/atualizar/remover as ferramentas |
| `d` | Dicas |
| `l` | Idioma PT ↔ EN |
| `p` | Pasta de destino |

### Baixando

Escolha o formato, cole as URLs (uma por linha) e dê Enter em branco.

- **`c`** verifica todas as URLs de uma vez, em paralelo, antes de baixar
- **`v`** volta ao menu
- **Enter** começa

Antes de começar dá para escolher o modo em **`[m]`**:

- **Solo** baixa um por vez, com o progresso na tela
- **Multi** dispara todos ao mesmo tempo e vai marcando ✔ conforme terminam

---

## O `[x]`, em uma linha

Quatro perguntas — resolução máxima, codec, fps mínimo, container — e ele monta
o seletor na hora. São 600 combinações contra os 37 formatos fixos do `[t]`.

Serve para o que a lista não tem: *4K em AV1 dentro de MKV*, *1080p em H.264 a
60fps*. Para 1080p, MP3 ou 4K use os Recomendados, que é uma tecla só.

Se a combinação exata não existir naquele vídeo, ele cai no melhor formato
daquela resolução em vez de dar erro.

---

## Imagens e galerias

O `yt-dlp` é bom em stream de vídeo; foto parada ele não faz — por isso um
*reel* do Instagram baixa e um post de foto não. É o que a aba **`[g]`** cobre,
usando o `gallery-dl`.

A diferença muda o resultado: aqui **uma URL vira uma pasta**, não um arquivo.
Um perfil do Pixiv, um álbum do Imgur ou a aba de mídia de alguém no X descem
inteiros, organizados em `pasta de destino / site / galeria`.

O `gallery-dl` é **opcional**. Sem ele instalado o resto do programa funciona
igual — só a aba `[g]` fica indisponível.

---

## Estrutura

```
V13 PRO/
  downloader.py  o programa
  NOTAS.md       como o código funciona por dentro
  bin/           ferramentas baixadas (fora do repositório)

V1-12/           versões anteriores, para histórico
outros/          colinha de comandos yt-dlp e requisitos
```

A pasta `bin/` **não** está no repositório: são ~300 MB de executáveis, o
`ffmpeg.exe` sozinho passa do limite de 100 MB por arquivo do GitHub. Ela é
recriada pelo `[i]` em segundos.

---

## Sites que não funcionam

Netflix, Spotify, Prime Video e qualquer serviço com DRM. Não é limitação do
programa: o conteúdo é criptografado e o `yt-dlp` não quebra DRM.

No YouTube, o `yt-dlp` avisa que sem um runtime de JavaScript instalado
(`deno`) **alguns formatos podem faltar**. O download continua funcionando.

---

## Licença e uso

Ferramenta pessoal. Baixe só o que você tem direito de baixar — conteúdo
próprio, material livre ou com permissão de quem publicou. Respeitar os termos
de cada site é responsabilidade de quem usa.
