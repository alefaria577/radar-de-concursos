package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Concursos CONFIRMADOS (ainda sem edital / sem data de inscrição): Autorizado, Banca definida, Confirmado...
// Fontes: JC Concursos (listas "previstos" e "autorizados" por estado) e Central de Concursos.

// Fases, da mais próxima do edital para a mais distante.
var ordemFase = map[string]int{"Banca definida": 0, "Edital iminente": 1, "Autorizado": 2, "Confirmado": 3, "Solicitado": 4, "Previsto": 5}

var explicaFase = map[string]string{
	"Edital iminente": "Notícias indicam que o edital está para sair (em ajustes finais, publicação iminente). Ainda sem datas.",
	"Banca definida":  "A banca organizadora já foi escolhida ou contratada. É o sinal mais forte de que o edital sai em breve. Ainda sem datas.",
	"Autorizado":      "O concurso foi autorizado oficialmente (portaria, decreto ou lei). O edital costuma sair em alguns meses. Ainda sem datas.",
	"Confirmado":      "O órgão anunciou que vai fazer o concurso, mas o edital ainda não saiu. Ainda sem datas.",
	"Solicitado":      "O órgão fez o pedido oficial para abrir o concurso e aguarda aprovação. Ainda sem datas.",
	"Previsto":        "Há expectativa ou estudos para um novo concurso, sem pedido ou autorização oficial. Ainda sem datas.",
}

var (
	reJCNome       = regexp.MustCompile(`(?s)<a href="(/concurso/[^"]+)"><h2[^>]*>(.*?)<span class="badge[^"]*">([^<]*)</span>`)
	reJCNoticia    = regexp.MustCompile(`(?s)<a href="(/noticia/[^"]+?-(\d+))"[^>]*class="preview_concurso"[^>]*>(.*?)</a>`)
	reJCBadges     = regexp.MustCompile(`(?s)<span class="salario_vaga_badge[^"]*">(.*?)</span>`)
	reJCNiveis     = regexp.MustCompile(`Ensino (Fundamental|Médio|Técnico|Superior)`)
	reBancaDef     = regexp.MustCompile(`banca (definida|contratada|escolhida|e definida|é definida|foi definida|vencedora)|definida (a )?banca|contratada (a )?banca|contrato com (a )?banca|assinado contrato|assina contrato|contrata banca|escolhe banca|(banca|organizadora) (sera|será) (a |o )?[A-Z]`)
	reIminente     = regexp.MustCompile(`(?i)edital (iminente|em breve|nos proximos dias|nos próximos dias|em ajustes|em fase final|deve sair|pode sair|ja pode sair|já pode sair|sai em|previsto para)|publica[cç][aã]o iminente|ajustes finais|edital ainda em`)
	reAutorizado   = regexp.MustCompile(`(?i)autoriza|autorizad|sanciona|sancionad|portaria .*vagas|aprovad[oa] (o |a )?(lei|projeto|concurso|novo)`)
	reSolicitado   = regexp.MustCompile(`(?i)solicita|pedido (de|para) (novo )?concurso|pede (novo )?concurso`)
	reConfirmado   = regexp.MustCompile(`(?i)confirma|anuncia|vai realizar|terá novo|tera novo|comissão (formada|organizadora)|comissao (formada|organizadora)|formada (a )?comiss|escolha da banca|licita[cç][aã]o|(sele[cç][aã]o|concurso) em breve|novo concurso em breve|banca em breve|pode ser definida`)
	reNegativoPrev = regexp.MustCompile(`(?i)suspens|cancelad|cancela|adiad|impugna|anulad|negad|nega |indeferid|revogad|resultado final|homolog|gabarito|convoca|nomea|inscri[cç][oõ]es (abertas|encerra|prorroga)|inscreve|abre inscri|publicado edital|edital publicado|publica edital|sai edital`)
)

