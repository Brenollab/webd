# webd 2.0 (Go)

Reescrita da 1.15 (Python) em Go, com as mesmas funções. A 1.15 e a 1.13 ficam só no PC
do dono, na pasta `python/` (fora do git).

## Por que Go

- **Um exe só, sem Python.** Antes era preciso ter Python 3.8+; agora o instalador copia
  o `webd.exe` (8 MB) e pronto. Testado num Windows zerado (Windows Sandbox).
- **Abre mais rápido:** ~0,19 s contra ~0,6 s do Python (`webd --version`).
- O download em si continua no `yt-dlp`, `ffmpeg` e `gallery-dl`: a velocidade de baixar é
  a mesma. Mudou o que fica em volta (abrir, desenhar a tela, ler teclas).
- HTTPS usa o verificador do Windows: some o problema de certificado da 1.15 num Windows
  novo (lá precisava do `curl.exe` de reserva).

## O que mudou para quem usa

- `webd` vira `webd.exe` na pasta `go` (ou `Downloads\webd` instalado). O PATH aponta para
  ela; não existe mais `webd.cmd`.
- `webd ferramentas` mostra as versões (na 1.15 só pelo modo de linha antigo).
- Sem terminal (saída em pipe) e sem argumentos, ele mostra o uso em vez do modo de
  perguntas linha a linha da 1.14, que saiu.
- Galeria sem o `gallery-dl` instalado mostra "rode webd instalar" na tela, em vez de sair
  da tela para perguntar (o instalador já baixa os quatro).
- Colar com o Windows Terminal usa "bracketed paste": vários links colados de uma vez
  chegam inteiros, mesmo com quebra de linha.

## Bugs achados no caminho (e corrigidos)

- No console clássico o botão "baixar outro" ficava mais largo que a moldura (o `↵` vira
  `enter` depois de medir). Agora a troca acontece antes de medir. A 1.15 tinha o mesmo.
- Fechar a janela no meio de um download registrava o link como "deu erro (falhou)":
  o yt-dlp morre junto e parecia falha. Agora fica em "não terminaram".
- Um download cancelado podia deixar um yt-dlp rodando se começasse logo depois do esc
  (a nova tentativa com deno). Agora é morto na hora.
- Ctrl+C na pergunta "Falta o yt-dlp. Baixar agora?" contava como "sim".
- O teste da tela da 1.15 gravava uma vez no `config.json` de verdade (a pasta de destino
  foi parar na pasta de teste). Corrigido lá e aqui o teste nunca toca no arquivo real.

## Segurança: o que ele pode e não pode mexer

- **Nada fica rodando.** Sem serviço, sem tarefa agendada, sem iniciar com o Windows.
  Os filhos (yt-dlp, ffmpeg, gallery-dl, deno) ficam num Job Object que o Windows mata
  quando o webd fecha, até se a janela for fechada no X ou o webd travar. Só o Explorer
  ("abrir pasta") e o Bloco de Notas ("editar ajustes") ficam abertos, de propósito.
- **Onde ele grava:** só na pasta dele (`bin`, `cache`, `config.json`, `historico.json`,
  `webd.log`) e na pasta de download escolhida.
- **Pasta do sistema é recusada:** raiz do disco, Windows, Arquivos de Programas e
  ProgramData não são aceitas como pasta de download (na tela, no `-o` e editando o
  `config.json` à mão; à mão, volta para Downloads).
- **O que ele apaga:** só o que ele mesmo criou: `.part` deste download ao cancelar, o
  arquivo original depois de converter, as legendas `.json3` depois de virar texto, e os
  temporários dele. `webd remover` apaga só as ferramentas que ele baixou em `bin`, não a
  pasta inteira.
- **Registro:** só a variável PATH do seu usuário, para pôr ou tirar a pasta do webd.
  Nada de admin.
- **Desinstalar:** apaga `Downloads\webd` só se lá dentro tiver o `webd.exe` (uma pasta
  sua que por acaso se chame `webd` não é apagada).
- **Rede:** só o GitHub (para baixar e atualizar as ferramentas) e os sites dos links que
  você colar. Nada de telemetria.

## Por dentro

- `formatos.go`: as palavras viram um `Spec` (`montar`) e o `Spec` vira a linha do
  yt-dlp (`cmdYtdlp`), igual à 1.15.
- `tela.go`: `App` guarda o estado; um `sync.Mutex` protege tudo o que as goroutines de
  download mexem. `loopTela` desenha, espera teclas e repassa; os testes trocam o teclado
  por uma lista de teclas.
- Teclas: `golang.org/x/term` põe o console em modo cru com entrada VT (setas viram
  `\x1b[A`, Ctrl+C vira a tecla `\x03`). `separar()` transforma isso em teclas.
- Windows: Job Object com "mata ao fechar" (os filhos morrem com o webd), e o fechamento
  da janela chega como SIGTERM: dá tempo de escrever o `webd.log`.
- `config.json` lido por reflexão: chave faltando ou valor inválido volta para o padrão.

## Como conferir

- `go test .`: formatos, ajustes, log, teclas, transcrição (sem internet, ~1 s).
- `go test -tags rede -run TestTelaReal -v`: a tela com teclas falsas e downloads reais
  (ogg, `link wma`, galeria, cancelar, erro, ajustes, idioma, sair no meio). ~30 s.
- `go test -tags console -run TestConsole -v`: abre o `webd.exe` de verdade num console,
  digita com eventos de teclado reais, lê a tela, e fecha a janela no meio de um
  download (confere o `webd.log` e que nenhum yt-dlp ficou rodando). ~12 s.
