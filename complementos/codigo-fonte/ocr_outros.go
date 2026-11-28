//go:build !windows

package main

import "fmt"

func ocrPDF(dados []byte) (string, error) { return "", fmt.Errorf("OCR só no Windows") }
