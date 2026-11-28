package main

import (
	"regexp"
	"sort"
	"strings"
)

// Etapa de um concurso, lida do edital.
type Etapa struct {
	Nome       string `json:"nome"`
	Modalidade string `json:"modalidade"` // Online | Presencial | Envio de documentos | "" (não informado)
	Carater    string `json:"carater"`
	Detalhe    string `json:"detalhe"`
	Pontos     string `json:"pontos"`
}

type AnaliseEdital struct {
	Etapas       []Etapa     `json:"etapas"`
	Modalidade   string      `json:"modalidade"` // Online | Presencial | Híbrida | Sem prova (títulos/currículo)
	Trecho       string      `json:"trecho"`     // frase do edital que justifica a modalidade
	PDF          string      `json:"pdf"`
	Quando       string      `json:"quando"`
	Erro         string      `json:"erro,omitempty"`
	ViaIA        bool        `json:"viaIA,omitempty"`
	Versao       int         `json:"versao,omitempty"`
	CidadesVaga  []CidadeUF  `json:"cidadesVaga,omitempty"`
	CidadesProva []CidadeUF  `json:"cidadesProva,omitempty"`
	Info         *InfoEdital `json:"info,omitempty"` // escolaridade, taxa e cargos lidos no edital
	NaoConcurso  string      `json:"naoConcurso,omitempty"`
	ViaOCR       bool        `json:"viaOCR,omitempty"` // texto lido de PDF escaneado (reconhecimento de texto do Windows) // motivo, quando o edital é de seleção de ALUNOS (não é concurso)
}

type tipoEtapa struct {
	nome   string
	termos []string
	docs   bool // etapa de envio de documentos
}

var tiposEtapa = []tipoEtapa{
	{"Prova objetiva", []string{"prova objetiva", "provas objetivas", "prova escrita objetiva", "prova de conhecimentos"}, false},
	{"Prova discursiva / redação", []string{"prova discursiva", "provas discursivas", "prova de redacao", "questoes discursivas", "prova dissertativa", "prova escrita discursiva"}, false},
	{"Prova prática", []string{"prova pratica", "provas praticas", "prova de aptidao pratica"}, false},
	{"Prova oral", []string{"prova oral", "provas orais"}, false},
	{"Prova de aula / didática", []string{"prova didatica", "prova de aula", "aula pratica", "desempenho didatico"}, false},
	{"Avaliação de títulos", []string{"avaliacao de titulos", "prova de titulos", "analise de titulos", "pontuacao de titulos"}, true},
	{"Experiência profissional", []string{"experiencia profissional"}, true},
	{"Análise curricular", []string{"analise curricular", "analise de curriculo", "avaliacao curricular"}, true},
	{"Entrevista", []string{"entrevista"}, false},
	{"Teste de aptidão física (TAF)", []string{"teste de aptidao fisica", "exame de aptidao fisica", "avaliacao de aptidao fisica", "teste de capacidade fisica", "teste fisico", "taf"}, false},
	{"Avaliação psicológica", []string{"avaliacao psicologica", "exame psicotecnico", "avaliacao psicotecnica", "exame psicologico"}, false},
	{"Exames médicos", []string{"exame medico", "exames medicos", "avaliacao medica", "inspecao de saude", "exames de saude"}, false},
	{"Investigação social", []string{"investigacao social", "sindicancia de vida pregressa", "investigacao de vida pregressa"}, false},
	{"Curso de formação", []string{"curso de formacao"}, false},
}

var (
	reOnline          = regexp.MustCompile(`on-line|online|telepresencial|remot[ao]|a distancia|ambiente virtual|plataforma digital|plataforma de prova|plataforma online|videoconferencia|video ?chamada|em sua residencia|em casa|por meio de computador|aplicativo de prova|proctor`)
	rePresencial      = regexp.MustCompile(`presencia(l|lmente)|locais? de (prova|realizacao)|cidades? de (prova|realizacao)|aplicadas? n[ao]s? cidades?|aplicadas? n[ao]s? municipios?|comparecer ao local|ensalamento|cartao de confirmacao|sala de prova|portoes|caneta esferografica`)
	reCarater         = regexp.MustCompile(`carater\s+(eliminatorio e classificatorio|classificatorio e eliminatorio|eliminatorio|classificatorio|apenas classificatorio|unicamente classificatorio|meramente classificatorio)`)
	rePontos          = regexp.MustCompile(`(?:totalizara|valera|valor(?: maximo)? de|maximo de|ate|total de)\s*(?:no maximo\s*)?(\d{1,3}(?:,\d{1,2})?)\s*(?:\([a-z ,]+\)\s*)?pontos`)
	reQuestoes        = regexp.MustCompile(`(\d{1,3})\s*(?:\([a-z ]+\)\s*)?questoes`)
	reListaEtapas     = regexp.MustCompile(`(compreendera|constara|consistira|sera composto|sera realizado|sera constituido|sera desenvolvido|envolvera|contara)[^.;:]{0,80}(seguintes etapas|seguintes fases|das seguintes|de duas etapas|de tres etapas|de quatro etapas|de etapas|em etapas|das etapas)`)
	reTodasOnline     = regexp.MustCompile(`(todas as (etapas|fases|provas)[^.]{0,120}(on-line|online|telepresencial|remot|a distancia))|((on-line|online|telepresencial)[^.]{0,40}todas as (etapas|fases))`)
	reTodasPresencial = regexp.MustCompile(`todas as (etapas|fases|provas)[^.]{0,120}presencia`)
	reEspNorm         = regexp.MustCompile(`\s+`)
	reProxSecao       = regexp.MustCompile(`\s\d{1,2}\.\s+d[aeo]s?\s`)
)

