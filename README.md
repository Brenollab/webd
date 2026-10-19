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
  ■ vídeo   ■ áudio   ■ texto / imagem   ■■ misto

  [1]  1080p
  [2]  MP3  máxima qualidade  (VBR 0)
  [3]  MP3  320kbps
  [4]  4K (2160p)
  ...
```

- **1.553 sites** de vídeo e áudio (YouTube, TikTok, Instagram, X, Twitch…)
- **196 sites** de imagem e galeria (Imgur, Pixiv, DeviantArt, ArtStation…)
- **63 formatos** prontos + um combinador para o que não está na lista
- **Transcrição** com tempo `[HH:MM:SS]` em MD, TXT ou JSON, com ou sem o vídeo
- Opções coloridas por tipo: vídeo, áudio, texto/imagem ou misto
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
| `t` | Todos os 29 formatos do dia a dia, por seção |
| `e` | Pouco usados: 34 formatos (8K, 144p, MOV, AV1, GIF, SponsorBlock, `.info.json`…) |
| `g` | Imagens e galerias — 8 modos, via gallery-dl |
| `x` | Combinar formato na hora: resolução × codec × fps × container |
| `c` | Transcrição: só o texto ou vídeo + texto |
| `w` | Lista de sites suportados, com busca (e a aba `[o]` de ocultos) |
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

### Cores

| cor da tecla | o que baixa |
|---|---|
| vermelho | vídeo |
| verde | áudio |
| azul (ciano) | texto ou imagem: transcrição, legenda, capa, metadados, galeria |
| metade / metade | mistura duas coisas — vídeo + transcrição, vídeo + legenda, MP3 + capa |

Nada foi apagado do `[t]` para o `[e]`: os códigos (`v2`, `a5`, `k3`…) funcionam
digitados em qualquer uma das duas telas.

---

## Transcrição `[c]`

Duas perguntas: **só a transcrição** ou **vídeo + transcrição**, e o tipo do texto
(**MD**, **TXT** ou **JSON**). Com vídeo, ele pergunta também a **resolução** e o
**fps** — "até 30 fps" deixa o arquivo menor, bom para mandar para IA.

Tudo cai numa pasta com o nome do vídeo:

```
RAUL SENA - Flow #651/
  RAUL SENA - Flow #651.mp4
  RAUL SENA - Flow #651.pt.txt
```

```
[00:00:00] Flow.
[00:00:03] >> Salve salve família, bem-vindos a mais
[00:00:05] um Flow. Eu sou o Igor e hoje eu vou
```

- Um arquivo por idioma (PT/EN); se o texto for idêntico, fica um só.
- Usa a legenda do próprio YouTube via `yt-dlp` — sem pip, sem biblioteca extra.
- Só YouTube. Vídeo sem legenda dá ✘ e não cria arquivo vazio.

Os mesmos modos estão no `[t]`, códigos `t1`–`t6`.

---

## O `[x]`, em uma linha

Quatro perguntas — resolução máxima, codec, fps mínimo, container — e ele monta
o seletor na hora. São 600 combinações contra os 63 formatos fixos.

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

## Sites ocultos

Na lista do `[w]`, os sites de conteúdo adulto ficam fora da lista normal, numa aba
à parte: aperte **`[o]`** (em cinza no rodapé) para ver, e `[o]` de novo para voltar.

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
