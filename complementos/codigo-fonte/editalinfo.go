package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Leitura de escolaridade, taxa de inscrição e cargos no texto do edital (sem IA).

type InfoEdital struct {
	Niveis       []string    `json:"niveis,omitempty"`
	NiveisTrecho string      `json:"niveisTrecho,omitempty"`
	Taxa         string      `json:"taxa,omitempty"`
	TaxaTrecho   string      `json:"taxaTrecho,omitempty"`
	Cargos       []string    `json:"cargos,omitempty"`
	CargosDet    []CargoInfo `json:"cargosDet,omitempty"` // atribuições, requisitos, vagas e salário de cada cargo
}

var (
	reTaxaCtx = regexp.MustCompile(`taxa de inscricao|valor da inscricao|valor da taxa|taxas? de inscricoes|valor de inscricao|valores das taxas|valor das inscricoes`)
	reReais   = regexp.MustCompile(`r\$\s*(\d{1,3}(?:\.\d{3})*,\d{2}|\d{1,3}(?:\.\d{3})*)`)
	reReqCtx  = regexp.MustCompile(`escolaridade|requisito|exigid|formacao|habilitacao|diploma|certificado|conclusao|nivel|completo|concluido|graduacao|pre-requisito`)
	reNivSup  = regexp.MustCompile(`nivel superior|ensino superior|curso superior|graduacao (completa|em|de nivel)|curso de graduacao|bacharelado|licenciatura (plena|em)|superior completo`)
	reNivMed  = regexp.MustCompile(`nivel medio|ensino medio|segundo grau|2o grau completo|medio completo`)
	reNivTec  = regexp.MustCompile(`nivel tecnico|curso tecnico|ensino medio tecnico|tecnico de nivel medio|ensino medio (completo )?(e|com) (curso )?tecnico|tecnico em [a-z]+ (completo|concluido)`)
	reNivFun  = regexp.MustCompile(`ensino fundamental|nivel fundamental|fundamental (completo|incompleto)|alfabetizad|primeiro grau|1o grau|series iniciais`)
	reCargoDe = regexp.MustCompile(`(?i)(?:cargos? de|emprego de|empregos de|fun[çc][ãa]o de|fun[çc][õo]es de|para o cargo|cargo/fun[çc][ãa]o|cargo:)\s*:?\s*([^\n,;.()–\-:]{4,70})`)
)

var cargoGenericoSozinho = map[string]bool{"tecnico": true, "tecnica": true, "agente": true, "auxiliar": true, "assistente": true,
	"analista": true, "oficial": true, "inspetor": true, "especialista": true, "operador": true, "trabalhador": true, "mestre": true,
	"supervisor": true, "coordenador": true, "monitor": true, "educador": true, "professor": true, "guarda": true}

// cabeças de nomes de cargo comuns (sem acento, minúsculas)
var cabecasCargo = []string{
	"analista", "tecnico", "tecnica", "assistente", "auxiliar", "agente", "professor", "professora", "medico", "medica",
	"enfermeiro", "enfermeira", "escriturario", "escrevente", "oficial", "procurador", "auditor", "fiscal", "engenheiro",
	"psicologo", "motorista", "guarda", "soldado", "delegado", "investigador", "escrivao", "contador", "advogado",
	"nutricionista", "farmaceutico", "fisioterapeuta", "cirurgiao", "dentista", "odontologo", "veterinario", "biologo",
	"arquiteto", "administrador", "economista", "bibliotecario", "jornalista", "secretario", "secretaria escolar",
	"recepcionista", "vigia", "vigilante", "servente", "merendeira", "merendeiro", "cozinheiro", "cozinheira", "operador",
	"eletricista", "pedreiro", "mecanico", "coveiro", "gari", "monitor", "monitora", "cuidador", "cuidadora", "educador",
	"inspetor", "pedagogo", "supervisor", "coordenador", "tesoureiro", "controlador", "topografo", "desenhista",
	"digitador", "telefonista", "porteiro", "zelador", "jardineiro", "fonoaudiologo", "terapeuta", "bioquimico",
	"programador", "juiz", "defensor", "promotor", "perito", "papiloscopista", "bombeiro", "farmaceutico-bioquimico",
	"especialista", "pesquisador", "tecnologo", "atendente", "copeiro", "copeira", "lavadeira", "costureira", "carpinteiro",
	"encanador", "pintor", "soldador", "borracheiro", "lubrificador", "tratorista", "trabalhador", "artifice", "mestre",
	"orientador", "psicopedagogo", "interprete", "tradutor", "visitador", "educadora", "conselheiro", "ouvidor",
	"controlador interno", "regente", "maestro", "musico", "instrumentista", "analista judiciario", "tecnico judiciario",
}

var conectoresCargo = map[string]bool{"de": true, "da": true, "do": true, "das": true, "dos": true, "em": true, "e": true, "/": true}

