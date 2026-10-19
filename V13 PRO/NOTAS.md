# Notas do downloader.py

Tudo que era comentário e docstring dentro do código. O `.py` tem só código; a
explicação de cada pedaço está aqui.

**Este arquivo é só documentação.** Pode apagar que o programa continua rodando
igual — ele não lê nada daqui.

---

## O que dá pra editar no código

- `AUTOR` (topo do arquivo) — o nome que aparece no cabeçalho. Máximo de 8
  caracteres; o excesso é cortado sozinho e não estoura a borda da caixa.
- `LINGUA` — idioma inicial, `"pt"` ou `"en"`. Também dá pra trocar em `[l]`.
- `DOWNLOADS` — pasta padrão de destino. Também dá pra trocar em `[p]`.
- `SUB_LANGS` — idiomas de legenda. Não use `"all"`: o YouTube auto-traduz para
  ~276 idiomas, toma HTTP 429 na terceira requisição e aborta.
- `MAX_CHECAGENS` — quantas URLs o `[c]` verifica ao mesmo tempo.

---

## Constantes e blocos de dados

- Não precisa de pip nem de admin: os executáveis oficiais são baixados aqui e o programa passa a usá-los automaticamente.
- gallery-dl (opcional, só para imagens/galerias). A série 1.32 deixou de publicar binário; por isso a URL é procurada na API, pegando a release mais nova que ainda traga o executável. Se voltarem a publicar, pega sozinho.
- caminho do yt-dlp    em uso (resolvido em runtime) caminho do ffmpeg    em uso (resolvido em runtime) caminho do gallery-dl em uso (opcional)
- Troque à vontade pelo seu nome. Máximo de 8 caracteres para caber na caixa (se digitar mais, o excesso é cortado automaticamente e não estoura a borda). ← edite aqui (máx. 8 caracteres)
- {formatos}, {extras}, {galeria} e {sites} são trocados pelos números reais na hora de desenhar a tela (menu_dicas).
- Sites que o yt-dlp cobria nesta versao. Serve de reserva: com o yt-dlp instalado, a lista dele (mais nova) tem prioridade. Nomes quebrados (CURRENTLY BROKEN) ficam de fora. '~' = espaco no nome. Para atualizar: yt-dlp --list-extractors
- Sites de imagem/galeria. Mesma ideia da lista de video. Para atualizar: gallery-dl --list-extractors (linhas 'Category:')
- Cada opção é um dicionário. _op() preenche o resto com o padrão, então aqui embaixo só aparece o que realmente muda de uma opção para a outra.
- fmt       seletor de formato do yt-dlp (-f) ext       extensão/container de saída audio     True  → extrai só o áudio (-x --audio-format ext) aq        qualidade do áudio ("0" = VBR máximo, ou "320K") raw       True  → baixa como veio, sem converter nada thumb     True  → só a capa/miniatura (ext = jpg, png ou webp) subs      True  → só as legendas (ext = srt, vtt, ass, lrc ou None) meta      True  → só arquivos de texto (.info.json, .description) recode    True  → re-encoda no container pedido (--recode-video) playlist  True  → baixa a playlist inteira extra     flags avulsas do yt-dlp
- atalho: seletor de vídeo por altura
- Idiomas de legenda. NÃO use "all": o YouTube auto-traduz para ~276 idiomas, o yt-dlp pede um por um, toma HTTP 429 na terceira e aborta sem converter nada. "pt.*,en.*" pega português e inglês (inclusive pt-BR, en-US...).
- --ignore-errors: se o site negar UMA legenda, não vale perder o resto do que já veio (nem o vídeo inteiro, no caso do s3).
- Coisa que existe, funciona, e quase ninguém usa. Fica fora da tela [t] para não afogar o que o pessoal abre todo dia.
- GIF não tem áudio
- MKA é só áudio
- O yt-dlp é bom em stream de vídeo; foto parada ele não faz. Por isso um post de foto do Instagram não baixa e um reel baixa. Estas opções usam o gallery-dl, que é opcional: sem ele instalado o programa funciona igual.
- Sites como TikTok, Instagram, Twitter/X e Reddit só têm UM formato combinado (vídeo+áudio juntos). Um seletor "bestvideo+bestaudio" sem alternativa falha nesses sites. Adiciona "/best" no fim para cair no melhor formato combinado.
- 1080p MP3 VBR 0 MP3 320 4K melhor automático 720p FLAC playlist MP3
- Seções da tela [t], em ordem de uso.
- Seções da tela [e].
- seções até este tamanho podem dividir a linha
- v ou qualquer outra coisa → só volta
- motor → (lista, ao_vivo). Não recarrega à toa.
- qualquer outra tecla → ignora
- inválido → repete
- consultas de compatibilidade ao mesmo tempo

