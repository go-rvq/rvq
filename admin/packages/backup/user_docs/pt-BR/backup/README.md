# Backup

Uma cópia da **aplicação inteira** — o banco de dados, os arquivos do site,
os uploads, o próprio programa, a sua configuração —, cada uma um **state**.
Um cliente baixa o state num diretório, e a aplicação sobe nele.

Um state é feito no próprio servidor, sem parar a aplicação: os arquivos
são ligados (hard links) e não copiados — um state ocupa no disco só o que
mudou desde então —, e um **manifesto** lista cada arquivo com o seu sha256.
O cliente compara o manifesto com o que já tem e baixa só o que mudou.

## Um state novo

**Novo** pede:

- **Descrição**: por que este state ("antes da migração 2.0").
- **Fontes**: o que entra. Sem alguma, o state é **parcial**: serve para
  recuperar uma parte, mas não sobe a aplicação sozinho.
- **Manter**: a retenção nunca o apaga.

Ele entra **na fila** e é **gerado** em segundo plano; a lista e o detalhe
mostram o progresso de cada fonte. Fica **pronto**, ou **falhou** (o erro no
detalhe), ou foi **cancelado**.

Um state também é feito sozinho, todo dia (origem **agendado**). Dos
states prontos, ficam os 7 mais novos (e outros tantos dos que falharam ou
foram cancelados); os marcados **Manter** ficam sempre.

## O detalhe

- **Estado**, **Origem**, **Criado por**, **Início** e **Fim**, **Arquivos** e
  **Tamanho**, **Manifesto (sha256)**.
- **Por fonte**: os arquivos, o tamanho, o tempo e os avisos de cada fonte.
- **Download**: pronto, o link do manifesto e as **rotas do cliente**, com o
  id do state.
- **Downloads**: as sessões de download abertas para ele.

Um state sendo gerado não pode ser excluído: cancele-o antes. Um state cujos
arquivos sumiram (a pasta removida no servidor) é marcado como falho ao
reiniciar a aplicação.

## Os arquivos de um state

**Arquivos**, no detalhe de um state pronto, abre os seus arquivos no
explorador, só para leitura: navegue pelas pastas, veja um texto ou uma
imagem e baixe.

- O ícone de download da barra baixa a pasta aberta em `.tar.gz`; com
  itens selecionados, o que estiver selecionado.
- Um arquivo vem como ele é; uma pasta, num `.tar.gz`.
- Mais de um item: um menu deixa escolher entre **um `.tar.gz`** com todos
  e **um a um**.
- O menu de contexto (clique direito) faz o mesmo: na área vazia, a pasta
  aberta; num item ou na seleção, o que estiver selecionado.

Quem pode ver o state pode ler todos os seus arquivos.

## Um link para baixar tudo

**Link de download (.tar.gz)**, no detalhe, cria um link de 24 horas que
baixa o state inteiro sem login (veja a ação). Os links criados ficam em
**Links**, onde podem ser revogados.

## Baixar um state

Um programa baixa um state com uma **chave de acesso** (o seu perfil ›
**Chaves de acesso**, pelo **+** da lista: o código aparece uma vez). A
chave só alcança o que as suas linhas concedem: dê a ela `admin:backup:*`
(esta página, com **Baixar**) — e nada mais.
A chave abre uma **sessão**, que dá um **token**; o token baixa o manifesto
e os arquivos — e renova a sessão — por uma hora.

```
ADMIN=https://seu-site/admin
KEY=hck_…                                   # a chave de acesso

# o state pronto e completo mais novo
curl -fsS -H "Authorization: Bearer $KEY" "$ADMIN/!backup/latest"
# → {"id":"…","created":"…","files":…,"bytes":…}

# uma sessão: o token
curl -fsS -X POST -H "Authorization: Bearer $KEY" "$ADMIN/!backup/<id>/session"
# → {"token":"…","expires":"…","state":"<id>","manifest":"…","files":"…"}

# o manifesto e cada arquivo, pelo token
curl -fsS -H "Authorization: Bearer $TOKEN" "$ADMIN/!backup/<id>/manifest" -o manifest.gz
curl -fsS -H "Authorization: Bearer $TOKEN" "$ADMIN/!backup/<id>/files/<caminho>" -o <caminho>
```

