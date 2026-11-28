//go:build !windows

package main

import "fmt"

func exportarComNavegador(formato, arqHTML, destino string, largura, altura int) error {
	return fmt.Errorf("PDF/imagem só no Windows")
}

func revelarArquivo(caminho string) { fmt.Println("arquivo:", caminho) }
