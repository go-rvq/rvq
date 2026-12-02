# Publicar

**Publicar** põe os commits do seu rascunho no site: os visitantes passam a
ver o site como ele o faz. Os estilos e scripts novos chegam aos navegadores
na hora — o endereço deles muda com a versão.

Publicar pede três coisas, e diz quando falta alguma:

- **Todas as alterações com commit** — faça o commit ou descarte o que
  sobrou.
- **O rascunho em dia com o site** — se outra pessoa publicou depois que o
  seu rascunho foi feito, use **Atualizar**: os commits dela entram no seu
  rascunho, os seus vão por cima, e as suas alterações sem commit ficam. Se as
  duas mudaram o mesmo trecho de um arquivo, a atualização é desfeita e o
  rascunho fica como estava: combine com a outra pessoa, ou **Recomeçar**.
- **O site sem alterações feitas por fora** — se um arquivo do site foi mudado
  fora deste editor, nada é sobrescrito: quem cuida do servidor precisa ver.

O rascunho é conferido de novo antes de publicar, como no commit.

## Releases: voltar atrás

Onde o site é servido **por releases** (a configuração do servidor), cada
publicação — pela página ou por um push — faz a **release** do commit
publicado, uma pasta só de leitura com os arquivos dele, e troca o site para
ela **de uma vez**: um visitante vê o site de antes ou o de depois inteiro,
nunca uma mistura. Os arquivos do site nunca mudam por fora, e o terceiro
item acima nunca falta.

A aba **Releases** da página lista as releases guardadas (as últimas, a
atual e a anterior sempre): o commit de cada uma, quem o fez e desde quando
ela é a servida. **Voltar a esta** faz o site servir uma delas na hora
(`!rollback`). O ramo não se move: a página avisa que ele está à frente, e a
próxima publicação faz a release do commit dele.
