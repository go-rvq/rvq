# Formulas

The **Σ** button of the editors — [rich text](../01-rich-text/README.md) and
[Markdown](../02-markdown/README.md) — writes a mathematical formula in
**LaTeX**, drawn by KaTeX, in the line or on a line of its own. The panel is
the same in both. A formula clicked in the text (in Markdown, Ctrl+click, or
**Σ** with the cursor in it) opens again, to change or remove it.

## The palette

No need to know LaTeX: the **palette**, above the field, builds the formula.

- The **tabs** group the buttons (Basic, Fractions and roots, Greek…); each
  button's label is the symbol itself, its name shown on hover.
- A button puts a **template** at the cursor of the LaTeX, with **gaps** (□):
  the cursor goes to the first; **Tab** goes to the next, **Shift+Tab** back.
  The preview tells how many gaps are left.
- With part of the LaTeX selected, the button **wraps** it: `x` and the
  fraction button make `\frac{x}{□}`.
- **Search**: write "root", "sum" or "greater or equal" to find a button.
- **Recent**: the last buttons used.
- The **?** of each tab shows its help, with the examples; **Use** puts an
  example in the field.
- **Ready formulas**: whole templates (quadratic formula, Pythagoras, mean,
  standard deviation, compound interest, area of a circle) to adjust.

## Expanded

The **⤢** of the header opens the panel over the whole screen (or over the
editor, in the admin), for long formulas: matrices, systems.

- The LaTeX is in a code editor: its commands in color, its lines numbered,
  the pair of the brace at the cursor shown; writing `{`, `(`, `[` or
  `\left(`, what closes it comes along.
- The gaps show as **□**; **Tab** and **Shift+Tab** go between them.
- **Every tab** of the palette is in sight, in columns, and the preview is
  larger.
- An error is **underlined** at its place, with a mark in the margin.
- **Ctrl+Enter** applies; **Esc** cancels; **⤡** goes back to its size, the
  text and what is selected the same.

## When the formula does not draw

The preview says **why** and where, instead of only staying empty:

- a **click on the message** selects, in the LaTeX, the piece in error;
- for a command that does not exist, the panel suggests the nearest one
  (`\alfa` → `\alpha`, `\frc` → `\frac`): **Use** puts it in its place;
- the gaps (□) to fill are not an error: they are counted apart.

In the text, the same explanation shows when the cursor is over the formula
in error.

| Message | What to do |
|---|---|
| this brace { has no closing } | close it: `` \frac{a}{b} `` |
| there is a } too many | delete it |
| two superscripts in a row | join them: `` x^{ab} `` |
| \left without its \right | every `` \left( `` asks a `` \right) `` |
| \end{pmatrix} is missing, to close the matrix | close it with the name of its `` \begin{pmatrix} `` |
| \tag only works in a formula on a line of its own | choose **On a line of its own** |

## The symbols of each tab

