# Notas da 1.15 (webd)

Só documentação: o programa não lê nada daqui.

## O que mudou da 1.14

- **Tela nova, no estilo do [yoinks](https://github.com/pablostanley/yoinks)**
  (MIT, Pablo Stanley). Rodar `webd` sem nada abre uma tela cheia: logo, caixa
  "Cole um link" com botão, e depois um painel com as escolhas. O prompt de
  texto `link › formato ›` da 1.14, com a tabela crua do `f`, saiu da frente.
  Ele só volta quando a entrada não é um terminal (pipe, script).
- **O yoinks não foi usado de base.** Ele é Node/React e baixa só mp4 por
  resolução ou mp3. Aqui a tela foi refeita em Python, sem dependências, em
  cima do motor do webd: todos os formatos, transcrição e gallery-dl continuam.
- **Painel com três abas:** vídeo (resoluções reais do link, com tamanho;
  `⇥` troca entre 13 formatos), áudio (19 formatos, com uma dica curta) e
  extras (legenda, transcrição, capa, info, descrição, comentários, galeria).
- **Colar um link já abre** (dá para reconhecer a colagem). Escrever
  `link mp3` pula o painel. Se o yt-dlp não achar vídeo, `g` tenta como galeria.
- Link de playlist mostra quantos vídeos tem. Link de vídeo dentro de uma
  playlist ganha `p`, para baixar só aquele vídeo ou a playlist inteira.
- **Também:**
  - barra de progresso grande;
  - `esc` cancela e apaga os `.part`;
  - `o` abre a pasta com o arquivo selecionado;
  - `↑` mostra o histórico de links (fica salvo no `config.json`);
  - `^p` troca a pasta e `^l` troca o idioma;
  - se tiver um link copiado, `⇥` cola ele.
- Ctrl+C na tela fecha direto, sem o "Deseja finalizar o arquivo em lotes?"
  do cmd.

## Depois, na mesma versão

- **Tudo arredondado:**
  - o botão virou uma célula `╭──╮` colada na caixa do link (`┬ ┴`), em vez do bloco quadrado;
  - a barra de progresso usa `━──`;
  - o indicador de carregamento é um canto que gira (`╭╮╯╰`).
- **cmd clássico:** a fonte Consolas não tem `❯ ✓ ✗ ▶ ◆ ↵ ⇥` nem o braille do
  indicador. Fora do Windows Terminal (sem `WT_SESSION`) a tela troca esses
  símbolos por `› √ × ► ♦ enter tab`.
- **Fechar mata tudo:**
  - o webd entra num Job Object do Windows com KILL_ON_JOB_CLOSE, então yt-dlp, ffmpeg e gallery-dl morrem junto, até fechando no X;
  - o `esc` mata a árvore inteira com `taskkill /T`;
  - Ctrl+C na tela fecha sem a pergunta do cmd.
- **`webd.log`** (na pasta do webd, fora do git): ao fechar, anota os links que
  não terminaram e os que deram erro. Cancelar com `esc` é de propósito e não
  entra no log.
- **Instalador** `instalar.ps1`, de uma linha. Também tem `webd path --tirar`.
- **Bugs que o debug achou:**
  - Num Windows novo o Python não conseguia baixar do GitHub (CERTIFICATE_VERIFY_FAILED). Agora usa o `curl.exe` do Windows como reserva. Apareceu no teste no Windows Sandbox.
  - Colar vários links em linhas separadas juntava todos num só.
  - `esc` deixava `.part` nas subpastas (playlist e transcrição).
  - O ⇥ colava o link que estava copiado quando a tela abriu, não o atual.
  - O erro "Sign in to confirm you're not a bot" virou uma dica: `LINK chrome`.

## Velocidade, ajustes e pasta própria

- **Velocidade** (vídeo de 3:33 em 1080, do colar ao arquivo pronto): 14,4 s → 3,3 s.
  - `yt-dlp_win.zip` (desempacotado) abre em 0,56 s; o `yt-dlp.exe` único levava 1,43 s.
  - `modo_rapido` passa `--no-js-runtimes`: pula o desafio de JavaScript do YouTube
    (~6 s). Sem ele só some o formato 18 (360p com áudio junto). Se o download falhar
    com erro de desafio, assinatura ou 403, refaz sozinho com o `deno`.
  - O JSON da consulta é reaproveitado no download (`--load-info-json`), em vez de
    consultar o site duas vezes. Se esse JSON estiver velho, refaz do zero.
  - `--concurrent-fragments` (ajuste `partes_paralelas`) e imports preguiçosos
    (abrir o programa: ~450 ms → ~310 ms).
- **Ajustes**: `^p` na tela, ou `config.json` à mão. `PADRAO` tem os valores de
  fábrica e `arrumar_config()` completa chave faltando e desfaz valor inválido.
  O histórico saiu do `config.json` para `historico.json`.
- **Tudo numa pasta**: o instalador cria `Downloads\webd`. Caches do yt-dlp,
  gallery-dl e deno vão para `webd\cache` (`--cache-dir`, `-c`, `DENO_DIR`), não para
  o AppData. `-Remover` apaga a pasta inteira e tira do PATH; o que foi baixado fica.
- Download das ferramentas tenta 3 vezes (a primeira conexão às vezes falha no DNS).
- Testado no Windows Sandbox: instala as 4 ferramentas, `webd` funciona num cmd
  novo, nada aparece no AppData, desinstalar não deixa rastro.

## O que não tem (de propósito)

- Clique de mouse e o brilho animado que passa pelo logo (o yoinks tem). Aqui
  só tem a entrada do logo, letra por letra.
- `-j` e os modificadores avulsos (`+capa`, `capitulos`, `live`) continuam só no
  comando. Legenda embutida, sem patrocínio e cookies do navegador viraram ajustes.

## Por dentro

- `tela.py` só desenha e lê teclas. Quem baixa é `webd.executar()`, o mesmo
  caminho do cmd. A escolha vira palavras de formato (`["ogg"]`, `["tr","txt"]`)
  e passa por `montar()`.
- O link é consultado com `yt-dlp -J --flat-playlist --no-playlist`: é rápido
  e não abre cada vídeo de uma playlist.
- `rodar_ytdlp` e `rodar_galeria` aceitam `cb(evento, dado)`. A tela usa isso
  para receber o progresso, em vez de deixar eles imprimirem.
- Teclas: `msvcrt` no Windows (com o Ctrl+C virando tecla) e `termios` no
  Linux/Mac.

## Como conferir

- `python teste_webd.py`: o leitor de formatos.
- `python teste_tela.py PASTA_VAZIA`: roda a tela com teclas falsas e
  downloads reais (ogg, `link wma`, galeria, cancelar, erro, ajustes, pasta, idioma,
  log ao fechar). Imprime cada quadro em texto. Precisa de internet, leva ~25 s.
