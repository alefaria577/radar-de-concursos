//go:build windows

package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// exportarComNavegador gera PDF (impressão) ou PNG (captura da página inteira) com o Edge/Chrome invisível.
func exportarComNavegador(formato, arqHTML, destino string, largura, altura int) error {
	var nav string
	for _, n := range navegadoresApp() {
		if _, err := os.Stat(n); err == nil {
			nav = n
			break
		}
	}
	if nav == "" {
		return fmt.Errorf("Edge/Chrome não encontrado")
	}
	if largura < 400 || largura > 2000 {
		largura = 900
	}
	if altura < 300 {
		altura = 2000
	}
	if altura > 15000 {
		altura = 15000
	}
	perfil := filepath.Join(pastaApp, "cache", "navegador-exportar")
	u := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(arqHTML)}).String()
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--mute-audio",
		"--user-data-dir=" + perfil, "--hide-scrollbars", "--allow-file-access-from-files", "--virtual-time-budget=4000"}
	if formato == "pdf" {
		args = append(args, "--no-pdf-header-footer", "--print-to-pdf-no-header", "--print-to-pdf="+destino)
	} else {
		args = append(args, "--force-device-scale-factor=1.5", "--default-background-color=ffffffff",
			fmt.Sprintf("--window-size=%d,%d", largura, altura), "--screenshot="+destino)
	}
	args = append(args, u)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, nav, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.CombinedOutput()
	if st, e := os.Stat(destino); e == nil && st.Size() > 0 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("o navegador não gerou o arquivo: %v %s", err, string(out))
	}
	return fmt.Errorf("o navegador não gerou o arquivo")
}

// revelarArquivo abre o Explorador de Arquivos com o arquivo selecionado (pronto para arrastar no WhatsApp/e-mail).
func revelarArquivo(caminho string) {
	var cmd *exec.Cmd
	if st, err := os.Stat(caminho); err == nil && st.IsDir() {
		cmd = exec.Command("explorer.exe", caminho)
	} else {
		cmd = exec.Command("explorer.exe", "/select,", caminho)
	}
	cmd.Start()
}
