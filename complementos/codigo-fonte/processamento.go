package main

import (
	"crypto/sha1"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Banca struct {
	Nome string `json:"nome"`
	Site string `json:"site"`
	Obs  string `json:"obs"`
}

// ---------- exclusões ----------

var termosExcluidos = []string{
	"vestibular", "fuvest", "comvest", "enem", "residencia medica", "residencia multiprofissional",
	"residencia em saude", "residencia em area profissional", "programa de residencia", "residencias medicas",
	"exame de suficiencia", "exame de ordem", "processo seletivo discente", "ingresso discente",
	"selecao de alunos", "transferencia externa", "mestrado", "doutorado", "pos-graduacao", "especializacao lato",
	"admissao ao", "avaliacao seriada", "cursos subsequentes", "cursos integrados", "colegio tecnico 20", "educacao profissional tecnica",
	"processo seletivo de ingresso", "aprova parana", "proficiencia em linguas", "qualificacao social", "processo de certificacao",
	"processo de habilitacao", "residencia juridica", "certificacao de diretor", "vendas online", "letramento digital",
	"prova amb", "titulo de especialista", "exame de qualificacao", "exame de proficiencia", "certificacao profissional",
	"jovem aprendiz", "graduacao - 1", "vagas de graduacao", "processo seletivo discente", "exame nacional", "enam", "enac",
	"proeja", "educacao de jovens e adultos", "selecao de estudantes", "ingresso de estudantes", "cursos tecnicos integrados", "sorteio de vagas",
	"exame cfc", "exame do cfc", "exame da oab", "exame oab", "exame de ordem unificado",
}

var reExcluidoSigla = regexp.MustCompile(`\bppg[a-z]{1,8}\b|\b(cfc|oab) \d{4}[./]\d\b`)

func excluido(c *Concurso) bool {
	t := semAcento(c.Titulo + " " + c.Orgao + " " + strings.Join(c.Cargos, " "))
	for _, x := range termosExcluidos {
		if strings.Contains(t, x) {
			return true
		}
	}
	if reExcluidoSigla.MatchString(t) {
		return true
	}
	d := semAcento(c.Descricao)
	return strings.Contains(d, "residencia medica") || strings.Contains(d, "vestibular")
}

// ---------- inferências ----------

type regra struct {
	nome   string
	termos []string
}

var regrasNivel = []regra{
	{"Superior", []string{"nivel superior", "ensino superior", "graduacao", "graduado", "bacharel", "licenciatura", "professor", "medico", "enfermeiro", "analista", "advogado", "procurador", "engenheiro", "contador", "psicolog", "nutricionista", "fisioterapeuta", "odontolog", "dentista", "farmaceutic", "assistente social", "auditor", "defensor", "juiz", "promotor", "delegado", "arquiteto", "veterinari", "fonoaudiolog", "biomedic", "pesquisador", "especialista", "docente", "controlador interno", "perito", "procurador", "terapeuta ocupacional", "bibliotecari", "jornalista", "economista", "estatistic", "pedagogo", "orientador educacional", "supervisor escolar"}},
	{"Técnico", []string{"nivel tecnico", "ensino tecnico", "curso tecnico", "tecnico em ", "tecnico de enfermagem", "tecnico de laboratorio", "tecnico ambiental", "tecnico agricola"}},
	{"Médio", []string{"nivel medio", "ensino medio", "agente comunitario", "agente de combate", "agente de endemias", "assistente administrativo", "auxiliar administrativo", "agente administrativo", "oficial administrativo", "escriturario", "soldado", "guarda municipal", "recepcionista", "monitor", "cuidador", "fiscal de", "agente de transito", "atendente", "secretario escolar", "inspetor de alunos", "tecnico", "agente penitenciario", "agente de seguranca", "telefonista", "digitador"}},
	{"Fundamental", []string{"ensino fundamental", "nivel fundamental", "alfabetizado", "servicos gerais", "gari", "motorista", "pedreiro", "operador de maquinas", "vigia", "merendeira", "coveiro", "zelador", "jardineiro", "auxiliar de servicos", "servente", "trabalhador bracal", "borracheiro", "lavador", "carpinteiro", "pintor", "encanador", "auxiliar de limpeza", "cozinheir", "mecanico", "eletricista", "agente de apoio operacional", "operario"}},
}

func nivelPorTexto(s string) string {
	t := semAcento(s)
	switch {
	case strings.Contains(t, "superior"):
		return "Superior"
	case strings.Contains(t, "tecnic"):
		return "Técnico"
	case strings.Contains(t, "medio"):
		return "Médio"
	case strings.Contains(t, "fundamental") || strings.Contains(t, "alfabetiz"):
		return "Fundamental"
	}
	return ""
}

var regrasArea = []regra{
	{"Saúde", []string{"saude", "medico", "enfermeir", "enfermagem", "hospital", "agente comunitario de saude", "fisioterap", "odontolog", "dentista", "farmac", "psicolog", "nutricion", "endemias", "ebserh", "fahece", "fonoaudiolog", "biomedic", "upa ", "samu", "radiolog", "laboratori"}},
	{"Educação", []string{"educacao", "professor", "escola", "ensino", "pedagog", "monitor", "cuidador", "docente", "instituto federal", "if-", "universidade", "educador", "secretario escolar", "inspetor de alunos", "creche", "merendeira"}},
	{"Segurança Pública", []string{"policia", "pc ", "pm ", "bombeiro", "guarda municipal", "guarda civil", "guarda de ", "penitenciari", "policial", "delegado", "perito", "prf", "penal", "agente de transito", "seguranca publica", "agente de seguranca"}},
	{"Jurídica e Tribunais", []string{"tribunal de justica", "tribunal regional", "tribunal superior", "tj ", "trf", "trt", "tre ", "ministerio publico", "mp ", "defensoria", "procuradoria", "advogado", "juiz", "promotor", "procurador", "oficial de justica", "dpe", "pge", "agu"}},
	{"Fiscal e Controle", []string{"fiscal", "receita", "auditor", "tribunal de contas", "tce", "tcm", "tcu", "controlador", "controle interno", "sefaz", "tribut", "contador", "contabil", "cgu"}},
	{"Bancária", []string{"banco", "bancari", "caixa economica", "banestes", "banpara", "banrisul", "bnb", "brb", "basa", "bndes", "escriturario"}},
	{"Tecnologia (TI)", []string{"tecnologia da informacao", " ti ", "sistemas", "programador", "informatica", "desenvolvedor", "suporte tecnico", "redes", "ciencia de dados", "dados"}},
	{"Engenharia e Obras", []string{"engenheir", "engenharia", "arquitet", "obras", "topograf", "agrimensor", "desenhista"}},
	{"Legislativa", []string{"camara", "assembleia", "senado", "legislativ", "vereador"}},
	{"Militar", []string{"marinha", "exercito", "aeronautica", "militar", "fab ", "fuzileiro", "sargento", "cadete", "eear", "espcex"}},
	{"Assistência Social", []string{"assistente social", "cras", "creas", "assistencia social", "educador social", "conselho tutelar", "conselheiro tutelar", "orientador social"}},
	{"Meio Ambiente e Agro", []string{"ambiental", "meio ambiente", "agronom", "agricola", "veterinari", "florestal", "zootecn", "agropecuari", "biolog"}},
	{"Operacional", []string{"servicos gerais", "motorista", "operador de maquinas", "gari", "pedreiro", "vigia", "zelador", "eletricista", "mecanico", "jardineiro", "coveiro", "servente", "braçal", "bracal", "borracheiro", "carpinteiro", "encanador", "apoio operacional", "operario", "limpeza"}},
	{"Administrativa", []string{"administrativ", "secretari", "recepcionista", "gestao", "almoxarif", "telefonista", "digitador", "atendente", "auxiliar de escritorio", "agente publico"}},
	{"Conselhos Profissionais", []string{"conselho regional", "conselho federal", "crea", "cref", "crm", "coren", "crc", "crf", "cro", "oab"}},
	{"Saneamento e Água", []string{"saae", "samae", "sabesp", "saneamento", "agua e esgoto", "dae ", "casan", "compesa", "copasa", "embasa"}},
	{"Estágio", []string{"estagio", "estagiario"}},
}

func contemAlgum(t string, termos []string) bool {
	for _, x := range termos {
		if strings.Contains(t, x) {
			return true
		}
	}
	return false
}

func inferir(c *Concurso) {
	base := " " + semAcento(c.Titulo+" "+c.Orgao+" "+strings.Join(c.Cargos, " ")+" "+c.Descricao) + " "
	if len(c.Niveis) == 0 {
		for _, r := range regrasNivel {
			if contemAlgum(base, r.termos) {
				c.Niveis = append(c.Niveis, r.nome)
			}
		}
		if len(c.Niveis) > 0 {
			c.NivelInferido = true
		}
	}
	// "Técnico" isolado também conta como médio para o filtro
	for _, r := range regrasArea {
		if contemAlgum(base, r.termos) {
			c.Areas = juntarUnicos(c.Areas, r.nome)
		}
	}
	if len(c.Areas) == 0 {
		c.Areas = []string{"Outras áreas"}
	}
	// modalidade
	switch {
	case contemAlgum(base, []string{"prova online", "prova on-line", "provas online", "provas on-line", "remota", "a distancia", "plataforma digital", "prova virtual"}):
		c.Modalidade = "Online"
	case contemAlgum(base, []string{"analise de curriculo", "analise curricular", "somente titulos", "apenas titulos", "exclusivamente de titulos", "analise de titulos", "avaliacao de titulos", "prova de titulos"}) &&
		!contemAlgum(base, []string{"prova objetiva", "provas objetivas", "prova escrita", "objetiva"}):
		c.Modalidade = "Sem prova (títulos/currículo)"
	default:
		c.Modalidade = "Presencial"
	}
	c.SalarioMax = maiorValor(c.Salario)
}

// ---------- local ----------

func resolverLocal(c *Concurso, ufsBanca map[string]map[string]int) {
	if c.UF == "" && len(c.Estados) == 1 {
		c.UF = c.Estados[0]
	}
	if c.UF != "" && len(c.Estados) == 0 {
		c.Estados = []string{c.UF}
	}
	// cidade a partir do órgão ("Prefeitura de X", "Câmara de X")
	if len(c.Cidades) == 0 {
		if m := reCidadeTit.FindStringSubmatch(c.Orgao); m != nil {
			cand := strings.TrimSpace(m[1])
			k := semAcento(cand)
			if ufs, ok := indiceMunicipio[k]; ok {
				uf := ""
				if c.UF != "" {
					for _, u := range ufs {
						if u == c.UF {
							uf = u
						}
					}
				} else if len(ufs) == 1 {
					uf = ufs[0]
				} else if cont, ok := ufsBanca[c.Banca]; ok {
					melhor := 0
					for _, u := range ufs {
						if cont[u] > melhor {
							melhor, uf = cont[u], u
						}
					}
				}
				if uf != "" {
					c.Cidades = []string{nomeMunicipio[k]}
					if c.UF == "" {
						c.UF = uf
						c.Estados = []string{uf}
					}
				}
			}
		}
	}
	if c.UF == "" && len(c.Cidades) == 1 {
		if ufs := indiceMunicipio[semAcento(c.Cidades[0])]; len(ufs) == 1 {
			c.UF = ufs[0]
			c.Estados = []string{ufs[0]}
		}
	}
	// nomes de cidades oficiais (com acento)
	for i, cd := range c.Cidades {
		if n, ok := nomeMunicipio[semAcento(cd)]; ok {
			c.Cidades[i] = n
		}
	}
	// sem estado: procura a sigla/nome do estado e a cidade no título ("Câmara de Descanso", "Guarda de Salvador", "(PB)")
	if c.UF == "" || c.UF == "BR" {
		if u := ufNoTexto(c.Titulo + " " + c.Orgao); u != "" && u != "BR" {
			c.UF = u
			c.Estados = []string{u}
		}
	}
	ot := " " + semAcento(c.Orgao+" "+c.Titulo) + " "
	if len(c.Cidades) == 0 && len(c.Estados) <= 1 && !reOrgaoEstadual.MatchString(ot) && !reFederal.MatchString(ot) && !strings.Contains(ot, "estado d") && !strings.Contains(ot, "consorcio") {
		uf := c.UF
		if uf == "BR" {
			uf = ""
		}
		if cd, ok := cidadeNoTitulo(c.Titulo+" – "+c.Orgao, uf); ok {
			c.Cidades = []string{cd.Nome}
			if c.UF == "" || c.UF == "BR" {
				c.UF = cd.UF
				c.Estados = []string{cd.UF}
			}
		}
	}
	if c.UF == "" && len(c.Estados) == 0 {
		c.UF = "BR"
	}
}

// ---------- bancas ----------

type Diretorio struct {
	bancas []Banca
	chaves []string
}

func novoDiretorio(b []Banca) *Diretorio {
	d := &Diretorio{bancas: b}
	for _, x := range b {
		d.chaves = append(d.chaves, chaveBanca(x.Nome))
	}
	return d
}

var reParenteses = regexp.MustCompile(`\([^)]*\)`)

func chaveBanca(s string) string {
	s = semAcento(reParenteses.ReplaceAllString(s, ""))
	s = strings.NewReplacer("instituto", "", "fundacao", "", "/", " ", "-", " ", ".", "", "&", " ", "consultoria", "", "concursos", "", "assessoria", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// procurar devolve a banca do diretório que corresponde ao nome.
func (d *Diretorio) procurar(nome string) *Banca {
	k := chaveBanca(nome)
	if k == "" {
		return nil
	}
	for i, ck := range d.chaves {
		if ck == k {
			return &d.bancas[i]
		}
	}
	// "Cebraspe" x "CESPE / CEBRASPE"
	for i, ck := range d.chaves {
		if len(k) >= 4 && len(ck) >= 4 {
			for _, p := range strings.Fields(ck) {
				if p == k {
					return &d.bancas[i]
				}
			}
		}
	}
	return nil
}

// bancaNoTexto acha o nome de uma banca conhecida citada num texto.
func (d *Diretorio) bancaNoTexto(txt string) string {
	t := " " + semAcento(txt) + " "
	melhor := ""
	for _, b := range d.bancas {
		n := semAcento(reParenteses.ReplaceAllString(b.Nome, ""))
		n = strings.TrimSpace(n)
		if len(n) < 4 || strings.HasPrefix(n, "prefeitura") || strings.HasPrefix(n, "camara") || strings.HasPrefix(n, "diretoria") {
			continue
		}
		if strings.Contains(t, " "+n+" ") || strings.Contains(t, " "+n+".") || strings.Contains(t, " "+n+",") || strings.Contains(t, "("+n+")") {
			if len(n) > len(melhor) {
				melhor = b.Nome
			}
		}
	}
	return melhor
}

// ---------- junção de fontes ----------

var stopwords = map[string]bool{
	"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true, "concurso": true, "concursos": true,
	"publico": true, "processo": true, "seletivo": true, "simplificado": true, "edital": true, "n": true, "no": true,
	"municipal": true, "estado": true, "sp": false, "a": true, "o": true, "em": true, "para": true, "selecao": true,
	"pss": true, "abre": true, "vagas": true, "cargos": true, "nivel": true,
}

var reNaoLetra = regexp.MustCompile(`[^a-z0-9 ]+`)
var reAno = regexp.MustCompile(`\b20\d{2}\b`)
var reNumEdital = regexp.MustCompile(`\b\d+(/\d+)?\b`)

func tokensNome(c *Concurso) map[string]bool {
	nome := c.Orgao
	if nome == "" {
		nome = c.Titulo
	}
	t := semAcento(nome)
	t = strings.NewReplacer("prefeitura municipal", "prefeitura", "camara municipal", "camara", "cm ", "camara ", "pm ", "pm ", "municipio de ", "prefeitura ", "municipio do ", "prefeitura ", "municipio da ", "prefeitura ").Replace(t)
	t = reAno.ReplaceAllString(t, " ")
	t = reNaoLetra.ReplaceAllString(t, " ")
	t = reNumEdital.ReplaceAllString(t, " ")
	out := map[string]bool{}
	for _, w := range strings.Fields(t) {
		if exp, ok := siglasCidade[w]; ok {
			for _, x := range strings.Fields(exp) {
				if !stopwords[x] {
					out[x] = true
				}
			}
			continue
		}
		if stopwords[w] || (len(w) == 2 && ufValida(w)) {
			continue
		}
		out[w] = true
	}
	return out
}

var palavrasToleradas = map[string]bool{"vereadores": true, "servidor": true, "servidores": true, "professores": true,
	"professor": true, "temporarios": true, "temporario": true, "saude": true, "educacao": true, "efetivos": true}

var reNumEditalTit = regexp.MustCompile(`\b0*(\d{1,4})\s*/\s*(20\d{2})\b`)

// numerosEditalDiferentes: "Processo Seletivo 004/2026" x "005/2026" são editais diferentes do mesmo órgão.
func numerosEditalDiferentes(a, b *Concurso) bool {
	ma := reNumEditalTit.FindStringSubmatch(a.Titulo)
	mb := reNumEditalTit.FindStringSubmatch(b.Titulo)
	return ma != nil && mb != nil && (ma[1] != mb[1] || ma[2] != mb[2])
}

// siglas comuns de cidades usadas nos títulos ("IPSM SJC", "PBH")
var siglasCidade = map[string]string{
	"sjc": "sao jose dos campos", "sjrp": "sao jose do rio preto", "sbc": "sao bernardo do campo", "bh": "belo horizonte",
	"pbh": "prefeitura belo horizonte", "poa": "porto alegre", "rp": "ribeirao preto", "sjp": "sao jose dos pinhais",
	"pmsp": "prefeitura sao paulo", "pmbh": "prefeitura belo horizonte", "pmpa": "prefeitura porto alegre",
	"pcr": "prefeitura recife", "pmf": "prefeitura florianopolis", "fln": "florianopolis", "sjdr": "sao joao del rei",
	"sjbv": "sao joao da boa vista", "sbo": "santa barbara d oeste", "jf": "juiz de fora", "cg": "campina grande",
}

// mesmoConcursoPorDatas: nomes escritos de jeitos diferentes ("IPSM SJC" x "IPSM São José dos Campos"),
// mas mesma sigla/palavra forte, mesmo fim de inscrição, mesma data de prova e mesma banca.
func mesmoConcursoPorDatas(a, b *Concurso, ta, tb map[string]bool) bool {
	if a.InscFim == "" || a.InscFim != b.InscFim || a.Prova == "" || a.Prova != b.Prova || numerosEditalDiferentes(a, b) {
		return false
	}
	if a.UF != "" && b.UF != "" && a.UF != "BR" && b.UF != "BR" && a.UF != b.UF {
		return false
	}
	if !vazio(a.Banca) && !vazio(b.Banca) && chaveBanca(a.Banca) != chaveBanca(b.Banca) {
		ka, kb := chaveBanca(a.Banca), chaveBanca(b.Banca)
		if !strings.Contains(ka, kb) && !strings.Contains(kb, ka) {
			return false
		}
	}
	// a palavra em comum precisa ser uma sigla escrita em maiúsculas nos dois (IPSM, EMDURB...),
	// para não juntar duas prefeituras diferentes da mesma banca com as mesmas datas
	sa, sb := a.Titulo+" "+a.Orgao, b.Titulo+" "+b.Orgao
	for w := range ta {
		if !tb[w] || len(w) < 3 || len(w) > 8 || palavrasGenericas[w] || stopwords[w] {
			continue
		}
		re := regexp.MustCompile(`\b` + strings.ToUpper(w) + `\b`)
		if re.MatchString(sa) && re.MatchString(sb) {
			return true
		}
	}
	return false
}

func parecidos(a, b *Concurso, ta, tb map[string]bool) bool {
	if a.UF != "" && b.UF != "" && a.UF != "BR" && b.UF != "BR" && a.UF != b.UF {
		return false
	}
	if len(ta) == 0 || len(tb) == 0 {
		return false
	}
	if numerosEditalDiferentes(a, b) || tiposDiferentes(a, b) {
		return false
	}
	comum := 0
	for w := range ta {
		if tb[w] {
			comum++
		}
	}
	menor := min(len(ta), len(tb))
	if comum < menor || comum == 0 {
		// tolera UMA palavra diferente quando os nomes são longos, mas só se for palavra genérica
		// ("Câmara de Vereadores de Descanso" x "de Jaborá" NÃO são o mesmo)
		if !(menor >= 3 && comum >= menor-1) {
			return false
		}
		pequeno, outro := ta, tb
		if len(tb) < len(ta) {
			pequeno, outro = tb, ta
		}
		for w := range pequeno {
			if !outro[w] && !palavrasGenericas[w] && !palavrasToleradas[w] {
				return false
			}
		}
	}
	if len(ta) == 1 && len(tb) == 1 && comum == 1 {
		// nome muito curto ("ipa"): exige mesmo estado
		if a.UF == "" || a.UF != b.UF {
			return false
		}
	}
	// datas de fim parecidas (quando as duas existem)
	if a.InscFim != "" && b.InscFim != "" {
		fa, _ := time.Parse("2006-01-02", a.InscFim)
		fb, _ := time.Parse("2006-01-02", b.InscFim)
		dif := fa.Sub(fb).Hours() / 24
		if dif > 5 || dif < -5 {
			return false
		}
	}
	return true
}

var prioridadeFonte = map[string]int{"banca": 0, "jc": 1, "qc": 2, "est": 3}

// juntar une o mesmo concurso vindo de sites diferentes.
func juntar(todos []*Concurso) []*Concurso {
	type grupo struct {
		itens  []*Concurso
		tokens []map[string]bool
		fontes map[string]bool
	}
	// ordem: Qconcursos primeiro (mais completo), depois JC, Estratégia e bancas
	ordem := map[string]int{"qc": 0, "jc": 1, "est": 2, "banca": 3}
	sort.SliceStable(todos, func(i, j int) bool { return ordem[todos[i].fonte] < ordem[todos[j].fonte] })
	var grupos []*grupo
	for _, c := range todos {
		tc := tokensNome(c)
		var melhor *grupo
		for _, g := range grupos {
			if g.fontes[c.fonte] {
				continue
			}
			for i, x := range g.itens {
				if parecidos(c, x, tc, g.tokens[i]) || mesmoConcursoPorDatas(c, x, tc, g.tokens[i]) {
					melhor = g
					break
				}
			}
			if melhor != nil {
				break
			}
		}
		if melhor == nil {
			melhor = &grupo{fontes: map[string]bool{}}
			grupos = append(grupos, melhor)
		}
		melhor.itens = append(melhor.itens, c)
		melhor.tokens = append(melhor.tokens, tc)
		melhor.fontes[c.fonte] = true
	}
	out := make([]*Concurso, 0, len(grupos))
	for _, g := range grupos {
		out = append(out, mesclar(g.itens))
	}
	return juntarRepetidos(out)
}

// juntarRepetidos: segunda passada para o mesmo concurso repetido (inclusive dentro do mesmo site),
// ex.: "Banestes 2026" x "BANESTES", "IPSM SJC (SP)" x "IPSM São José dos Campos (SP) 2026".
// Regras mais rígidas: mesmo fim de inscrição e um título contido no outro.
func juntarRepetidos(lista []*Concurso) []*Concurso {
	tokTit := func(c *Concurso) map[string]bool {
		x := *c
		x.Orgao = ""
		return tokensNome(&x)
	}
	contido := func(a, b map[string]bool) bool {
		if len(a) == 0 {
			return false
		}
		for w := range a {
			if !b[w] {
				return false
			}
		}
		// a palavra a mais não pode indicar outra seleção ("Temporários", "Estágio", "Procurador"...)
		for w := range b {
			if !a[w] && palavrasQueSeparam[w] {
				return false
			}
		}
		return true
	}
	riqueza := func(c *Concurso) int {
		n := len(c.Fontes) * 2
		for _, v := range []string{c.Banca, c.Vagas, c.Salario, c.Taxa, c.Prova, c.InscInicio, c.LinkEdital, c.LinkInscricao} {
			if !vazio(v) {
				n++
			}
		}
		n += len(c.Cargos) + len(c.Niveis) + len(c.Cidades)
		return n
	}
	fora := make([]bool, len(lista))
	for i := range lista {
		if fora[i] {
			continue
		}
		for j := i + 1; j < len(lista); j++ {
			if fora[j] {
				continue
			}
			a, b := lista[i], lista[j]
			if a.InscFim == "" || a.InscFim != b.InscFim || tiposDiferentes(a, b) {
				continue
			}
			ta, tb := tokensNome(a), tokensNome(b)
			// nomes escritos de jeitos diferentes ("DPE SP – Defensor Público" x "Defensoria Pública SP Defensor",
			// "Bombeiros PE" x "Corpo de Bombeiros PE"): compara os TÍTULOS com siglas expandidas
			if !mesmoPeloTitulo(a, b) {
				if !parecidos(a, b, ta, tb) && !mesmoConcursoPorDatas(a, b, ta, tb) {
					continue
				}
				xa, xb := tokTit(a), tokTit(b)
				if !contido(xa, xb) && !contido(xb, xa) && !mesmoConcursoPorDatas(a, b, ta, tb) {
					continue
				}
				if !mesmaBanca(a, b) {
					continue
				}
			}
			itens := []*Concurso{a, b}
			if riqueza(b) > riqueza(a) {
				itens = []*Concurso{b, a}
			}
			m := mesclar(itens)
			// fontes sem repetir
			vistas := map[string]bool{}
			var fs []Fonte
			for _, f := range m.Fontes {
				if !vistas[f.Nome+"|"+f.URL] {
					vistas[f.Nome+"|"+f.URL] = true
					fs = append(fs, f)
				}
			}
			m.Fontes = fs
			lista[i] = m
			fora[j] = true
		}
	}
	var out []*Concurso
	for i, c := range lista {
		if !fora[i] {
			out = append(out, c)
		}
	}
	return out
}

var palavrasQueSeparam = map[string]bool{"temporarios": true, "temporario": true, "estagio": true, "estagiarios": true,
	"estagiario": true, "substituto": true, "substitutos": true, "professor": true, "professores": true, "procurador": true,
	"delegado": true, "oficial": true, "oficiais": true, "soldado": true, "juiz": true, "magistratura": true, "defensor": true,
	"medico": true, "medicos": true, "agente": true, "agentes": true, "guarda": true, "tecnico": true, "tecnicos": true,
	"analista": true, "auditor": true, "fiscal": true, "escrevente": true, "residencia": true, "aprendiz": true, "cadastro": true}

// siglas de órgãos expandidas só para COMPARAR títulos (não muda as chaves guardadas)
var siglasOrgao = map[string]string{
	"dpe": "defensoria", "dpu": "defensoria uniao", "pge": "procuradoria", "tj": "tribunal justica", "magistratura": "tribunal justica juiz substituto",
	"tce": "tribunal contas", "tcm": "tribunal contas", "mp": "ministerio", "mpe": "ministerio", "cbm": "bombeiro", "cbmerj": "bombeiro",
	"gcm": "guarda", "gm": "guarda", "sefaz": "fazenda", "alepa": "assembleia legislativa", "alesp": "assembleia legislativa",
	"alerj": "assembleia legislativa", "almg": "assembleia legislativa", "alba": "assembleia legislativa", "alepe": "assembleia legislativa",
	"pc": "policia civil", "pm": "policia militar", "pcpe": "policia civil", "pmpe": "policia militar", "pcsp": "policia civil", "pmsp": "policia militar",
}

var palavrasSoltas = map[string]bool{"corpo": true, "municipal": true, "publico": true, "publica": true, "estado": true,
	"concurso": true, "processo": true, "seletivo": true, "simplificado": true, "edital": true, "abertura": true}

var singular = map[string]string{"bombeiros": "bombeiro", "militares": "militar", "professores": "professor", "agentes": "agente"}

func tokensComparar(nome string) map[string]bool {
	t := semAcento(nome)
	t = reAno.ReplaceAllString(t, " ")
	t = reNaoLetra.ReplaceAllString(t, " ")
	t = reNumEdital.ReplaceAllString(t, " ")
	out := map[string]bool{}
	add := func(w string) {
		if stopwords[w] || palavrasSoltas[w] || len(w) < 2 || (len(w) == 2 && ufValida(w)) {
			return
		}
		if x, ok := singular[w]; ok {
			w = x // bombeiros -> bombeiro
		}
		out[w] = true
	}
	for _, w := range strings.Fields(t) {
		if exp, ok := siglasOrgao[w]; ok {
			for _, x := range strings.Fields(exp) {
				add(x)
			}
			continue
		}
		if exp, ok := siglasCidade[w]; ok {
			for _, x := range strings.Fields(exp) {
				add(x)
			}
			continue
		}
		add(w)
	}
	// "defensor" e "defensoria" contam como a mesma palavra
	if out["defensor"] {
		delete(out, "defensor")
		out["defensoria"] = true
	}
	return out
}

func mesmaBanca(a, b *Concurso) bool {
	if vazio(a.Banca) || vazio(b.Banca) {
		return true
	}
	ka, kb := chaveBanca(a.Banca), chaveBanca(b.Banca)
	return ka == kb || strings.Contains(ka, kb) || strings.Contains(kb, ka)
}

// mesmoPeloTitulo: mesmo fim de inscrição, mesmo estado, mesma banca e um título contido no outro
// (com siglas expandidas e sem palavras que indiquem outra seleção).
func mesmoPeloTitulo(a, b *Concurso) bool {
	if a.InscFim == "" || a.InscFim != b.InscFim || tiposDiferentes(a, b) || numerosEditalDiferentes(a, b) {
		return false
	}
	if a.UF != "" && b.UF != "" && a.UF != "BR" && b.UF != "BR" && a.UF != b.UF {
		return false
	}
	if vazio(a.Banca) || vazio(b.Banca) || !mesmaBanca(a, b) {
		return false
	}
	ta, tb := tokensComparar(a.Titulo), tokensComparar(b.Titulo)
	if len(ta) == 0 || len(tb) == 0 {
		return false
	}
	pequeno, grande := ta, tb
	if len(tb) < len(ta) {
		pequeno, grande = tb, ta
	}
	for w := range pequeno {
		if !grande[w] {
			return false
		}
	}
	for w := range grande {
		if !pequeno[w] && palavrasQueSeparam[w] {
			return false
		}
	}
	return true
}

// tiposDiferentes: "Concurso Público 001/2026" x "Processo Seletivo 001/2026" do mesmo órgão são seleções diferentes.
func tiposDiferentes(a, b *Concurso) bool {
	tipo := func(c *Concurso) string {
		t := semAcento(c.Titulo)
		switch {
		case strings.Contains(t, "processo seletivo"):
			return "ps"
		case strings.Contains(t, "concurso publico"):
			return "cp"
		}
		return ""
	}
	ta, tb := tipo(a), tipo(b)
	return ta != "" && tb != "" && ta != tb
}

func mesclar(itens []*Concurso) *Concurso {
	if len(itens) == 1 {
		itens[0].Verif = verificacaoDoGrupo(itens)
		return itens[0]
	}
	porPrioridade := func(ordem []string) []*Concurso {
		var r []*Concurso
		usado := map[*Concurso]bool{}
		for _, f := range ordem {
			for _, c := range itens {
				if c.fonte == f && !usado[c] {
					r = append(r, c)
					usado[c] = true
				}
			}
		}
		for _, c := range itens {
			if !usado[c] {
				r = append(r, c)
			}
		}
		return r
	}
	datas := porPrioridade([]string{"banca", "jc", "qc", "est"})
	titulos := porPrioridade([]string{"qc", "jc", "est", "banca"})
	geral := porPrioridade([]string{"jc", "qc", "est", "banca"})
	r := *titulos[0]
	primeiro := func(lista []*Concurso, f func(*Concurso) string) string {
		for _, c := range lista {
			if v := f(c); !vazio(v) {
				return v
			}
		}
		return ""
	}
	r.Titulo = primeiro(titulos, func(c *Concurso) string { return c.Titulo })
	r.Orgao = primeiro(geral, func(c *Concurso) string { return c.Orgao })
	r.InscFim = primeiro(datas, func(c *Concurso) string { return c.InscFim })
	r.InscInicio = primeiro(datas, func(c *Concurso) string { return c.InscInicio })
	r.Prova = primeiro(geral, func(c *Concurso) string { return c.Prova })
	r.ProvaTexto = primeiro(geral, func(c *Concurso) string { return c.ProvaTexto })
	r.Banca = primeiro(porPrioridade([]string{"banca", "jc", "est", "qc"}), func(c *Concurso) string {
		// Qconcursos às vezes repete o órgão como banca
		if c.fonte == "qc" && semAcento(c.Banca) == semAcento(c.Orgao) {
			return ""
		}
		return c.Banca
	})
	if r.Banca == "" {
		r.Banca = primeiro(geral, func(c *Concurso) string { return c.Banca })
	}
	r.Vagas = primeiro(geral, func(c *Concurso) string { return c.Vagas })
	r.Salario = primeiro(geral, func(c *Concurso) string { return c.Salario })
	r.Taxa = primeiro(geral, func(c *Concurso) string { return c.Taxa })
	r.LinkInscricao = primeiro(datas, func(c *Concurso) string { return c.LinkInscricao })
	r.LinkEdital = primeiro(porPrioridade([]string{"qc", "jc", "banca", "est"}), func(c *Concurso) string { return c.LinkEdital })
	r.Descricao = primeiro(titulos, func(c *Concurso) string { return c.Descricao })
	r.UF = primeiro(geral, func(c *Concurso) string {
		if c.UF == "BR" {
			return ""
		}
		return c.UF
	})
	r.Niveis, r.Cargos, r.Areas, r.Estados, r.Cidades, r.Fontes = nil, nil, nil, nil, nil, nil
	for _, c := range geral {
		if len(r.Niveis) == 0 && len(c.Niveis) > 0 {
			r.Niveis = c.Niveis
			r.NivelInferido = c.NivelInferido
		}
		r.Cargos = juntarUnicos(r.Cargos, c.Cargos...)
		r.Areas = juntarUnicos(r.Areas, c.Areas...)
		r.Estados = juntarUnicos(r.Estados, c.Estados...)
		r.Cidades = juntarUnicos(r.Cidades, c.Cidades...)
		if len(c.CargosDet) > len(r.CargosDet) {
			r.CargosDet = c.CargosDet
		}
	}
	for _, c := range itens {
		r.Fontes = append(r.Fontes, c.Fontes...)
	}
	r.Verif = verificacaoDoGrupo(itens)
	return &r
}

// ---------- pipeline ----------

func finalizar(todos []*Concurso, dir *Diretorio, paginas map[string]*PaginaBanca) []*Concurso {
	h := hoje()
	limite := fmtData(h)
	// estatística de estados por banca (para desempatar cidades com mesmo nome)
	ufsBanca := map[string]map[string]int{}
	for _, c := range todos {
		if c.UF != "" && c.Banca != "" {
			if ufsBanca[c.Banca] == nil {
				ufsBanca[c.Banca] = map[string]int{}
			}
			ufsBanca[c.Banca][c.UF]++
		}
	}
	var validos []*Concurso
	for _, c := range todos {
		c.Titulo = strings.TrimSpace(c.Titulo)
		if c.Titulo == "" || excluido(c) {
			continue
		}
		resolverLocal(c, ufsBanca)
		validos = append(validos, c)
	}
	unidos := juntar(validos)
	var out []*Concurso
	for _, c := range unidos {
		// título confiável: se parecer frase/etiqueta, usa o nome do órgão; sem nome bom, não mostra
		if tituloRuim(c.Titulo) {
			if !tituloRuim(c.Orgao) {
				c.Titulo = c.Orgao
			} else {
				continue
			}
		}
		// precisa ter data de inscrição definida e ainda não encerrada
		if c.InscFim == "" && c.InscInicio == "" {
			continue
		}
		if c.InscFim != "" && c.InscFim < limite {
			continue
		}
		if c.InscInicio != "" && c.InscFim != "" && c.InscInicio > c.InscFim {
			c.InscInicio = ""
		}
		// banca: procura no texto quando não veio pronta
		if vazio(c.Banca) || semAcento(c.Banca) == semAcento(c.Orgao) {
			if b := dir.bancaNoTexto(c.Descricao + " " + c.Titulo); b != "" {
				c.Banca = b
			} else if semAcento(c.Banca) == semAcento(c.Orgao) && c.Banca != "" {
				c.Banca = c.Banca + " (o próprio órgão)"
			}
		}
		if b := dir.procurar(c.Banca); b != nil {
			c.SiteBanca = b.Site
		}
		if c.LinkInscricao == "" && c.SiteBanca != "" {
			c.LinkInscricao = c.SiteBanca
		}
		inferir(c)
		if c.SalarioMax == 0 {
			c.Salario = ""
		}
		if len(c.Areas) == 1 && c.Areas[0] == "Outras áreas" {
			o := semAcento(c.Orgao + " " + c.Titulo)
			if strings.Contains(o, "prefeitura") || strings.Contains(o, "municipio") || strings.Contains(o, "consorcio") {
				c.Areas = []string{"Diversas áreas"}
			}
		}
		if len(c.Estados) == 0 && c.UF != "" && c.UF != "BR" {
			c.Estados = []string{c.UF}
		}
		sum := sha1.Sum([]byte(c.Titulo + c.InscFim + c.Fontes[0].URL))
		c.ID = hex.EncodeToString(sum[:6])
		c.Atualizado = time.Now().Format("2006-01-02 15:04")
		out = append(out, c)
	}
	conferir(out, paginas, dir)
	aplicarCacheIA(out)
	for _, c := range out {
		definirAbrangencia(c)
	}
	aplicarEditais(out)
	out = removerNaoConcursos(out)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].InscFim, out[j].InscFim
		if a == "" {
			a = "9999"
		}
		if b == "" {
			b = "9999"
		}
		return a < b
	})
	return out
}
