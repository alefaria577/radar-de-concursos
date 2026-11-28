package main

import (
	"regexp"
	"strings"
)

// Áreas de atuação (filtro "Área de atuação").
//
// Regras:
//   - a área vem do ÓRGÃO (título/órgão: "Polícia Militar", "Banco", "Câmara") e dos CARGOS (todos os cargos
//     conhecidos: do edital, das fontes e da previsão), nunca do texto de descrição/notícia;
//   - a comparação é por PALAVRA (começo de palavra), para "soldados" não virar "dados" (TI) etc.;
//   - termos de cargo valem só nos nomes dos cargos (e na parte do título depois do " – "), para
//     "Secretaria da Saúde" não virar "Administrativa" por causa de "secretaria".
// Recalculada sempre no fim de montarResumo (para todos os concursos, com ou sem edital).

type regraArea struct {
	nome   string
	orgao  []string // termos procurados no nome do órgão / título
	cargos []string // termos procurados nos nomes dos cargos
}

var regrasAreas = []regraArea{
	{"Saúde",
		[]string{"hospital", "saude", "ebserh", "hc ", "hcfmusp", "hcpa", "santa casa", "sesau", "sesab", "sesa ", "ses ", "emserh", "funsau", "ghc ", "grupo hospitalar", "fhemig", "samu", "upa ", "policlinica", "hemo", "fundacao municipal de saude", "consorcio intermunicipal de saude", "cisamavi"},
		[]string{"medic", "enfermeir", "enfermagem", "fisioterap", "odontolog", "dentista", "cirurgiao", "farmac", "psicolog", "nutricion", "fonoaudiolog", "biomedic", "radiolog", "agente comunitario de saude", "agente de saude", "endemias", "saude", "terapeuta ocupacional", "socorrista", "maqueiro", "analises clinicas", "patologia", "vigilancia sanitaria", "sanitarista", "auxiliar de consultorio", "protetico", "protese dentaria", "instrumentador", "necropsia", "bioquimic", "optometr", "obstetr", "pediatr", "psiquiatr", "ortoped", "anestesi", "cardiolog", "ginecolog", "clinico geral", "medicina"}},
	{"Educação",
		[]string{"educacao", "escola", "colegio", "universidade", "instituto federal", "faculdade", "seduc", "sedf", "see ", "sme ", "fatec", "ceeteps", "centro paula souza", "creche", "ensino"},
		[]string{"professor", "docente", "pedagog", "educador", "monitor escolar", "monitor de educacao", "monitor de creche", "monitor de alunos", "monitor de transporte escolar", "auxiliar de desenvolvimento infantil", "auxiliar de vida escolar", "auxiliar de classe", "auxiliar de creche", "auxiliar escolar", "agente escolar", "agente de apoio escolar", "agente educacional", "agente de educacao", "agente de inclusao escolar", "inspetor de alunos", "secretario escolar", "secretario de escola", "diretor de escola", "vice diretor", "coordenador pedagogico", "orientador educacional", "supervisor escolar", "supervisor de ensino", "supervisor de educacao", "merendeir", "cuidador de alunos", "cuidador de criancas", "interprete de libras", "tradutor e interprete", "tecnico em assuntos educacionais", "assistente de alunos", "psicopedagog", "atendente de educacao", "atendente de desenvolvimento educacional", "especialista em educacao", "analista educacional", "peb "}},
	{"Segurança Pública",
		[]string{"policia", "bombeiro", "pm ", "pc ", "pmerj", "pmesp", "gcm", "guarda municipal", "guarda civil", "guarda de ", "seguranca publica", "sejus", "seap", "sap ", "penitenciari", "prf", "pf ", "funac", "socioeducativ", "fundacao casa", "cbm"},
		[]string{"soldado ", "soldados ", "policial", "delegado", "investigador", "escrivao de policia", "escrivao policial", "agente de policia", "perito", "papiloscop", "guarda municipal", "guarda civil", "guarda ", "agente penitenciari", "policia", "agente socioeducativ", "socioeducador", "agente de seguranca penitenciaria", "bombeiro", "oficial da policia", "oficial bombeiro", "aluno oficial", "agente de transito", "medico legista", "inspetor de policia", "oficial investigador", "agente de custodia"}},
	{"Jurídica e Tribunais",
		[]string{"tribunal de justica", "tribunal regional", "tribunal superior", "justica", "tj ", "tjm", "trf", "trt", "tre ", "stj", "stf", "tst", "tse", "stm", "ministerio publico", "mp ", "mpe", "mpu", "mpf", "mpt", "mpm", "mpdft", "defensoria", "dpe", "dpu", "procuradoria", "pge", "pgm", "pgr", "agu", "magistratura"},
		[]string{"advogado", "procurador", "subprocurador", "juiz", "promotor", "defensor", "oficial de justica", "analista judiciari", "tecnico judiciari", "auxiliar judiciari", "escrevente", "analista juridico", "assessor juridico", "assistente juridico", "analista de promotoria", "oficial de promotoria", "auxiliar de promotoria", "agente de policia judicial", "conciliador", "direito"}},
	{"Fiscal e Controle",
		[]string{"tribunal de contas", "tce", "tcm", "tcu", "receita", "sefaz", "sefin", "fazenda", "cgu", "controladoria", "fisco", "procon", "defesa do consumidor"},
		[]string{"auditor", "fiscal", "controlador", "controle interno", "controle externo", "contador", "contabil", "contabilidade", "tributari", "fazendari", "tributos", "rendas", "analista de financas", "financas e controle", "economista", "tesoureiro", "orcamento"}},
	{"Bancária",
		[]string{"banco", "caixa economica", "caixa ", "bb ", "banestes", "banpara", "banrisul", "bnb", "brb", "basa", "bndes", "bacen", "banese", "banseg", "sicredi", "cooperativa de credito"},
		[]string{"tecnico bancario", "caixa executivo", "bancari", "securitari"}},
	{"Tecnologia (TI)",
		[]string{"dataprev", "serpro", "prodesp", "prodemge", "celepar", "processamento de dados", "tecnologia da informacao", "prodam", "procergs", "empresa de tecnologia"},
		[]string{"tecnologia da informacao", "tecnologia de informacao", "ti ", "infraestrutura de ti", "informatica", "programador", "programacao", "desenvolvimento de sistemas", "desenvolvedor", "analista de sistemas", "analise de sistemas", "sistemas de informacao", "suporte tecnico", "suporte de informatica", "suporte ao usuario", "suporte e infraestrutura", "redes de computadores", "banco de dados", "ciencia de dados", "cientista de dados", "engenheiro de software", "engenharia de software", "seguranca da informacao", "computacao", "tecnico em computacao", "analista de suporte", "administrador de banco", "administrador de redes", "infraestrutura de redes", "telecomunicac", "governanca de ti", "dados e pesquisas", "analista de dados", "inteligencia artificial", "web designer", "designer grafico", "ux "}},
	{"Engenharia e Obras",
		[]string{"der ", "dnit", "obras", "infraestrutura", "dersa", "departamento de estradas", "departamento de edificacoes"},
		[]string{"engenheir", "engenharia", "arquitet", "urbanista", "topograf", "agrimens", "desenhista", "projetista", "tecnico em edificacoes", "tecnico de edificacoes", "mestre de obras", "encarregado de obras", "fiscal de obras", "tecnico em estradas", "geolog", "cartograf", "geoprocessamento", "seguranca do trabalho", "tecnico em eletrotecnica", "tecnico em mecanica", "tecnico em eletronica", "tecnico em agrimensura", "orcamentista", "edificacoes"}},
	{"Legislativa",
		[]string{"camara", "assembleia", "senado", "alesp", "alerj", "alepa", "almg", "alego", "ale ", "al mt", "almt", "alba", "alesc", "alems", "alepe", "alece", "alern", "alap", "aleam", "alepi", "alema", "aleac", "alero", "alerr", "aleto", "alese", "alpb", "cldf", "legislativ"},
		[]string{"legislativ", "consultor legislativo", "policial legislativo", "vereador"}},
	{"Militar",
		[]string{"marinha", "exercito", "aeronautica", "forcas armadas", "fab ", "eear", "espcex", "esa ", "afa ", "escola naval", "colegio naval", "cfn", "comando da"},
		[]string{"sargento", "marinheiro", "fuzileiro", "taifeiro", "cabo ", "oficial temporari", "servico militar", "militar temporari", "cadete do exercito", "cadete da aeronautica"}},
	{"Assistência Social",
		[]string{"assistencia social", "desenvolvimento social", "cras", "creas", "conselho tutelar", "acao social", "promocao social", "bem estar social"},
		[]string{"assistente social", "servico social", "educador social", "orientador social", "cuidador social", "conselheiro tutelar", "assistencia social", "entrevistador social", "visitador social", "monitor social", "cuidador de idosos", "cuidador"}},
	{"Meio Ambiente e Agro",
		[]string{"meio ambiente", "ambiental", "ibama", "icmbio", "inea", "inema", "cetesb", "ima ", "idaf", "emater", "embrapa", "agropecuari", "semma", "sema ", "femarh", "idr ", "iema", "fepam", "naturatins", "semad", "ipaam", "recursos hidricos", "agricultura", "defesa agropecuaria", "adab", "adagri", "itesp", "florestal"},
		[]string{"ambiental", "meio ambiente", "agronom", "agricola", "veterinari", "florestal", "zootecn", "agropecuari", "biolog", "extensionista", "recursos hidricos", "engenheiro de pesca", "oceanograf", "agrimensura rural", "tecnico agricola", "fiscal agropecuari", "guarda parque", "guarda ambiental", "jardinagem", "viveirista"}},
	{"Operacional",
		nil,
		[]string{"servicos gerais", "motorista", "operador de maquina", "operador de motoniveladora", "operador de retro", "gari", "pedreiro", "vigia", "vigilante", "zelador", "eletricista", "mecanico", "jardineiro", "coveiro", "sepultador", "servente", "bracal", "borracheiro", "carpinteiro", "encanador", "apoio operacional", "operario", "limpeza", "higienizacao", "auxiliar operacional", "agente operacional", "tratorista", "pintor", "soldador", "serralheiro", "marceneiro", "ajudante", "coletor", "copeir", "cozinheir", "lavadeira", "costureira", "porteiro", "calceteiro", "leiturista", "operador de tratamento", "operador de eta", "operador de ete", "operador de estacao", "operador de saneamento", "agente de saneamento", "trabalhador", "artifice", "oficial de manutencao", "oficial de conservacao", "auxiliar de manutencao", "tecnico de manutencao", "mecanico", "lubrificador", "almoxarife", "auxiliar de cozinha", "condutor", "operador de transporte", "operador de trem", "agente de estacao", "operador metro"}},
	{"Administrativa",
		[]string{"saeb", "seplag", "eppgg", "sead ", "secretaria de administracao", "secretaria da administracao", "gestao publica", "abdi", "inss", "seguro social", "previdencia", "iprev", "ipsm", "iprem", "detran"},
		[]string{"administrativ", "administrador", "administracao", "secretari", "recepcionista", "almoxarif", "telefonista", "digitador", "atendente", "escriturario", "auxiliar de escritorio", "oficial de escola", "agente publico", "arquivista", "arquivologia", "tesoureiro", "assessor", "ouvidor", "analista de gestao", "gestao", "recursos humanos", "gestao de pessoas", "comprador", "compras", "licitac", "agente de servicos publicos", "agente de servico publico", "assistente tecnico", "tecnico administrativo", "assistente em administracao", "auxiliar em administracao", "agente de atendimento", "analista de planejamento", "planejamento", "bibliotecari", "biblioteconomia", "jornalista", "comunicacao social", "analista de comunicacao", "relacoes publicas", "estatistic", "economista", "agente de pesquisa", "recenseador", "previdenciari", "seguro social", "gestor", "especialista em politicas publicas", "vistoriador", "assistente de transito", "analista de transito"}},
	{"Conselhos Profissionais",
		[]string{"conselho regional", "conselho federal", "crea", "cref", "crm", "coren", "crc ", "crf", "cro ", "cra ", "cau ", "crp", "crbio", "crefito", "cremer", "cremesp", "cremern", "core ", "crn", "crt ", "crmv", "crq", "cress", "crefono", "cofen", "corecon", "confea", "cfm ", "cfc ", "cfo "},
		[]string{"fiscal do conselho", "agente de orientacao e fiscalizacao"}},
	{"Saneamento e Água",
		[]string{"saae", "samae", "semae", "sabesp", "saneamento", "agua e esgoto", "aguas e esgoto", "dae ", "daae", "daee", "casan", "compesa", "copasa", "embasa", "sanasa", "cagece", "caesb", "sanepar", "corsan", "cedae", "saneago", "caerd", "cosanpa", "agespisa", "deso", "caern", "cagepa", "casal", "cesan", "sanesul", "saneatins", "caema", "cosama", "caer ", "caesa", "samasa", "sama ", "semasa", "emasa", "sanep", "saema", "saec "},
		[]string{"operador de eta", "operador de ete", "operador de saneamento", "agente de saneamento", "tecnico em saneamento", "auxiliar de saneamento", "agente de agua", "operador de estacao de tratamento", "operador de tratamento de agua"}},
	{"Estágio",
		[]string{"estagio", "estagiario"},
		[]string{"estagio", "estagiari"}},
}

