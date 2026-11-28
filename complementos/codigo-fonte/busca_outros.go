//go:build !windows

package main

import "fmt"

func baixarCurl(u string) (string, error) { return "", fmt.Errorf("só no Windows") }
func baixarEdge(u string) (string, error) { return "", fmt.Errorf("só no Windows") }
