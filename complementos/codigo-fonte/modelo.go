package main

import (
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Fonte é um site de onde uma informação foi tirada.
type Fonte struct {
	Nome string `json:"nome"`
	URL  string `json:"url"`
}

// Concurso é o formato padrão de todos os concursos exibidos no app.
type Concurso struct {
	ID               string            `json:"id"`
	Titulo           string            `json:"titulo"`
	Orgao            string            `json:"orgao"`
	Banca            string            `json:"banca"`
	SiteBanca        string            `json:"siteBanca"`
	UF               string            `json:"uf"`
	Estados          []string          `json:"estados"`
	Cidades          []string          `json:"cidades"`
	InscInicio       string            `json:"inscInicio"` // AAAA-MM-DD
	InscFim          string            `json:"inscFim"`
	Prova            string            `json:"prova"`
	ProvaTexto       string            `json:"provaTexto"`
	Vagas            string            `json:"vagas"`
	Salario          string            `json:"salario"`
	SalarioMax       float64           `json:"salarioMax"`
	Taxa             string            `json:"taxa"`
	Niveis           []string          `json:"niveis"`
	NivelInferido    bool              `json:"nivelInferido"`
	Cargos           []string          `json:"cargos"`
	Areas            []string          `json:"areas"`
	Modalidade       string            `json:"modalidade"`
	LinkInscricao    string            `json:"linkInscricao"`
	LinkEdital       string            `json:"linkEdital"`
	Descricao        string            `json:"descricao"`
	Fontes           []Fonte           `json:"fontes"`
	Atualizado       string            `json:"atualizado"`
	Verif            Verificacao       `json:"verificacao"`
	Etapas           []Etapa           `json:"etapas,omitempty"`
	ModalidadeFonte  string            `json:"modalidadeFonte,omitempty"` // edital | edital-ia | "" (estimado)
	ModalidadeTrecho string            `json:"modalidadeTrecho,omitempty"`
	EditalPDF        string            `json:"editalPDF,omitempty"`
	Abrangencia      string            `json:"abrangencia"`
	DoEdital         map[string]string `json:"doEdital,omitempty"`      // campo -> trecho do edital de onde saiu
	CidadesVaga      []CidadeUF        `json:"cidadesVaga,omitempty"`   // lidas no edital
	CidadesProva     []CidadeUF        `json:"cidadesProva,omitempty"`  // lidas no edital
	IA               map[string]string `json:"ia,omitempty"`            // campo -> fonte usada pela IA
	SobreOrgao       string            `json:"sobreOrgao,omitempty"`    // o que é o órgão (descrição geral)
	CargosTipicos    string            `json:"cargosTipicos,omitempty"` // áreas/cargos que esse tipo de órgão costuma abrir
	CargosInfo       []CargoInfo       `json:"cargosInfo,omitempty"`    // cada cargo: o que faz, requisitos, vagas, salário
	CargosDet        []CargoInfo       `json:"cargosFonte,omitempty"`   // cargos com especialidade lidos nas páginas das fontes
	Fase             string            `json:"fase,omitempty"`          // concurso confirmado sem edital: Autorizado, Banca definida, Confirmado...
	FaseTexto        string            `json:"faseTexto,omitempty"`     // notícia que mostra a fase
	FaseLink         string            `json:"faseLink,omitempty"`
	CargosAnteriores []CargoInfo       `json:"cargosAnteriores,omitempty"` // cargos do último concurso do órgão (das notícias)
	UltimoConcurso   string            `json:"ultimoConcurso,omitempty"`   // como foi o último concurso (ano, vagas, banca)
	ProvaAnterior    []string          `json:"provaAnterior,omitempty"`    // matérias e nº de questões da última prova
	PrevisaoBase     string            `json:"previsaoBase,omitempty"`     // de onde veio a lista de cargos sem edital: noticia | anterior | tipico

	fonte        string // id da fonte de origem (uso interno)
	idNoticia    int
	slugCentral  string
	noticia      *NoticiaLida // matéria da confirmação (só para concursos sem edital)
	naoEConcurso bool         // edital (ou IA) mostrou que é seleção de alunos
	textoBusca   string
}

var hoje = func() time.Time {
	t := time.Now()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// ---------- texto ----------

var (
	reScript  = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle   = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reSvg     = regexp.MustCompile(`(?is)<svg[^>]*>.*?</svg>`)
	reComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reTag     = regexp.MustCompile(`(?s)<[^>]+>`)
	reEspacos = regexp.MustCompile(`[ \t\r\f\v\x{00a0}]+`)
	reLinhas  = regexp.MustCompile(`\n\s*\n+`)
)

// paraTexto converte HTML em texto, uma "caixa" por linha.
func paraTexto(h string) string {
	h = reScript.ReplaceAllString(h, "")
	h = reStyle.ReplaceAllString(h, "")
	h = reSvg.ReplaceAllString(h, "")
	h = reComment.ReplaceAllString(h, "")
	h = reTag.ReplaceAllString(h, "\n")
	h = html.UnescapeString(html.UnescapeString(h))
	// travessões do Windows-1252 que chegam como caracteres de controle (\x96, \x97)
	h = strings.NewReplacer("\u0096", "–", "\u0097", "—", "\u0093", "“", "\u0094", "”", "\u0092", "'").Replace(h)
	h = reEspacos.ReplaceAllString(h, " ")
	linhas := strings.Split(h, "\n")
	out := make([]string, 0, len(linhas))
	for _, l := range linhas {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// limpar remove tags e espaços extras de um trecho curto.
func limpar(h string) string {
	h = reTag.ReplaceAllString(h, " ")
	h = html.UnescapeString(html.UnescapeString(h))
	h = reEspacos.ReplaceAllString(h, " ")
	h = strings.ReplaceAll(h, "\n", " ")
	h = reEspacos.ReplaceAllString(h, " ")
	return strings.TrimSpace(h)
}

// semAcento devolve o texto em minúsculas e sem acentos.
var trocaAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n", "º", "o", "ª", "a",
)

func semAcento(s string) string {
	return trocaAcento.Replace(strings.ToLower(s))
}

func tituloBonito(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	// só converte se estiver todo em maiúsculas
	if strings.ToUpper(s) != s {
		return s
	}
	minus := map[string]bool{"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true, "em": true, "a": true, "o": true}
	sig := map[string]bool{"SAAE": true, "SAMAE": true, "DAE": true, "CEU": true, "IPREM": true, "UF": true}
	partes := strings.Fields(s)
	for i, p := range partes {
		if sig[p] || (len(p) == 2 && ufValida(p)) || (len(p) <= 5 && !strings.ContainsAny(p, "AEIOUÁÉÍÓÚÂÊÔÃÕ")) {
			continue
		}
		l := strings.ToLower(p)
		if i > 0 && minus[l] {
			partes[i] = l
			continue
		}
		rs := []rune(l)
		rs[0] = unicode.ToUpper(rs[0])
		partes[i] = string(rs)
	}
	t := strings.Join(partes, " ")
	// "Trindade-pe" -> "Trindade-PE"; "(câmara" -> "(Câmara"
	t = reUFHifen.ReplaceAllStringFunc(t, func(m string) string {
		if ufValida(m[1:]) {
			return strings.ToUpper(m)
		}
		return m
	})
	t = reAposParen.ReplaceAllStringFunc(t, strings.ToUpper)
	return t
}

var (
	reUFHifen   = regexp.MustCompile(`-[a-z]{2}\b`)
	reAposParen = regexp.MustCompile(`\([a-zà-ú]`)
)

// tituloRuim: o título parece uma frase solta, uma etiqueta de página ou está vazio.
func tituloRuim(t string) bool {
	t = strings.TrimSpace(t)
	r := []rune(t)
	if len(r) < 5 {
		return true
	}
	if unicode.IsLower(r[0]) || strings.ContainsRune("()[]{}.,;:!?\"'–-", r[0]) {
		return true
	}
	n := semAcento(t)
	if reLixoSeg.MatchString(n) || reFrase.MatchString(n) {
		return true
	}
	for _, p := range []string{"quantidade de vagas", "imediatas )", "suspensos e cancelados", "data da prova", "fim do menu"} {
		if strings.Contains(n, p) {
			return true
		}
	}
	return false
}

// ---------- estados ----------

var nomesUF = map[string]string{
	"AC": "Acre", "AL": "Alagoas", "AP": "Amapá", "AM": "Amazonas", "BA": "Bahia", "CE": "Ceará",
	"DF": "Distrito Federal", "ES": "Espírito Santo", "GO": "Goiás", "MA": "Maranhão", "MT": "Mato Grosso",
	"MS": "Mato Grosso do Sul", "MG": "Minas Gerais", "PA": "Pará", "PB": "Paraíba", "PR": "Paraná",
	"PE": "Pernambuco", "PI": "Piauí", "RJ": "Rio de Janeiro", "RN": "Rio Grande do Norte",
	"RS": "Rio Grande do Sul", "RO": "Rondônia", "RR": "Roraima", "SC": "Santa Catarina",
	"SP": "São Paulo", "SE": "Sergipe", "TO": "Tocantins",
}

func ufValida(s string) bool { _, ok := nomesUF[strings.ToUpper(s)]; return ok }

func ufPorNome(nome string) string {
	n := semAcento(strings.TrimSpace(nome))
	for uf, nm := range nomesUF {
		if semAcento(nm) == n {
			return uf
		}
	}
	return ""
}

// municipios: UF -> lista; indice: nome sem acento -> UFs
var municipios map[string][]string
var indiceMunicipio map[string][]string
var nomeMunicipio map[string]string // chave sem acento -> nome oficial

func prepararMunicipios(m map[string][]string) {
	municipios = m
	indiceMunicipio = map[string][]string{}
	nomeMunicipio = map[string]string{}
	for uf, lista := range m {
		for _, c := range lista {
			k := semAcento(c)
			indiceMunicipio[k] = append(indiceMunicipio[k], uf)
			nomeMunicipio[k] = c
		}
	}
}

// ---------- datas ----------

var meses = map[string]int{
	"janeiro": 1, "fevereiro": 2, "marco": 3, "abril": 4, "maio": 5, "junho": 6, "julho": 7,
	"agosto": 8, "setembro": 9, "outubro": 10, "novembro": 11, "dezembro": 12,
	"jan": 1, "fev": 2, "mar": 3, "abr": 4, "mai": 5, "jun": 6, "jul": 7, "ago": 8, "set": 9, "out": 10, "nov": 11, "dez": 12,
}

type dataParcial struct {
	d, m, a int // a=0 quando o ano não foi informado
}

var (
	reDataNum    = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})(?:/(\d{2,4}))?\b`)
	reDataExtens = regexp.MustCompile(`\b(\d{1,2})º?\s+de\s+(janeiro|fevereiro|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)(?:\s+de\s+(\d{4}))?`)
	reISO        = regexp.MustCompile(`\b(20\d{2})-(\d{2})-(\d{2})\b`)
)

// extrairDatas encontra todas as datas de um texto, na ordem em que aparecem.
func extrairDatas(s string) []dataParcial {
	t := semAcento(s)
	type pos struct {
		i int
		d dataParcial
	}
	var ps []pos
	for _, m := range reISO.FindAllStringSubmatchIndex(t, -1) {
		a, _ := strconv.Atoi(t[m[2]:m[3]])
		mm, _ := strconv.Atoi(t[m[4]:m[5]])
		d, _ := strconv.Atoi(t[m[6]:m[7]])
		ps = append(ps, pos{m[0], dataParcial{d, mm, a}})
	}
	for _, m := range reDataNum.FindAllStringSubmatchIndex(t, -1) {
		d, _ := strconv.Atoi(t[m[2]:m[3]])
		mm, _ := strconv.Atoi(t[m[4]:m[5]])
		a := 0
		if m[6] >= 0 {
			a, _ = strconv.Atoi(t[m[6]:m[7]])
			if a < 100 {
				a += 2000
			}
		}
		if d < 1 || d > 31 || mm < 1 || mm > 12 {
			continue
		}
		ps = append(ps, pos{m[0], dataParcial{d, mm, a}})
	}
	for _, m := range reDataExtens.FindAllStringSubmatchIndex(t, -1) {
		d, _ := strconv.Atoi(t[m[2]:m[3]])
		mm := meses[t[m[4]:m[5]]]
		a := 0
		if m[6] >= 0 {
			a, _ = strconv.Atoi(t[m[6]:m[7]])
		}
		ps = append(ps, pos{m[0], dataParcial{d, mm, a}})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].i < ps[j].i })
	out := make([]dataParcial, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.d)
	}
	return out
}

func (p dataParcial) com(ano int) time.Time {
	return time.Date(ano, time.Month(p.m), p.d, 0, 0, 0, 0, time.Local)
}

func fmtData(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

// periodoInscricao interpreta textos como "De 20 de outubro a 25 de outubro de 2026",
// "15/10 a 16/12", "até 30/10" e devolve início e fim (AAAA-MM-DD).
func periodoInscricao(s string) (string, string) {
	ds := extrairDatas(s)
	if len(ds) == 0 {
		return "", ""
	}
	h := hoje()
	if len(ds) == 1 {
		fim := resolverAno(ds[0], h, true)
		low := semAcento(s)
		if strings.Contains(low, "a partir") || strings.HasPrefix(strings.TrimSpace(low), "de ") && !strings.Contains(low, " a ") {
			return fmtData(fim), ""
		}
		return "", fmtData(fim)
	}
	ini, fimP := ds[0], ds[len(ds)-1]
	var fim time.Time
	if fimP.a != 0 {
		fim = fimP.com(fimP.a)
	} else if ini.a != 0 {
		fim = fimP.com(ini.a)
		if fim.Before(ini.com(ini.a)) {
			fim = fimP.com(ini.a + 1)
		}
	} else {
		fim = resolverAno(fimP, h, true)
	}
	var iniT time.Time
	if ini.a != 0 {
		iniT = ini.com(ini.a)
	} else {
		iniT = ini.com(fim.Year())
		if iniT.After(fim) {
			iniT = ini.com(fim.Year() - 1)
		}
	}
	return fmtData(iniT), fmtData(fim)
}

// resolverAno escolhe o ano mais provável para uma data sem ano.
func resolverAno(p dataParcial, ref time.Time, futuro bool) time.Time {
	if p.a != 0 {
		return p.com(p.a)
	}
	t := p.com(ref.Year())
	if futuro && t.Before(ref.AddDate(0, -4, 0)) {
		t = p.com(ref.Year() + 1)
	}
	return t
}

// dataProva interpreta a data da prova; ref é o fim das inscrições (se houver).
func dataProva(s string, ref string) string {
	ds := extrairDatas(s)
	if len(ds) == 0 {
		return ""
	}
	p := ds[0]
	if p.a != 0 {
		return fmtData(p.com(p.a))
	}
	base := hoje()
	if ref != "" {
		if r, err := time.ParseInLocation("2006-01-02", ref, time.Local); err == nil {
			base = r
		}
	}
	t := p.com(base.Year())
	if t.Before(base) {
		t = p.com(base.Year() + 1)
	}
	return fmtData(t)
}

// ---------- valores ----------

var reValor = regexp.MustCompile(`(\d{1,3}(?:\.\d{3})+|\d+)(?:,(\d{2}))?`)

func maiorValor(s string) float64 {
	var maior float64
	for _, m := range reValor.FindAllStringSubmatch(s, -1) {
		inteiro := strings.ReplaceAll(m[1], ".", "")
		v, err := strconv.ParseFloat(inteiro, 64)
		if err != nil {
			continue
		}
		if m[2] != "" {
			c, _ := strconv.ParseFloat(m[2], 64)
			v += c / 100
		}
		if v > maior && v < 200000 {
			maior = v
		}
	}
	// "R$ 31 mil"
	if strings.Contains(semAcento(s), " mil") && maior < 1000 {
		maior *= 1000
	}
	return maior
}

func vazio(s string) bool {
	l := semAcento(strings.TrimSpace(s))
	return l == "" || l == "em definicao" || l == "a definir" || l == "-" || l == "nao informado" || l == "–" || l == "r$ 0,00" || l == "de r$ 0,00"
}

func juntarUnicos(a []string, b ...string) []string {
	visto := map[string]bool{}
	var out []string
	for _, x := range append(append([]string{}, a...), b...) {
		x = strings.TrimSpace(x)
		k := semAcento(x)
		if x == "" || visto[k] {
			continue
		}
		visto[k] = true
		out = append(out, x)
	}
	return out
}