---

## Funções

### `_bin_path(nome)`

Caminho de um executável dentro da pasta bin local.

### `achar_ytdlp()`

Caminho do yt-dlp: prioriza o bin local, depois o PATH do sistema.

### `achar_ffmpeg()`

Caminho do ffmpeg: prioriza o bin local, depois o PATH do sistema.

### `achar_gallerydl()`

Caminho do gallery-dl: prioriza o bin local, depois o PATH.
É opcional — sem ele o programa funciona igual, só sem a aba [g].

### `resolver_binarios()`

Atualiza YTDLP, FFMPEG e GALLERYDL com o que estiver disponível agora.
(As funções abaixo resolvem AO VIVO, então isto é só para manter os
globais sincronizados — nunca fica desatualizado.)

### `_ytdlp_cmd()`

Comando do yt-dlp (bin local ou PATH), resolvido na hora do uso.

### `_gallerydl_cmd()`

Comando do gallery-dl (bin local ou PATH), resolvido na hora do uso.

### `_ffmpeg_loc()`

Flag --ffmpeg-location apontando para a pasta do ffmpeg, se houver.

### `_verifica_exe(caminho, args)`

Roda 'caminho args' e diz se o executável realmente funciona.
Pega arquivo corrompido, download parcial ou antivírus que apagou.

### `_download_com_progresso(url, destino)`

Baixa 'url' para 'destino' (Path) mostrando barra de progresso.
Retorna True em sucesso, False em erro.

### `baixar_ytdlp()`

Baixa o executável do yt-dlp para a pasta bin local.

Anotações no meio do código:

- Confere se o arquivo continua lá e realmente executa (antivírus/corrompido)

### `baixar_ffmpeg()`

Baixa e extrai ffmpeg.exe / ffprobe.exe para a pasta bin local (Windows).

### `_url_gallerydl()`

Release mais nova que ainda traz o executável do gallery-dl.
Se a API não responder, cai na última versão conhecida com binário.

### `baixar_gallerydl()`

Baixa o executável do gallery-dl para a pasta bin local.

### `_alvos_gallerydl()`

Arquivos do gallery-dl na pasta bin (incl. sobras de download).

### `_alvos_ytdlp()`

Todos os arquivos do yt-dlp na pasta bin (incl. sobras de download).

### `_alvos_ffmpeg()`

Todos os arquivos do ffmpeg na pasta bin (incl. zip/sobras de extração).

Anotações no meio do código:

- pastas extraídas por versões antigas

### `_remover_arquivos(caminhos)`

Remove os arquivos/pastas que existirem. Retorna a lista do que foi removido.

### `_desinstalar(titulo, alvos)`

Tela genérica de remoção: mostra o que existe, confirma e apaga.

### `_linha_status(nome, caminho, opcional)`

Uma linha de status: nome + ✔ instalado / ✘ não instalado.

### `_status_deps_curto()`

Marcador compacto (✔ yt-dlp · ✘ ffmpeg · ○ gallery-dl) para os menus.
O símbolo vem antes do nome de propósito: em vários terminais o ✔/✘ ocupa
duas colunas e encosta no caractere seguinte — colava no ')' e no '·'.
Com ele na frente, o que vem depois é sempre uma letra do nome.
O gallery-dl é opcional, então quando falta aparece em cinza (○), não em
vermelho: não estar instalado não é problema nenhum.

### `menu_dependencias()`

Seção para verificar e baixar yt-dlp e ffmpeg sem precisar de pip.

### `_op(oid, label, label_en)`

Cria uma opção já com todos os campos padrão preenchidos.

### `_tem_combinado(fmt)`

O seletor já termina em uma alternativa combinada ('best')?
Cuidado: procurar a substring '/best' casa dentro de '/bestvideo', que
NÃO é fallback nenhum — era esse o furo. Aqui olha alternativa por
alternativa.