// palavras que encerram o nome do cargo
var fimCargo = map[string]bool{"nivel": true, "vagas": true, "vaga": true, "carga": true, "horaria": true, "salario": true,
	"remuneracao": true, "requisitos": true, "requisito": true, "escolaridade": true, "cr": true, "total": true, "codigo": true,
	"jornada": true, "ampla": true, "pcd": true, "deficiencia": true, "negros": true, "lotacao": true, "habilitacao": true,
	"para": true, "que": true, "sera": true, "somente": true, "deverao": true, "havera": true, "houve": true,
	"constara": true, "constar": true, "saber": true, "pertinentes": true, "ensino": true, "se": true, "cujas": true, "cujos": true, "serao": true, "com": true, "no": true, "na": true, "nos": true, "nas": true,
	"ao": true, "aos": true, "pelo": true, "pela": true, "conforme": true, "cujo": true, "sendo": true, "devera": true}

func infoDoEdital(texto string) *InfoEdital {
	t := normEdital(texto)
	inf := &InfoEdital{}
	inf.Taxa, inf.TaxaTrecho = taxaDoEdital(t)
	inf.Niveis, inf.NiveisTrecho = niveisDoEdital(t)
	inf.Cargos = cargosDoEdital(texto)
	inf.CargosDet = detalharCargos(texto, inf.Cargos)
	return inf
}

func valorReais(s string) float64 {
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", ".")
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func reaisFmt(v float64) string {
	inteiro := int64(v)
	cent := int64((v-float64(inteiro))*100 + 0.5)
	s := strconv.FormatInt(inteiro, 10)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("R$ %s,%02d", b.String(), cent)
}

func taxaDoEdital(t string) (string, string) {
	vals := map[float64]bool{}
	trecho := ""
	locs := reTaxaCtx.FindAllStringIndex(t, 40)
	for _, l := range locs {
		jan := t[l[0]:min(len(t), l[1]+260)]
		// a janela termina no próximo item numerado de outro assunto
		achou := false
		for _, mi := range reReais.FindAllStringSubmatchIndex(jan, -1) {
			m := []string{jan[mi[0]:mi[1]], jan[mi[2]:mi[3]]}
			apos := jan[mi[1]:min(len(jan), mi[1]+14)]
			// "R$ 16,27 por hora", "R$ 23,67/h": é salário por hora, não taxa
			if strings.Contains(apos, "hora") || strings.HasPrefix(strings.TrimSpace(apos), "/h") || strings.Contains(apos, "+") {
				continue
			}
			v := valorReais(m[1])
			if v >= 5 && v <= 400 {
				vals[v] = true
				achou = true
			}
		}
		if achou && trecho == "" {
			trecho = strings.TrimSpace(t[l[0]:min(len(t), l[1]+120)])
		}
		if len(vals) >= 6 {
			break
		}
	}
	if len(vals) == 0 {
		return "", ""
	}
	var vs []float64
	for v := range vals {
		vs = append(vs, v)
	}
	sort.Float64s(vs)
	if len(vs) == 1 {
		return reaisFmt(vs[0]), trecho
	}
	return "De " + reaisFmt(vs[0]) + " Até " + reaisFmt(vs[len(vs)-1]), trecho
}

var reMedioTecnico = regexp.MustCompile(`tecnico (de )?nivel medio|medio( completo)? (e|com|\+) (curso )?tecnic|medio tecnic|medio integrado|medio/tecnic`)

var ordemNivel = map[string]int{"Fundamental": 0, "Médio": 1, "Técnico": 2, "Superior": 3}

func niveisDoEdital(t string) ([]string, string) {
	conta := func(re *regexp.Regexp) (int, string) {
		n, tr := 0, ""
		for _, l := range re.FindAllStringIndex(t, 200) {
			jan := t[max(0, l[0]-100):min(len(t), l[1]+100)]
			// "isenção" e "cotas" costumam citar ensino médio sem ser requisito do cargo
			if strings.Contains(jan, "isencao") || strings.Contains(jan, "escola publica") || strings.Contains(jan, "bolsista") {
				continue
			}
			if reReqCtx.MatchString(jan) {
				n++
				if tr == "" {
					tr = strings.TrimSpace(t[max(0, l[0]-60):min(len(t), l[1]+60)])
				}
			}
		}
		return n, tr
	}
	var out []string
	trecho := ""
	add := func(nome string, re *regexp.Regexp, minimo int) {
		if n, tr := conta(re); n >= minimo {
			out = append(out, nome)
			if trecho == "" {
				trecho = tr
			}
		}
	}
	add("Fundamental", reNivFun, 1)
	// "técnico de nível médio" conta para Técnico, não para Médio
	for _, l := range reNivMed.FindAllStringIndex(t, 200) {
		jan := t[max(0, l[0]-100):min(len(t), l[1]+100)]
		perto := t[max(0, l[0]-25):min(len(t), l[1]+25)]
		if reMedioTecnico.MatchString(perto) || strings.Contains(jan, "isencao") || strings.Contains(jan, "escola publica") || !reReqCtx.MatchString(jan) {
			continue
		}
		out = append(out, "Médio")
		break
	}
	add("Técnico", reNivTec, 1)
	add("Superior", reNivSup, 1)
	sort.Slice(out, func(i, j int) bool { return ordemNivel[out[i]] < ordemNivel[out[j]] })
	return out, trecho
}

// cargosDoEdital procura nomes de cargos: "cargo de Analista de ...", e linhas de quadros de vagas que começam por
// nomes como "Professor de Educação Básica", "Agente Comunitário de Saúde".
func cargosDoEdital(texto string) []string {
	conta := map[string]int{}
	nomeDe := map[string]string{}
	add := func(orig string, peso int) {
		n := nomeCargoEdital(orig)
		if n == "" {
			return
		}
		k := semAcento(n)
		conta[k] += peso
		if len(nomeDe[k]) < len(n) {
			nomeDe[k] = n
		}
	}
	// 1) "cargo de X"
	for _, m := range reCargoDe.FindAllStringSubmatch(texto, 400) {
		if cabecaCargo(semAcento(strings.TrimSpace(m[1]))) {
			add(m[1], 3)
		}
	}
	// 2) linhas de quadro de vagas: "Agente Comunitário de Saúde 10 40h R$ 2.824,00 ..."
	for _, ln := range strings.Split(texto, "\n") {
		l := strings.TrimSpace(ln)
		l = strings.TrimLeft(l, "0123456789.-–)( ")
		if len(l) < 5 || !cabecaCargo(semAcento(l)) {
			continue
		}
		nome := nomeCargoEdital(l)
		if nome == "" {
			continue
		}
		resto := strings.TrimSpace(l[min(len(l), len(nome)):])
		// depois do nome vem número de vagas, "R$", "(" ou "CR": é linha de tabela
		if resto != "" && (strings.IndexAny(resto[:1], "0123456789(") == 0 || strings.HasPrefix(strings.ToUpper(resto), "R$") || strings.HasPrefix(strings.ToUpper(resto), "CR")) {
			add(l, 2)
		}
	}
	type kv struct {
		k string
		n int
	}
	var lista []kv
	for k, n := range conta {
		if n >= 2 {
			lista = append(lista, kv{k, n})
		}
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].n != lista[j].n {
			return lista[i].n > lista[j].n
		}
		return lista[i].k < lista[j].k
	})
	var out []string
	for _, x := range lista {
		// "Professor" some quando existe "Professor de Matemática"
		redundante := false
		for _, y := range lista {
			if y.k != x.k && strings.HasPrefix(y.k, x.k+" ") && conta[y.k] >= 2 {
				redundante = true
				break
			}
		}
		if !redundante {
			out = append(out, nomeDe[x.k])
		}
		if len(out) >= 30 {
			break
		}
	}
	sort.Strings(out)
	return out
}

