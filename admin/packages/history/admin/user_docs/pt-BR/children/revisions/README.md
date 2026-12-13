# Revisões

Todo salvamento de um registro cria uma **revisão**: o que o registro
continha, quem o salvou, quando e de onde. As revisões são listadas das mais
recentes às mais antigas.

- Abra uma revisão para ver o registro como era então, desenhado pelo detalhe
  do próprio model. Uma tarja no topo diz que é o detalhe de uma revisão (o
  hash, quando, quem; "Atual" se é a mais nova); se o registro foi excluído
  depois, o aviso da exclusão (o da lixeira, se ele está nela) — mas a revisão
  continua aberta.
- Na revisão, {%= admin.doc("actions/compare_revisions").link %} abre as
  revisões com ela de referência.
- Cada linha tem o botão de comparar: com a referência, quando há uma; com a
  atual, senão.
- Selecione duas revisões e escolha **Comparar selecionadas** para ver o que
  mudou entre elas — veja {%= admin.doc("actions/Diff").link %}.
- Volte a uma revisão com {%= admin.doc("actions/revert").link %}.
- Veja onde uma revisão foi feita com {%= admin.doc("actions/origin").link %}.
- Um link com `?reference=<hash>` faz da revisão a referência (destacada como
  com `highlight`).
- Um link com `?highlight=<hash>` destaca uma revisão (em azul; a atual fica em
  verde) e abre a lista na página em que ela está.
