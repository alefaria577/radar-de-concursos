package main

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Resumo "do que se trata" de cada concurso: o órgão, os cargos, o que cada profissional faz e o que é exigido.
// Ordem de preferência das informações:
//  1. o que foi lido no EDITAL (atribuições, requisitos, vagas, salário, carga horária de cada cargo);
//  2. o que as fontes informaram (cargos, níveis, descrição);
//  3. a descrição geral do cargo/órgão em dados/cargos.json e dados/orgaos.json (marcada como "descrição geral").

type CargoInfo struct {
	Nome        string   `json:"nome"`
	Vagas       string   `json:"vagas,omitempty"`
	Salario     string   `json:"salario,omitempty"`
	Carga       string   `json:"carga,omitempty"`
	Requisito   string   `json:"requisito,omitempty"`
	ReqFonte    string   `json:"reqFonte,omitempty"` // edital | geral
	Atribuicoes string   `json:"atribuicoes,omitempty"`
	AtribFonte  string   `json:"atribFonte,omitempty"` // edital | geral
	Tipo        string   `json:"tipo,omitempty"`       // nome geral do cargo na base (ex.: "Técnico/Auxiliar de Enfermagem")
	Area        string   `json:"area,omitempty"`       // especialidade/área (ex.: "Biologia marinha")
	Origem      string   `json:"origem,omitempty"`
	Areas       []string `json:"areas,omitempty"` // áreas de atuação deste cargo (para destacar no filtro de área)     // só sem edital: noticia | anterior (último concurso) | tipico (previsão pelo tipo de órgão)
}

type baseCargo struct {
	Termos    []string `json:"termos"`
	Nome      string   `json:"nome"`
	Resumo    string   `json:"resumo"`
	Requisito string   `json:"requisito"`
}

type baseOrgao struct {
	Termos       []string `json:"termos"`
	Resumo       string   `json:"resumo"`
	AreasTipicas string   `json:"areasTipicas"`
	// cargos que esse tipo de órgão costuma oferecer (previsão para concursos ainda sem edital)
	CargosPrevistos []cargoPrevisto `json:"cargosPrevistos,omitempty"`
}

var (
	baseCargos []baseCargo
	baseOrgaos []baseOrgao
)

func carregarBasesResumo() {
	var bc struct {
		Cargos []baseCargo `json:"cargos"`
	}
	if b, err := os.ReadFile(filepath.Join(pastaApp, "dados", "cargos.json")); err == nil {
		json.Unmarshal(b, &bc)
	}
	baseCargos = bc.Cargos
	var bo struct {
		Orgaos []baseOrgao `json:"orgaos"`
	}
	if b, err := os.ReadFile(filepath.Join(pastaApp, "dados", "orgaos.json")); err == nil {
		json.Unmarshal(b, &bo)
	}
	baseOrgaos = bo.Orgaos
}

// cargoNaBase acha a descrição geral do cargo (o termo mais longo que aparece no nome).
func cargoNaBase(nome string) *baseCargo {
	n := " " + strings.Join(strings.Fields(strings.NewReplacer("-", " ", "/", " ", "(", " ", ")", " ", ",", " ").Replace(semAcento(nome))), " ") + " "
	var melhor *baseCargo
	tam := 0
	for i := range baseCargos {
		for _, t := range baseCargos[i].Termos {
			t2 := strings.ReplaceAll(t, "-", " ")
			if len(t2) > tam && strings.Contains(n, " "+t2+" ") {
				melhor, tam = &baseCargos[i], len(t2)
			}
		}
	}
	return melhor
}

var (
	reNomeLixo = regexp.MustCompile(`inscri|edital|clique|link|arquivo|download|valor d|periodo|publica|atualiza|remunera|r\$|vide |horario|pagamento|boleto|retifica|abertura|resultado|gabarito|\d{1,2}/\d{1,2}|^cargos?$|^nocoes|^lingua (portuguesa|inglesa)|^matematica( e|$)|^conhecimentos|^raciocinio|^atualidades|^total$|^ultimo concurso|^legislacao|^area/|banco do estado|tribunal regional|ultima|informac|isencao|requerimento|cronograma|anexo|candidat`)
	feminino   = map[string]string{"medica": "medico", "professora": "professor", "enfermeira": "enfermeiro", "psicologa": "psicologo",
		"nutricionista": "nutricionista", "secretaria": "secretario", "cozinheira": "cozinheiro", "auxiliar": "auxiliar", "tecnica": "tecnico",
		"farmaceutica": "farmaceutico", "odontologa": "odontologo", "fonoaudiologa": "fonoaudiologo", "pedagoga": "pedagogo", "biologa": "biologo",
		"veterinaria": "veterinario", "agronoma": "agronomo", "engenheira": "engenheiro", "arquiteta": "arquiteto", "advogada": "advogado"}
	// "Especialidade Contabilidade" -> cargo típico dessa formação
	formacaoCargo = map[string]string{"contabilidade": "contador", "ciencias contabeis": "contador", "medicina": "medico", "engenharia": "engenheiro",
		"psicologia": "psicologo", "servico social": "assistente social", "biblioteconomia": "bibliotecario", "arquitetura": "arquiteto",
		"enfermagem": "enfermeiro", "comunicacao social": "jornalista", "jornalismo": "jornalista", "estatistica": "estatistico",
		"direito": "advogado", "tecnologia da informacao": "analista de ti", "informatica": "analista de ti", "nutricao": "nutricionista",
		"odontologia": "dentista", "farmacia": "farmaceutico", "fisioterapia": "fisioterapeuta", "economia": "economista",
		"administracao": "administrador", "area judiciaria": "analista judiciario", "area administrativa": "assistente administrativo",
		"apoio especializado": "analista", "pedagogia": "pedagogo", "educacao fisica": "professor de educacao fisica", "biologia": "biologo",
		"quimica": "quimico", "geologia": "geologo", "veterinaria": "medico veterinario", "agronomia": "agronomo", "fonoaudiologia": "fonoaudiologo",
		"terapia ocupacional": "terapeuta ocupacional", "arquivologia": "arquivista", "letras": "professor", "historia": "professor", "matematica": "professor"}
)