var reSiglaEnsino = regexp.MustCompile(`\b(if[a-z]{1,10}|uf[a-z]{1,5}|unifesp|unicamp|unesp|usp|uerj|uece|uneb|uem|uel|unb|udesc|uespi|uepa|uepb|uern|uema|unemat|unimontes|cefet[a-z]*)\b`)

// textoPalavras: sem acento, minúsculas, só letras/números separados por um espaço, com espaço nas pontas.
func textoPalavras(s string) string {
	s = semAcento(s)
	var b strings.Builder
	b.WriteByte(' ')
	espaco := true
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			espaco = false
		} else if !espaco {
			b.WriteByte(' ')
			espaco = true
		}
	}
	if !espaco {
		b.WriteByte(' ')
	}
	return b.String()
}

// temPalavra: o termo aparece no começo de uma palavra ("bombeiro" acha "bombeiros"; "dados" não acha "soldados").
// Termo com espaço no fim ("ti ", "pm ") precisa ser a palavra inteira.
func temPalavra(t string, termos []string) bool {
	for _, x := range termos {
		if strings.Contains(t, " "+x) {
			return true
		}
	}
	return false
}

func definirAreas(c *Concurso) {
	base, cargoTit := c.Titulo, ""
	if p := strings.SplitN(c.Titulo, " – ", 2); len(p) == 2 {
		base, cargoTit = p[0], p[1]
	}
	orgao := textoPalavras(base + " " + c.Orgao)
	var nomes []string
	for _, ci := range c.CargosInfo {
		nomes = append(nomes, ci.Nome)
	}
	for _, n := range c.Cargos {
		if nomeCargoValido(n) && !strings.Contains(semAcento(n), "diversos") {
			nomes = append(nomes, n)
		}
	}
	cargos := textoPalavras(cargoTit + " | " + strings.Join(nomes, " | "))
	var areas []string
	add := func(a string) {
		for _, x := range areas {
			if x == a {
				return
			}
		}
		areas = append(areas, a)
	}
	// primeiro as áreas do órgão (definem a cor do cartão), depois as dos cargos
	for _, r := range regrasAreas {
		if temPalavra(orgao, r.orgao) {
			add(r.nome)
		}
	}
	// instituições de ensino por sigla (UFPE, IFSP, Unicamp, Cefet...)
	if reSiglaEnsino.MatchString(orgao) {
		add("Educação")
	}
	// "Polícia Militar" / "Corpo de Bombeiros Militar" são Segurança Pública, não Forças Armadas
	if strings.Contains(orgao, " militar") && !strings.Contains(orgao, " policia militar") && !strings.Contains(orgao, " bombeiro") &&
		!strings.Contains(orgao, " justica militar") && !strings.Contains(orgao, " tjm") && !strings.Contains(orgao, " pm") {
		add("Militar")
	}
	for _, r := range regrasAreas {
		if temPalavra(cargos, r.cargos) {
			add(r.nome)
		}
	}
	// área de cada cargo (para o cartão mostrar primeiro os cargos da área filtrada)
	for i := range c.CargosInfo {
		t := textoPalavras(c.CargosInfo[i].Nome)
		var l []string
		for _, r := range regrasAreas {
			if temPalavra(t, r.cargos) {
				l = append(l, r.nome)
			}
		}
		c.CargosInfo[i].Areas = l
	}
	if len(areas) == 0 {
		o := semAcento(c.Orgao + " " + c.Titulo)
		if strings.Contains(o, "prefeitura") || strings.Contains(o, "municipio") || strings.Contains(o, "consorcio") {
			areas = []string{"Diversas áreas"}
		} else {
			areas = []string{"Outras áreas"}
		}
	}
	c.Areas = areas
}
