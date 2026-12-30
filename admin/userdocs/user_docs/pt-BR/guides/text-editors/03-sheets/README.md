# Sheets: tabelas com fórmulas

Uma **Sheet** é uma tabela do construtor de tabela com fórmulas: uma célula
que começa com `=` é calculada, como numa planilha. Ela vale nos dois
editores — [texto formatado](../01-rich-text/README.md) e
[Markdown](../02-markdown/README.md) — e aparece no site, nos detalhes e nas
saídas com os valores calculados.

## Escrevendo uma fórmula

- Numa célula do construtor, escreva `=` e a fórmula: `=B2*C2`,
  `=SOMA(B2:B10)`.
- A célula mostra o **valor**; enquanto você escreve nela, a **fórmula**.
- A **barra da fórmula**, acima da planilha, mostra a célula escolhida (`B2`)
  e a fórmula dela, para escrever com mais espaço.
- Um erro aparece em vermelho; o motivo aparece sob a barra da fórmula da
  célula escolhida, e ao passar o cursor sobre a célula.
- No **estilo Gad**, a barra é um editor de código: o lugar do erro fica
  sublinhado nela, e o motivo começa pela **linha** e pela **coluna** dele
  (`Linha 1, coluna 6: …`). Shift+Enter escreve outra linha.
- O cálculo é feito no navegador. Na primeira fórmula, o construtor carrega o
  cálculo (uma vez; depois fica em cache) e mostra a barra de carregamento
  enquanto isso.

O botão **fx** da barra da tabela abre o menu da Sheet:

- **Fórmulas**: o estilo de todas as fórmulas da Sheet — **Planilha** (como o
  Excel, o padrão) ou **Gad**. Não se misturam.
- **Nome da Sheet**: o nome usado nas referências estruturadas (`T` quando
  vazio).
- **Nomes internos das colunas**: o nome de cada coluna nas fórmulas, quando
  não deve ser o texto do cabeçalho (por exemplo, `valor` para a coluna
  "Valor (R$)").