func normEdital(t string) string {
	t = semAcento(t)
	t = strings.ReplaceAll(t, "-\n", "")
	t = reEspNorm.ReplaceAllString(t, " ")
	return t
}

// frasesCom devolve trechos (±janela) em volta das ocorrências de um termo.
func frasesCom(t, termo string, janela, max int) []string {
	var out []string
	i := 0
	for len(out) < max {
		k := strings.Index(t[i:], termo)
		if k < 0 {
			break
		}
		p := i + k
		// palavra inteira
		if (p > 0 && letraOuNum(t[p-1])) || (p+len(termo) < len(t) && letraOuNum(t[p+len(termo)])) {
			i = p + len(termo)
			continue
		}
		ini := max0(p - janela)
		fim := minInt(len(t), p+len(termo)+janela)
		// limita ao período (frase)
		trecho := t[ini:fim]
		out = append(out, trecho)
		i = p + len(termo)
	}
	return out
}

func max0(x int) int {
	if x < 0 {
		return 0
	}
	return x
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// fraseEm devolve a frase (entre pontos) que contém a posição p.
func fraseEm(t string, p int) string {
	ini := strings.LastIndex(t[:p], ". ")
	if ini < 0 {
		ini = 0
	} else {
		ini += 2
	}
	fim := strings.Index(t[p:], ". ")
	if fim < 0 {
		fim = len(t)
	} else {
		fim = p + fim + 1
	}
	if fim-ini > 500 {
		ini = max0(p - 200)
		fim = minInt(len(t), p+300)
	}
	return t[ini:fim]
}

func contarModalidade(trechos []string) (online, presencial int) {
	for _, s := range trechos {
		s = strings.ReplaceAll(s, "telepresencial", "online")
		s = strings.ReplaceAll(s, "nao presencial", "online")
		if reOnline.MatchString(s) {
			online++
		}
		if rePresencial.MatchString(s) {
			presencial++
		}
	}
	return
}

// analisarEdital lê o texto do edital e monta as etapas e a modalidade.
func analisarEdital(texto string) *AnaliseEdital {
	t := normEdital(texto)
	a := &AnaliseEdital{}
	// 1) lista de etapas declarada (ex.: "compreenderá as seguintes etapas: i. ...")
	ordem := map[string]int{}
	carater := map[string]string{}
	if loc := reListaEtapas.FindStringIndex(t); loc != nil {
		bloco := t[loc[0]:minInt(len(t), loc[1]+900)]
		for _, te := range tiposEtapa {
			for _, termo := range te.termos {
				if k := strings.Index(bloco, termo); k >= 0 {
					if _, ja := ordem[te.nome]; !ja || k < ordem[te.nome] {
						ordem[te.nome] = k
						resto := bloco[k:minInt(len(bloco), k+160)]
						if m := reCarater.FindStringSubmatch(resto); m != nil {
							carater[te.nome] = m[1]
						}
					}
				}
			}
		}
	}
	// 2) se não achou a lista, usa as etapas mais citadas no edital
	if len(ordem) == 0 {
		for _, te := range tiposEtapa {
			n := 0
			pos := -1
			for _, termo := range te.termos {
				fr := frasesCom(t, termo, 0, 50)
				n += len(fr)
				if k := strings.Index(t, termo); k >= 0 && (pos < 0 || k < pos) {
					pos = k
				}
			}
			if n >= 3 {
				ordem[te.nome] = pos
			}
		}
	}
	// "títulos e experiência" juntos viram uma etapa só
	if _, ok := ordem["Avaliação de títulos"]; ok {
		if strings.Contains(t, "titulos e experiencia profissional") || strings.Contains(t, "titulos e de experiencia") {
			delete(ordem, "Experiência profissional")
			for i := range tiposEtapa {
				if tiposEtapa[i].nome == "Avaliação de títulos" {
					_ = i
				}
			}
		}
	}
	nomes := make([]string, 0, len(ordem))
	for n := range ordem {
		nomes = append(nomes, n)
	}
	sort.Slice(nomes, func(i, j int) bool { return ordem[nomes[i]] < ordem[nomes[j]] })

	todasOnline := reTodasOnline.FindString(t)
	todasPresencial := reTodasPresencial.FindString(t)

	for _, nome := range nomes {
		var te tipoEtapa
		for _, x := range tiposEtapa {
			if x.nome == nome {
				te = x
			}
		}
		e := Etapa{Nome: nome, Carater: carater[nome]}
		if nome == "Avaliação de títulos" && (strings.Contains(t, "titulos e experiencia profissional") || strings.Contains(t, "titulos e de experiencia")) {
			e.Nome = "Títulos e experiência profissional"
		}
		// trechos em que a etapa aparece
		var trechos []string
		for _, termo := range te.termos {
			for _, idx := range indicesPalavra(t, termo, 25) {
				trechos = append(trechos, fraseEm(t, idx))
			}
		}
		// início das seções do edital ("11. DA AVALIAÇÃO DE TÍTULOS ...")
		var secoes []string
		for _, termo := range te.termos {
			for _, pre := range []string{"da ", "das ", "do "} {
				for _, idx := range indicesPalavra(t, pre+termo, 6) {
					sec := t[idx:minInt(len(t), idx+1200)]
					if m := reProxSecao.FindStringIndex(sec[minInt(len(sec), 30):]); m != nil {
						sec = sec[:30+m[0]]
					}
					secoes = append(secoes, sec)
				}
			}
		}
		on, pr := contarModalidade(trechos)
		if on == 0 && pr == 0 {
			on, pr = contarModalidade(secoes)
		}
		switch {
		case todasOnline != "" && !te.docs:
			e.Modalidade = "Online"
		case te.docs:
			if on > 0 || strings.Contains(strings.Join(trechos, " "), "upload") || strings.Contains(strings.Join(trechos, " "), "envio") {
				e.Modalidade = "Envio de documentos (online)"
			} else {
				e.Modalidade = "Envio de documentos"
			}
		case on > 0 && on >= pr:
			e.Modalidade = "Online"
		case pr > 0:
			e.Modalidade = "Presencial"
		case todasPresencial != "":
			e.Modalidade = "Presencial"
		}
		if e.Carater == "" {
			for _, s := range trechos {
				if m := reCarater.FindStringSubmatch(s); m != nil {
					e.Carater = m[1]
					break
				}
			}
		}
		// pontos e número de questões
		for _, s := range append(append([]string{}, trechos...), secoes...) {
			if e.Pontos == "" {
				if m := rePontos.FindStringSubmatch(s); m != nil {
					e.Pontos = "até " + m[1] + " pontos"
				}
			}
			if nome == "Prova objetiva" && e.Detalhe == "" {
				if m := reQuestoes.FindStringSubmatch(s); m != nil && m[1] != "0" {
					e.Detalhe = m[1] + " questões"
				}
			}
		}
		if e.Carater != "" {
			e.Carater = strings.Replace(strings.Replace(e.Carater, "eliminatorio", "eliminatório", 1), "classificatorio", "classificatório", 1)
		}
		a.Etapas = append(a.Etapas, e)
	}
	// modalidade geral
	var principal *Etapa
	for i := range a.Etapas {
		n := a.Etapas[i].Nome
		if strings.HasPrefix(n, "Prova objetiva") || strings.HasPrefix(n, "Prova discursiva") {
			principal = &a.Etapas[i]
			break
		}
	}
	temOnline, temPres := false, false
	for _, e := range a.Etapas {
		if e.Modalidade == "Online" {
			temOnline = true
		}
		if e.Modalidade == "Presencial" {
			temPres = true
		}
	}
	switch {
	case len(a.Etapas) == 0:
		a.Modalidade = ""
	case principal == nil && !temPres && !temOnline:
		a.Modalidade = "Sem prova (títulos/currículo)"
	case principal != nil && principal.Modalidade == "Online" && !temPres:
		a.Modalidade = "Online"
	case principal != nil && principal.Modalidade == "Online" && temPres:
		a.Modalidade = "Híbrida"
	case temOnline && temPres:
		a.Modalidade = "Híbrida"
	case temOnline && !temPres && principal == nil:
		a.Modalidade = "Online"
	case principal != nil && principal.Modalidade == "Presencial":
		if temOnline {
			a.Modalidade = "Híbrida"
		} else {
			a.Modalidade = "Presencial"
		}
	default:
		a.Modalidade = "Presencial"
	}
	if todasOnline != "" {
		a.Trecho = fraseEm(t, strings.Index(t, todasOnline))
	} else if principal != nil {
		for _, termo := range []string{"prova objetiva", "provas objetivas"} {
			for _, idx := range indicesPalavra(t, termo, 25) {
				f := fraseEm(t, idx)
				if reOnline.MatchString(f) || rePresencial.MatchString(f) {
					a.Trecho = f
					break
				}
			}
			if a.Trecho != "" {
				break
			}
		}
	}
	if len(a.Trecho) > 300 {
		a.Trecho = a.Trecho[:300] + "…"
	}
	return a
}

func indicesPalavra(t, termo string, max int) []int {
	var out []int
	i := 0
	for len(out) < max {
		k := strings.Index(t[i:], termo)
		if k < 0 {
			break
		}
		p := i + k
		if !((p > 0 && letraOuNum(t[p-1])) || (p+len(termo) < len(t) && letraOuNum(t[p+len(termo)]))) {
			out = append(out, p)
		}
		i = p + len(termo)
	}
	return out
}
