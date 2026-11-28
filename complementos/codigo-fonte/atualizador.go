package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Atualizacao descreve uma versão nova encontrada num .zip (ex.: na pasta Downloads).
type Atualizacao struct {
	Versao    string `json:"versao"`
	Arquivo   string `json:"arquivo"`
	Novidades string `json:"novidades"`
}

var (
	muAtual     sync.Mutex
	atualizacao *Atualizacao
	ouvinte     interface{ Close() error }
)

func compararVersao(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 4; i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(strings.TrimSpace(pa[i]))
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(strings.TrimSpace(pb[i]))
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

func pastasProcurar() []string {
	var ps []string
	if h, err := os.UserHomeDir(); err == nil {
		ps = append(ps, filepath.Join(h, "Downloads"))
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		ps = append(ps, d, filepath.Dir(d))
	}
	return ps
}

// lerZip devolve a versão e as novidades de um pacote do app.
func lerZip(arq string) (string, string, error) {
	z, err := zip.OpenReader(arq)
	if err != nil {
		return "", "", err
	}
	defer z.Close()
	ler := func(f *zip.File) string {
		r, err := f.Open()
		if err != nil {
			return ""
		}
		defer r.Close()
		b, _ := io.ReadAll(io.LimitReader(r, 64<<10))
		return strings.TrimSpace(string(b))
	}
	var v, nov string
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasSuffix(n, "complementos/versao.txt") {
			v = ler(f)
		}
		if strings.HasSuffix(n, "complementos/NOVIDADES.txt") {
			nov = ler(f)
		}
	}
	if v == "" {
		return "", "", fmt.Errorf("não é um pacote do Radar de Concursos")
	}
	return v, nov, nil
}

func procurarAtualizacao() {
	var melhor *Atualizacao
	visto := map[string]bool{}
	for _, p := range pastasProcurar() {
		ms, _ := filepath.Glob(filepath.Join(p, "RadarConcursos*.zip"))
		for _, m := range ms {
			if visto[m] {
				continue
			}
			visto[m] = true
			v, nov, err := lerZip(m)
			if err != nil || compararVersao(v, versao) <= 0 {
				continue
			}
			if melhor == nil || compararVersao(v, melhor.Versao) > 0 {
				melhor = &Atualizacao{v, m, nov}
			}
		}
	}
	muAtual.Lock()
	atualizacao = melhor
	muAtual.Unlock()
}

func verificarAtualizacoesLoop() {
	for {
		procurarAtualizacao()
		time.Sleep(60 * time.Second)
	}
}

// instalarAtualizacao copia os arquivos novos (mantendo tudo o que já foi pesquisado) e reabre o programa.
func instalarAtualizacao(arq string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	dir := filepath.Dir(exe)
	z, err := zip.OpenReader(arq)
	if err != nil {
		return err
	}
	defer z.Close()
	// descobre a pasta raiz dentro do zip (ex.: "RadarConcursos/")
	prefixo := ""
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if i := strings.Index(n, "complementos/versao.txt"); i >= 0 {
			prefixo = n[:i]
		}
	}
	preserva := []string{"complementos/cache/", "complementos/navegador", "complementos/dados/ia.json", "complementos/codigo-fonte/saida/"}
	var novoExe *zip.File
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, "\\", "/")
		if !strings.HasPrefix(n, prefixo) || f.FileInfo().IsDir() {
			continue
		}
		rel := strings.TrimPrefix(n, prefixo)
		if strings.HasSuffix(strings.ToLower(rel), ".exe") && !strings.Contains(rel, "/") {
			novoExe = f
			continue
		}
		if !strings.HasPrefix(rel, "complementos/") || strings.Contains(rel, "..") {
			continue
		}
		pula := false
		for _, p := range preserva {
			if strings.HasPrefix(rel, p) {
				pula = true
			}
		}
		if pula {
			continue
		}
		destino := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(destino), 0755)
		if err := extrair(f, destino); err != nil {
			return fmt.Errorf("não consegui gravar %s: %v", rel, err)
		}
	}
	if novoExe == nil {
		return fmt.Errorf("o pacote não tem o programa (.exe)")
	}
	tmp := exe + ".novo"
	if err := extrair(novoExe, tmp); err != nil {
		return err
	}
	antigo := exe + ".antigo"
	os.Remove(antigo)
	if err := os.Rename(exe, antigo); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("não consegui trocar o programa: %v", err)
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(antigo, exe)
		return fmt.Errorf("não consegui trocar o programa: %v", err)
	}
	log.Printf("atualizado para o pacote %s", arq)
	// libera a porta e abre a versão nova (a janela atual continua e recarrega sozinha)
	cacheDet.salvar()
	salvarCacheIA()
	go func() {
		time.Sleep(400 * time.Millisecond)
		if ouvinte != nil {
			ouvinte.Close()
		}
		cmd := exec.Command(exe, "--reiniciar")
		cmd.Dir = dir
		if err := cmd.Start(); err != nil {
			log.Println("não consegui reabrir:", err)
		}
		os.Exit(0)
	}()
	return nil
}

func extrair(f *zip.File, destino string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(destino, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}

// limparAntigo apaga o programa da versão anterior que ficou para trás.
func limparAntigo() {
	if exe, err := os.Executable(); err == nil {
		for i := 0; i < 10; i++ {
			if err := os.Remove(exe + ".antigo"); err == nil || os.IsNotExist(err) {
				return
			}
			time.Sleep(time.Second)
		}
	}
}