### `_getch(setas)`

Lê uma única tecla sem precisar de Enter (Windows/Unix).
Retorna '\r' para Enter.
setas=True  → as setas viram '\r' (próxima) ou 'p' (anterior): é o que a
              paginação da lista de sites usa.
setas=False → teclas especiais devolvem "" e não disparam nada. Num menu,
              uma seta sem querer não pode virar uma opção escolhida.

Anotações no meio do código:

- tecla especial (setas) → 2º código
- Ctrl+C

### `tecla_menu(prefixos)`

Lê a opção de um menu em UMA tecla, sem Enter, e ecoa o que foi digitado.

Devolve:
  ""    → Enter (algumas telas usam como 'padrão')
  None  → tecla sem uso (seta, backspace...): a tela só se redesenha
  str   → a tecla em minúscula; se ela estiver em 'prefixos', espera a
          segunda tecla e devolve o par (é o caso de v1, a3, s5...).

Vale só para menu de escolha. Onde o usuário digita texto (URL, pasta,
filtro, altura, fps) e na confirmação de remoção continua valendo Enter.

Anotações no meio do código:

- mostra a 1ª e espera a 2ª
- desistiu no meio → ignora

### `_visivel(txt)`

Quantas colunas o texto ocupa de fato, sem contar os códigos de cor.

### `_bloco_secao(mapa, sec_key, ids)`

Título da seção + uma linha por opção.

### `_imprime_secoes(mapa, secoes)`

Imprime as seções. Duas curtas seguidas saem lado a lado — senão a
tela de formatos passa de 60 linhas e o rodapé some para fora do
terminal.

### `menu_extras(mapa)`

Tela [e]: o que existe, funciona e quase ninguém pede.

### `menu_galeria(mapa)`

Aba [g]: imagens e galerias, motor gallery-dl.
Fica separada das outras de propósito — '1080p' e 'FLAC' não querem dizer
nada para uma foto, e aqui uma URL vira uma pasta, não um arquivo.

### `construir_galeria_cookies()`

Galeria completa lendo os cookies de um navegador já logado.
Instagram, Pixiv e afins não entregam nada para quem não está logado.

Anotações no meio do código:

- voltou

### `menu_dicas()`

Anotações no meio do código:

- as dicas citam contagens como {formatos}, {sites}...

### `_sites_embutidos()`

Lista de reserva, lida de sites-video.txt → [nome, ...].

### `_sites_do_ytdlp()`

Lista do yt-dlp instalado → [nome, ...], já sem os extratores quebrados
e sem repetição. Devolve [] se não der para ler.

Anotações no meio do código:

- vazio, fora do ar ou repetido → pula

### `_sites_do_gallerydl()`

Sites do gallery-dl instalado → [nome, ...].
Ele lista ~937 extratores, mas vários são do mesmo site (post, perfil,
tag...). O que interessa é a linha 'Category:', que é o site em si.

### `carregar_sites(motor)`

Sites suportados pelo motor pedido: prioriza o programa instalado (mais
atual) e cai na lista embutida se ele não estiver aí.
Retorna ([nome, ...], ao_vivo).

### `menu_sites(motor)`

Lista os sites suportados, com paginação e filtro.
motor="ytdlp"   → os ~1600 sites de vídeo/áudio
motor="gallery" → os ~245 sites de imagem e galeria

Anotações no meio do código:

- 3 colunas x 10 linhas
- 1 tecla, sem Enter
- Enter / Espaço / seta → próxima
- 'p' / seta ← → anterior
- filtro: aí sim digita o texto + Enter

### `seletor_modo()`

Seletor Solo/Multi + Manual/Auto.
Retorna {"tipo": "solo"|"multi", "pausa": "manual"|"auto"}
ou None se o usuário pressionar [v] para voltar.

Anotações no meio do código:

- ── Tela 1: Solo ou Multi ──────────────────────────────────────────────
- volta para confirmacao
- input inválido → repete
- ── Tela 2: Manual ou Auto (só para Solo) ─────────────────────────────
- volta para confirmacao
- input inválido → repete

### `_menu_escolha(titulo, itens, extra)`