// nomeCargoValido descarta textos que não são nome de cargo ("Inscrições abertas", "clique aqui", datas...).
func nomeCargoValido(n string) bool {
	k := semAcento(strings.TrimSpace(n))
	if len(k) < 4 || len(k) > 160 || reNomeLixo.MatchString(k) {
		return false
	}
	return true
}

// descricaoCargo acha a descrição geral: nome inteiro, cada parte ("Assessoramento – Técnico Legislativo"),
// forma masculina ("Médica" -> "Médico"), formação ("Especialidade Contabilidade" -> Contador) e por fim a 1ª palavra.
func descricaoCargo(nome string) *baseCargo {
	if b := cargoNaBase(nome); b != nil {
		return b
	}
	partes := strings.Split(nome, " – ")
	for i := len(partes) - 1; i >= 0; i-- {
		if b := cargoNaBase(partes[i]); b != nil {
			return b
		}
	}
	ws := strings.Fields(semAcento(nome))
	if len(ws) > 0 {
		if m, ok := feminino[ws[0]]; ok && m != ws[0] {
			ws[0] = m
			if b := cargoNaBase(strings.Join(ws, " ")); b != nil {
				return b
			}
		}
	}
	k := strings.TrimSpace(semAcento(reEspecialid.ReplaceAllString(" "+nome, " ")))
	k = strings.TrimPrefix(strings.TrimPrefix(k, "especialidade "), "area ")
	for f, cg := range formacaoCargo {
		if strings.HasPrefix(k, f) || strings.Contains(" "+k+" ", " "+f+" ") {
			if b := cargoNaBase(cg); b != nil {
				return b
			}
		}
	}
	if len(ws) > 0 {
		return cargoNaBase(ws[0])
	}
	return nil
}

func orgaoNaBase(c *Concurso) *baseOrgao {
	// primeiro pelo título (o nome que aparece na tela), depois pelo nome do órgão
	for _, nome := range []string{c.Titulo, c.Orgao} {
		n := " " + strings.Join(strings.Fields(strings.NewReplacer("-", " ", "/", " ", "(", " ", ")", " ", ",", " ", "–", " ").Replace(semAcento(nome))), " ") + " "
		for i := range baseOrgaos {
			for _, t := range baseOrgaos[i].Termos {
				// o termo vale no início de uma palavra ("bombeiro" acha "bombeiros"); termos com espaço no fim são exatos ("tj ")
				if strings.Contains(n, " "+t) {
					return &baseOrgaos[i]
				}
			}
		}
	}
	return nil
}

// comArea troca o "na área da especialidade do cargo" da descrição geral pela área real (quando conhecida).
func comArea(desc, area string) string {
	if area == "" {
		return desc
	}
	r := []rune(area)
	r[0] = unicode.ToLower(r[0])
	a := string(r)
	for _, f := range []string{"na área da especialidade do cargo", "na especialidade do cargo", "na área do cargo", "na área de formação"} {
		if strings.Contains(desc, f) {
			return strings.Replace(desc, f, "na área de "+a, 1)
		}
	}
	return strings.TrimRight(desc, ".") + ". Área/especialidade: " + area + "."
}

func reqComArea(req, area string) string {
	if area == "" {
		return req
	}
	r := []rune(area)
	r[0] = unicode.ToLower(r[0])
	a := string(r)
	if strings.Contains(req, "na área do cargo") {
		return strings.Replace(req, "na área do cargo", "na área de "+a, 1)
	}
	if strings.HasSuffix(req, " na área") {
		return req + " de " + a
	}
	return req
}

func ufEntre(uf string) string {
	if uf == "" {
		return ""
	}
	return " (" + uf + ")"
}

// limparNomeCargo tira pontuação solta e palavras de frase que grudaram no nome ("— ", "haverá").
func limparNomeCargo(n string) string {
	ws := strings.Fields(strings.Trim(n, " –—-:;,."))
	for len(ws) > 1 {
		k := semAcento(strings.Trim(ws[len(ws)-1], " –—-:;,."))
		if fimCargo[k] || conectoresCargo[k] || k == "" {
			ws = ws[:len(ws)-1]
			continue
		}
		break
	}
	return strings.Trim(strings.Join(ws, " "), " –—-:;,.")
}

