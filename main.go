package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	version = "1.0.0"
	name    = "lang-go"
)

func fib(n int) []uint64 {
	if n < 0 {
		n = 0
	}
	if n > 50 {
		n = 50
	}
	out := make([]uint64, 0, n)
	var a, b uint64 = 0, 1
	for i := 0; i < n; i++ {
		out = append(out, a)
		a, b = b, a+b
	}
	return out
}

func primes(rawLimit int) []int {
	limit := rawLimit
	if limit < 2 {
		limit = 2
	}
	if limit > 200 {
		limit = 200
	}
	sieve := make([]bool, limit+1)
	for i := 2; i <= limit; i++ {
		sieve[i] = true
	}
	for p := 2; p*p <= limit; p++ {
		if sieve[p] {
			for m := p * p; m <= limit; m += p {
				sieve[m] = false
			}
		}
	}
	out := make([]int, 0)
	for i := 2; i <= limit; i++ {
		if sieve[i] {
			out = append(out, i)
		}
	}
	return out
}

func atoiOr(value string, fallback int) int {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}

func joinUint64(values []uint64) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatUint(v, 10)
	}
	return strings.Join(parts, " ")
}

func joinInt(values []int) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, " ")
}

func usage() string {
	return strings.Join([]string{
		"Sunset Polyglot - Go CLI v" + version,
		"Usage: go run . <command> [arg]",
		"Commands:",
		"  hello [name]    Greet someone",
		"  fib [n]         First n Fibonacci numbers (default 10)",
		"  primes [limit]  Primes up to limit (default 30)",
		"  version         Show CLI version",
	}, "\n")
}

func main() {
	cmd := "help"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	arg := ""
	if len(os.Args) > 2 {
		arg = os.Args[2]
	}

	switch cmd {
	case "hello":
		who := arg
		if who == "" {
			who = "world"
		}
		fmt.Printf("Hello, %s! Welcome to Go x Sunset Polyglot.\n", who)
	case "fib":
		fmt.Println(joinUint64(fib(atoiOr(arg, 10))))
	case "primes":
		fmt.Println(joinInt(primes(atoiOr(arg, 30))))
	case "version":
		fmt.Printf("%s v%s - sunsetcomp\n", name, version)
	default:
		fmt.Println(usage())
	}
}