Mostra um menu simples [tecla] texto e devolve o valor escolhido.
'itens' = lista de (tecla, texto, valor). 'extra' = linhas avulsas iguais.
Retorna o valor, a string 'voltar' se [v], ou None se inválido (repete).

### `construir_personalizado()`

Combina resolução × codec × fps × container na hora.

Existe porque a tela [t] tem formato fixo e aqui saem 10×5×3×4 = 600
combinações — "4K em AV1 dentro de MKV" não dá para deixar pronto na lista.

A versão antiga também deixava digitar uma altura exata (900p) e re-encodava
com o ffmpeg. Foi removido: fazia upscale quando a fonte era menor que o
pedido, ignorava o codec escolhido (forçava libx264) e, em WebM, encodava em
libvpx-vp9 — horas de CPU sem aviso. Baixar é uma coisa, converter é outra.

Retorna a opção pronta, ou None se o usuário voltar em qualquer etapa.

Anotações no meio do código:

- ── Tela 1: resolução máxima ───────────────────────────────────────
- voltou
- [0] sem limite
- ── Tela 2: codec ──────────────────────────────────────────────────
- ── Tela 3: fps mínimo ─────────────────────────────────────────────
- Sempre mínimo. Na versão antiga 60 virava "pelo menos 50" e 30 virava
- "no máximo 30" — a mesma tela perguntava duas coisas diferentes.
- ── Tela 4: container ──────────────────────────────────────────────
- ── Monta o seletor ────────────────────────────────────────────────
- Três degraus: o pedido exato → só a resolução → qualquer coisa que exista.
- dict.fromkeys tira degrau repetido: sem filtro nenhum os dois primeiros
- ficam idênticos e o seletor sairia com o mesmo trecho duas vezes.

### `_msg_falta(op)`

Qual programa está faltando para esta opção.

### `_rotulo_compat(estado, op)`

Linha de resultado da checagem de uma URL.

### `pedir_urls(op)`

Pede URLs ao usuário.

Nada é checado sozinho: cada checagem é uma consulta de rede e, com vários
links, isso trava a digitação à toa — quem já sabe que o link funciona não
precisa esperar. A checagem só roda quando o usuário pede, com [c].

[c] checa · [v] volta · Enter em branco começa. O [v] é 'voltar' em todas
as telas do programa, então não podia ser ele a checar também.

Retorna a lista de URLs, ou None se o usuário voltar.

Anotações no meio do código:

- nº da URL → True / False / None
- volta ao menu, descartando o que foi colado
- redesenha, com os resultados se houve algum
- Enter em branco → começa
- pode ser [] se não digitou nada

### `_build_cmd_galeria(op, url)`

Comando do gallery-dl.
Ele já organiza a saída em <site>/<galeria>/, então basta apontar a pasta
base com -d. Diferença de fundo para o yt-dlp: lá uma URL vira um arquivo,
aqui vira uma pasta com N arquivos.
--sleep-request segura o ritmo: galeria grande sem pausa toma 429.

### `_build_cmd(op, url)`

Anotações no meio do código:

- só arquivo de texto, sem mídia nenhuma
- srt, vtt, ass, lrc — sem isso vem como veio
- container que o merge não faz (gif, aiff, mka)
- --merge-output-format é ignorado quando não há o que juntar; sem isto
- quem pede MKV/MOV às vezes recebe o container original.

### `_cmd_checar(op, url)`

Comando que só consulta (não baixa) se o formato existe para a URL.

Anotações no meio do código:

- --range 1: basta saber se o gallery-dl entende a URL, não custa ler
- a galeria inteira só para responder isso.
- legendas/thumb: depende só da URL ser válida

### `verificar_urls(op, urls, estados)`

Checa todas as URLs de uma vez e escreve o resultado em 'estados'
({nº da URL: True/False/None}). Roda MAX_CHECAGENS consultas em paralelo,
então o tempo é o da mais lenta, não a soma de todas.

Anotações no meio do código:

- yt-dlp ausente, corrompido ou apagado pelo antivírus

### `baixar_um(op, url, silent)`

Executa um download. silent=True suprime output (multi-download).

Anotações no meio do código:

- yt-dlp ausente, corrompido ou apagado pelo antivírus

### `baixar_solo(op, urls, pausa)`

Anotações no meio do código:

- auto: pausa breve para ler ✔/✘ antes de limpar

### `baixar_multi(op, urls)`

Anotações no meio do código:

- Com apenas 1 URL não faz sentido paralelo → cai no Solo automático
- yt-dlp ausente, corrompido ou apagado pelo antivírus
- encerra quem já começou para não deixar processos órfãos

### `confirmacao(op, urls)`

Tela de confirmação antes de baixar.
Enter = Solo Manual (padrão). [m] = escolher modo. [v] = voltar.

Anotações no meio do código:

- tecla sem uso → só redesenha
- usuário voltou do seletor → mostra confirmacao de novo
- volta ao menu

### `main()`

Anotações no meio do código:

- inclui os extras da tela [e]
- atualiza status de yt-dlp / ffmpeg a cada volta
- Enter ou tecla sem uso → só redesenha
- None ou [] → volta ao menu
- ids de 2 teclas
- Enter ou tecla sem uso → só redesenha
- ids de 2 teclas
- Enter ou tecla sem uso → só redesenha
- ids de 2 teclas
- Enter ou tecla sem uso → só redesenha

---

## Verificar atualizações (tela `[i]` > `[5]`)

Cada programa se identifica de um jeito diferente, e é isso que a comparação
tem que respeitar:

| programa | versão local | versão publicada | como compara |
|---|---|---|---|
| yt-dlp | `--version` → `2026.08.19` | `releases/latest` → `tag_name` | string, direto |
| gallery-dl | `--version` → `1.31.10` | release mais nova **que tenha o .exe** | string, sem o `v` da tag |
| ffmpeg | `-version` → `N-126386-...-20260901` | nome da release → `Latest Auto-Build (2026-09-01 …)` | só a **data** do build |

O ffmpeg é build diário e rolante: não existe "versão 3.2" para comparar, então
o que sobra é a data. `_data_build()` acha `AAAAMMDD` em qualquer um dos dois
formatos e `_data_legivel()` devolve `2026-09-01` para a tela.

O gallery-dl parou de publicar `.exe` na série 1.32, então `_release_gallerydl()`
varre as 30 releases mais novas e para na primeira que **tenha o binário** — se
voltarem a publicar, ele pega sozinho, sem mexer no código.

`[a]` baixa tudo que estiver atrasado ou faltando de uma vez. É um toque a mais
de propósito: o ffmpeg tem ~150 MB e não deve começar a baixar só porque você
abriu a tela para dar uma olhada.

---

## Bugs corrigidos na auditoria da V12

- **Pasta colada entre aspas era recusada.** No Windows, Shift + botão direito >
  "Copiar como caminho" entrega `"C:\...\pasta"` **com aspas**, e
  `os.path.isdir` devolve `False`. Agora `mudar_pasta()` tira aspas e resolve
  `~` e variáveis de ambiente.
- **Uma dica com marcador desconhecido derrubava a tela.** `linha.format()`
  levanta `KeyError` se alguém escrever `{qualquercoisa}` numa dica. Agora o
  format é protegido: marcador que não existe fica como está.
- **Opção de playlist num vídeo avulso criava uma pasta `NA`.**
  `%(playlist_title)s` vira o texto literal `NA` quando não há playlist. Trocado
  por `%(playlist&{}|)s/%(playlist_index&{:02d} - |)s%(title)s.%(ext)s`: com
  playlist vira pasta, sem playlist some e a barra sobrando encosta na anterior,
  que o Windows normaliza. Atenção: a `/` **dentro** do `&…|` é sanitizada e
  desaparece — por isso ela fica fora do condicional.
- **Chaves duplicadas no dicionário de textos.** As chaves `atu_*` foram parar
  duas vezes no bloco `pt` e nenhuma no `en`. Pegado pela checagem de chave
  repetida, não pelo olho.

---
## V13 — Transcrição, cores e sites ocultos

### Transcrição  (`[c]` no menu principal)

Duas perguntas: **só a transcrição** ou **vídeo + transcrição**, e o tipo do texto
(**MD**, **TXT** ou **JSON**). Tudo cai numa pasta com o nome do vídeo
(`%(title).80s/` — limitado a 80 caracteres porque o título aparece duas vezes
no caminho e o Windows para em 260).

