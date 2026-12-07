<div align="center">
  <img src="assets/logo-ara313.svg" alt="ARA 313 — agente de análise numérica" width="520" />
  <h1>ARA 313 · RaizLab</h1>
  <p><strong>Um agente matemático em Go para encontrar raízes de funções e explicar cada aproximação.</strong></p>
  <p>
    <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.22 ou superior" />
    <img src="https://img.shields.io/badge/m%C3%A9todos-bisse%C3%A7%C3%A3o%20%7C%20Newton-7C5CFC?style=for-the-badge" alt="Bisseção e Newton" />
    <img src="https://img.shields.io/badge/depend%C3%AAncias-zero-24B47E?style=for-the-badge" alt="Sem dependências externas" />
  </p>
</div>

> **ARA 313** transforma uma função de uma variável em um experimento numérico reproduzível: você escolhe o método, acompanha as iterações e recebe a raiz aproximada com resíduo e erro estimado.

## Demonstração

![Captura de terminal do ARA 313 resolvendo x³ − x − 2](assets/screenshot-terminal.svg)

### A aproximação convergindo

![GIF mostrando as iterações do método da bisseção](assets/bisection-demo.gif)

## O que ele faz

- **Bisseção:** encontra uma raiz dentro de um intervalo que contém uma mudança de sinal. É um método estável e previsível.
- **Newton:** aproxima a derivada numericamente e atualiza um chute inicial para convergir rapidamente.
- **Expressões matemáticas:** aceita `x`, constantes `pi` e `e`, parênteses, operações `+ - * / ^` e as funções `sin`, `cos`, `tan`, `sqrt`, `log`, `log10`, `exp` e `abs`.
- **Histórico legível:** mostra aproximações, valores de `f(x)` e estimativa de erro. A saída JSON facilita integração com outros programas.
- **Go puro:** sem dependências externas; um único binário pode rodar em Linux, macOS e Windows.

## Comece em segundos

### Requisitos

- Go 1.22 ou superior.

### Executar

```bash
git clone https://github.com/allyxzs/ara313.git
cd ara313
go run . solve --expr "x^3 - x - 2" --method bisection --a 1 --b 2
```

Saída resumida:

```text
ARA 313  ·  RELATÓRIO DE ANÁLISE NUMÉRICA
Função     f(x) = x^3 - x - 2
Método     bisection · convergiu
Raiz       1.5213797068
Resíduo    próximo de zero
```

Para compilar um executável local:

```bash
go build -o ara313 .
./ara313 solve --expr "cos(x) - x" --method newton --x0 0.7
```

No PowerShell, execute `.\ara313.exe solve ...` após compilar.

## Exemplos

### Bisseção — raiz cúbica aproximada

```bash
go run . solve --expr "x^3 - x - 2" --method bisection --a 1 --b 2 --tol 1e-10
```

Antes de começar, o programa confirma que os extremos têm sinais opostos. Se o intervalo não isolar uma raiz, explica o problema em vez de retornar um resultado enganoso.

### Newton — ponto inicial

```bash
go run . solve --expr "cos(x) - x" --method newton --x0 0.7 --tol 1e-12
```

O método de Newton costuma precisar de menos passos. O resultado depende do chute inicial; uma derivada muito pequena ou uma sequência que diverge gera uma mensagem de erro clara.

### Funções e constantes

```bash
go run . solve --expr "sqrt(x) - 3" --method bisection --a 0 --b 16
go run . solve --expr "sin(x)" --method newton --x0 3
go run . solve --expr "log(x) - 1" --method newton --x0 2
```

Use multiplicação explícita: escreva `2*x`, não `2x`. As funções trigonométricas usam radianos.

### Resultado para automações

```bash
go run . solve --expr "x^2 - 2" --method newton --x0 1 --json
```

O JSON inclui `root`, `residual`, `iterations`, `converged` e a lista `history` com cada aproximação e seu erro estimado.

## Opções da linha de comando

| Opção | Padrão | Uso |
| --- | --- | --- |
| `--expr` | `x^3 - x - 2` | Expressão matemática em `x` |
| `--method` | `bisection` | `bisection` ou `newton` |
| `--a`, `--b` | `1`, `2` | Extremos do intervalo da bisseção |
| `--x0` | `1.5` | Ponto inicial de Newton |
| `--tol` | `1e-10` | Tolerância numérica positiva |
| `--max-iter` | `100` | Limite de iterações positivas |
| `--json` | `false` | Resultado formatado em JSON |

## Como o cálculo é feito

1. A expressão é analisada com precedência aritmética, parênteses e funções de uma variável.
2. Na **bisseção**, o intervalo é dividido pela metade a cada etapa. O método para quando o resíduo ou a largura estimada do intervalo atende à tolerância.
3. Em **Newton**, a derivada é estimada por diferenças centrais. O próximo ponto usa `xₙ₊₁ = xₙ − f(xₙ)/f′(xₙ)`.
4. O relatório registra cada ponto, o valor da função e a estimativa de erro; o modo JSON expõe os mesmos dados para outras ferramentas.

O resultado é uma aproximação numérica, não uma prova simbólica. Escolha um intervalo válido para bisseção e um chute inicial adequado para Newton.

## Estrutura

```text
.
├── main.go          # CLI, métodos numéricos e relatórios
├── expression.go    # analisador e avaliador de expressões
├── go.mod
└── assets/
    ├── logo-ara313.svg
    ├── screenshot-terminal.svg
    └── bisection-demo.gif
```

## Licença

Distribuído sob a licença MIT. Consulte [LICENSE](LICENSE).

<div align="center">
  <sub>Feito com Go · ARA 313 · Projeto educacional de análise numérica</sub>
</div>
