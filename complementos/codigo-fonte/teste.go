package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// modoTeste roda os leitores sobre páginas salvas em ./amostras (só para desenvolvimento).
func modoTeste() {
	dir := "amostras"
	if len(os.Args) > 2 {
		dir = os.Args[2]
	}
	ler := func(n string) string {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return ""
		}
		return string(b)
	}
	carregarDados()
	mostrar := func(nome string, v any) {
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Printf("===== %s =====\n%s\n", nome, b)
	}
	var todos []*Concurso
	if h := ler("qc_det.html"); h != "" {
		d := parseQcDetalhe(h)
		mostrar("qc detalhe", d)
		c := &Concurso{fonte: "qc", Titulo: "Prefeitura de Nova Era - MG - 2026 - Auxiliar de Serviços Gerais - Edital nº 51", Fontes: []Fonte{{"Qconcursos", "x"}}}
		aplicarQcDetalhe(c, d)
		c.UF, c.Orgao = "MG", "Prefeitura de Nova Era"
		todos = append(todos, c)
	}
	if h := ler("qc_det2.html"); h != "" {
		d := parseQcDetalhe(h)
		mostrar("qc detalhe 2", d)
	}
	if h := ler("jc_det.html"); h != "" {
		d := parseJcDetalhe(h)
		mostrar("jc detalhe", d)
		c := &Concurso{fonte: "jc", Titulo: "FJPO Campinas (SP) 2026", UF: "SP", Fontes: []Fonte{{"JC", "y"}}}
		aplicarJcDetalhe(c, d)
		todos = append(todos, c)
	}
	if h := ler("jc_lista.html"); h != "" {
		n := 0
		for _, m := range reJcItem.FindAllStringSubmatch(h, -1) {
			if n < 3 {
				fmt.Println("jc lista:", m[1], "|", limpar(m[2]), "|", m[3])
			}
			n++
		}
		fmt.Println("jc lista total:", n)
	}
	if h := ler("qc_lista.html"); h != "" {
		fmt.Println("qc blocos:", len(reQcLink.FindAllString(h, -1)))
	}
	for _, f := range []string{"est.html", "est_pref.html"} {
		if h := ler(f); h != "" {
			l := parseEstrategia(h, map[string]string{"est.html": paginasEstrategia[0], "est_pref.html": paginasEstrategia[1]}[f])
			mostrar(f+fmt.Sprintf(" (%d)", len(l)), l[:min(4, len(l))])
			todos = append(todos, l...)
		}
	}
	if h := ler("sel.html"); h != "" {
		l := parseSelecao(h, "https://avancasp.selecao.net.br/index/abertos/", "Avança SP")
		mostrar(fmt.Sprintf("selecao (%d)", len(l)), l[:min(3, len(l))])
		todos = append(todos, l...)
	}
	if h := ler("vunesp.html"); h != "" {
		l := parseVunesp(h)
		mostrar(fmt.Sprintf("vunesp (%d)", len(l)), l)
		todos = append(todos, l...)
	}
	if ents, err := os.ReadDir(filepath.Join(dir, "gen")); err == nil {
		for _, e := range ents {
			h := ler(filepath.Join("gen", e.Name()))
			l := lerListaGenerica(h, "https://exemplo.org/lista/", "Banca "+e.Name())
			fmt.Printf("===== generico %s: %d =====\n", e.Name(), len(l))
			for _, c := range l {
				fmt.Printf("  - %q | orgao=%q | %s -> %s | uf=%s | %s\n", c.Titulo, c.Orgao, c.InscInicio, c.InscFim, c.UF, c.LinkInscricao)
			}
			todos = append(todos, l...)
		}
	}
	final := finalizar(todos, diretorio, nil)
	if b, err := json.Marshal(&Base{Atualizado: "teste", Concursos: final, Fontes: []StatusFonte{{"Qconcursos", true, 2, ""}, {"JC Concursos", true, 1, ""}, {"Estratégia Concursos", true, 6, ""}, {"Sites das bancas (1 de 31 responderam)", true, 2, ""}}}); err == nil {
		os.WriteFile(filepath.Join(pastaCache, "concursos.json"), b, 0644)
	}
	mostrar(fmt.Sprintf("final (%d)", len(final)), final[:min(6, len(final))])
}