- **Fixar dados**, **Atualizar dados**, **Soltar dados**: veja
  [Os dados](#os-dados).

Inserir ou retirar linhas e colunas reescreve as referências das fórmulas
(uma célula retirada vira `#REF!`); mudar o texto de um cabeçalho renomeia a
coluna nas fórmulas.

## Estilo Planilha

### Referências

| Escrita | O que é |
|---|---|
| `B2` | a célula da coluna B, linha 2 (a linha 1 é a primeira da tabela, o cabeçalho incluído) |
| `B2:C10` | o intervalo de B2 a C10 |
| `$B$2`, `$B2`, `B$2` | absolutas: no construtor, as referências se movem do mesmo jeito ao inserir e retirar linhas e colunas |

### Referências estruturadas

Pelo nome das colunas — o texto do cabeçalho, ou o nome interno — e o nome
da Sheet (`T` por padrão):

| Escrita | O que é |
|---|---|
| `T[valor]` | a coluna `valor`, os dados (sem o cabeçalho) |
| `[@valor]` ou `T[@valor]` | a célula da coluna `valor` na linha da fórmula |
| `T[[#This Row],[valor]]` | o mesmo que `[@valor]` |
| `T[#Data]` | todos os dados |
| `T[#All]` | a tabela inteira, o cabeçalho incluído |
| `T[#Headers]` | o cabeçalho |
| `T[[valor]:[quantidade]]` | as colunas de `valor` a `quantidade` |

Um nome com `[`, `]`, `#` ou `'` leva um `'` antes desse caractere.

### Operadores

`+ - * / ^` (potência), `&` (junta textos), `%` (por cento: `10%` é `0,1`) e
as comparações `= <> < > <= >=`.

Sobre intervalos, a conta é feita **linha a linha**:
`=SOMA(T[valor]*T[quantidade])` multiplica cada valor pela sua quantidade e
soma tudo.

### Funções

Os nomes valem em inglês ou em português, com ou sem acento, em maiúsculas ou
minúsculas.

| Inglês | Português | O que faz |
|---|---|---|
| `SUM` | `SOMA` | soma os números |
| `AVERAGE` | `MÉDIA` | a média dos números (`#DIV/0!` sem nenhum) |
| `MIN`, `MAX` | `MÍNIMO`, `MÁXIMO` | o menor e o maior número |
| `COUNT` | `CONT.NÚM` | quantos números |
| `COUNTA` | `CONT.VALORES` | quantas células não vazias |
| `COUNTIF(intervalo; critério)` | `CONT.SE` | quantas células atendem ao critério |
| `SUMIF(intervalo; critério; [soma])` | `SOMASE` | soma as que atendem ao critério |
| `ROUND(x; [casas])` | `ARRED` | arredonda |
| `ABS(x)` | `ABS` | o valor absoluto |
| `IF(teste; se sim; [se não])` | `SE` | um ou outro |
| `AND`, `OR`, `NOT` | `E`, `OU`, `NÃO` | lógica |
| `CONCAT` | `CONCATENAR` | junta os textos |
| `TEXT(valor; formato)` | `TEXTO` | o valor escrito num formato |
| `TODAY()` | `HOJE()` | o dia de hoje |

- **Critério** de `CONT.SE` e `SOMASE`: `">5"`, `"<>x"`, `"=x"`, `"x"`, um
  número; texto sem diferença de maiúsculas; `*` e `?` como curingas
  (`"a*"`).
- **Formato** de `TEXTO`: `"0"`, `"0,00"`, `"#.##0,00"` (com vírgula decimal)
  ou `"#,##0.00"`, `"0%"`, e datas: `"dd/mm/yyyy"`, `"yyyy-mm-dd"`.
- Entre os argumentos, `;` ou `,`. Com `;`, um número pode ter vírgula
  decimal: `=SOMA(1;2,5)`.

Os números das células são lidos nas duas formas: `1.234,56` e `1,234.56`,
`10%`.

### Erros

| Erro | Quando |
|---|---|
| `#DIV/0!` | divisão por zero |
| `#NAME?` | uma função ou um nome desconhecido, ou uma fórmula que não se entende |
| `#REF!` | uma referência que não existe (uma célula retirada, uma coluna sem esse nome) |
| `#VALUE!` | um valor do tipo errado (texto numa conta) |
| `#CIRC!` | uma célula que depende de si mesma (todas as células do ciclo) |

Uma fórmula na mesma coluna que ela soma (`=SOMA(T[valor])` dentro de
`valor`) depende de si mesma: escreva os totais numa coluna própria, ou fora
dos dados.

## Estilo Gad

Cada fórmula é uma expressão da linguagem gad, com o que a Sheet fornece:

| Nome | O que é |
|---|---|
| `rows` | as linhas dos dados, cada uma pelo nome das colunas: `r.valor`, `r["valor"]` |
| `row` | a linha da fórmula |
| `col.valor` | os valores da coluna (um nome com espaço ou acento: `col["valor total"]`) |
| `cell("B2")` | o valor de uma célula |
| `range("B2:C9")` | os valores de um intervalo (uma linha ou uma coluna: uma lista; mais, uma lista de linhas) |
| `sum`, `avg`, `min`, `max`, `count` | sobre listas (o gad não tem soma própria) |

Exemplos:

```text
=row.valor * row.quantidade
=sum([r.valor * r.quantidade for r in rows])
=avg(col.nota)
=count(filter(col.status, func(s) { return s == "pago" }))
```

- Um número é decimal; uma célula vazia é `nil`.
- Só uma parte dos builtins do gad está disponível — nada de arquivos, saída,
  `eval`, espera nem de funções de texto que geram textos grandes.
- Uma fórmula tem tempo e memória limitados; passando do limite, `#VALUE!`.
  Uma cadeia muito profunda de fórmulas que leem umas às outras também dá
  `#VALUE!`: para saldos acumulados, use o estilo Planilha.

## Os dados

O valor de cada fórmula é gravado junto da fórmula, e o site mostra os
valores gravados, sem calcular de novo:

- **Fixar dados** (📌): os valores ficam como estão — nunca são calculados de
  novo, nem no construtor nem no site.
- **Atualizar dados**: calcula uma Sheet fixada mais uma vez e a mantém
  fixada.
- **Soltar dados**: volta a calcular a cada mudança.

O servidor calcula uma Sheet não fixada só quando precisa: quando uma
fórmula usa `HOJE()` (o dia muda) ou quando um valor falta (um texto gravado
sem passar pelo editor).

## Recolher no editor

Uma tabela grande (uma Sheet ou qualquer tabela) pode ser **recolhida no
editor**: a chave **Recolher no editor** do menu da Sheet. O construtor
sugere isso para tabelas com mais de 200 células.

- No editor, a tabela aparece como um **cartão** — o título, o tamanho, as
  fórmulas, o começo do cabeçalho —, e as linhas dela não são desenhadas: o
  texto continua leve.
- **Abrir no construtor** edita a tabela; **Mostrar aqui** mostra a tabela
  inteira só nesta edição; **Não recolher** tira a marca.
- No construtor, na página publicada e nos detalhes (inclusive na revisão),
  a tabela aparece inteira.
- No Markdown, as linhas da tabela ficam dobradas no cartão; a prévia do
  editor mostra o cartão.

## No texto

- **Texto formatado**: a tabela mostra os valores; a fórmula de cada célula
  fica guardada nela. Clique na tabela e no botão **tabela** para abrir a
  Sheet no construtor.
- **Markdown**: uma célula com fórmula é escrita
  `<!--=fórmula-->valor`, e as opções da Sheet num comentário na linha antes
  da tabela:

```markdown
<!--table name=Vendas cols=valor,quantidade-->
| Valor (R$) | Quantidade | Total |
| --- | --- | --- |
| 10 | 3 | <!--=[@valor]*[@quantidade]-->30 |
| 5 | 4 | <!--=[@valor]*[@quantidade]-->20 |
```
