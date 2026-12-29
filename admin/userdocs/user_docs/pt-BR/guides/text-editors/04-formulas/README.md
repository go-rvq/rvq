# Fórmulas

O botão **Σ** dos editores — [texto formatado](../01-rich-text/README.md) e
[Markdown](../02-markdown/README.md) — escreve uma fórmula matemática em
**LaTeX**, desenhada pelo KaTeX, na linha ou em linha própria. O painel é o
mesmo nos dois. Uma fórmula clicada no texto (no Markdown, Ctrl+clique, ou
**Σ** com o cursor nela) abre de novo, para mudar ou remover.

## A paleta

Não é preciso saber LaTeX: a **paleta**, acima do campo, monta a fórmula.

- As **abas** agrupam os botões (Básico, Frações e raízes, Grego…); o rótulo
  de cada botão é o próprio símbolo, e o nome aparece ao passar o cursor.
- Um botão põe um **modelo** no cursor do LaTeX, com **lacunas** (□): o
  cursor vai para a primeira; **Tab** pula para a próxima, **Shift+Tab**
  volta. A prévia avisa quantas lacunas faltam preencher.
- Com um trecho selecionado no LaTeX, o botão o **envolve**: `x` e o botão da
  fração viram `\frac{x}{□}`.
- **Buscar**: escreva "raiz", "somatório" ou "maior ou igual" para achar o
  botão.
- **Recentes**: os últimos botões usados.
- O **?** de cada aba mostra a ajuda dela, com os exemplos; **Usar** põe um
  exemplo no campo.
- **Fórmulas prontas**: modelos completos (Bhaskara, Pitágoras, média, desvio
  padrão, juros compostos, área do círculo) para ajustar.

## Modo expandido

O **⤢** do cabeçalho abre o painel na tela inteira (ou sobre o editor, no
admin), para fórmulas longas: matrizes, sistemas.

- O LaTeX passa a um editor de código: comandos coloridos, linhas numeradas,
  o par da chave sob o cursor destacado; ao escrever `{`, `(`, `[` ou
  `\left(`, o fechamento já entra.
- As lacunas aparecem como **□**; **Tab** e **Shift+Tab** pulam entre elas.
- **Todas as abas** da paleta ficam à vista, em colunas, e a prévia é maior.
- O erro fica **sublinhado** no ponto, com uma marca na margem.
- **Ctrl+Enter** aplica; **Esc** cancela; **⤡** volta ao tamanho normal, com
  o mesmo texto e a mesma seleção.

## Quando a fórmula não desenha

A prévia diz **por quê** e onde, em vez de só ficar vazia:

- um **clique na mensagem** seleciona, no LaTeX, o trecho com o erro;
- num comando que não existe, o painel sugere o mais parecido (`\alfa` →
  `\alpha`, `\sen` → `\operatorname{sen}`): **Usar** o põe no lugar;
- as lacunas (□) por preencher não são erro: são contadas à parte.

No texto, a mesma explicação aparece ao passar o cursor sobre a fórmula com
erro.

| Mensagem | O que fazer |
|---|---|
| falta fechar esta chave { com } | feche a chave: `` \frac{a}{b} `` |
| há uma chave } sobrando | apague-a |
| dois expoentes seguidos | junte-os: `` x^{ab} `` |
| \left sem o \right correspondente | todo `` \left( `` pede um `` \right) `` |
| falta \end{pmatrix} para fechar a matriz | feche com o mesmo nome do `` \begin{pmatrix} `` |
| \tag só vale com a fórmula em linha própria | escolha **Em linha própria** |

## Os símbolos de cada aba

