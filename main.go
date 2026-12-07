package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

type Step struct {
	Iteration int     `json:"iteration"`
	X         float64 `json:"x"`
	FX        float64 `json:"f_x"`
	Error     float64 `json:"estimated_error"`
}

type Result struct {
	Expression string  `json:"expression"`
	Method     string  `json:"method"`
	Root       float64 `json:"root"`
	Residual   float64 `json:"residual"`
	Iterations int     `json:"iterations"`
	Converged  bool    `json:"converged"`
	History    []Step  `json:"history"`
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "solve" {
		usage()
		return
	}
	fs := flag.NewFlagSet("solve", flag.ExitOnError)
	expr := fs.String("expr", "x^3 - x - 2", "função de x")
	method := fs.String("method", "bisection", "método: bisection ou newton")
	a := fs.Float64("a", 1, "limite esquerdo (bisseção)")
	b := fs.Float64("b", 2, "limite direito (bisseção)")
	x0 := fs.Float64("x0", 1.5, "chute inicial (Newton)")
	tol := fs.Float64("tol", 1e-10, "tolerância")
	maxIter := fs.Int("max-iter", 100, "máximo de iterações")
	jsonOut := fs.Bool("json", false, "imprimir resultado em JSON")
	_ = fs.Parse(os.Args[2:])
	if *tol <= 0 || *maxIter <= 0 {
	fatal("a tolerância e o limite de iterações devem ser positivos")
	}
	fn, err := compile(*expr)
	if err != nil {
		fatal("expressão inválida: " + err.Error())
	}
	var result Result
	switch strings.ToLower(*method) {
	case "bisection", "bissection", "bissecao", "bisseção":
		result, err = bisection(*expr, fn, *a, *b, *tol, *maxIter)
	case "newton":
		result, err = newton(*expr, fn, *x0, *tol, *maxIter)
	default:
		fatal("método desconhecido: use bisection ou newton")
	}
	if err != nil {
		fatal(err.Error())
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil { fatal(err.Error()) }
		return
	}
	printResult(result)
}

func usage() {
	fmt.Println("ARA 313 · agente de análise numérica")
	fmt.Println("Uso: go run . solve [opções]")
	fmt.Println(`Exemplo: go run . solve --expr "x^3-x-2" --method bisection --a 1 --b 2`)
	fmt.Println("Opções: --expr, --method, --a, --b, --x0, --tol, --max-iter, --json")
}

func fatal(message string) { fmt.Fprintln(os.Stderr, "Erro:", message); os.Exit(2) }

func bisection(expr string, f func(float64) float64, a, b, tol float64, max int) (Result, error) {
	fa, fb := f(a), f(b)
	if !finite(fa) || !finite(fb) { return Result{}, errors.New("a função não está definida nos extremos") }
	if fa == 0 { return result(expr, "bisection", a, 0, true, nil), nil }
	if fb == 0 { return result(expr, "bisection", b, 0, true, nil), nil }
	if math.Signbit(fa) == math.Signbit(fb) { return Result{}, errors.New("a bisseção exige que f(a) e f(b) tenham sinais opostos") }
	history := make([]Step, 0, max)
	for i := 1; i <= max; i++ {
		mid := a + (b-a)/2
		fm := f(mid)
		if !finite(fm) { return Result{}, errors.New("a função deixou de estar definida dentro do intervalo") }
		errBound := math.Abs(b-a) / 2
		history = append(history, Step{i, mid, fm, errBound})
		if math.Abs(fm) <= tol || errBound <= tol { return result(expr, "bisection", mid, i, true, history), nil }
		if math.Signbit(fa) != math.Signbit(fm) { b, fb = mid, fm } else { a, fa = mid, fm }
		_ = fb
	}
	return result(expr, "bisection", history[len(history)-1].X, max, false, history), nil
}

func newton(expr string, f func(float64) float64, x, tol float64, max int) (Result, error) {
	history := make([]Step, 0, max)
	for i := 1; i <= max; i++ {
		fx := f(x)
		if !finite(fx) { return Result{}, errors.New("a função não está definida no ponto atual") }
		if math.Abs(fx) <= tol { return result(expr, "newton", x, i-1, true, history), nil }
		h := math.Sqrt(math.Nextafter(1, 2)-1) * math.Max(1, math.Abs(x))
		d := (f(x+h) - f(x-h)) / (2*h)
		if !finite(d) || math.Abs(d) < 1e-14 { return Result{}, errors.New("derivada muito próxima de zero; tente outro chute inicial") }
		next := x - fx/d
		if !finite(next) { return Result{}, errors.New("o método divergiu; tente outro chute inicial") }
		delta := math.Abs(next-x)
		fn := f(next)
		if !finite(fn) { return Result{}, errors.New("o próximo ponto está fora do domínio da função") }
		history = append(history, Step{i, next, fn, delta})
		x = next
		if math.Abs(fn) <= tol || delta <= tol*(1+math.Abs(x)) { return result(expr, "newton", x, i, true, history), nil }
	}
	return result(expr, "newton", x, max, false, history), nil
}

func result(expr, method string, x float64, iterations int, converged bool, history []Step) Result {
	fn, _ := compile(expr)
	return Result{expr, method, x, fn(x), iterations, converged, history}
}

func printResult(r Result) {
	status := "convergiu"
	if !r.Converged { status = "limite de iterações atingido" }
	fmt.Println("╭──────────────────────────────────────────────╮")
	fmt.Println("│  ARA 313  ·  RELATÓRIO DE ANÁLISE NUMÉRICA   │")
	fmt.Println("╰──────────────────────────────────────────────╯")
	fmt.Printf(" Função     f(x) = %s\n Método     %s · %s\n Raiz       %.12g\n Resíduo    %.3e\n Iterações  %d\n\n", r.Expression, r.Method, status, r.Root, r.Residual, r.Iterations)
	fmt.Println(" HISTÓRICO")
	fmt.Println(" ──────┬────────────────┬────────────────┬────────────────")
	fmt.Printf(" %-4s │ %-14s │ %-14s │ %-14s\n", "passo", "x", "f(x)", "erro estimado")
	fmt.Println(" ──────┼────────────────┼────────────────┼────────────────")
	start := 0
	if len(r.History) > 8 { start = len(r.History)-8; fmt.Printf(" ...  │ últimas 8 de %d iterações\n", len(r.History)) }
	for _, s := range r.History[start:] { fmt.Printf(" %-4d │ % .8e │ % .6e │ %.3e\n", s.Iteration, s.X, s.FX, s.Error) }
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