Os mesmos modos existem no `[t]`, seção `t`: `t1`–`t3` só texto, `t4`–`t6` vídeo + texto.

Linha: `[HH:MM:SS] texto`. No JSON: `{titulo, idioma, trechos:[{inicio, tempo, texto}]}`.

**Por que yt-dlp e não `youtube-transcript-api`:** o yt-dlp já está no `bin/` e já
sabe pegar a legenda. A biblioteca pediria `pip install`, e o programa existe para
rodar sem instalar nada. O resultado é o mesmo.

**Como funciona:** o yt-dlp baixa a legenda em `json3` (o formato do YouTube, sem as
linhas repetidas que o VTT das legendas automáticas tem) e `_converter_transcricoes()`
transforma em MD/TXT/JSON e apaga o `.json3`. Só converte arquivos criados nesta
rodada. O YouTube entrega o mesmo texto com dois códigos (`pt` e `pt-orig`, `en` e
`en-en`); se o conteúdo é idêntico, fica um arquivo só (o de nome mais curto).

**Limites:**
- Idiomas em `SUB_LANGS` (`pt.*,en.*`).
- `json3` é do YouTube. Em outros sites só sai se o site entregar `json3`; senão o
  item acusa ✘ em vez de criar arquivo vazio.
- Vídeo sem legenda → ✘. Em vídeo + transcrição, o vídeo baixa mesmo assim, mas o
  item sai ✘ porque faltou o texto.
- No modo Multi o ✔/✘ é do download; a conversão roda uma vez no fim.

### Cores das opções

`_cor_op()` decide pela opção: **vermelho** = vídeo, **verde** = áudio (inclui
`bestaudio`, AIFF, MKA e playlist de áudio), **ciano** = texto ou imagem (legenda,
transcrição, capa, metadados, galeria). `_legenda()` mostra isso no topo das telas.

### Sites ocultos (`[w]` > `[o]`)

Sites de conteúdo adulto saem da lista normal e ficam numa aba `[o] ocultos` (em cinza).
`_adulto(nome)` decide pelo nome: um regex (`ADULTOS_RE`) para o que se repete
(`porn`, `xxx`, `hentai`, `fap`...) mais uma lista fixa (`ADULTOS_EXTRA`) para os
que o nome não entrega. O contador do menu (`TOTAL_SITES`) já desconta os ocultos.
Como a lista de sites vem do yt-dlp/gallery-dl instalados, site novo é classificado
só pelo nome — se um escapar, adiciona em `ADULTOS_EXTRA`.
Cuidado com o regex: `sex` casava dentro de `ParamountPressExpress`; por isso é `(?<!s)sex`.

### Pouco usados (`[e]`, antes "Formatos raros")

Para a tela `[t]` não ficar com 64 linhas, os formatos que quase ninguém pede saíram dela
e foram para `[e]`. **Nada foi apagado:** os códigos continuam os mesmos (`v2`, `a5`, `k3`,
`c2`...) e funcionam digitados em qualquer uma das duas telas.

Saíram do `[t]`: `v2` `v9` `v0` `s7` (qualidades extremas) · `k3` `c2` `c3` `c4`
(container e codec) · `a3` `a4` `a5` `a7` `a0` `ad` (áudio). Para mudar o que fica onde,
é só mexer em `SECOES` e `SECOES_EXTRA`; as contagens do menu (`N_FORMATOS`, `N_EXTRAS`)
são calculadas dali.

### Qualidade e fps no vídeo + transcrição

`t4`–`t6` (e o `[c]` com vídeo) perguntam resolução e fps antes de baixar
(`escolher_qualidade()`). "Até 30 fps" usa `[fps<=30]`, que deixa o arquivo menor, bom
para mandar para IA. O seletor tem três degraus (pedido exato → só a resolução → `best`),
então nunca falha por falta da combinação exata. A opção original no `mapa` não é
alterada: sai uma cópia com o `fmt` e o rótulo novos.

### Cor dividida (opções mistas)

`_chave()` pinta metade da tecla com a cor principal e metade em ciano quando a opção
junta mídia com texto/imagem: `t4`–`t6`, `s3` (legenda embutida), `s4` (capítulos e
metadados) e `ab` (MP3 + capa). Quem decide é `op["transcr"]` ou uma das flags em `MISTOS`.