Um arquivo aceita **Range** (um download interrompido continua de onde
parou) e **If-Match** com o seu sha256 (o ETag): se o arquivo mudou, a
resposta é 412 em vez de um arquivo misturado.

O manifesto é um texto compactado (gzip), uma linha por entrada, separada
por tabulações: o sha256 (base64url, sem `=`), o modo, a data, o tamanho, o
tipo (`f` arquivo, `d` pasta, `l` link) e o caminho.

## O cliente: `app backup pull`

O próprio programa da aplicação traz um state para um diretório com a
estrutura real da aplicação — o binário, a configuração, o dump do banco,
os arquivos do site, os envios. Ele roda sem banco e sem subir nada.

```
BACKUP_URL='https://seu-site/admin/!backup' BACKUP_KEY=hck_… \
  app backup pull --dest /srv/copia
```

- **`BACKUP_URL`** (ou `--from`) é o endereço do backup **como esta
  máquina o alcança** — por um proxy, de outro container: o seu. As rotas
  do servidor são relativas a ele. Só https (http só na própria máquina;
  `--insecure-http` libera).
- **`BACKUP_KEY`** é a chave de acesso — só pelo ambiente, nunca numa
  opção (ela apareceria nos processos e no histórico).
- `--state <id>` traz um state; sem ele, o pronto e completo mais novo.
- Compara com o que já está no diretório pelo sha256 (um cache em
  `.backup/sums.gz`): o igual fica; só o modo ou a data, ajustados; um
  arquivo movido é **copiado aqui**, não baixado; o que falta ou difere é
  baixado — em paralelo (`--workers`), retomando um download interrompido.
- O que está nas pastas do state e saiu dele vai para
  **`.backup/trash/<data>/`**; nada mais do diretório é tocado.
- Os **arquivos do site** vêm como o repositório (o `.git`) e o que não
  estava commitado; o cliente escreve o resto da cópia de trabalho pelo
  índice (precisa do `git`). Ele nunca usa a config, os hooks ou os
  filtros do `.git` do servidor: faz um repositório seu em
  `.backup/git/`. Não rode `git` direto no `.git` da cópia sem conferir a
  config dele.
- Rode de novo quando quiser: só o que mudou vem.
- **`app backup verify --dest /srv/copia`** confere a cópia contra o
  state: cada arquivo lido (`--fast` usa o cache), as pastas, os links, a
  cópia de trabalho contra o índice, e nada a mais nas pastas do state.
  Termina com erro se algo não confere; `--metadata` mostra também o modo
  e a data.

### A autoatualização: `--self-update`

`--self-update` troca antes o programa pelo binário do state e roda de
novo. O binário é executado, então só é aceito:

- **assinado** por uma chave em que o programa que roda confia — a chave
  de quem compila, nunca a do servidor (quem tomasse o servidor assinaria
  o que quisesse);
- **mais novo** que o programa que roda: a assinatura diz quando foi
  emitida, e o cliente guarda a do seu binário ao lado dele (`app.sig`).
  Um binário mais antigo — assinado no seu tempo e servido de novo — é
  recusado;
- da mesma plataforma, e só por https.

Quem compila faz a chave uma vez e a guarda fora do servidor:

```
app backup keygen --out ~/.chaves/backup-sign.key   # diz a chave pública
```

A chave pública entra no programa ao compilar:

```
go build -ldflags "-X github.com/go-rvq/rvq/x/packages/backup/client.TrustedKeys=<chave pública>" …
```

