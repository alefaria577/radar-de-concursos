//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func navegadoresApp() []string {
	var c []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		b := os.Getenv(env)
		if b == "" {
			continue
		}
		c = append(c,
			filepath.Join(b, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(b, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(b, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
		)
	}
	return c
}

func abrirJanela(endereco string) {
	perfil := filepath.Join(pastaApp, "navegador")
	for _, nav := range navegadoresApp() {
		if _, err := os.Stat(nav); err != nil {
			continue
		}
		cmd := exec.Command(nav,
			"--app="+endereco,
			"--user-data-dir="+perfil,
			"--start-maximized",
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-features=Translate,msEdgeSidebarV2",
			"--lang=pt-BR",
			"--disable-background-timer-throttling",
			"--disable-renderer-backgrounding",
			"--disable-backgrounding-occluded-windows",
		)
		if cmd.Start() == nil {
			return
		}
	}
	abrirNoNavegador(endereco)
}

func abrirNoNavegador(u string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}