func cabecaCargo(s string) bool {
	s = strings.TrimSpace(s)
	for _, c := range cabecasCargo {
		if strings.HasPrefix(s, c+" ") || s == c || strings.HasPrefix(s, c+"(") || strings.HasPrefix(s, c+"/") {
			return true
		}
	}
	return false
}

// nomeCargoEdital corta o nome do cargo no primeiro sinal de "fim" (números, nível, vagas...) e põe em formato de título.
func nomeCargoEdital(s string) string {
	ws := strings.Fields(strings.NewReplacer("–", " – ", "|", " | ", ":", " : ", ";", " ; ").Replace(s))
	var out []string
	maiusculas := strings.ToUpper(s) == s
	for i, w := range ws {
		k := semAcento(strings.Trim(w, ".,;:()*"))
		if k == "" || strings.ContainsAny(w, "0123456789$|–—:;") || w == "-" {
			break
		}
		if fimCargo[k] && i > 0 {
			break
		}
		if i > 1 && (k == "prefeitura" || k == "camara" || k == "municipio") {
			break
		}
		// depois da 1ª palavra, o nome do cargo só tem palavras com maiúscula e conectores
		// ("Motorista somente poderão realizar..." para em "somente")
		if i > 0 && !maiusculas && !conectoresCargo[k] && k != "a" {
			r := []rune(strings.Trim(w, ".,;:()*"))
			if len(r) > 0 && !unicode.IsUpper(r[0]) {
				break
			}
		}
		if len(out) >= 7 {
			break
		}
		out = append(out, strings.Trim(w, ".,;:()*"))
	}
	for len(out) > 0 && (conectoresCargo[semAcento(out[len(out)-1])] || semAcento(out[len(out)-1]) == "a") {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return ""
	}
	if len(out) == 1 && cargoGenericoSozinho[semAcento(out[0])] {
		return ""
	}
	n := tituloBonito(strings.Join(out, " "))
	if partes := strings.Split(n, " / "); len(partes) == 2 && semAcento(partes[0]) == semAcento(partes[1]) {
		n = partes[0]
	}
	if r := []rune(n); len(r) > 0 && unicode.IsLower(r[0]) {
		r[0] = unicode.ToUpper(r[0])
		n = string(r)
	}
	if len([]rune(n)) < 4 || len([]rune(n)) > 70 {
		return ""
	}
	return n
}
