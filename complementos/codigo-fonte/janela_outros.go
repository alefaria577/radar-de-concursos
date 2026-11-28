//go:build !windows

package main

import "fmt"

func abrirJanela(endereco string) { fmt.Println("Abra no navegador:", endereco) }

func abrirNoNavegador(u string) { fmt.Println("abrir:", u) }