// montarResumo preenche SobreOrgao e CargosInfo de um concurso (vale para todos, com ou sem edital).
func montarResumo(c *Concurso, doEdital []CargoInfo) {
	o := orgaoNaBase(c)
	if o != nil {
		c.SobreOrgao = o.Resumo
		c.CargosTipicos = o.AreasTipicas
	} else {
		// sem descrição específica: explica pelo tipo/abrangência
		c.CargosTipicos = ""
		local := ""
		if len(c.Cidades) == 1 {
			local = " de " + c.Cidades[0]
		}
		uf := c.UF
		if uf == "BR" {
			uf = ""
		}
		switch c.Abrangencia {
		case "Municipal":
			c.SobreOrgao = "Órgão ou empresa pública municipal" + local + ufEntre(uf) + ". As vagas são para trabalhar nessa cidade."
		case "Estadual":
			c.SobreOrgao = "Órgão ou empresa do governo estadual" + ufEntre(uf) + ". As vagas podem ser em várias cidades do estado."
		case "Regional":
			c.SobreOrgao = "Órgão regional (atende alguns estados ou uma região). As vagas podem ser em mais de uma cidade."
		case "Nacional":
			c.SobreOrgao = "Órgão ou empresa federal/nacional. As vagas podem ser em vários estados."
		default:
			c.SobreOrgao = ""
		}
	}
	var lista []CargoInfo
	visto := map[string]bool{}
	pos := map[string]int{}
	add := func(ci CargoInfo) {
		ci.Nome = normalizarNomeCargo(limparNomeCargo(ci.Nome))
		k := semAcento(ci.Nome)
		if k == "" || !nomeCargoValido(ci.Nome) || tituloDeSecao(ci.Nome) {
			return
		}
		if requisitoLixo(ci.Requisito) {
			ci.Requisito, ci.ReqFonte = "", ""
		}
		if visto[k] {
			// mesmo cargo escrito de outro jeito ("- GESTÃO CONTÁBIL" x "– Gestão Contábil"): completa o que faltar
			o := &lista[pos[k]]
			if o.Vagas == "" {
				o.Vagas = ci.Vagas
			}
			if o.Salario == "" {
				o.Salario = ci.Salario
			}
			if o.Carga == "" {
				o.Carga = ci.Carga
			}
			if o.Requisito == "" && ci.Requisito != "" {
				o.Requisito, o.ReqFonte = ci.Requisito, ci.ReqFonte
			}
			if o.Atribuicoes == "" && ci.Atribuicoes != "" {
				o.Atribuicoes, o.AtribFonte = ci.Atribuicoes, ci.AtribFonte
			}
			return
		}
		visto[k] = true
		pos[k] = len(lista)
		lista = append(lista, ci)
	}
	for _, ci := range doEdital {
		add(ci)
	}
	// cargos com especialidade lidos nas páginas das fontes (ex.: "Técnico de Laboratório – Biologia marinha")
	if len(doEdital) < len(c.CargosDet) {
		for _, ci := range c.CargosDet {
			add(ci)
		}
	}
	for _, n := range c.Cargos {
		if strings.Contains(semAcento(n), "diversos") {
			continue
		}
		add(CargoInfo{Nome: n})
	}
	// sem nenhum cargo informado: tenta pelo título ("Guarda de Salvador", "TJ SP – Escrevente")
	if len(lista) == 0 {
		if b := cargoNaBase(c.Titulo); b != nil && b.Nome != "Analista" && b.Nome != "Técnico / Assistente" && b.Nome != "Auxiliar / Agente" {
			add(CargoInfo{Nome: b.Nome})
		}
	}
	// "Técnico" sozinho some quando há "Técnico de Laboratório – ..."; "Médico" some quando há "Médico – Patologia"
	if len(lista) > 1 {
		var filtrada []CargoInfo
		for _, ci := range lista {
			k := semAcento(ci.Nome)
			generico := false
			if !strings.Contains(ci.Nome, " – ") && len(strings.Fields(k)) <= 2 {
				for _, o := range lista {
					ko := semAcento(o.Nome)
					if ko != k && (strings.HasPrefix(ko, k+" ") || strings.HasPrefix(ko, k+"–")) {
						generico = true
						break
					}
				}
			}
			if !generico {
				filtrada = append(filtrada, ci)
			}
		}
		lista = filtrada
	}
	// sem edital: cargos anunciados, do último concurso ou típicos do órgão
	lista = completarPrevisao(c, lista, o)
	ordenarPorOrigem(lista)
	// mesmo cargo com outra especialidade: aproveita as atribuições lidas na fonte/edital
	for i := range lista {
		if lista[i].Atribuicoes != "" {
			continue
		}
		bi := semAcento(strings.SplitN(lista[i].Nome, " – ", 2)[0])
		for _, o := range lista {
			if o.Atribuicoes != "" && o.AtribFonte != "geral" && semAcento(strings.SplitN(o.Nome, " – ", 2)[0]) == bi {
				lista[i].Atribuicoes, lista[i].AtribFonte = o.Atribuicoes, o.AtribFonte
				break
			}
		}
	}
	for i := range lista {
		ci := &lista[i]
		if ci.Area == "" {
			if k := semAcento(ci.Nome); strings.HasPrefix(k, "especialidade ") || strings.HasPrefix(k, "area ") {
				ci.Area = strings.TrimSpace(strings.SplitN(ci.Nome, " ", 2)[1])
			}
		}
		b := descricaoCargo(ci.Nome)
		if b != nil {
			ci.Tipo = b.Nome
			if ci.Atribuicoes == "" {
				ci.Atribuicoes, ci.AtribFonte = comArea(b.Resumo, ci.Area), "geral"
			}
			if ci.Requisito == "" {
				ci.Requisito, ci.ReqFonte = reqComArea(b.Requisito, ci.Area), "geral"
			}
			// descrição genérica demais ("Analista", "Técnico") sem especialidade: avisa
			if ci.AtribFonte == "geral" && ci.Area == "" && (b.Nome == "Analista" || b.Nome == "Técnico / Assistente" || b.Nome == "Auxiliar / Agente") {
				ci.Atribuicoes += " A especialidade/área deste cargo não foi informada pelas fontes: confira no edital."
			}
		}
		if len(lista) == 1 && ci.Origem != "anterior" && ci.Origem != "tipico" {
			if ci.Vagas == "" && !vazio(c.Vagas) {
				ci.Vagas = c.Vagas
			}
			if ci.Salario == "" && !vazio(c.Salario) {
				ci.Salario = c.Salario
			}
		}
	}
	for i := range lista {
		if lista[i].Atribuicoes == "" {
			lista[i].Atribuicoes, lista[i].AtribFonte = "As fontes e o edital não descrevem as atividades deste cargo. Confira no edital (botão “Ver edital”).", "nenhuma"
		}
	}
	if len(lista) > 40 {
		lista = lista[:40]
	}
	c.CargosInfo = lista
	definirAreas(c)
}

// ---------- leitura no edital: detalhes de cada cargo ----------

