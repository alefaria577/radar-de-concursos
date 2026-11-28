//go:build windows

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// baixarCurl usa o curl.exe que vem no Windows 10/11 (conexão igual à do sistema).
func baixarCurl(u string) (string, error) {
	curl := filepath.Join(os.Getenv("SystemRoot"), "System32", "curl.exe")
	if _, err := os.Stat(curl); err != nil {
		return "", fmt.Errorf("curl não disponível")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, curl, "-s", "-L", "--compressed", "--max-time", "40",
		"-A", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 Edg/129.0.0.0",
		"-H", "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		"-H", "Accept-Language: pt-BR,pt;q=0.9",
		"-w", "\n@@STATUS@@%{http_code}", u)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return "", err
	}
	return separarStatus(string(out))
}

// semáforo para não abrir muitos navegadores invisíveis ao mesmo tempo
var vagasEdge = make(chan int, 4)

func init() {
	for i := 0; i < 4; i++ {
		vagasEdge <- i
	}
}

// baixarEdge abre a página no Microsoft Edge invisível (como um navegador de verdade).
func baixarEdge(u string) (string, error) {
	var nav string
	for _, n := range navegadoresApp() {
		if _, err := os.Stat(n); err == nil {
			nav = n
			break
		}
	}
	if nav == "" {
		return "", fmt.Errorf("Edge/Chrome não encontrado")
	}
	vaga := <-vagasEdge
	defer func() { vagasEdge <- vaga }()
	perfil := filepath.Join(pastaApp, "cache", fmt.Sprintf("navegador-busca-%d", vaga))
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, nav, "--headless=new", "--disable-gpu", "--no-first-run",
		"--no-default-browser-check", "--mute-audio", "--user-data-dir="+perfil,
		"--virtual-time-budget=8000", "--dump-dom", u)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return "", err
	}
	return string(out), nil
}
