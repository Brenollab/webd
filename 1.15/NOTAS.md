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

## O que não tem (de propósito)

- Clique de mouse e o brilho animado que passa pelo logo (o yoinks tem). Aqui
  só tem a entrada do logo, letra por letra.
- Modificadores (`+legenda`, `sem-patrocinio`, `chrome` para cookies, `-j`)
  continuam só no comando: `webd LINK 1080 +legenda chrome`.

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
  downloads reais (ogg, `link wma`, galeria, cancelar, erro, pasta, idioma).
  Imprime cada quadro em texto. Precisa de internet e leva cerca de 1 minuto.
