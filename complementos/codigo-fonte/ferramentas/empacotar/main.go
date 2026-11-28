// Ferramenta de empacotamento do Radar de Concursos.
//
// Uso (dentro da pasta complementos/codigo-fonte):
//
//	go run ./ferramentas/empacotar
//
// O que faz:
//  1. Lê a versão em complementos/versao.txt.
//  2. Compila o RadarConcursos.exe para Windows (64 bits) em codigo-fonte/saida/.
//  3. Se o Node.js estiver instalado, aplica o ícone e a versão no .exe (opcional).
//  4. Gera saida/RadarConcursos-<versão>.zip com o .exe e a pasta complementos COMPLETA
//     (inclusive este código-fonte), sem os dados pessoais: cache/, navegador/,
//     dados/ia.json (chave da IA) e codigo-fonte/saida/.
//
// Coloque o .zip gerado na pasta Downloads: o app mostra o botão "Update para a versão X".
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	fonte, err := os.Getwd()
	falhar(err)
	if _, err := os.Stat(filepath.Join(fonte, "main.go")); err != nil {
		falhar(fmt.Errorf("rode este comando dentro da pasta complementos/codigo-fonte"))
	}
	complementos := filepath.Dir(fonte)
	raiz := filepath.Dir(complementos)
	b, err := os.ReadFile(filepath.Join(complementos, "versao.txt"))
	falhar(err)
	versao := strings.TrimSpace(string(b))
	saida := filepath.Join(fonte, "saida")
	os.MkdirAll(saida, 0755)
	exe := filepath.Join(saida, "RadarConcursos.exe")

	fmt.Println("1) Compilando RadarConcursos.exe versão", versao, "...")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-H windowsgui -s -w", "-o", exe, ".")
	cmd.Dir = fonte
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	falhar(cmd.Run())

	fmt.Println("2) Ícone e versão no .exe (opcional, precisa do Node.js)...")
	pastaIcone := filepath.Join(fonte, "ferramentas", "icone")
	if _, err := exec.LookPath("node"); err == nil {
		if _, err := os.Stat(filepath.Join(pastaIcone, "node_modules", "resedit")); err != nil {
			npm := exec.Command("npm", "install", "--no-audit", "--no-fund")
			npm.Dir = pastaIcone
			npm.Stdout, npm.Stderr = os.Stdout, os.Stderr
			if err := npm.Run(); err != nil {
				fmt.Println("   (não consegui instalar as dependências do ícone; segue sem ícone)")
			}
		}
		ic := exec.Command("node", filepath.Join(pastaIcone, "icone.cjs"), exe, versao)
		ic.Stdout, ic.Stderr = os.Stdout, os.Stderr
		if err := ic.Run(); err != nil {
			fmt.Println("   (ícone não aplicado; o programa funciona normalmente)")
		}
	} else {
		fmt.Println("   Node.js não encontrado: o .exe fica sem o ícone (funciona normalmente).")
	}

	nomeZip := filepath.Join(saida, "RadarConcursos-"+versao+".zip")
	fmt.Println("3) Gerando", nomeZip, "...")
	f, err := os.Create(nomeZip)
	falhar(err)
	z := zip.NewWriter(f)
	adicionar(z, exe, "RadarConcursos/RadarConcursos.exe")
	err = filepath.Walk(complementos, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, p)
		rel = filepath.ToSlash(rel)
		dentro := strings.TrimPrefix(rel, "complementos/")
		if info.IsDir() {
			switch dentro {
			case "cache", "navegador", "codigo-fonte/saida", "codigo-fonte/ferramentas/icone/node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if dentro == "dados/ia.json" || strings.HasSuffix(p, ".exe") || strings.HasSuffix(p, ".antigo") {
			return nil // chave da IA e programas não vão no pacote
		}
		adicionar(z, p, "RadarConcursos/"+rel)
		return nil
	})
	falhar(err)
	falhar(z.Close())
	falhar(f.Close())
	fmt.Println("Pronto!", nomeZip)
	fmt.Println("Copie esse .zip para a pasta Downloads: o app vai mostrar \"Update para a versão " + versao + "\".")
}

func adicionar(z *zip.Writer, origem, nome string) {
	in, err := os.Open(origem)
	falhar(err)
	defer in.Close()
	info, _ := in.Stat()
	h, _ := zip.FileInfoHeader(info)
	h.Name = nome
	h.Method = zip.Deflate
	w, err := z.CreateHeader(h)
	falhar(err)
	_, err = io.Copy(w, in)
	falhar(err)
}

func falhar(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERRO:", err)
		os.Exit(1)
	}
}