// faseDaManchete classifica a fase pela notícia mais recente do concurso.
func faseDaManchete(m string, padrao string) string {
	switch {
	case reBancaDef.MatchString(m) || reBancaDef.MatchString(semAcento(m)):
		return "Banca definida"
	case reIminente.MatchString(m):
		return "Edital iminente"
	case reAindaNaoAutorizado.MatchString(semAcento(m)):
		return "Solicitado"
	case reAutorizado.MatchString(m):
		return "Autorizado"
	case reSolicitado.MatchString(m):
		return "Solicitado"
	case reConfirmado.MatchString(m):
		return "Confirmado"
	}
	return padrao
}

// coletarConfirmados lê as listas de concursos previstos/autorizados.
func coletarConfirmados(prog func(string)) ([]*Concurso, error) {
	prog("Lendo concursos confirmados (ainda sem edital)...")
	var mu sync.Mutex
	var todos []*Concurso
	var erros []string
	ufs := append([]string{"nacional"}, siglasUF()...)
	type tarefa struct{ tipo, uf string }
	var tarefas []tarefa
	for _, u := range ufs {
		tarefas = append(tarefas, tarefa{"previstos", u}, tarefa{"autorizados", u})
	}
	idMax := 0
	paralelo(tarefas, 6, func(t tarefa) {
		caminho := strings.ToLower(t.uf)
		if t.uf == "nacional" {
			caminho = "nacional"
		}
		uf := strings.ToUpper(t.uf)
		if t.uf == "nacional" {
			uf = "BR"
		}
		var l []*Concurso
		mx := 0
		for pg := 1; pg <= 6; pg++ {
			u := jcBase + "/concursos/" + t.tipo + "/" + caminho
			if pg > 1 {
				u += fmt.Sprintf("?page=%d", pg)
			}
			h, err := baixar(u)
			if err != nil {
				if pg == 1 {
					mu.Lock()
					erros = append(erros, err.Error())
					mu.Unlock()
				}
				break
			}
			lp, m := parseJCPrevistos(h, uf, t.tipo == "autorizados")
			l = append(l, lp...)
			if m > mx {
				mx = m
			}
			if !strings.Contains(h, fmt.Sprintf("?page=%d", pg+1)) {
				break
			}
		}
		mu.Lock()
		todos = append(todos, l...)
		if mx > idMax {
			idMax = mx
		}
		mu.Unlock()
	})
	// só notícias recentes (os ids das notícias do JC crescem ~650 por mês): últimos ~7 meses
	var recentes []*Concurso
	for _, c := range todos {
		if c.idNoticia > 0 && c.idNoticia >= idMax-4500 {
			recentes = append(recentes, c)
		}
	}
	// Central de Concursos (curadoria com a fase explícita)
	cc, errCC := coletarCentral()
	if errCC != nil {
		erros = append(erros, errCC.Error())
	}
	// lê a matéria de cada um (cargos anunciados, banca, cidade e como foi o último concurso)
	var comSinal []*Concurso
	for _, c := range recentes {
		if c.Fase != "Previsto" {
			comSinal = append(comSinal, c)
		}
	}
	lerNoticiasJC(comSinal, prog)
	recentes = append(recentes, cc...)
	if len(recentes) == 0 {
		if len(erros) > 0 {
			return nil, fmt.Errorf("%s", erros[0])
		}
		return nil, fmt.Errorf("nenhum concurso confirmado encontrado")
	}
	return recentes, nil
}

func siglasUF() []string {
	var l []string
	for u := range nomesUF {
		if u != "BR" {
			l = append(l, u)
		}
	}
	sort.Strings(l)
	return l
}

