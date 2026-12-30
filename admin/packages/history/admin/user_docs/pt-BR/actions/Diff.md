# Comparar selecionadas

Mostra o que mudou entre duas revisões de um registro, campo a campo: o que
foi removido em vermelho, o que foi acrescentado em verde.

Os campos que mudaram ficam à esquerda, os de dentro de um campo estruturado
numa pasta com o nome dele; o escolhido aparece à direita, com as duas versões
lado a lado: como o detalhe o desenha (o olho) ou como texto (**<>**).

Como na comparação de duas pastas, um campo que era vazio é um novo (**A**), um
que ficou vazio foi excluído (**D**), e os outros foram alterados (**M**). Um
campo estruturado que só uma das versões tem não é aberto em pastas: aparece
inteiro.

Uma versão sem nada no campo aparece toda hachurada, com **Vazio nesta versão**
no meio. **Não** e `0` são valores, e um campo que não foi preenchido mas tem um
padrão mostra o padrão.

Num texto rico, o que não é texto para escrever aparece à parte: tabelas,
Sheets, gráficos, diagramas e vídeos como **cartões**; abas, botões, fórmulas e
cartões de link desenhados dentro de uma **moldura** com o nome deles. Num
Markdown, as linhas deles têm uma barra à esquerda. Quando um deles mudou, o
botão **Comparar a configuração**, no meio, abre as propriedades que mudaram na
mesma árvore: `Células/B3` de uma tabela, a fonte de um diagrama, o título e o
conteúdo de cada aba. De uma Sheet ou de um gráfico por referência, comparam-se
as opções da referência; os dados têm o seu próprio histórico.

Quando uma das duas é a revisão atual, cada campo que pode ser revertido
sozinho tem o seu botão na lista.

Selecione duas revisões na listagem das revisões e escolha **Comparar
selecionadas** entre as ações em massa.

A versão mais antiga fica sempre à esquerda e a mais recente à direita; o botão
das duas setas troca os lados. Um texto simples — de uma linha ou de várias — é
comparado como texto, com o que mudou marcado.