<!-- palette:begin -->
### Básico

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;frac{a}{b}"></span> | `` \frac{\square}{\square} `` | Fração — a sobre b | <span data-type="inline-math" data-latex="&#92;frac{1}{2}"></span><br>`` \frac{1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;sqrt{x}"></span> | `` \sqrt{\square} `` | Raiz quadrada | <span data-type="inline-math" data-latex="&#92;sqrt{2}"></span><br>`` \sqrt{2} `` |
| <span data-type="inline-math" data-latex="x^{n}"></span> | `` \square^{\square} `` | Potência | <span data-type="inline-math" data-latex="x^{2}"></span><br>`` x^{2} `` |
| <span data-type="inline-math" data-latex="x_{n}"></span> | `` \square_{\square} `` | Índice | <span data-type="inline-math" data-latex="a_{1}"></span><br>`` a_{1} `` |
| <span data-type="inline-math" data-latex="&#92;left( x &#92;right)"></span> | `` \left( \square \right) `` | Parênteses que crescem | <span data-type="inline-math" data-latex="&#92;left( &#92;frac{a}{b} &#92;right)"></span><br>`` \left( \frac{a}{b} \right) `` |
| <span data-type="inline-math" data-latex="&#92;left[ x &#92;right]"></span> | `` \left[ \square \right] `` | Colchetes que crescem | <span data-type="inline-math" data-latex="&#92;left[ &#92;frac{a}{b} &#92;right]"></span><br>`` \left[ \frac{a}{b} \right] `` |
| <span data-type="inline-math" data-latex="&#92;left&#92;{ x &#92;right&#92;}"></span> | `` \left\{ \square \right\} `` | Chaves que crescem | <span data-type="inline-math" data-latex="&#92;left&#92;{ a, b &#92;right&#92;}"></span><br>`` \left\{ a, b \right\} `` |
| <span data-type="inline-math" data-latex="&#92;left&#124; x &#92;right&#124;"></span> | `` \left\| \square \right\| `` | Valor absoluto | <span data-type="inline-math" data-latex="&#92;left&#124; -3 &#92;right&#124; = 3"></span><br>`` \left\| -3 \right\| = 3 `` |
| <span data-type="inline-math" data-latex="&#92;pm"></span> | `` \pm `` | Mais ou menos |  |
| <span data-type="inline-math" data-latex="&#92;times"></span> | `` \times `` | Vezes |  |
| <span data-type="inline-math" data-latex="&#92;div"></span> | `` \div `` | Dividido por |  |
| <span data-type="inline-math" data-latex="&#92;cdot"></span> | `` \cdot `` | Ponto (multiplicação) |  |
| <span data-type="inline-math" data-latex="&#92;infty"></span> | `` \infty `` | Infinito |  |
| <span data-type="inline-math" data-latex="&#92;%"></span> | `` \% `` | Por cento |  |

### Frações e raízes

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;frac{a}{b}"></span> | `` \frac{\square}{\square} `` | Fração | <span data-type="inline-math" data-latex="&#92;frac{x+1}{2}"></span><br>`` \frac{x+1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;tfrac{a}{b}"></span> | `` \tfrac{\square}{\square} `` | Fração pequena | <span data-type="inline-math" data-latex="&#92;tfrac{1}{2}"></span><br>`` \tfrac{1}{2} `` |
| <span data-type="inline-math" data-latex="a/b"></span> | `` \square/\square `` | Fração em linha | <span data-type="inline-math" data-latex="1/2"></span><br>`` 1/2 `` |
| <span data-type="inline-math" data-latex="&#92;sqrt[n]{x}"></span> | `` \sqrt[\square]{\square} `` | Raiz n-ésima | <span data-type="inline-math" data-latex="&#92;sqrt[3]{8} = 2"></span><br>`` \sqrt[3]{8} = 2 `` |
| <span data-type="inline-math" data-latex="&#92;sqrt[3]{x}"></span> | `` \sqrt[3]{\square} `` | Raiz cúbica | <span data-type="inline-math" data-latex="&#92;sqrt[3]{27}"></span><br>`` \sqrt[3]{27} `` |
| <span data-type="inline-math" data-latex="&#92;binom{n}{k}"></span> | `` \binom{\square}{\square} `` | Binomial (combinação) | <span data-type="inline-math" data-latex="&#92;binom{5}{2} = 10"></span><br>`` \binom{5}{2} = 10 `` |