func parseJCPrevistos(h, uf string, autorizados bool) ([]*Concurso, int) {
	var out []*Concurso
	idMax := 0
	blocos := strings.Split(h, `<div class="row border-bottom py-3">`)
	for _, b := range blocos[1:] {
		m := reJCNome.FindStringSubmatch(b)
		if m == nil {
			continue
		}
		nome := limpar(m[2])
		status := limpar(m[3])
		c := &Concurso{Titulo: nome, Orgao: nome, UF: uf, fonte: "prev-jc"}
		if uf != "BR" {
			c.Estados = []string{uf}
		}
		c.Fontes = []Fonte{{Nome: "JC Concursos (previstos)", URL: jcBase + m[1]}}
		padrao := "Previsto"
		if autorizados || strings.Contains(semAcento(status), "autoriz") {
			padrao = "Autorizado"
		}
		if n := reJCNoticia.FindStringSubmatch(b); n != nil {
			c.idNoticia, _ = strconv.Atoi(n[2])
			if c.idNoticia > idMax {
				idMax = c.idNoticia
			}
			c.FaseTexto = limpar(n[3])
			c.FaseLink = jcBase + n[1]
			if reNegativoPrev.MatchString(c.FaseTexto) {
				continue // já tem edital, foi suspenso/cancelado: não é "confirmado"
			}
			c.Fase = faseDaManchete(c.FaseTexto, padrao)
		} else {
			c.Fase = padrao
		}
		for _, nv := range reJCNiveis.FindAllStringSubmatch(b, -1) {
			c.Niveis = juntarUnicos(c.Niveis, nv[1])
		}
		for _, bd := range reJCBadges.FindAllStringSubmatch(b, -1) {
			t := limpar(bd[1])
			if i := strings.Index(t, "vagas"); i > 0 {
				campos := strings.Fields(t[:i])
				if len(campos) > 0 {
					c.Vagas = campos[len(campos)-1]
				}
			}
			if i := strings.Index(t, "Até"); i >= 0 {
				v := strings.Fields(t[i+len("Até"):])
				if len(v) > 0 {
					c.Salario = "Até R$ " + v[0]
				}
			}
		}
		out = append(out, c)
	}
	return out, idMax
}

// ---------- Central de Concursos (site Nuxt: dados no JSON da página) ----------

const centralBase = "https://centraldeconcursos.com.br"

var reNuxtDados = regexp.MustCompile(`(?s)<script[^>]*>(\[\["ShallowReactive".*?)</script>`)