e cada binário é assinado antes de ir para o servidor — `app.sig` ao lado
dele, que o backup leva junto:

```
app backup sign --key ~/.chaves/backup-sign.key ./app
```

Um programa sem chave, um binário sem assinatura ou assinado por outra
chave: a troca é recusada (um erro) e nada muda.

As abas **Cliente (app)**, **Bash (curl)** e **Python** do detalhe de um
state trazem o comando e dois scripts prontos, com o id do state.

## A cópia rodando

O `app.yml` que vem no state é o **de produção** (o banco, os segredos).
Uma cópia só sobe com o seu próprio **`app.backup.yml`**, ao lado dele, lido
por cima: o banco da cópia, a sua porta.

```yaml
# /srv/copia/app.backup.yml — seu, nunca do servidor
env:
  DB_PARAMS: "user=… password=… dbname=copia host=localhost port=5432"
  SERVER_ADDR: "127.0.0.1:9030"
```

- **`app backup restore-db --dest /srv/copia`** carrega o dump do state no
  banco do `app.backup.yml` (`pg_restore --clean`; `PG_RESTORE` escolhe o
  programa). Recusa o banco do `app.yml` (o de produção) e um
  `app.backup.yml` que tenha vindo do servidor.
- Sem `app.backup.yml`, a cópia **não sobe** (o `app.yml` dela é o de
  produção).
- A cópia sobe em **standby**: nada sai dela — sem tarefas, sem e-mails,
  sem ler a caixa de entrada; o topo do admin diz **Standby**. Promovê-la é
  `HERMON_STANDBY=0`.
- Entra-se na cópia com as **contas e senhas do banco de origem**. O que o
  servidor tinha só no ambiente do processo (o `compose`, o systemd), e não
  no seu `app.yml`, não vem — `LOGIN_INITIAL_USER_PASSWORD`, por exemplo:
  ponha no `app.backup.yml` o que faltar.

## Permissões

- **Ver** a página: a lista, o detalhe, a página **Arquivos** (ler e baixar os arquivos de um state), o manifesto pelo admin.
- **Criar**, **Editar** (a descrição, **Manter**), **Excluir**, **Cancelar**.
- **Baixar** (`!download`): o cliente (o manifesto e os arquivos por uma
  chave de acesso) e o **Link de download** — todos os dados e segredos da
  aplicação. Dê-a com cuidado.

## Caminhos estáveis

O cliente usa o serviço `!backup`, fora das páginas do menu e do login do
admin (veja o guia **Caminhos estáveis**). Os endereços não mudam com o
menu. `<admin>` é o endereço do admin.

| Método | Caminho | Acesso | O que dá |
| --- | --- | --- | --- |
| GET | `<admin>/!backup/latest` | chave de acesso | o id do state pronto e completo mais novo |
| POST | `<admin>/!backup/{id}/session` | chave de acesso, ou o token (renova) | uma sessão: o seu token, os endereços do manifesto e dos arquivos |
| GET | `<admin>/!backup/{id}/manifest` | token, ou a sessão do admin | o manifesto |
| GET | `<admin>/!backup/{id}/files/{caminho}` | token | um arquivo do manifesto (Range, If-Match) |
| GET | `<admin>/!backup/{id}/archive/{token}.tar.gz` | link | o state inteiro em `.tar.gz` (24 horas; sem Range) |
| GET | `<admin>/!backup/{id}/fs/api/fs/{op}?path=…` | sessão | o explorador da página Arquivos: listar, ler, baixar (só leitura) |

O link de download não pede `Authorization`: o próprio link é o acesso. Nos outros caminhos, sem o cabeçalho `Authorization`, um pedido vai ao admin: pela sessão do
admin, só o manifesto (o link do detalhe). Respostas de erro são JSON
(`{"error": "…"}`): 401 sem chave ou com uma recusada, 403 se a chave não
pode baixar, 404 se o state não existe, 409 se ainda não está pronto.