var (
	reCarga      = regexp.MustCompile(`(?i)\b(\d{2})\s*(?:h\b|horas)(?:\s*semanais)?`)
	reHorasLogo  = regexp.MustCompile(`^\s*(h\b|hs\b|horas|hrs)`)
	reVagasLinha = regexp.MustCompile(`^\s*(\d{1,4}|CR|C\.R\.)\b`)
	reReqInicio  = regexp.MustCompile(`(?i)(ensino (fundamental|m[ée]dio|superior)|curso (t[ée]cnico|superior|de gradua)|gradua[çc][ãa]o|licenciatura|bacharel|n[íi]vel (fundamental|m[ée]dio|superior|t[ée]cnico)|forma[çc][ãa]o|diploma|certificado|habilita[çc][ãa]o|alfabetizado|carteira nacional)`)
	reAtribTit   = regexp.MustCompile(`(?i)atribui[çc][õo]es|descri[çc][ãa]o (sum[áa]ria|das atividades|do cargo|das atribui)|s[íi]ntese das (atribui|atividades)|atividades (do cargo|a serem desenvolvidas)`)
	reVerboAtrib = regexp.MustCompile(`colaborar|proceder|apoiar|produzir|narrar|assessorar|analisar|emitir|registrar|atuar|garantir|assistir|examinar|diagnosticar|avaliar|lecionar|implementar|projetar|executar|realizar|atender|elaborar|planejar|desenvolver|prestar|ministrar|orientar|zelar|efetuar|operar|dirigir|conduzir|organizar|controlar|acompanhar|fiscalizar|auxiliar|participar|cuidar|preparar|manter|exercer|desempenhar|coordenar|supervisionar|promover|responsavel|compete|compreende|consiste`)
	reFimAtrib   = regexp.MustCompile(`(?i)\n\s*(requisitos?|escolaridade|carga hor[áa]ria|vencimento|remunera[çc][ãa]o|sal[áa]rio|vagas|cargo\s*:|anexo\s+[ivx]+|\d{1,2}(\.\d{1,2})+\s+[A-ZÁÉÍÓÚ])`)
)

// detalharCargos procura, para cada cargo, a linha do quadro de vagas (vagas, carga, salário, requisito)
// e o texto das atribuições.
func detalharCargos(texto string, cargos []string) []CargoInfo {
	if len(cargos) == 0 {
		return nil
	}
	if len(cargos) > 40 {
		cargos = cargos[:40]
	}
	linhas := strings.Split(texto, "\n")
	var out []CargoInfo
	for _, nome := range cargos {
		ci := CargoInfo{Nome: nome}
		kn := semAcento(nome)
		// 1) linha do quadro
		for i, ln := range linhas {
			l := strings.TrimLeft(strings.TrimSpace(ln), "0123456789.-–)( ")
			if !strings.HasPrefix(semAcento(l), kn) {
				continue
			}
			resto := strings.TrimSpace(l[min(len(l), len(nome)):])
			// junta com as próximas linhas quando a tabela quebrou (até achar outro cargo)
			for j := i + 1; j < len(linhas) && j <= i+3; j++ {
				prox := strings.TrimSpace(linhas[j])
				if prox == "" || cabecaCargo(semAcento(strings.TrimLeft(prox, "0123456789.-–)( "))) {
					break
				}
				resto += " " + prox
			}
			if resto == "" || !(strings.IndexAny(resto[:1], "0123456789(") == 0 || strings.HasPrefix(strings.ToUpper(resto), "R$") || strings.HasPrefix(strings.ToUpper(resto), "CR") || reReqInicio.MatchString(resto)) {
				continue
			}
			if m := reVagasLinha.FindStringSubmatchIndex(resto); m != nil && ci.Vagas == "" && !reHorasLogo.MatchString(resto[m[1]:]) {
				m := []string{resto[m[0]:m[1]], resto[m[2]:m[3]]}
				ci.Vagas = strings.TrimLeft(m[1], "0")
				if ci.Vagas == "" {
					ci.Vagas = "CR"
				}
			}
			if m := reCarga.FindStringSubmatch(resto); m != nil && ci.Carga == "" {
				if h, _ := strconv.Atoi(m[1]); h >= 8 && h <= 44 {
					ci.Carga = m[1] + "h semanais"
				}
			}
			if ci.Salario == "" {
				for _, mv := range reReais.FindAllStringSubmatch(semAcento(resto), -1) {
					if v := valorReais(mv[1]); v >= 900 && v <= 60000 {
						ci.Salario = reaisFmt(v)
						break
					}
				}
			}
			if ci.Requisito == "" {
				if p := reReqInicio.FindStringIndex(resto); p != nil {
					r := resto[p[0]:]
					if k := strings.Index(r, "R$"); k > 0 {
						r = r[:k]
					}
					if r = limparRequisito(r); r != "" && (p[0] < 80 || strings.IndexAny(resto[:1], "0123456789(") == 0) {
						ci.Requisito, ci.ReqFonte = r, "edital"
					}
				}
			}
			if ci.Vagas != "" && ci.Requisito != "" {
				break
			}
		}
		// 2) atribuições
		if a := atribuicoesDoCargo(texto, nome, cargos); a != "" {
			ci.Atribuicoes, ci.AtribFonte = a, "edital"
		}
		out = append(out, ci)
	}
	return out
}

func atribuicoesDoCargo(texto, nome string, todos []string) string {
	// strings.ToLower mantém o tamanho em bytes do português, então as posições valem no texto original
	tn := strings.ToLower(texto)
	kn := strings.ToLower(nome)
	melhor, nota := "", 0
	for ini := 0; ; {
		k := strings.Index(tn[ini:], kn)
		if k < 0 {
			break
		}
		p := ini + k
		ini = p + len(kn)
		antes := semAcento(tn[max(0, p-250):p])
		depois := texto[min(len(texto), p+len(kn)):min(len(texto), p+len(kn)+1200)]
		cabeca := semAcento(depois[:min(len(depois), 160)])
		n := 0
		if reAtribTit.MatchString(antes) {
			n += 2
		}
		if reAtribTit.MatchString(cabeca) {
			n += 3
		}
		if n == 0 {
			continue
		}
		// começa depois do título "Atribuições:" / "Descrição sumária:"
		corpo := depois
		if loc := reAtribTit.FindStringIndex(corpo[:min(len(corpo), 200)]); loc != nil {
			corpo = corpo[loc[1]:]
		}
		corpo = strings.TrimLeft(corpo, " :–-.\n\t")
		// termina no próximo cargo ou no próximo título
		fim := len(corpo)
		if m := reFimAtrib.FindStringIndex(corpo); m != nil && m[0] > 40 {
			fim = m[0]
		}
		cn := strings.ToLower(corpo)
		for _, outro := range todos {
			ko := strings.ToLower(outro)
			if ko == kn {
				continue
			}
			if j := strings.Index(cn, ko); j > 40 && j < fim {
				fim = j
			}
		}
		corpo = limparAtribuicao(corpo[:fim])
		if len(corpo) < 40 {
			continue
		}
		if n > nota {
			melhor, nota = corpo, n
		}
	}
	return resumirFrases(melhor, 420)
}