// resolverNuxt converte o formato "devalue" do Nuxt (array com referências por índice) em objetos comuns.
func resolverNuxt(a []any) any {
	memo := map[int]any{}
	var r func(i int, profundidade int) any
	r = func(i int, profundidade int) any {
		if i < 0 || i >= len(a) || profundidade > 60 {
			return nil
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := a[i]
		switch x := v.(type) {
		case []any:
			if len(x) == 2 {
				if s, ok := x[0].(string); ok && (s == "ShallowReactive" || s == "Reactive" || s == "Ref" || s == "ShallowRef") {
					if n, ok := x[1].(float64); ok {
						return r(int(n), profundidade+1)
					}
				}
			}
			o := make([]any, 0, len(x))
			memo[i] = o
			for _, e := range x {
				if n, ok := e.(float64); ok {
					o = append(o, r(int(n), profundidade+1))
				} else {
					o = append(o, e)
				}
			}
			memo[i] = o
			return o
		case map[string]any:
			o := map[string]any{}
			memo[i] = o
			for k, e := range x {
				if n, ok := e.(float64); ok {
					o[k] = r(int(n), profundidade+1)
				} else {
					o[k] = e
				}
			}
			return o
		}
		return v
	}
	return r(0, 0)
}

func campo(m any, caminho ...string) any {
	for _, k := range caminho {
		mm, ok := m.(map[string]any)
		if !ok {
			return nil
		}
		m = mm[k]
	}
	return m
}

func texto(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

func lerPaginaCentral(n int) (lista []any, ultima int, err error) {
	h, err := baixar(fmt.Sprintf("%s/concursos?page=%d", centralBase, n))
	if err != nil {
		return nil, 0, err
	}
	m := reNuxtDados.FindStringSubmatch(h)
	if m == nil {
		return nil, 0, fmt.Errorf("formato da página mudou")
	}
	var a []any
	if err := json.Unmarshal([]byte(m[1]), &a); err != nil {
		return nil, 0, err
	}
	raiz := resolverNuxt(a)
	dados, _ := campo(raiz, "data").(map[string]any)
	for k, v := range dados {
		if strings.HasPrefix(k, "contests") {
			cs := campo(v, "contests")
			if l, ok := campo(cs, "data").([]any); ok {
				lista = l
			}
			if u, ok := campo(cs, "meta", "lastPage").(float64); ok {
				ultima = int(u)
			}
		}
	}
	return lista, ultima, nil
}

var reH1 = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)

// detalheCentral lê a página do concurso na Central: banca (jury), estados e a manchete da notícia.
func detalheCentral(c *Concurso) {
	if c.slugCentral == "" {
		return
	}
	h, err := baixar(centralBase + "/concursos/" + c.slugCentral)
	if err != nil {
		return
	}
	m := reNuxtDados.FindStringSubmatch(h)
	if m == nil {
		return
	}
	var a []any
	if json.Unmarshal([]byte(m[1]), &a) != nil {
		return
	}
	dados, _ := campo(resolverNuxt(a), "data").(map[string]any)
	for k, v := range dados {
		if !strings.HasPrefix(k, "contests:") {
			continue
		}
		// a página do concurso guarda os dados em {"contest": {...}}
		if x := campo(v, "contest"); x != nil {
			v = x
		}
		if b := texto(campo(v, "jury", "name")); b != "" && !strings.Contains(semAcento(b), "definir") {
			c.Banca = tituloBonito(b)
			// banca já definida: é a fase mais próxima do edital
			c.Fase = "Banca definida"
		}
		if l, ok := campo(v, "states").([]any); ok {
			for _, e := range l {
				u := strings.ToUpper(texto(campo(e, "initials")))
				if u == "" {
					u = strings.ToUpper(texto(campo(e, "uf")))
				}
				if len(u) == 2 && ufValida(u) {
					c.Estados = juntarUnicos(c.Estados, u)
				}
			}
			if len(c.Estados) == 1 {
				c.UF = c.Estados[0]
			}
		}
		if d := texto(campo(v, "description")); d != "" {
			// a matéria da Central também conta os cargos e como foi o último concurso
			c.noticia = analisarNoticia(textoArtigo(d))
			if t := reH1.FindStringSubmatch(d); t != nil {
				manchete := strings.TrimSpace(strings.TrimLeftFunc(limpar(t[1]), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
				if manchete != "" {
					c.FaseTexto = manchete
				}
			}
			if c.Banca == "" {
				// a notícia às vezes cita a banca contratada ("A Fundação Cesgranrio, banca organizadora, tem contrato vigente")
				if mb := reBancaNaNoticia.FindStringSubmatch(limpar(d)); mb != nil {
					c.Banca = strings.TrimSpace(mb[1])
					c.Fase = "Banca definida"
				}
			}
		}
		if s := texto(campo(v, "registration_fee")); s != "" && vazio(c.Taxa) {
			c.Taxa = s
		}
	}
}

var reBancaNaNoticia = regexp.MustCompile(`(?i)(?:a |o )?((?:Funda[çc][ãa]o |Instituto )?(?:Cesgranrio|Vunesp|FGV|Cebraspe|FCC|IBFC|Instituto AOCP|Consulplan|Quadrix|IDECAN|IADES|Fundatec|Selecon))[^.]{0,40}(?:banca organizadora|foi contratad|contrato vigente|foi escolhid|ser[áa] a banca)`)

func coletarCentral() ([]*Concurso, error) {
	primeira, ultima, err := lerPaginaCentral(1)
	if err != nil {
		return nil, err
	}
	itens := primeira
	for p := 2; p <= ultima && p <= 10; p++ {
		l, _, err := lerPaginaCentral(p)
		if err != nil {
			break
		}
		itens = append(itens, l...)
	}
	var out []*Concurso
	defer func() { paralelo(out, 4, detalheCentral) }()
	for _, it := range itens {
		sit := texto(campo(it, "situation", "name"))
		if sit == "" || strings.EqualFold(sit, "Publicado") || strings.Contains(semAcento(sit), "abert") || strings.Contains(semAcento(sit), "encerr") {
			continue
		}
		orgao := texto(campo(it, "organ", "name"))
		sigla := texto(campo(it, "organ", "initials"))
		if orgao == "" {
			continue
		}
		c := &Concurso{Orgao: orgao, fonte: "prev-central"}
		c.Titulo = sigla
		if c.Titulo == "" || len([]rune(c.Titulo)) > 40 {
			c.Titulo = orgao
		}
		var cargos []string
		if l, ok := campo(it, "offices").([]any); ok {
			for _, o := range l {
				if n := texto(campo(o, "name")); n != "" {
					cargos = append(cargos, n)
				}
			}
		}
		if len(cargos) > 0 && !strings.Contains(semAcento(strings.Join(cargos, " ")), "diversos") {
			c.Titulo += " – " + strings.Join(cargos, ", ")
		}
		c.Cargos = cargos
		if l, ok := campo(it, "scholarities").([]any); ok {
			for _, s := range l {
				switch n := semAcento(texto(campo(s, "name"))); {
				case strings.Contains(n, "tecnico"):
					c.Niveis = juntarUnicos(c.Niveis, "Técnico")
				case strings.Contains(n, "medio"):
					c.Niveis = juntarUnicos(c.Niveis, "Médio")
				case strings.Contains(n, "superior"):
					c.Niveis = juntarUnicos(c.Niveis, "Superior")
				case strings.Contains(n, "fundamental"):
					c.Niveis = juntarUnicos(c.Niveis, "Fundamental")
				}
			}
		}
		c.Vagas = texto(campo(it, "vacancies"))
		if s := texto(campo(it, "remuneration_value")); s != "" {
			c.Salario = strings.TrimSpace(texto(campo(it, "remuneration_prefix")) + " " + s)
		}
		switch semAcento(sit) {
		case "confirmado":
			c.Fase = "Confirmado"
		case "autorizado":
			c.Fase = "Autorizado"
		case "solicitado":
			c.Fase = "Solicitado"
		default:
			c.Fase = "Previsto"
		}
		slug := texto(campo(it, "slug"))
		c.Fontes = []Fonte{{Nome: "Central de Concursos", URL: centralBase + "/concursos/" + slug}}
		c.FaseLink = centralBase + "/concursos/" + slug
		c.FaseTexto = "Central de Concursos: " + sit
		if u := ufNoTexto(sigla + " " + orgao); u != "" {
			c.UF = u
			c.Estados = []string{u}
		}
		c.slugCentral = slug
		out = append(out, c)
	}
	return out, nil
}

// ---------- juntar com a lista principal ----------

// finalizarConfirmados prepara a lista de confirmados: tira os que já têm edital/inscrição na lista
// principal, junta repetidos (JC + Central) e completa estado, área e abrangência.
func finalizarConfirmados(prev []*Concurso, abertos []*Concurso) []*Concurso {
	if len(prev) == 0 {
		return nil
	}
	tokAbertos := make([]map[string]bool, len(abertos))
	for i, a := range abertos {
		tokAbertos[i] = tokensNome(a)
	}
	var validos []*Concurso
	for _, c := range prev {
		c.Titulo = strings.TrimSpace(reAnoSolto.ReplaceAllString(c.Titulo, ""))
		if ws := strings.Fields(c.Titulo); len(ws) > 1 && strings.EqualFold(ws[0], ws[1]) {
			c.Titulo = strings.Join(ws[1:], " ")
		}
		if c.fonte == "prev-jc" {
			c.Orgao = c.Titulo
		}
		if c.Titulo == "" || excluido(c) || reNaoConcurso.MatchString(semAcento(c.Titulo)) {
			continue
		}
		// do JC, só entra o que tem sinal concreto na notícia (autorizado, banca, edital iminente...);
		// "previsto" sem nenhum sinal é só expectativa
		if c.fonte == "prev-jc" && c.Fase == "Previsto" {
			continue
		}
		// órgão federal aparece nas listas de vários estados: é nacional
		o := " " + semAcento(c.Titulo+" "+c.Orgao) + " "
		if reFederal.MatchString(o) && !reEstadualRegional.MatchString(o) {
			c.UF, c.Estados = "BR", nil
		}
		resolverLocal(c, nil)
		tc := tokensNome(c)
		jaAberto := false
		tt := tokensComparar(strings.SplitN(c.Titulo, " – ", 2)[0])
		for i, a := range abertos {
			if mesmoOrgao(c, a, tc, tokAbertos[i]) {
				jaAberto = true
				break
			}
			// "TRF 3 – Técnico Judiciário" (confirmado) x "TRF-3 (SP e MS) 2026" (edital já saiu)
			if len(tt) >= 2 && (c.UF == "" || c.UF == "BR" || a.UF == "" || a.UF == "BR" || c.UF == a.UF) {
				ta := tokensComparar(a.Titulo + " " + a.Orgao)
				todos := true
				for w := range tt {
					if !ta[w] {
						todos = false
						break
					}
				}
				if todos {
					jaAberto = true
					break
				}
			}
		}
		if !jaAberto {
			validos = append(validos, c)
		}
	}
	// junta repetidos (mesmo órgão em listas diferentes)
	var out []*Concurso
	var toks []map[string]bool
	for _, c := range validos {
		tc := tokensNome(c)
		achou := false
		for i, o := range out {
			mesmaNot := mesmaNoticia(c, o)
			if mesmaNot || mesmoOrgao(c, o, tc, toks[i]) || mesmaBaseTitulo(c, o) {
				if mesmaNot {
					// conselho regional/órgão de vários estados listado em cada estado: um item só, com todos os estados
					for _, u := range append([]string{c.UF}, c.Estados...) {
						if ufValida(u) && u != "BR" {
							o.Estados = juntarUnicos(o.Estados, u)
						}
					}
					if o.UF != "" && o.UF != "BR" {
						o.Estados = juntarUnicos([]string{o.UF}, o.Estados...)
					}
				}
				// fica a fase mais avançada; a Central tem nome/cargos melhores
				if ordemFase[c.Fase] < ordemFase[o.Fase] {
					o.Fase, o.FaseTexto, o.FaseLink = c.Fase, c.FaseTexto, c.FaseLink
				}
				if c.fonte == "prev-central" || o.fonte == "prev-central" {
					jc, ce := o, c
					if o.fonte == "prev-central" {
						jc, ce = c, o
					}
					// "INSS" (JC: técnico e analista) + "INSS – Técnico do Seguro Social" (Central): se a notícia
					// do JC cita mais cargos que a Central, o título fica só com o órgão para não esconder os outros
					nJC := len(jc.Cargos)
					if jc.noticia != nil && len(jc.noticia.Atual) > nJC {
						nJC = len(jc.noticia.Atual)
					}
					cargos := juntarUnicos(append([]string(nil), ce.Cargos...), jc.Cargos...)
					if strings.Contains(ce.Titulo, " – ") && nJC > len(ce.Cargos) {
						o.Titulo = strings.TrimSpace(strings.SplitN(ce.Titulo, " – ", 2)[0])
					} else {
						o.Titulo = ce.Titulo
					}
					o.Orgao, o.Cargos = ce.Orgao, cargos
				}
				if vazio(o.Vagas) {
					o.Vagas = c.Vagas
				}
				if vazio(o.Banca) {
					o.Banca = c.Banca
				}
				if vazio(o.Salario) {
					o.Salario = c.Salario
				}
				if o.noticia == nil || (c.noticia != nil && len(c.noticia.Atual)+len(c.noticia.Anterior) > len(o.noticia.Atual)+len(o.noticia.Anterior)) {
					if c.noticia != nil {
						o.noticia = c.noticia
					}
				}
				o.Niveis = juntarUnicos(o.Niveis, c.Niveis...)
				for _, f := range c.Fontes {
					repetida := false
					for _, g := range o.Fontes {
						if g.URL == f.URL {
							repetida = true
							break
						}
					}
					if !repetida {
						o.Fontes = append(o.Fontes, f)
					}
				}
				achou = true
				break
			}
		}
		if !achou {
			out = append(out, c)
			toks = append(toks, tc)
		}
	}
	agora := time.Now().Format("2006-01-02 15:04")
	for _, c := range out {
		aplicarNoticia(c)
		inferir(c)
		c.Modalidade = ""
		c.NivelInferido = c.NivelInferido && len(c.Niveis) > 0
		if c.UF == "" {
			c.UF = "BR"
		}
		if len(c.Estados) == 0 && c.UF != "BR" {
			c.Estados = []string{c.UF}
		}
		if c.UF == "BR" {
			if m := reTRF.FindStringSubmatch(semAcento(c.Titulo + " " + c.Orgao)); m != nil {
				n := m[2]
				if n == "" {
					n = m[3]
				}
				if e := estadosTRF[n]; len(e) > 0 {
					c.Estados = e
					c.UF = e[0]
				}
			}
		}
		definirAbrangencia(c)
		sum := sha1.Sum([]byte("prev|" + c.Titulo + "|" + c.UF))
		c.ID = hex.EncodeToString(sum[:6])
		c.Atualizado = agora
		c.Descricao = explicaFase[c.Fase]
		montarResumo(c, nil)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if ordemFase[out[i].Fase] != ordemFase[out[j].Fase] {
			return ordemFase[out[i].Fase] < ordemFase[out[j].Fase]
		}
		return out[i].Titulo < out[j].Titulo
	})
	return out
}

var reTRF = regexp.MustCompile(`\btrf\s*-?\s*(da\s*)?(\d)|tribunal regional federal da (\d)`)

var estadosTRF = map[string][]string{"2": {"RJ", "ES"}, "3": {"SP", "MS"}, "4": {"RS", "SC", "PR"}, "5": {"PE", "AL", "CE", "PB", "RN", "SE"}, "6": {"MG"}}

var reAindaNaoAutorizado = regexp.MustCompile(`(pode|deve|podera|devera|deverá|poderá) ser (oficialmente )?autorizad|aguarda(ndo)? (a )?autoriza|espera (a )?autoriza|aguarda parecer|pedido de autoriza|solicita autoriza`)

var (
	reAnoSolto    = regexp.MustCompile(`\s+(19|20)\d\d\b`)
	reNaoConcurso = regexp.MustCompile(`auxilio brasil|exame nacional|enam\b|vestibular|residencia|jovem aprendiz|estagio`)
)

// mesmoOrgao: mesmo concurso/órgão sem olhar datas (os confirmados não têm datas).
func mesmoOrgao(a, b *Concurso, ta, tb map[string]bool) bool {
	if a.UF != "" && b.UF != "" && a.UF != "BR" && b.UF != "BR" && a.UF != b.UF {
		return false
	}
	if len(ta) == 0 || len(tb) == 0 {
		return false
	}
	comum := 0
	for w := range ta {
		if tb[w] {
			comum++
		}
	}
	menor := min(len(ta), len(tb))
	if comum < menor {
		return false
	}
	// nome de uma palavra só ("BB", "Caixa"): exige que o outro também seja curto
	if menor == 1 && max(len(ta), len(tb)) > 3 {
		return false
	}
	return true
}

// mesmaBaseTitulo: "INSS" x "INSS – Técnico do Seguro Social" (o nome do órgão antes do " – " é o mesmo).
// Dois itens com cargos diferentes depois do " – " ("INSS – Técnico" x "INSS – Analista") continuam separados.
func mesmaBaseTitulo(a, b *Concurso) bool {
	if a.UF != "" && b.UF != "" && a.UF != "BR" && b.UF != "BR" && a.UF != b.UF {
		return false
	}
	pa := strings.SplitN(a.Titulo, " – ", 2)
	pb := strings.SplitN(b.Titulo, " – ", 2)
	ta, tb := tokensComparar(pa[0]), tokensComparar(pb[0])
	if len(ta) == 0 || len(ta) != len(tb) {
		return false
	}
	for w := range ta {
		if !tb[w] {
			return false
		}
	}
	if len(pa) == 2 && len(pb) == 2 && semAcento(strings.TrimSpace(pa[1])) != semAcento(strings.TrimSpace(pb[1])) {
		return false
	}
	return true
}

// mesmaNoticia: o mesmo concurso aparece na lista de cada estado com o mesmo link (ex.: Crefito 12 em AM, AP, PA, RR e TO).
func mesmaNoticia(a, b *Concurso) bool {
	if a.FaseLink != "" && a.FaseLink == b.FaseLink {
		return true
	}
	for _, fa := range a.Fontes {
		for _, fb := range b.Fontes {
			if fa.URL != "" && fa.URL == fb.URL {
				return true
			}
		}
	}
	return false
}
