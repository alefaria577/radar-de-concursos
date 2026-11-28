package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Compartilhar um concurso: a tela monta uma página com o resumo completo (o mesmo conteúdo da ficha)
// e o programa salva como PDF, imagem (PNG) ou Word (.doc) na pasta
// Downloads\Radar de Concursos - compartilhados. PDF e PNG são gerados pelo Edge/Chrome invisível.

type pedidoExportar struct {
	Formato string `json:"formato"` // pdf | png | doc
	Nome    string `json:"nome"`
	HTML    string `json:"html"`
	Largura int    `json:"largura"`
	Altura  int    `json:"altura"`
}

func pastaCompartilhados() string {
	home, _ := os.UserHomeDir()
	p := filepath.Join(home, "Downloads", "Radar de Concursos - compartilhados")
	if os.MkdirAll(p, 0755) != nil {
		p = filepath.Join(pastaApp, "compartilhados")
		os.MkdirAll(p, 0755)
	}
	return p
}

var reNomeArquivo = regexp.MustCompile(`[^\p{L}\p{N} ()._-]+`)

func nomeArquivoSeguro(n string) string {
	n = strings.TrimSpace(reNomeArquivo.ReplaceAllString(n, " "))
	n = strings.Join(strings.Fields(n), " ")
	if r := []rune(n); len(r) > 90 {
		n = strings.TrimSpace(string(r[:90]))
	}
	if n == "" {
		n = "Concurso"
	}
	return n
}

func registrarExportar(mux *http.ServeMux) {
	mux.HandleFunc("/api/exportar", func(w http.ResponseWriter, r *http.Request) {
		var p pedidoExportar
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 40<<20)).Decode(&p); err != nil {
			jsonResp(w, map[string]any{"ok": false, "erro": "pedido inválido"})
			return
		}
		ext := map[string]string{"pdf": ".pdf", "png": ".png", "doc": ".doc"}[p.Formato]
		if ext == "" || p.HTML == "" {
			jsonResp(w, map[string]any{"ok": false, "erro": "formato inválido"})
			return
		}
		pasta := pastaCompartilhados()
		base := nomeArquivoSeguro(p.Nome)
		destino := filepath.Join(pasta, base+ext)
		for i := 2; ; i++ { // não sobrescreve um arquivo aberto no Word/leitor de PDF
			if _, err := os.Stat(destino); err != nil {
				break
			}
			if os.Remove(destino) == nil {
				break
			}
			destino = filepath.Join(pasta, fmt.Sprintf("%s (%d)%s", base, i, ext))
		}
		var err error
		switch p.Formato {
		case "doc":
			// o Word abre HTML salvo como .doc (com acentos, cores e tabelas)
			err = os.WriteFile(destino, append([]byte{0xEF, 0xBB, 0xBF}, p.HTML...), 0644)
		default:
			tmp := filepath.Join(pastaApp, "cache", "exportar")
			os.MkdirAll(tmp, 0755)
			arqHTML := filepath.Join(tmp, fmt.Sprintf("resumo-%d.html", time.Now().UnixNano()))
			if err = os.WriteFile(arqHTML, []byte(p.HTML), 0644); err == nil {
				err = exportarComNavegador(p.Formato, arqHTML, destino, p.Largura, p.Altura)
				os.Remove(arqHTML)
			}
		}
		if err != nil {
			log.Printf("exportar %s: %v", p.Formato, err)
			jsonResp(w, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		revelarArquivo(destino)
		jsonResp(w, map[string]any{"ok": true, "arquivo": filepath.Base(destino), "caminho": destino, "pasta": pasta})
	})
	// devolve um arquivo gerado (para o botão "Enviar…" do Windows)
	mux.HandleFunc("/api/exportado", func(w http.ResponseWriter, r *http.Request) {
		nome := filepath.Base(r.URL.Query().Get("arquivo"))
		if nome == "." || nome == "" || strings.Contains(nome, "..") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(pastaCompartilhados(), nome))
	})
	mux.HandleFunc("/api/abrirpasta", func(w http.ResponseWriter, r *http.Request) {
		nome := filepath.Base(r.URL.Query().Get("arquivo"))
		if nome != "" && nome != "." {
			revelarArquivo(filepath.Join(pastaCompartilhados(), nome))
		} else {
			revelarArquivo(pastaCompartilhados())
		}
		jsonResp(w, map[string]bool{"ok": true})
	})
}