var (
	reCabecalhoTabela = regexp.MustCompile(`\b(CARGO|CARGOS|REMUNERA[ÇC][ÃA]O|VAGAS|TOTAL|EXPEDIENTE|VENCIMENTO|PCD|AC)\b.*\b(CARGO|CARGOS|REMUNERA[ÇC][ÃA]O|VAGAS|TOTAL|EXPEDIENTE|VENCIMENTO|PCD|AC)\b`)
	reConteudoProva   = regexp.MustCompile(`(?i)classes de palavras|ora[çc][ãa]o|interpreta[çc][ãa]o de texto|conte[úu]do program|bibliografia`)
	reColunaProva     = regexp.MustCompile(`(?i)\s+(escrita|objetiva|pr[áa]tica|t[íi]tulos|prova\s+objetiva)\s*$`)
)

// limparRequisito valida e limpa o requisito tirado da linha do quadro de vagas.
func limparRequisito(r string) string {
	r = strings.Join(strings.Fields(r), " ")
	if k := strings.Index(r, ". "); k > 0 {
		r = r[:k]
	}
	if k := strings.Index(r, ";"); k > 0 {
		r = r[:k]
	}
	if reCabecalhoTabela.MatchString(r) || reConteudoProva.MatchString(r) || reLixoReq.MatchString(semAcento(r)) || maiusculasDemais(r, 50) && len(r) > 45 {
		return ""
	}
	// requisito não tem verbo de atribuição ("promover", "executar"...)
	if reVerboAtrib.MatchString(semAcento(r)) {
		return ""
	}
	for i := 0; i < 3; i++ {
		r = reColunaProva.ReplaceAllString(r, "")
		r = strings.TrimRight(strings.TrimSpace(r), " .;,-–0123456789")
		ws := strings.Fields(r)
		if len(ws) > 1 && conectoresCargo[semAcento(ws[len(ws)-1])] {
			r = strings.Join(ws[:len(ws)-1], " ")
		}
	}
	if len([]rune(r)) > 200 {
		r = string([]rune(r)[:200]) + "…"
	}
	if len([]rune(r)) < 12 {
		return ""
	}
	return r
}

// limparAtribuicao valida e limpa o texto das atribuições.
func limparAtribuicao(t string) string {
	t = strings.Join(strings.Fields(t), " ")
	// se o trecho tem "ATRIBUIÇÕES:" logo no começo (depois de requisitos), começa dali
	if loc := reAtribTit.FindAllStringIndex(t[:min(len(t), 400)], -1); len(loc) > 0 {
		ult := loc[len(loc)-1]
		if ult[0] < 350 {
			t = t[ult[1]:]
		}
	}
	t = strings.TrimLeft(t, " :–-.,;)")
	// começa com requisito ("Ensino Fundamental Completo e CNH D Dirigir veículos..."): pula até o 1º verbo
	if reReqInicio.MatchString(t[:min(len(t), 30)]) {
		if v := reVerboMaiusculo.FindStringIndex(t); v != nil && v[0] < 200 {
			t = t[v[0]:]
		}
	}
	inicio := semAcento(t[:min(len(t), 160)])
	if reLixoAtrib.MatchString(inicio) {
		return ""
	}
	// a maior parte em MAIÚSCULAS = lista de nomes de cargos, não atribuições
	if maiusculasDemais(t[:min(len(t), 120)], 45) {
		return ""
	}
	// cabeçalho de página no meio ("ESTADO DE SANTA CATARINA MUNICÍPIO DE ..."): corta ali
	if m := reCabecalhoPagina.FindStringIndex(t); m != nil && m[0] > 80 {
		t = strings.TrimSpace(t[:m[0]])
	}
	if !reVerboAtrib.MatchString(semAcento(t[:min(len(t), 90)])) {
		return ""
	}
	if r := []rune(t); len(r) > 0 && unicode.IsLower(r[0]) {
		r[0] = unicode.ToUpper(r[0])
		t = string(r)
	}
	return t
}

func maiusculasDemais(t string, pct int) bool {
	letras, maius := 0, 0
	for _, r := range t {
		if unicode.IsLetter(r) {
			letras++
			if unicode.IsUpper(r) {
				maius++
			}
		}
	}
	return letras == 0 || maius*100/letras > pct
}

var (
	reLixoReq         = regexp.MustCompile(`palavras|\bapto\b|inapto|capitulo|edital|candidat|conteudo`)
	reCabecalhoPagina = regexp.MustCompile(`(\s[A-ZÁÉÍÓÚÂÊÔÃÕÇ]{2,}){4,}`)
	reLixoAtrib       = regexp.MustCompile(`impugna|recurso|candidato|inscri[cç]|anexo [ivx]+|prova pratica|provas praticas|parte integrante|deste edital|convoca`)
	reVerboMaiusculo  = regexp.MustCompile(`\b(Executar|Realizar|Atender|Elaborar|Planejar|Desenvolver|Prestar|Ministrar|Orientar|Zelar|Efetuar|Operar|Dirigir|Conduzir|Organizar|Controlar|Acompanhar|Fiscalizar|Auxiliar|Participar|Cuidar|Preparar|Manter|Exercer|Desempenhar|Coordenar|Supervisionar|Promover)\b`)
)

// resumirFrases corta o texto nas primeiras frases, até o limite de caracteres.
func resumirFrases(t string, limite int) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return ""
	}
	r := []rune(t)
	if len(r) <= limite {
		return t
	}
	corte := string(r[:limite])
	if k := strings.LastIndexAny(corte, ".;"); k > limite/3 {
		return strings.TrimSpace(corte[:k+1])
	}
	if k := strings.LastIndex(corte, " "); k > 0 {
		corte = corte[:k]
	}
	return strings.TrimSpace(corte) + "…"
}

