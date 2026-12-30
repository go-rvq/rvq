# Reverter para esta revisão

Faz o registro voltar a ser o que era na revisão escolhida. A mudança é um
novo salvamento: ela cria uma nova revisão, então as revisões posteriores à
escolhida não se perdem, e uma reversão pode ela mesma ser desfeita.

Abra a revisão e escolha **Reverter para esta revisão** no menu dela
(**⋯**).

Antes de salvar, as alterações aparecem como as de um git: à esquerda, os
campos que mudam; à direita, o campo escolhido, com o valor atual e o valor
depois de reverter lado a lado, alinhados e rolando juntos. As setas vão para
a próxima alteração e para a anterior. Nada muda até você confirmar.

O lado direito é uma proposta, e **o que ele mostrar é o que será salvo**:

- corrija nele o que a revisão tinha: cada campo se edita como no formulário do
  registro — uma escolha, um interruptor, o seletor de ícones —, ou como texto
  (**<>**);
- a **caixa de seleção** de cada alteração diz se ela é revertida: desmarcada, o
  que o registro tem agora fica ali, e a alteração continua visível, esmaecida,
  para ser marcada de novo;
- em cada alteração, **›** copia o que o registro tem agora, e **‹** aceita o que
  a revisão tinha — a alteração fica resolvida e deixa de ser marcada;
- no início da barra, **»** mantém tudo do atual no campo, e **«** usa de novo
  tudo da revisão, deixando de lado o que foi digitado;
- **Desfazer** e **Refazer** percorrem tudo isso em um texto;
- um texto rico ou em Markdown é comparado no próprio editor (o olho), com a
  barra e as ferramentas dele: os parágrafos que mudaram ficam marcados e lado a
  lado, cada um com a mesma caixa, **‹** e **›**; **<>** mostra o texto.
- a configuração de uma tabela, de um diagrama, de abas… (**Comparar a
  configuração**) também se edita, propriedade a propriedade; **Aplicar** a leva
  para o lado direito.

Os campos também têm caixa de seleção, na árvore e na barra deles — a de uma
pasta vale para os que estão nela; **Todos os campos**, para todos —: o desmarcado
**fica como está**. Um traço diz que só algumas das alterações dele estão marcadas.
Campos que só fazem sentido juntos, como quem pode ver uma página e a lista dessas
pessoas, têm a marca de um elo: são marcados, e revertidos, juntos. Sem nada
marcado, nada é salvo.

Um campo que não se escreve como texto (um arquivo, um registro escolhido) é
restaurado inteiro, ou fica como está. O que foi digitado é validado como no formulário do
registro: se algo for recusado, os erros aparecem e nada é salvo.

Os campos vêm na ordem e nas abas do formulário do registro; os que o formulário
não tem ficam no fim, em **Outros**.

Um campo que você não pode editar é só comparado, com um cadeado e uma nota: ele
fica como está. Se alguém mudar o registro com a prévia aberta, a reversão é
recusada — o que foi salvo não se perde — e **Abrir a reversão de novo** a mostra
com o registro como está agora.