### Grego

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;alpha"></span> | `` \alpha `` | alfa |  |
| <span data-type="inline-math" data-latex="&#92;beta"></span> | `` \beta `` | beta |  |
| <span data-type="inline-math" data-latex="&#92;gamma"></span> | `` \gamma `` | gama |  |
| <span data-type="inline-math" data-latex="&#92;delta"></span> | `` \delta `` | delta |  |
| <span data-type="inline-math" data-latex="&#92;epsilon"></span> | `` \epsilon `` | épsilon |  |
| <span data-type="inline-math" data-latex="&#92;theta"></span> | `` \theta `` | teta |  |
| <span data-type="inline-math" data-latex="&#92;lambda"></span> | `` \lambda `` | lambda |  |
| <span data-type="inline-math" data-latex="&#92;mu"></span> | `` \mu `` | mi |  |
| <span data-type="inline-math" data-latex="&#92;pi"></span> | `` \pi `` | pi |  |
| <span data-type="inline-math" data-latex="&#92;sigma"></span> | `` \sigma `` | sigma |  |
| <span data-type="inline-math" data-latex="&#92;phi"></span> | `` \phi `` | fi |  |
| <span data-type="inline-math" data-latex="&#92;omega"></span> | `` \omega `` | ômega |  |
| <span data-type="inline-math" data-latex="&#92;Gamma"></span> | `` \Gamma `` | Gama (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Delta"></span> | `` \Delta `` | Delta (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Theta"></span> | `` \Theta `` | Teta (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Lambda"></span> | `` \Lambda `` | Lambda (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Pi"></span> | `` \Pi `` | Pi (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Sigma"></span> | `` \Sigma `` | Sigma (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Phi"></span> | `` \Phi `` | Fi (maiúscula) |  |
| <span data-type="inline-math" data-latex="&#92;Omega"></span> | `` \Omega `` | Ômega (maiúscula) |  |

### Relações

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="="></span> | `` = `` | Igual |  |
| <span data-type="inline-math" data-latex="&#92;neq"></span> | `` \neq `` | Diferente |  |
| <span data-type="inline-math" data-latex="&#92;approx"></span> | `` \approx `` | Aproximadamente |  |
| <span data-type="inline-math" data-latex="&#92;equiv"></span> | `` \equiv `` | Equivalente (idêntico) |  |
| <span data-type="inline-math" data-latex="&lt;"></span> | `` < `` | Menor que |  |
| <span data-type="inline-math" data-latex=">"></span> | `` > `` | Maior que |  |
| <span data-type="inline-math" data-latex="&#92;leq"></span> | `` \leq `` | Menor ou igual |  |
| <span data-type="inline-math" data-latex="&#92;geq"></span> | `` \geq `` | Maior ou igual |  |
| <span data-type="inline-math" data-latex="&#92;propto"></span> | `` \propto `` | Proporcional |  |
| <span data-type="inline-math" data-latex="&#92;sim"></span> | `` \sim `` | Semelhante |  |

### Setas

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;to"></span> | `` \to `` | Seta para a direita (tende a) |  |
| <span data-type="inline-math" data-latex="&#92;leftarrow"></span> | `` \leftarrow `` | Seta para a esquerda |  |
| <span data-type="inline-math" data-latex="&#92;leftrightarrow"></span> | `` \leftrightarrow `` | Seta dupla |  |
| <span data-type="inline-math" data-latex="&#92;Rightarrow"></span> | `` \Rightarrow `` | Implica |  |
| <span data-type="inline-math" data-latex="&#92;Leftarrow"></span> | `` \Leftarrow `` | É implicado por |  |
| <span data-type="inline-math" data-latex="&#92;Leftrightarrow"></span> | `` \Leftrightarrow `` | Se e somente se |  |
| <span data-type="inline-math" data-latex="&#92;mapsto"></span> | `` \mapsto `` | Leva a (função) |  |

### Conjuntos e lógica

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;in"></span> | `` \in `` | Pertence |  |
| <span data-type="inline-math" data-latex="&#92;notin"></span> | `` \notin `` | Não pertence |  |
| <span data-type="inline-math" data-latex="&#92;subset"></span> | `` \subset `` | Contido |  |
| <span data-type="inline-math" data-latex="&#92;subseteq"></span> | `` \subseteq `` | Contido ou igual |  |
| <span data-type="inline-math" data-latex="&#92;cup"></span> | `` \cup `` | União |  |
| <span data-type="inline-math" data-latex="&#92;cap"></span> | `` \cap `` | Interseção |  |
| <span data-type="inline-math" data-latex="&#92;emptyset"></span> | `` \emptyset `` | Conjunto vazio |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{N}"></span> | `` \mathbb{N} `` | Naturais |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{Z}"></span> | `` \mathbb{Z} `` | Inteiros |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{Q}"></span> | `` \mathbb{Q} `` | Racionais |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{R}"></span> | `` \mathbb{R} `` | Reais |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{C}"></span> | `` \mathbb{C} `` | Complexos |  |
| <span data-type="inline-math" data-latex="&#92;forall"></span> | `` \forall `` | Para todo |  |
| <span data-type="inline-math" data-latex="&#92;exists"></span> | `` \exists `` | Existe |  |
| <span data-type="inline-math" data-latex="&#92;neg"></span> | `` \neg `` | Não (negação) |  |
| <span data-type="inline-math" data-latex="&#92;land"></span> | `` \land `` | E (lógico) |  |
| <span data-type="inline-math" data-latex="&#92;lor"></span> | `` \lor `` | Ou (lógico) |  |

### Cálculo

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;lim_{x &#92;to a}"></span> | `` \lim_{\square \to \square} \square `` | Limite | <span data-type="inline-math" data-latex="&#92;lim_{x &#92;to 0} &#92;frac{&#92;sin x}{x} = 1"></span><br>`` \lim_{x \to 0} \frac{\sin x}{x} = 1 `` |
| <span data-type="inline-math" data-latex="&#92;frac{d}{dx}"></span> | `` \frac{d}{d\square} \square `` | Derivada | <span data-type="inline-math" data-latex="&#92;frac{d}{dx} x^{2} = 2x"></span><br>`` \frac{d}{dx} x^{2} = 2x `` |
| <span data-type="inline-math" data-latex="&#92;frac{&#92;partial f}{&#92;partial x}"></span> | `` \frac{\partial \square}{\partial \square} `` | Derivada parcial | <span data-type="inline-math" data-latex="&#92;frac{&#92;partial f}{&#92;partial y}"></span><br>`` \frac{\partial f}{\partial y} `` |
| <span data-type="inline-math" data-latex="&#92;int f"></span> | `` \int \square \, d\square `` | Integral | <span data-type="inline-math" data-latex="&#92;int x &#92;, dx = &#92;frac{x^{2}}{2} + C"></span><br>`` \int x \, dx = \frac{x^{2}}{2} + C `` |
| <span data-type="inline-math" data-latex="&#92;int_{a}^{b}"></span> | `` \int_{\square}^{\square} \square \, d\square `` | Integral definida | <span data-type="inline-math" data-latex="&#92;int_{0}^{1} x &#92;, dx = &#92;frac{1}{2}"></span><br>`` \int_{0}^{1} x \, dx = \frac{1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;sum_{i=1}^{n}"></span> | `` \sum_{\square}^{\square} \square `` | Somatório | <span data-type="inline-math" data-latex="&#92;sum_{i=1}^{n} i = &#92;frac{n(n+1)}{2}"></span><br>`` \sum_{i=1}^{n} i = \frac{n(n+1)}{2} `` |
| <span data-type="inline-math" data-latex="&#92;prod_{i=1}^{n}"></span> | `` \prod_{\square}^{\square} \square `` | Produtório | <span data-type="inline-math" data-latex="&#92;prod_{i=1}^{n} i = n!"></span><br>`` \prod_{i=1}^{n} i = n! `` |
| <span data-type="inline-math" data-latex="&#92;nabla"></span> | `` \nabla `` | Nabla (gradiente) |  |
| <span data-type="inline-math" data-latex="&#92;partial"></span> | `` \partial `` | Parcial |  |

### Matrizes

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;begin{pmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{pmatrix}"></span> | `` \begin{pmatrix} \square & \square \\ \square & \square \end{pmatrix} `` | Matriz 2×2 (parênteses) | <span data-type="inline-math" data-latex="&#92;begin{pmatrix} 1 &amp; 0 &#92;&#92; 0 &amp; 1 &#92;end{pmatrix}"></span><br>`` \begin{pmatrix} 1 & 0 \\ 0 & 1 \end{pmatrix} `` |
| <span data-type="inline-math" data-latex="&#92;begin{bmatrix} a &amp; b &amp; c &#92;&#92; d &amp; e &amp; f &#92;&#92; g &amp; h &amp; i &#92;end{bmatrix}"></span> | `` \begin{bmatrix} \square & \square & \square \\ \square & \square & \square \\ \square & \square & \square \end{bmatrix} `` | Matriz 3×3 (colchetes) |  |
| <span data-type="inline-math" data-latex="&#92;begin{vmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{vmatrix}"></span> | `` \begin{vmatrix} \square & \square \\ \square & \square \end{vmatrix} `` | Determinante 2×2 | <span data-type="inline-math" data-latex="&#92;begin{vmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{vmatrix} = ad - bc"></span><br>`` \begin{vmatrix} a & b \\ c & d \end{vmatrix} = ad - bc `` |
| <span data-type="inline-math" data-latex="&#92;begin{cases} x &amp; &#92;text{se } a &#92;&#92; y &amp; &#92;text{se } b &#92;end{cases}"></span> | `` \begin{cases} \square & \text{se } \square \\ \square & \text{se } \square \end{cases} `` | Casos (função por partes) | <span data-type="inline-math" data-latex="&#124;x&#124; = &#92;begin{cases} x &amp; &#92;text{se } x &#92;geq 0 &#92;&#92; -x &amp; &#92;text{se } x &lt; 0 &#92;end{cases}"></span><br>`` \|x\| = \begin{cases} x & \text{se } x \geq 0 \\ -x & \text{se } x < 0 \end{cases} `` |
| <span data-type="inline-math" data-latex="&#92;left&#92;{ &#92;begin{aligned} x + y &amp;= 2 &#92;&#92; x - y &amp;= 0 &#92;end{aligned} &#92;right."></span> | `` \left\{ \begin{aligned} \square &= \square \\ \square &= \square \end{aligned} \right. `` | Sistema de equações |  |

### Funções

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;sin"></span> | `` \sin `` | Seno (inglês) |  |
| <span data-type="inline-math" data-latex="&#92;operatorname{sen}"></span> | `` \operatorname{sen} `` | Seno |  |
| <span data-type="inline-math" data-latex="&#92;cos"></span> | `` \cos `` | Cosseno |  |
| <span data-type="inline-math" data-latex="&#92;tan"></span> | `` \tan `` | Tangente (inglês) |  |
| <span data-type="inline-math" data-latex="&#92;operatorname{tg}"></span> | `` \operatorname{tg} `` | Tangente |  |
| <span data-type="inline-math" data-latex="&#92;log_{b} x"></span> | `` \log_{\square} \square `` | Logaritmo na base b | <span data-type="inline-math" data-latex="&#92;log_{2} 8 = 3"></span><br>`` \log_{2} 8 = 3 `` |
| <span data-type="inline-math" data-latex="&#92;ln"></span> | `` \ln `` | Logaritmo natural |  |
| <span data-type="inline-math" data-latex="&#92;exp"></span> | `` \exp `` | Exponencial |  |
| <span data-type="inline-math" data-latex="&#92;max"></span> | `` \max `` | Máximo |  |
| <span data-type="inline-math" data-latex="&#92;min"></span> | `` \min `` | Mínimo |  |

### Acentos

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;bar{x}"></span> | `` \bar{\square} `` | Barra (média) | <span data-type="inline-math" data-latex="&#92;bar{x} = &#92;frac{1}{n} &#92;sum x_{i}"></span><br>`` \bar{x} = \frac{1}{n} \sum x_{i} `` |
| <span data-type="inline-math" data-latex="&#92;hat{x}"></span> | `` \hat{\square} `` | Chapéu |  |
| <span data-type="inline-math" data-latex="&#92;vec{v}"></span> | `` \vec{\square} `` | Vetor |  |
| <span data-type="inline-math" data-latex="&#92;dot{x}"></span> | `` \dot{\square} `` | Ponto (derivada no tempo) |  |
| <span data-type="inline-math" data-latex="&#92;overbrace{a+b}^{n}"></span> | `` \overbrace{\square}^{\square} `` | Chave por cima |  |
| <span data-type="inline-math" data-latex="&#92;underbrace{a+b}_{n}"></span> | `` \underbrace{\square}_{\square} `` | Chave por baixo |  |
| <span data-type="inline-math" data-latex="&#92;text{texto}"></span> | `` \text{texto} `` | Texto dentro da fórmula | <span data-type="inline-math" data-latex="v = &#92;frac{d}{t} &#92;text{ (velocidade)}"></span><br>`` v = \frac{d}{t} \text{ (velocidade)} `` |

### Fórmulas prontas

| Símbolo | LaTeX | Nome | Exemplo |
|---|---|---|---|
| <span data-type="inline-math" data-latex="x = &#92;frac{-b &#92;pm &#92;sqrt{b^2 - 4ac}}{2a}"></span> | `` x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a} `` | Bhaskara |  |
| <span data-type="inline-math" data-latex="a^2 + b^2 = c^2"></span> | `` a^2 + b^2 = c^2 `` | Pitágoras |  |
| <span data-type="inline-math" data-latex="&#92;bar{x} = &#92;frac{1}{n} &#92;sum_{i=1}^{n} x_i"></span> | `` \bar{x} = \frac{1}{n} \sum_{i=1}^{n} x_i `` | Média |  |
| <span data-type="inline-math" data-latex="&#92;sigma = &#92;sqrt{&#92;frac{1}{n} &#92;sum_{i=1}^{n} (x_i - &#92;bar{x})^2}"></span> | `` \sigma = \sqrt{\frac{1}{n} \sum_{i=1}^{n} (x_i - \bar{x})^2} `` | Desvio padrão |  |
| <span data-type="inline-math" data-latex="M = C (1 + i)^t"></span> | `` M = C (1 + i)^t `` | Juros compostos |  |
| <span data-type="inline-math" data-latex="A = &#92;pi r^2"></span> | `` A = \pi r^2 `` | Área do círculo |  |
<!-- palette:end -->

## Escrever sem a paleta

- **Potência e índice:** `x^2`, `a_1`; com mais de um caractere, entre
  chaves: `x^{10}`, `a_{ij}`.
- **Chaves `{ }`** agrupam: `\frac{a+b}{2}`. Para mostrar uma chave, `\{` e
  `\}`.
- **Espaços** no LaTeX não aparecem: para afastar, `\,` (pequeno), `\;`,
  `\quad` (grande).
- **Texto** dentro da fórmula: `\text{se } x > 0`.
- **Parênteses que crescem** com o conteúdo: `\left( \frac{a}{b} \right)`.
- **Na linha** ou **em linha própria**: na linha, a fórmula fica no meio do
  texto, menor; em linha própria, centralizada e maior (frações e somatórios
  maiores).
- Comandos começam com `\` (`\alpha`, `\sqrt`); letras soltas são variáveis,
  em itálico.

## Erros comuns

| O que aparece | Por quê |
|---|---|
| a prévia avisa que "não desenha" | um comando escrito errado (`\frak` em vez de `\frac`) ou que o KaTeX não conhece |
| tudo depois de um ponto some ou fica estranho | falta fechar uma chave `}` |
| `x^10` mostra só o 1 em cima | a potência tem mais de um caractere: `x^{10}` |
| palavras grudadas e em itálico | texto fora de `\text{ }` |
| □ na fórmula | uma lacuna da paleta ainda não preenchida |
| `%` corta o resto | `%` começa um comentário em LaTeX: escreva `\%` |

---

Baseado na documentação do KaTeX (["Supported Functions"](https://katex.org/docs/supported.html),
versão 0.16.47), licença MIT, © Khan Academy e colaboradores; traduzido e
adaptado.