// ordenarCargos deixa os com mais informação primeiro (mantém a ordem do edital entre iguais).
func ordenarCargos(l []CargoInfo) {
	sort.SliceStable(l, func(i, j int) bool {
		pi := btoi(l[i].AtribFonte == "edital") + btoi(l[i].Vagas != "")
		pj := btoi(l[j].AtribFonte == "edital") + btoi(l[j].Vagas != "")
		return pi > pj
	})
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ---------- edital que não é concurso (seleção de alunos, sorteio de vagas em cursos) ----------

var (
	reSelecaoAlunos = regexp.MustCompile(`proeja|\bmatricula|\balunos?\b|\bestudantes?\b|\bdiscentes?\b|responsavel legal|menor de idade|renda (familiar|per capita)|ingresso (no|nos|em) curso|turmas? de|ano letivo|historico escolar`)
	reContratacao   = regexp.MustCompile(`remuneracao|vencimento basico|vencimentos|nomeacao|tomar posse|posse (no|do) cargo|estagio probatorio|cargo efetivo|provimento (de|do|dos) cargo|contratacao temporaria|lotacao|\bcargos?\b`)
)

// motivoNaoConcurso diz se o edital é de seleção de alunos (e não de contratação de profissionais).
func motivoNaoConcurso(texto string) string {
	t := normEdital(texto)
	aluno := len(reSelecaoAlunos.FindAllStringIndex(t, 400))
	trabalho := len(reContratacao.FindAllStringIndex(t, 400))
	// seleção de alunos: fala muito de matrícula/alunos e quase nada de cargo/remuneração/posse
	if aluno >= 30 && trabalho*15 < aluno {
		return "O edital é de seleção de ALUNOS (ingresso em curso), não de contratação de profissionais."
	}
	return ""
}

// removerNaoConcursos tira da lista os itens cujo edital mostrou que não são concursos.
func removerNaoConcursos(lista []*Concurso) []*Concurso {
	out := lista[:0]
	for _, c := range lista {
		if !c.naoEConcurso {
			out = append(out, c)
		}
	}
	return out
}

// ---------- cargos descritos nas páginas das fontes (ex.: matéria do JC Concursos) ----------

const versaoDetalhe = 2 // aumente para reler os detalhes guardados quando o leitor mudar

var (
	reCelulaFim   = regexp.MustCompile(`(?i)</t[dh]>`)
	reVagasCel    = regexp.MustCompile(`^\d{1,5}(\s*\+\s*cr)?$`)
	reValorCel    = regexp.MustCompile(`\d{1,3}(\.\d{3})*,\d{2}`)
	reBlocoFim    = regexp.MustCompile(`(?i)</(p|li|h[1-6]|div|tr|td|ul|ol)>|<br\s*/?>`)
	reTagQualquer = regexp.MustCompile(`(?s)<[^>]+>`)
	reLinhaVagas  = regexp.MustCompile(`(?i)^(.{4,220}?)\s*\(\s*(\d{1,5}|cadastro reserva|cr)\s*(?:\+\s*cr\s*)?(?:vagas?)?[^)]{0,40}\)\s*[;.,]?\s*(?:e|ou)?\s*$`)
	reLinhaVagas2 = regexp.MustCompile(`(?i)^(.{4,160}?)\s*[:–-]\s*(\d{1,5})\s*vagas?\b`)
	reEspecialid  = regexp.MustCompile(`(?i)\s*[–—-]?\s*(?:especialidade|área|area|habilita[çc][ãa]o)\s*:\s*`)
	reMarcadores  = regexp.MustCompile(`^[\s•·\-–—*➡️►▶✅✔️>]+`)
	reAtribLinha  = regexp.MustCompile(`^([^:]{4,230}):\s+(.{40,})$`)
	reRemuneracao = regexp.MustCompile(`(?i)r\$\s*(\d{1,3}(?:\.\d{3})*,\d{2})`)
)

// textoArtigo converte o HTML de uma matéria em linhas (um parágrafo/item por linha).
func textoArtigo(h string) string {
	h = reScript.ReplaceAllString(h, "")
	h = reStyle.ReplaceAllString(h, "")
	h = reCelulaFim.ReplaceAllString(h, " | ")
	h = reBlocoFim.ReplaceAllString(h, "\n")
	h = reTagQualquer.ReplaceAllString(h, "")
	h = html.UnescapeString(html.UnescapeString(h))
	h = strings.NewReplacer("\u0096", "–", "\u0097", "—", " ", " ").Replace(h)
	var out []string
	for _, l := range strings.Split(h, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// separarArea: "técnico de laboratório – especialidade: biologia marinha" -> ("Técnico de Laboratório", "Biologia marinha")
func separarArea(nome string) (string, string) {
	nome = strings.TrimSpace(reMarcadores.ReplaceAllString(nome, ""))
	if loc := reEspecialid.FindStringIndex(nome); loc != nil && loc[0] > 2 {
		base := strings.Trim(nome[:loc[0]], " –—-,")
		area := strings.Trim(nome[loc[1]:], " –—-,.;")
		return capitalizarCargo(base), maiusculaInicial(area)
	}
	return capitalizarCargo(strings.Trim(nome, " –—-,.;")), ""
}

func maiusculaInicial(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return ""
	}
	if strings.ToUpper(string(r)) == string(r) && len(r) > 4 {
		r = []rune(strings.ToLower(string(r)))
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// capitalizarCargo: "técnico de laboratório" -> "Técnico de Laboratório"
func capitalizarCargo(s string) string {
	orig := strings.Fields(s)
	ws := strings.Fields(strings.ToLower(s))
	romanos := map[string]bool{"i": true, "ii": true, "iii": true, "iv": true, "v": true, "vi": true}
	for i, w := range ws {
		if romanos[w] && i > 0 {
			ws[i] = strings.ToUpper(w)
			continue
		}
		// siglas escritas em maiúsculas no original (AMTI, TI, SAMU) continuam assim
		if i < len(orig) && len([]rune(orig[i])) <= 5 && len([]rune(orig[i])) >= 2 && strings.ToUpper(orig[i]) == orig[i] && strings.ToLower(orig[i]) != orig[i] && strings.ToUpper(s) != s {
			ws[i] = orig[i]
			continue
		}
		if i > 0 && conectoresCargo[semAcento(w)] {
			continue
		}
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		ws[i] = string(r)
	}
	return strings.Join(ws, " ")
}

// cargosDoTextoFonte acha na matéria: a lista de cargos (com especialidade e vagas),
// as atribuições ("CARGO: faz isso e aquilo") e as remunerações de cada cargo.
func cargosDoTextoFonte(txt string) []CargoInfo {
	if txt == "" {
		return nil
	}
	linhas := strings.Split(txt, "\n")
	var out []CargoInfo
	visto := map[string]bool{}
	// 1) tabelas "Cargo | Vagas | Salário" (com o nível do título logo acima: "Ensino Médio e Técnico")
	nivelAtual := ""
	for _, l := range linhas {
		if !strings.Contains(l, "|") {
			if m := reNivelProsa.FindString(l); m != "" && len(l) < 60 {
				nivelAtual = maiusculaInicial(strings.TrimSpace(l))
			}
			continue
		}
		cel := strings.Split(l, "|")
		for i := range cel {
			cel[i] = strings.TrimSpace(cel[i])
		}
		nome := cel[0]
		k := semAcento(nome)
		reconhecido := cabecaCargo(k) || cargoNaBase(nome) != nil || strings.Contains(k, "especialidade")
		// linha de tabela com vagas E salário é cargo mesmo sem estar na base (ex.: "Turismólogo | CR | 1.915,35")
		temNumeros := len(cel) >= 3 && reValorCel.MatchString(l) && (reVagasCel.MatchString(semAcento(cel[1])) || strings.EqualFold(cel[1], "CR"))
		if len(k) < 4 || !nomeCargoValido(nome) || strings.HasPrefix(k, "cargo") || len(strings.Fields(k)) > 9 || (!reconhecido && !temNumeros) {
			continue
		}
		ci := CargoInfo{Nome: strings.TrimSpace(nome)}
		for _, x := range cel[1:] {
			kx := semAcento(x)
			switch {
			case ci.Vagas == "" && (reVagasCel.MatchString(kx) || kx == "cr" || strings.HasPrefix(kx, "cadastro")):
				ci.Vagas = strings.ToUpper(x)
				if strings.HasPrefix(kx, "cadastro") {
					ci.Vagas = "CR"
				}
			case ci.Salario == "" && reValorCel.MatchString(x):
				v := reValorCel.FindString(x)
				if valorReais(v) >= 500 {
					ci.Salario = "R$ " + v
				}
			case ci.Carga == "" && reCarga.MatchString(x):
				ci.Carga = reCarga.FindStringSubmatch(x)[1] + "h semanais"
			case ci.Requisito == "" && reReqInicio.MatchString(x) && len(x) < 200:
				ci.Requisito, ci.ReqFonte = x, "fonte"
			}
		}
		if ci.Requisito == "" && nivelAtual != "" {
			ci.Requisito, ci.ReqFonte = nivelAtual, "fonte"
		}
		base, area := separarArea(ci.Nome)
		if area != "" {
			ci.Nome, ci.Area = base+" – "+area, area
		} else {
			ci.Nome = capitalizarCargo(ci.Nome)
		}
		if ck := semAcento(ci.Nome); !visto[ck] && (ci.Vagas != "" || ci.Salario != "") {
			visto[ck] = true
			out = append(out, ci)
		}
	}
	// 2) listas "cargo – especialidade: X (N vagas)"
	for _, l := range linhas {
		l = strings.TrimSpace(reMarcadores.ReplaceAllString(l, ""))
		var nome, vagas string
		if m := reLinhaVagas.FindStringSubmatch(l); m != nil {
			nome, vagas = m[1], m[2]
		} else if m := reLinhaVagas2.FindStringSubmatch(l); m != nil {
			nome, vagas = m[1], m[2]
		} else {
			continue
		}
		k := semAcento(nome)
		if !cabecaCargo(k) && !strings.Contains(k, "especialidade") && cargoNaBase(nome) == nil {
			continue
		}
		if reVerboAtrib.MatchString(k) && !strings.Contains(k, "especialidade") {
			continue // frase, não nome de cargo
		}
		base, area := separarArea(nome)
		if len([]rune(base)) > 70 || base == "" {
			continue
		}
		ci := CargoInfo{Nome: base, Area: area, Vagas: strings.ToUpper(strings.TrimLeft(vagas, "0"))}
		if strings.Contains(semAcento(ci.Vagas), "cadastro") {
			ci.Vagas = "CR"
		}
		if area != "" {
			a := area
			if len([]rune(a)) > 90 {
				a = string([]rune(a)[:90]) + "…"
			}
			ci.Nome = base + " – " + a
		}
		chave := semAcento(ci.Nome)
		if visto[chave] {
			continue
		}
		visto[chave] = true
		out = append(out, ci)
		if len(out) >= 60 {
			break
		}
	}
	if len(out) == 0 {
		// matéria em texto corrido: "funções de coveiro (1 vaga), jardineiro (2) e operador de máquinas (3)"
		out = cargosEmProsa(txt)
	}
	if len(out) == 0 {
		return nil
	}
	// atribuições: "TÉCNICO DE LABORATÓRIO – ESPECIALIDADE: BIOLOGIA MARINHA: Colaborar..."
	for _, l := range linhas {
		m := reAtribLinha.FindStringSubmatch(l)
		if m == nil {
			// o nome pode ter ":" dentro ("ESPECIALIDADE: X: texto"): tenta o último ":" antes do texto
			continue
		}
		cab, corpo := m[1], m[2]
		if k := strings.LastIndex(corpo[:min(len(corpo), 200)], ": "); k > 0 && maiusculasDemais(corpo[:k], 60) {
			cab, corpo = cab+": "+corpo[:k], corpo[k+2:]
		}
		if !maiusculasDemais(cab, 60) || !reVerboAtrib.MatchString(semAcento(corpo[:min(len(corpo), 80)])) {
			continue
		}
		bc, ac := separarArea(cab)
		kb, ka := semAcento(bc), semAcento(ac)
		for i := range out {
			ob, oa := separarArea(strings.Replace(out[i].Nome, " – ", " – especialidade: ", 1))
			if out[i].Area == "" {
				ob, oa = out[i].Nome, ""
			}
			if semAcento(ob) != kb {
				continue
			}
			if oa != "" && ka != "" && !strings.HasPrefix(semAcento(out[i].Area), ka[:min(len(ka), 25)]) {
				continue
			}
			if out[i].Atribuicoes == "" {
				out[i].Atribuicoes, out[i].AtribFonte = resumirFrases(corpo, 420), "fonte"
			}
		}
	}
	// remunerações: "técnico de laboratório: R$ 6.264,04"
	for _, l := range linhas {
		mv := reRemuneracao.FindStringSubmatch(l)
		if mv == nil {
			continue
		}
		kl := semAcento(l)
		for i := range out {
			b := semAcento(strings.SplitN(out[i].Nome, " – ", 2)[0])
			if out[i].Salario == "" && strings.HasPrefix(kl, b) {
				out[i].Salario = "R$ " + mv[1]
			}
		}
	}
	return out
}

var (
	reItemProsa  = regexp.MustCompile(`([A-Za-zÀ-ÿ/“”"'.\- ]{3,90}?)\s*\(\s*(\d{1,4})\s*(?:vagas?)?\s*\)`)
	reSepProsa   = regexp.MustCompile(`(?i)(,|;|:|\be\b|\bou\b|fun[çc][õo]es de|fun[çc][ãa]o de|cargos? de|carreiras? de|emprego de|vagas? (?:para|de)|para|às|aos|como)\s+`)
	reNivelProsa = regexp.MustCompile(`(?i)(ensino (fundamental|m[ée]dio|superior)( completo| incompleto)?|forma[çc][ãa]o (de|em) ensino superior|n[íi]vel (fundamental|m[ée]dio|superior|t[ée]cnico)|curso t[ée]cnico|gradua[çc][ãa]o em [a-zà-ú ]{3,40})`)
	reCNH        = regexp.MustCompile(`(?i)\s+(cnh|carteira de habilita)\b.*$`)
	reCorteNome  = regexp.MustCompile(`(?i)\s+(cnh|nas|na|no|com|que|exige|categoria|categorias|para|em|de nível)\b.*$`)
)

func cargosEmProsa(txt string) []CargoInfo {
	var out []CargoInfo
	visto := map[string]bool{}
	for _, par := range strings.Split(txt, "\n") {
		for _, frase := range strings.Split(par, ". ") {
			ms := reItemProsa.FindAllStringSubmatchIndex(frase, -1)
			if len(ms) == 0 {
				continue
			}
			nivel := ""
			if m := reNivelProsa.FindString(frase); m != "" {
				nivel = maiusculaInicial(m)
			}
			salario := ""
			if mv := reRemuneracao.FindAllStringSubmatch(frase, -1); len(mv) == 1 {
				salario = "R$ " + mv[0][1]
			}
			for _, m := range ms {
				bruto := reCNH.ReplaceAllString(frase[m[2]:m[3]], "")
				// fica só o pedaço depois do último separador ("candidatos ... às funções de coveiro" -> "coveiro")
				locs := reSepProsa.FindAllStringIndex(bruto, -1)
				if len(locs) > 0 {
					bruto = bruto[locs[len(locs)-1][1]:]
				}
				bruto = reCorteNome.ReplaceAllString(strings.Trim(bruto, " “”\"'.-"), "")
				nome := capitalizarCargo(strings.TrimSpace(bruto))
				k := semAcento(nome)
				if len(k) < 4 || visto[k] || !nomeCargoValido(nome) {
					continue
				}
				if !cabecaCargo(k) && cargoNaBase(nome) == nil {
					continue
				}
				visto[k] = true
				ci := CargoInfo{Nome: nome, Vagas: strings.TrimLeft(frase[m[4]:m[5]], "0")}
				if nivel != "" {
					ci.Requisito, ci.ReqFonte = nivel, "fonte"
				}
				if salario != "" && len(ms) == 1 {
					ci.Salario = salario
				}
				out = append(out, ci)
			}
		}
	}
	return out
}

var (
	reSepCargo   = regexp.MustCompile(`\s+[-–—]\s+`)
	reNivelSecao = regexp.MustCompile(`^(ensino|nivel|niveis|escolaridade|cargos? de nivel|vagas? de nivel)\b`)
	reReqLixo    = regexp.MustCompile(`^(concurso |informac(ao|oes) do concurso|cargos e vagas|veja |confira |clique)|cargos e vagas de nivel`)
)

// normalizarNomeCargo: " - " vira " – " e partes em MAIÚSCULAS ficam só com a inicial ("GESTÃO CONTÁBIL" -> "Gestão Contábil")
func normalizarNomeCargo(n string) string {
	partes := reSepCargo.Split(strings.TrimSpace(n), -1)
	for i, p := range partes {
		letras := 0
		for _, r := range p {
			if unicode.IsLetter(r) {
				letras++
			}
		}
		if letras > 4 && strings.ToUpper(p) == p {
			partes[i] = capitalizarCargo(p)
		}
	}
	return strings.Join(partes, " – ")
}

// tituloDeSecao: "Ensino Superior", "Nível Médio", "Banestes – Nível Médio e Técnico" são títulos de tabela, não cargos
func tituloDeSecao(n string) bool {
	partes := strings.Split(n, " – ")
	for i, p := range partes {
		if reNivelSecao.MatchString(semAcento(strings.TrimSpace(p))) {
			if i == 0 {
				return true
			}
			// "X – Nível Médio": título se X não for um cargo
			x := semAcento(partes[0])
			return !cabecaCargo(x) && cargoNaBase(partes[0]) == nil
		}
	}
	return false
}

// requisitoLixo: títulos de notícia que entraram no lugar do requisito ("Concurso Banestes: cargos e vagas de nível superior")
func requisitoLixo(r string) bool {
	return r != "" && reReqLixo.MatchString(semAcento(strings.TrimSpace(r)))
}