<!-- palette:begin -->
### Basic

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;frac{a}{b}"></span> | `` \frac{\square}{\square} `` | Fraction — a over b | <span data-type="inline-math" data-latex="&#92;frac{1}{2}"></span><br>`` \frac{1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;sqrt{x}"></span> | `` \sqrt{\square} `` | Square root | <span data-type="inline-math" data-latex="&#92;sqrt{2}"></span><br>`` \sqrt{2} `` |
| <span data-type="inline-math" data-latex="x^{n}"></span> | `` \square^{\square} `` | Power | <span data-type="inline-math" data-latex="x^{2}"></span><br>`` x^{2} `` |
| <span data-type="inline-math" data-latex="x_{n}"></span> | `` \square_{\square} `` | Subscript | <span data-type="inline-math" data-latex="a_{1}"></span><br>`` a_{1} `` |
| <span data-type="inline-math" data-latex="&#92;left( x &#92;right)"></span> | `` \left( \square \right) `` | Growing parentheses | <span data-type="inline-math" data-latex="&#92;left( &#92;frac{a}{b} &#92;right)"></span><br>`` \left( \frac{a}{b} \right) `` |
| <span data-type="inline-math" data-latex="&#92;left[ x &#92;right]"></span> | `` \left[ \square \right] `` | Growing brackets | <span data-type="inline-math" data-latex="&#92;left[ &#92;frac{a}{b} &#92;right]"></span><br>`` \left[ \frac{a}{b} \right] `` |
| <span data-type="inline-math" data-latex="&#92;left&#92;{ x &#92;right&#92;}"></span> | `` \left\{ \square \right\} `` | Growing braces | <span data-type="inline-math" data-latex="&#92;left&#92;{ a, b &#92;right&#92;}"></span><br>`` \left\{ a, b \right\} `` |
| <span data-type="inline-math" data-latex="&#92;left&#124; x &#92;right&#124;"></span> | `` \left\| \square \right\| `` | Absolute value | <span data-type="inline-math" data-latex="&#92;left&#124; -3 &#92;right&#124; = 3"></span><br>`` \left\| -3 \right\| = 3 `` |
| <span data-type="inline-math" data-latex="&#92;pm"></span> | `` \pm `` | Plus or minus |  |
| <span data-type="inline-math" data-latex="&#92;times"></span> | `` \times `` | Times |  |
| <span data-type="inline-math" data-latex="&#92;div"></span> | `` \div `` | Divided by |  |
| <span data-type="inline-math" data-latex="&#92;cdot"></span> | `` \cdot `` | Dot (multiplication) |  |
| <span data-type="inline-math" data-latex="&#92;infty"></span> | `` \infty `` | Infinity |  |
| <span data-type="inline-math" data-latex="&#92;%"></span> | `` \% `` | Percent |  |

### Fractions and roots

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;frac{a}{b}"></span> | `` \frac{\square}{\square} `` | Fraction | <span data-type="inline-math" data-latex="&#92;frac{x+1}{2}"></span><br>`` \frac{x+1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;tfrac{a}{b}"></span> | `` \tfrac{\square}{\square} `` | Small fraction | <span data-type="inline-math" data-latex="&#92;tfrac{1}{2}"></span><br>`` \tfrac{1}{2} `` |
| <span data-type="inline-math" data-latex="a/b"></span> | `` \square/\square `` | Fraction in the line | <span data-type="inline-math" data-latex="1/2"></span><br>`` 1/2 `` |
| <span data-type="inline-math" data-latex="&#92;sqrt[n]{x}"></span> | `` \sqrt[\square]{\square} `` | n-th root | <span data-type="inline-math" data-latex="&#92;sqrt[3]{8} = 2"></span><br>`` \sqrt[3]{8} = 2 `` |
| <span data-type="inline-math" data-latex="&#92;sqrt[3]{x}"></span> | `` \sqrt[3]{\square} `` | Cube root | <span data-type="inline-math" data-latex="&#92;sqrt[3]{27}"></span><br>`` \sqrt[3]{27} `` |
| <span data-type="inline-math" data-latex="&#92;binom{n}{k}"></span> | `` \binom{\square}{\square} `` | Binomial (combination) | <span data-type="inline-math" data-latex="&#92;binom{5}{2} = 10"></span><br>`` \binom{5}{2} = 10 `` |

