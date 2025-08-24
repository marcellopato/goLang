package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Printf("🚀 Compilado para: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Println("✅ Binário estático - sem dependências!")
}