### Greek

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;alpha"></span> | `` \alpha `` | alpha |  |
| <span data-type="inline-math" data-latex="&#92;beta"></span> | `` \beta `` | beta |  |
| <span data-type="inline-math" data-latex="&#92;gamma"></span> | `` \gamma `` | gamma |  |
| <span data-type="inline-math" data-latex="&#92;delta"></span> | `` \delta `` | delta |  |
| <span data-type="inline-math" data-latex="&#92;epsilon"></span> | `` \epsilon `` | epsilon |  |
| <span data-type="inline-math" data-latex="&#92;theta"></span> | `` \theta `` | theta |  |
| <span data-type="inline-math" data-latex="&#92;lambda"></span> | `` \lambda `` | lambda |  |
| <span data-type="inline-math" data-latex="&#92;mu"></span> | `` \mu `` | mu |  |
| <span data-type="inline-math" data-latex="&#92;pi"></span> | `` \pi `` | pi |  |
| <span data-type="inline-math" data-latex="&#92;sigma"></span> | `` \sigma `` | sigma |  |
| <span data-type="inline-math" data-latex="&#92;phi"></span> | `` \phi `` | phi |  |
| <span data-type="inline-math" data-latex="&#92;omega"></span> | `` \omega `` | omega |  |
| <span data-type="inline-math" data-latex="&#92;Gamma"></span> | `` \Gamma `` | Gamma (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Delta"></span> | `` \Delta `` | Delta (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Theta"></span> | `` \Theta `` | Theta (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Lambda"></span> | `` \Lambda `` | Lambda (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Pi"></span> | `` \Pi `` | Pi (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Sigma"></span> | `` \Sigma `` | Sigma (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Phi"></span> | `` \Phi `` | Phi (capital) |  |
| <span data-type="inline-math" data-latex="&#92;Omega"></span> | `` \Omega `` | Omega (capital) |  |

### Relations

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="="></span> | `` = `` | Equal |  |
| <span data-type="inline-math" data-latex="&#92;neq"></span> | `` \neq `` | Not equal |  |
| <span data-type="inline-math" data-latex="&#92;approx"></span> | `` \approx `` | Approximately |  |
| <span data-type="inline-math" data-latex="&#92;equiv"></span> | `` \equiv `` | Equivalent (identical) |  |
| <span data-type="inline-math" data-latex="&lt;"></span> | `` < `` | Less than |  |
| <span data-type="inline-math" data-latex=">"></span> | `` > `` | Greater than |  |
| <span data-type="inline-math" data-latex="&#92;leq"></span> | `` \leq `` | Less than or equal |  |
| <span data-type="inline-math" data-latex="&#92;geq"></span> | `` \geq `` | Greater than or equal |  |
| <span data-type="inline-math" data-latex="&#92;propto"></span> | `` \propto `` | Proportional |  |
| <span data-type="inline-math" data-latex="&#92;sim"></span> | `` \sim `` | Similar |  |

### Arrows

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;to"></span> | `` \to `` | Right arrow (tends to) |  |
| <span data-type="inline-math" data-latex="&#92;leftarrow"></span> | `` \leftarrow `` | Left arrow |  |
| <span data-type="inline-math" data-latex="&#92;leftrightarrow"></span> | `` \leftrightarrow `` | Double arrow |  |
| <span data-type="inline-math" data-latex="&#92;Rightarrow"></span> | `` \Rightarrow `` | Implies |  |
| <span data-type="inline-math" data-latex="&#92;Leftarrow"></span> | `` \Leftarrow `` | Is implied by |  |
| <span data-type="inline-math" data-latex="&#92;Leftrightarrow"></span> | `` \Leftrightarrow `` | If and only if |  |
| <span data-type="inline-math" data-latex="&#92;mapsto"></span> | `` \mapsto `` | Maps to |  |

### Sets and logic

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;in"></span> | `` \in `` | Element of |  |
| <span data-type="inline-math" data-latex="&#92;notin"></span> | `` \notin `` | Not an element of |  |
| <span data-type="inline-math" data-latex="&#92;subset"></span> | `` \subset `` | Subset |  |
| <span data-type="inline-math" data-latex="&#92;subseteq"></span> | `` \subseteq `` | Subset or equal |  |
| <span data-type="inline-math" data-latex="&#92;cup"></span> | `` \cup `` | Union |  |
| <span data-type="inline-math" data-latex="&#92;cap"></span> | `` \cap `` | Intersection |  |
| <span data-type="inline-math" data-latex="&#92;emptyset"></span> | `` \emptyset `` | Empty set |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{N}"></span> | `` \mathbb{N} `` | Natural numbers |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{Z}"></span> | `` \mathbb{Z} `` | Integers |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{Q}"></span> | `` \mathbb{Q} `` | Rationals |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{R}"></span> | `` \mathbb{R} `` | Reals |  |
| <span data-type="inline-math" data-latex="&#92;mathbb{C}"></span> | `` \mathbb{C} `` | Complex numbers |  |
| <span data-type="inline-math" data-latex="&#92;forall"></span> | `` \forall `` | For all |  |
| <span data-type="inline-math" data-latex="&#92;exists"></span> | `` \exists `` | There exists |  |
| <span data-type="inline-math" data-latex="&#92;neg"></span> | `` \neg `` | Not (negation) |  |
| <span data-type="inline-math" data-latex="&#92;land"></span> | `` \land `` | And (logical) |  |
| <span data-type="inline-math" data-latex="&#92;lor"></span> | `` \lor `` | Or (logical) |  |

### Calculus

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;lim_{x &#92;to a}"></span> | `` \lim_{\square \to \square} \square `` | Limit | <span data-type="inline-math" data-latex="&#92;lim_{x &#92;to 0} &#92;frac{&#92;sin x}{x} = 1"></span><br>`` \lim_{x \to 0} \frac{\sin x}{x} = 1 `` |
| <span data-type="inline-math" data-latex="&#92;frac{d}{dx}"></span> | `` \frac{d}{d\square} \square `` | Derivative | <span data-type="inline-math" data-latex="&#92;frac{d}{dx} x^{2} = 2x"></span><br>`` \frac{d}{dx} x^{2} = 2x `` |
| <span data-type="inline-math" data-latex="&#92;frac{&#92;partial f}{&#92;partial x}"></span> | `` \frac{\partial \square}{\partial \square} `` | Partial derivative | <span data-type="inline-math" data-latex="&#92;frac{&#92;partial f}{&#92;partial y}"></span><br>`` \frac{\partial f}{\partial y} `` |
| <span data-type="inline-math" data-latex="&#92;int f"></span> | `` \int \square \, d\square `` | Integral | <span data-type="inline-math" data-latex="&#92;int x &#92;, dx = &#92;frac{x^{2}}{2} + C"></span><br>`` \int x \, dx = \frac{x^{2}}{2} + C `` |
| <span data-type="inline-math" data-latex="&#92;int_{a}^{b}"></span> | `` \int_{\square}^{\square} \square \, d\square `` | Definite integral | <span data-type="inline-math" data-latex="&#92;int_{0}^{1} x &#92;, dx = &#92;frac{1}{2}"></span><br>`` \int_{0}^{1} x \, dx = \frac{1}{2} `` |
| <span data-type="inline-math" data-latex="&#92;sum_{i=1}^{n}"></span> | `` \sum_{\square}^{\square} \square `` | Summation | <span data-type="inline-math" data-latex="&#92;sum_{i=1}^{n} i = &#92;frac{n(n+1)}{2}"></span><br>`` \sum_{i=1}^{n} i = \frac{n(n+1)}{2} `` |
| <span data-type="inline-math" data-latex="&#92;prod_{i=1}^{n}"></span> | `` \prod_{\square}^{\square} \square `` | Product | <span data-type="inline-math" data-latex="&#92;prod_{i=1}^{n} i = n!"></span><br>`` \prod_{i=1}^{n} i = n! `` |
| <span data-type="inline-math" data-latex="&#92;nabla"></span> | `` \nabla `` | Nabla (gradient) |  |
| <span data-type="inline-math" data-latex="&#92;partial"></span> | `` \partial `` | Partial |  |

### Matrices

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;begin{pmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{pmatrix}"></span> | `` \begin{pmatrix} \square & \square \\ \square & \square \end{pmatrix} `` | Matrix 2×2 (parentheses) | <span data-type="inline-math" data-latex="&#92;begin{pmatrix} 1 &amp; 0 &#92;&#92; 0 &amp; 1 &#92;end{pmatrix}"></span><br>`` \begin{pmatrix} 1 & 0 \\ 0 & 1 \end{pmatrix} `` |
| <span data-type="inline-math" data-latex="&#92;begin{bmatrix} a &amp; b &amp; c &#92;&#92; d &amp; e &amp; f &#92;&#92; g &amp; h &amp; i &#92;end{bmatrix}"></span> | `` \begin{bmatrix} \square & \square & \square \\ \square & \square & \square \\ \square & \square & \square \end{bmatrix} `` | Matrix 3×3 (brackets) |  |
| <span data-type="inline-math" data-latex="&#92;begin{vmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{vmatrix}"></span> | `` \begin{vmatrix} \square & \square \\ \square & \square \end{vmatrix} `` | Determinant 2×2 | <span data-type="inline-math" data-latex="&#92;begin{vmatrix} a &amp; b &#92;&#92; c &amp; d &#92;end{vmatrix} = ad - bc"></span><br>`` \begin{vmatrix} a & b \\ c & d \end{vmatrix} = ad - bc `` |
| <span data-type="inline-math" data-latex="&#92;begin{cases} x &amp; &#92;text{se } a &#92;&#92; y &amp; &#92;text{se } b &#92;end{cases}"></span> | `` \begin{cases} \square & \text{se } \square \\ \square & \text{se } \square \end{cases} `` | Cases (piecewise) | <span data-type="inline-math" data-latex="&#124;x&#124; = &#92;begin{cases} x &amp; &#92;text{se } x &#92;geq 0 &#92;&#92; -x &amp; &#92;text{se } x &lt; 0 &#92;end{cases}"></span><br>`` \|x\| = \begin{cases} x & \text{se } x \geq 0 \\ -x & \text{se } x < 0 \end{cases} `` |
| <span data-type="inline-math" data-latex="&#92;left&#92;{ &#92;begin{aligned} x + y &amp;= 2 &#92;&#92; x - y &amp;= 0 &#92;end{aligned} &#92;right."></span> | `` \left\{ \begin{aligned} \square &= \square \\ \square &= \square \end{aligned} \right. `` | System of equations |  |

### Functions

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;sin"></span> | `` \sin `` | Sine |  |
| <span data-type="inline-math" data-latex="&#92;operatorname{sen}"></span> | `` \operatorname{sen} `` | Sine (Portuguese) |  |
| <span data-type="inline-math" data-latex="&#92;cos"></span> | `` \cos `` | Cosine |  |
| <span data-type="inline-math" data-latex="&#92;tan"></span> | `` \tan `` | Tangent |  |
| <span data-type="inline-math" data-latex="&#92;operatorname{tg}"></span> | `` \operatorname{tg} `` | Tangent (Portuguese) |  |
| <span data-type="inline-math" data-latex="&#92;log_{b} x"></span> | `` \log_{\square} \square `` | Logarithm base b | <span data-type="inline-math" data-latex="&#92;log_{2} 8 = 3"></span><br>`` \log_{2} 8 = 3 `` |
| <span data-type="inline-math" data-latex="&#92;ln"></span> | `` \ln `` | Natural logarithm |  |
| <span data-type="inline-math" data-latex="&#92;exp"></span> | `` \exp `` | Exponential |  |
| <span data-type="inline-math" data-latex="&#92;max"></span> | `` \max `` | Maximum |  |
| <span data-type="inline-math" data-latex="&#92;min"></span> | `` \min `` | Minimum |  |

### Accents

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="&#92;bar{x}"></span> | `` \bar{\square} `` | Bar (mean) | <span data-type="inline-math" data-latex="&#92;bar{x} = &#92;frac{1}{n} &#92;sum x_{i}"></span><br>`` \bar{x} = \frac{1}{n} \sum x_{i} `` |
| <span data-type="inline-math" data-latex="&#92;hat{x}"></span> | `` \hat{\square} `` | Hat |  |
| <span data-type="inline-math" data-latex="&#92;vec{v}"></span> | `` \vec{\square} `` | Vector |  |
| <span data-type="inline-math" data-latex="&#92;dot{x}"></span> | `` \dot{\square} `` | Dot (time derivative) |  |
| <span data-type="inline-math" data-latex="&#92;overbrace{a+b}^{n}"></span> | `` \overbrace{\square}^{\square} `` | Brace above |  |
| <span data-type="inline-math" data-latex="&#92;underbrace{a+b}_{n}"></span> | `` \underbrace{\square}_{\square} `` | Brace below |  |
| <span data-type="inline-math" data-latex="&#92;text{texto}"></span> | `` \text{texto} `` | Text in the formula | <span data-type="inline-math" data-latex="v = &#92;frac{d}{t} &#92;text{ (velocidade)}"></span><br>`` v = \frac{d}{t} \text{ (velocidade)} `` |

### Ready formulas

| Symbol | LaTeX | Name | Example |
|---|---|---|---|
| <span data-type="inline-math" data-latex="x = &#92;frac{-b &#92;pm &#92;sqrt{b^2 - 4ac}}{2a}"></span> | `` x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a} `` | Quadratic formula |  |
| <span data-type="inline-math" data-latex="a^2 + b^2 = c^2"></span> | `` a^2 + b^2 = c^2 `` | Pythagoras |  |
| <span data-type="inline-math" data-latex="&#92;bar{x} = &#92;frac{1}{n} &#92;sum_{i=1}^{n} x_i"></span> | `` \bar{x} = \frac{1}{n} \sum_{i=1}^{n} x_i `` | Mean |  |
| <span data-type="inline-math" data-latex="&#92;sigma = &#92;sqrt{&#92;frac{1}{n} &#92;sum_{i=1}^{n} (x_i - &#92;bar{x})^2}"></span> | `` \sigma = \sqrt{\frac{1}{n} \sum_{i=1}^{n} (x_i - \bar{x})^2} `` | Standard deviation |  |
| <span data-type="inline-math" data-latex="M = C (1 + i)^t"></span> | `` M = C (1 + i)^t `` | Compound interest |  |
| <span data-type="inline-math" data-latex="A = &#92;pi r^2"></span> | `` A = \pi r^2 `` | Area of a circle |  |
<!-- palette:end -->

## Writing without the palette

- **Power and subscript:** `x^2`, `a_1`; with more than one character, in
  braces: `x^{10}`, `a_{ij}`.
- **Braces `{ }`** group: `\frac{a+b}{2}`. To show a brace, `\{` and `\}`.
- **Spaces** in the LaTeX are not shown: to set apart, `\,` (small), `\;`,
  `\quad` (large).
- **Text** in the formula: `\text{if } x > 0`.
- **Parentheses that grow** with what they hold: `\left( \frac{a}{b} \right)`.
- **In the line** or **on a line of its own**: in the line, the formula sits
  in the text, smaller; on a line of its own, centered and larger (larger
  fractions and sums).
- Commands begin with `\` (`\alpha`, `\sqrt`); loose letters are variables,
  in italics.

## Common mistakes

| What shows | Why |
|---|---|
| the preview says it "does not draw" | a command misspelled (`\frak` for `\frac`) or one KaTeX does not know |
| everything after a point vanishes or looks odd | a brace `}` not closed |
| `x^10` raises only the 1 | the power has more than one character: `x^{10}` |
| words stuck together, in italics | text out of `\text{ }` |
| □ in the formula | a gap of the palette not filled yet |
| `%` cuts the rest | `%` begins a comment in LaTeX: write `\%` |

---

Based on KaTeX's documentation (["Supported Functions"](https://katex.org/docs/supported.html),
version 0.16.47), MIT license, © Khan Academy and contributors; adapted.
