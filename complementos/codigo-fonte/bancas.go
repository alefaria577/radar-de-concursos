package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// ================= utilidades =================

var clienteRapido = &http.Client{Timeout: 12 * time.Second}

// baixarRapido é usado na varredura dos sites das bancas (muitos sites, tempo menor).
func baixarRapido(u string) (string, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9")
	resp, err := clienteRapido.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b := make([]byte, 0, 1<<16)
	buf := make([]byte, 32<<10)
	for len(b) < 6<<20 {
		n, e := resp.Body.Read(buf)
		b = append(b, buf[:n]...)
		if e != nil {
			break
		}
	}
	return converterLatin1(string(b), resp.Header.Get("Content-Type")), nil
}

func baixarJSON(u string, v any) error {
	h, err := baixar(u)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(h), v)
}

// ufNoTexto tenta achar o estado citado num nome ("... do Estado de Pernambuco", "CBM AL 26", "Recife/PE").
var reSiglaUF = regexp.MustCompile(`(?:^|[\s/(\-–])([A-Z]{2})(?:$|[\s/)\-–,.])`)

func ufNoTexto(s string) string {
	for _, m := range reSiglaUF.FindAllStringSubmatch(s, -1) {
		if ufValida(m[1]) && m[1] != "DE" && m[1] != "DO" && m[1] != "DA" {
			return m[1]
		}
	}
	t := " " + semAcento(s) + " "
	melhor, tam := "", 0
	for uf, nome := range nomesUF {
		n := semAcento(nome)
		if (strings.Contains(t, " "+n+" ") || strings.Contains(t, " "+n+",") || strings.Contains(t, " "+n+".") || strings.Contains(t, " "+n+")")) && len(n) > tam {
			melhor, tam = uf, len(n)
		}
	}
	return melhor
}

// ================= leitor genérico de páginas de bancas =================

type linhaPos struct {
	txt string
	pos int
}

type ancora struct {
	pos  int
	fim  int
	href string
	txt  string
}

var (
	reInline      = regexp.MustCompile(`(?i)</?(b|strong|i|em|span|small|font|u|sup|sub)\b[^>]*>`)
	reInicioInsc  = regexp.MustCompile(`(?i)(edital\s*n|inscri[çc]|per[ií]odo)`)
	reStatusSolto = regexp.MustCompile(`(?i)inscri[çc][õo]es\s+abertas!?|em\s+andamento|encerrad[oa]s?`)
	reTodoEsp     = regexp.MustCompile(`\s+`)
	reAncora      = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*["']([^"'#][^"']*)["'][^>]*>(.*?)</a>`)
	reDataGen     = regexp.MustCompile(`(?i)\b\d{1,2}/\d{1,2}(?:/\d{2,4})?\b|\b\d{1,2}º?\s+de\s+(?:janeiro|fevereiro|mar[cç]o|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro)(?:\s+de\s+\d{4})?`)
	reRuimGen     = regexp.MustCompile(`isen|pagamento|recurso|resultado|homolog|gabarito|boleto|encerrad|prorroga|reembolso|restitui|atendimento especial|condic|nome social|titulos|vista da prova|cartao|local de prova`)
	reCabGen      = regexp.MustCompile(`^(em andamento|inscricoes abertas!?|inscricoes abertas|em inscricao|novos|abertos|encerrados|finalizados?|proximos|futuros|concursos|saiba mais|mais informacoes|ver mais|detalhes|acessar|inscreva-se|clique aqui|faca sua inscricao|inscricao|status|situacao|edital|ver edital|confira)!?:?$`)
	reRotuloInsc  = regexp.MustCompile(`^(periodo (de|das|para) inscric(ao|oes)|inscric(ao|oes)|periodo|data(s)? (de|das) inscric(ao|oes))\s*:?$`)
	reOrgaoPal    = regexp.MustCompile(`prefeitura|camara|municip|concurso|processo seletivo|secretaria|tribunal|instituto|conselho|fundacao|servico|consorcio|policia|banco|universidade|empresa|companhia|agencia|autarquia|saae|samae|hospital|governo|estado d|assembleia|defensoria|ministerio|procuradoria|bombeiro|guarda|departamento|superintendencia|autonomo|previdencia|ipsm|ipm`)
)

func linhasComPos(h string) (string, []linhaPos, []ancora) {
	h = reScript.ReplaceAllString(h, " ")
	h = reStyle.ReplaceAllString(h, " ")
	h = reSvg.ReplaceAllString(h, " ")
	h = reComment.ReplaceAllString(h, " ")
	h = reTodoEsp.ReplaceAllString(h, " ")
	h = reInline.ReplaceAllString(h, " ")
	var ancs []ancora
	for _, m := range reAncora.FindAllStringSubmatchIndex(h, -1) {
		ancs = append(ancs, ancora{m[0], m[1], h[m[2]:m[3]], limpar(h[m[4]:m[5]])})
	}
	var ls []linhaPos
	ini := 0
	for _, m := range reTag.FindAllStringIndex(h, -1) {
		if m[0] > ini {
			t := strings.TrimSpace(htmlUnescape(h[ini:m[0]]))
			if t != "" {
				ls = append(ls, linhaPos{reEspacos.ReplaceAllString(t, " "), ini})
			}
		}
		ini = m[1]
	}
	if ini < len(h) {
		if t := strings.TrimSpace(htmlUnescape(h[ini:])); t != "" {
			ls = append(ls, linhaPos{t, ini})
		}
	}
	return h, ls, ancs
}

func htmlUnescape(s string) string { return limpar(s) }

// lerListaGenerica acha blocos "nome do concurso + período de inscrição" numa página qualquer.
func lerListaGenerica(h, pagina, banca string) []*Concurso {
	_, ls, ancs := linhasComPos(h)
	// em que "aba/seção" da página cada linha está (ex.: "Suspensos e cancelados")
	estadoRuim := make([]bool, len(ls))
	ruim := false
	for k, l := range ls {
		n := strings.TrimSpace(strings.Trim(semAcento(l.txt), ":!.-– "))
		if len(n) < 45 {
			switch {
			case reSecaoRuim.MatchString(n):
				ruim = true
			case reSecaoBoa.MatchString(n):
				ruim = false
			}
		}
		estadoRuim[k] = ruim
	}
	type bloco struct {
		tit      []string
		periodo  string
		ini, fim int // posições no html
		iLinha   int
	}
	var blocos []bloco
	ultimo := -1
	for i := 0; i < len(ls); i++ {
		l := semAcento(ls[i].txt)
		if !strings.Contains(l, "inscri") && !strings.HasPrefix(l, "periodo") {
			continue
		}
		texto := ls[i].txt
		// corta partes sobre isenção na mesma linha
		if k := regexp.MustCompile(`(?i)(pedidos? de isen|isen[çc][ãa]o|pagamento)`).FindStringIndex(texto); k != nil {
			texto = texto[:k[0]]
		}
		lt := semAcento(texto)
		if reRuimGen.MatchString(lt) && !reDataGen.MatchString(texto) {
			continue
		}
		ds := reDataGen.FindAllString(texto, -1)
		rotulo := reRotuloInsc.MatchString(strings.TrimSpace(lt))
		if len(ds) == 0 && !rotulo && !strings.HasSuffix(strings.TrimSpace(lt), " de") && !strings.HasSuffix(strings.TrimSpace(lt), "ate") {
			continue
		}
		bl := texto
		j := i
		for len(ds) < 2 && j < i+3 && j+1 < len(ls) {
			lj := semAcento(ls[j+1].txt)
			if reRuimGen.MatchString(lj) || strings.Contains(lj, "inscri") {
				break
			}
			nd := reDataGen.FindAllString(ls[j+1].txt, -1)
			if len(nd) == 0 && len(ds) > 0 {
				break
			}
			if len(nd) == 0 && len(lj) > 25 {
				break
			}
			j++
			ds = append(ds, nd...)
			bl += " " + ls[j].txt
		}
		if len(ds) == 0 {
			continue
		}
		var tit []string
		var tIdx []int
		// nome do concurso na mesma linha, antes de "Edital nº"/"Inscrições"
		if m := reInicioInsc.FindStringIndex(ls[i].txt); m != nil && m[0] > 0 {
			pre := limparTituloBloco(ls[i].txt[:m[0]])
			if len([]rune(pre)) >= 8 {
				tit = []string{pre}
			}
		}
		inline := len(tit) > 0
		for k := i - 1; k > ultimo && k >= i-7 && !inline; k-- {
			lk := semAcento(ls[k].txt)
			if reRuimGen.MatchString(lk) || reCabGen.MatchString(lk) || len([]rune(lk)) < 4 ||
				regexp.MustCompile(`^(edital n|n[ºo°]\s*\d|\d+$|r\$|\d{1,2}/\d|vagas?\b|de:|ate:|as \d|\d+ vagas)`).MatchString(lk) {
				continue
			}
			tl := limparTituloBloco(ls[k].txt)
			if len([]rune(tl)) < 4 {
				continue
			}
			tit = append([]string{tl}, tit...)
			tIdx = append([]int{k}, tIdx...)
			if len(tit) >= 3 {
				break
			}
			_ = k
		}
		if len(tIdx) == 0 && len(tit) > 0 {
			tIdx = []int{i}
		}
		ini := ls[i].pos
		if len(tIdx) > 0 {
			ini = ls[tIdx[0]].pos
		}
		blocos = append(blocos, bloco{tit, bl, ini, 0, i})
		ultimo = j
	}
	for k := range blocos {
		if k+1 < len(blocos) {
			blocos[k].fim = blocos[k+1].ini
		} else {
			blocos[k].fim = blocos[k].ini + 4000
		}
	}
	var out []*Concurso
	visto := map[string]bool{}
	for _, b := range blocos {
		if len(b.tit) == 0 || estadoRuim[b.iLinha] {
			continue // sem nome ou dentro de "suspensos/cancelados/encerrados"
		}
		bruto := semAcento(strings.Join(b.tit, " ") + " " + b.periodo)
		excl := false
		for _, x := range termosExcluidos {
			if strings.Contains(bruto, x) {
				excl = true
				break
			}
		}
		if excl {
			continue // vestibular, residência, jovem aprendiz, habilitação etc.
		}
		titulo, orgao, ok := montarTitulo(b.tit, b.periodo, banca)
		if !ok {
			continue // não achamos um nome de órgão confiável: melhor não mostrar
		}
		ini, fim := periodoInscricao(b.periodo)
		if fim == "" && ini == "" {
			continue
		}
		link := escolherLink(ancs, b.ini, b.fim, pagina)
		if link == "" {
			link = pagina
		}
		chave := semAcento(titulo) + fim
		if visto[chave] {
			continue
		}
		visto[chave] = true
		c := &Concurso{fonte: "banca", Banca: banca, Orgao: orgao, Titulo: titulo, InscInicio: ini, InscFim: fim, LinkInscricao: link}
		c.UF = ufNoTexto(strings.Join(b.tit, " "))
		c.Fontes = []Fonte{{"Site da banca " + banca, link}}
		out = append(out, c)
	}
	return out
}

func linkUtil(href string) bool {
	hl := strings.ToLower(href)
	if strings.HasPrefix(hl, "javascript") || strings.HasPrefix(hl, "mailto") || strings.HasPrefix(hl, "tel:") {
		return false
	}
	for _, x := range []string{"facebook", "instagram", "whatsapp", "twitter", "youtube", "linkedin"} {
		if strings.Contains(hl, x) {
			return false
		}
	}
	return true
}

// escolherLink: 1) link que envolve o nome do concurso; 2) primeiro link dentro do bloco; 3) link logo antes.
func escolherLink(ancs []ancora, ini, fim int, pagina string) string {
	for _, a := range ancs {
		if a.pos <= ini && a.fim > ini && linkUtil(a.href) {
			return absoluto(pagina, a.href)
		}
	}
	for _, a := range ancs {
		if a.pos >= ini && a.pos < fim && linkUtil(a.href) {
			return absoluto(pagina, a.href)
		}
	}
	melhor := ""
	for _, a := range ancs {
		if a.pos < ini && a.pos >= ini-500 && linkUtil(a.href) {
			melhor = absoluto(pagina, a.href)
		}
	}
	return melhor
}

var reEditalNoFim = regexp.MustCompile(`(?i)\s*edital\s*n[ºo°.]?\s*[\d/.\- ]+$`)

func limparTituloBloco(t string) string {
	t = reStatusSolto.ReplaceAllString(t, " ")
	t = reEditalNoFim.ReplaceAllString(t, "")
	return strings.Trim(reEspacos.ReplaceAllString(strings.TrimSpace(t), " "), " -–:|")
}

var (
	reSecaoRuim  = regexp.MustCompile(`^(concursos? |processos? seletivos? )?(suspensos?( e cancelados)?|cancelados?( e suspensos)?|encerrados?|finalizados?|homologados?|concluidos?|resultados?( finais)?|anteriores|arquivados?)$`)
	reSecaoBoa   = regexp.MustCompile(`^(concursos? |processos? seletivos? )?(inscricoes abertas|em inscricao|abertos?|com inscricoes abertas|futuros?|proximos?( editais| concursos)?|novos?( concursos)?|em andamento|previstos?|inscricoes)$`)
	reLixoSeg    = regexp.MustCompile(`^(quantidade de vagas.*|vagas.*|\(?\s*\d+\s*imediatas\s*\)?|cr vagas|cr|\d+\s*(vagas?|cargos?)|concursos?|concursos? publicos?|processos? seletivos?( simplificados?)?|processos seletivos|teste seletivo|selecao|inscricoes?.*|data da prova.*|escolaridade.*|fundamental, medio, superior|edital( completo)?|editais|acompanhe.*|cancelad[oa]s?|suspens[oa]s?.*|abertas?|aberto|people|work|galeria de fotos|podcasts|fim do menu.*|inicio do conteudo.*|de segunda-feira.*|atencao.*|saiba mais|mais informacoes|leia mais|confira|novo|novidade|destaque)$`)
	reFrase      = regexp.MustCompile(`(^| )(esta|estao|sera|serao|havera|divulgou|divulga|abriu|abre|abrem|sao oferecidas|oferece|oferta|disponibiliza|disponibilizadas|prevista|previsto|integra|tenham|devem|deve|podera|poderao|foi|foram|com vaga|vaga de|o prazo|confira|veja|saiba)( |$)`)
	reOrgaoForte = regexp.MustCompile(`(^| |\()(prefeitura|camara|municipio|consorcio|secretaria|tribunal|instituto|fundacao|hospital|assembleia|autarquia|servico autonomo|saae|samae|conselho|universidade|policia|corpo de bombeiros|bombeiros|agencia|empresa|companhia|ministerio|defensoria|procuradoria|governo|estado d|departamento|superintendencia|previdencia|guarda|banco|cia|caixa|colegio|escola|faculdade|centro|comissao|orquestra|teatro|museu|biblioteca|porto|metro|sociedade|associacao|cooperativa|junta|cartorio|ordem|ipsm|iprev|prudenprev|cemmil|cidema|cisamavi|mgs|pge|tce|tj|trt|trf|tre|mp|alepa|al[a-z]{2}|cbm|pm|pc|if[a-z]{1,4}|uf[a-z]{1,4})( |$|/|-)`)
	reSigla      = regexp.MustCompile(`^[A-Z]{2,6}$`)
	reNumEditalT = regexp.MustCompile(`\b(\d{1,4}/20\d{2})\b`)
	reSepTitulo  = regexp.MustCompile(`\s+[–—|·]\s+|\s+-\s+`)
)

// montarTitulo escolhe o nome do órgão entre as linhas do bloco e monta um título limpo:
// "Prefeitura Municipal de Matão – Concurso Público 02/2026".
func montarTitulo(linhas []string, periodo string, banca ...string) (string, string, bool) {
	for _, l := range linhas {
		if regexp.MustCompile(`(^| )(cancelad[oa]s?|suspens[oa]s?|revogad[oa])( |$)`).MatchString(semAcento(l)) {
			return "", "", false
		}
	}
	var segs []string
	for _, l := range linhas {
		for _, p := range reSepTitulo.Split(l, -1) {
			p = strings.Trim(strings.TrimSpace(p), " -–:|·,;")
			if p == "" {
				continue
			}
			// "SP", "PR" sozinho: junta com o pedaço anterior
			if len(p) == 2 && ufValida(p) && len(segs) > 0 {
				segs[len(segs)-1] += " - " + strings.ToUpper(p)
				continue
			}
			// "MGS - Minas Gerais ...": sigla seguida do nome fica junto
			if len(segs) > 0 && reSigla.MatchString(segs[len(segs)-1]) && !reLixoSeg.MatchString(semAcento(p)) {
				segs[len(segs)-1] += " - " + p
				continue
			}
			segs = append(segs, p)
		}
	}
	todo := semAcento(strings.Join(linhas, " ") + " " + periodo)
	melhor, pont := "", -100
	for _, sg := range segs {
		n := semAcento(sg)
		if reLixoSeg.MatchString(n) || reSecaoRuim.MatchString(n) {
			continue
		}
		p := 0
		if reOrgaoForte.MatchString(n) {
			p += 3
		}
		if m := reCidadeTit.FindStringSubmatch(sg); m != nil {
			if _, ok := indiceMunicipio[semAcento(strings.TrimSpace(m[1]))]; ok {
				p += 2
			}
		}
		r := []rune(sg)
		if len(r) > 0 && (unicode.IsLower(r[0]) || strings.ContainsRune("()[]{}.,;:!?\"'", r[0])) {
			p -= 10
		}
		if reFrase.MatchString(n) {
			p -= 10
		}
		if len(r) > 110 {
			p -= 3
		}
		if strings.HasPrefix(n, "concurso publico ") || strings.HasPrefix(n, "processo seletivo ") || strings.HasPrefix(n, "teste seletivo ") {
			p-- // prefere o nome do órgão a "Concurso Público do Município de X"
		}
		if p > pont || (p == pont && len([]rune(sg)) > len([]rune(melhor)) && len([]rune(sg)) <= 100) {
			melhor, pont = sg, p
		}
	}
	if pont < 3 {
		// a própria banca é o órgão (ex.: "Colégio Pedro II", "Prefeitura de Contagem")
		if len(banca) > 0 && reOrgaoForte.MatchString(semAcento(banca[0])) && !strings.Contains(semAcento(banca[0]), "instituto") && !strings.Contains(semAcento(banca[0]), "fundacao") {
			melhor, pont = banca[0], 3
		} else {
			return "", "", false
		}
	}
	// tira "Concurso Público do/da" do começo do órgão
	org := regexp.MustCompile(`(?i)^(concurso p[úu]blico|processo seletivo( simplificado)?( p[úu]blico)?|teste seletivo( p[úu]blico)?)\s+(do|da|de|para o|para a)\s+`).ReplaceAllString(melhor, "")
	org = reNumEditalT.ReplaceAllString(org, "")
	org = regexp.MustCompile(`(?i)\s+(n[º°o.]|edital n[º°o.]?|edital)\s*$`).ReplaceAllString(strings.TrimSpace(org), "")
	org = strings.Trim(reEspacos.ReplaceAllString(org, " "), " -–:/·")
	org = tituloBonito(org)
	if len([]rune(org)) > 100 {
		org = string([]rune(org)[:100]) + "…"
	}
	tipo := ""
	switch {
	case strings.Contains(todo, "concurso publico") || strings.Contains(todo, "concurso "):
		tipo = "Concurso Público"
	case strings.Contains(todo, "processo seletivo simplificado"):
		tipo = "Processo Seletivo Simplificado"
	case strings.Contains(todo, "teste seletivo"):
		tipo = "Teste Seletivo"
	case strings.Contains(todo, "processo seletivo"):
		tipo = "Processo Seletivo"
	}
	num := ""
	jl := strings.Join(linhas, " ")
	for _, m := range reNumEditalT.FindAllStringSubmatchIndex(jl, -1) {
		if m[0] > 0 && (jl[m[0]-1] == '/' || (jl[m[0]-1] >= '0' && jl[m[0]-1] <= '9')) {
			continue // parte de uma data (29/11/2026)
		}
		num = jl[m[2]:m[3]]
		break
	}
	titulo := org
	switch {
	case tipo != "" && num != "":
		titulo += " – " + tipo + " " + num
	case tipo != "":
		titulo += " – " + tipo
	case num != "":
		titulo += " – Edital " + num
	}
	return titulo, org, true
}

// periodoNoTexto procura o período de inscrição dentro de um texto já convertido (página de detalhe).
func periodoNoTexto(txt string) (string, string) {
	ls := strings.Split(txt, "\n")
	melhorIni, melhorFim, melhorPont := "", "", -1
	for i, l := range ls {
		s := semAcento(l)
		if !strings.Contains(s, "inscri") || strings.Contains(s, "isen") || strings.Contains(s, "pagamento") || strings.Contains(s, "resultado") {
			continue
		}
		bloco := l
		for j := i + 1; j < len(ls) && j <= i+2; j++ {
			sj := semAcento(ls[j])
			if strings.Contains(sj, "isen") || strings.Contains(sj, "pagamento") {
				break
			}
			bloco += " " + ls[j]
			if len(reDataGen.FindAllString(bloco, -1)) >= 2 {
				break
			}
		}
		if len(reDataGen.FindAllString(bloco, -1)) == 0 {
			continue
		}
		ini, fim := periodoInscricao(bloco)
		pont := 0
		if strings.Contains(s, "periodo") {
			pont += 2
		}
		if strings.Contains(s, "todos os candidatos") {
			pont += 3
		}
		if ini != "" && fim != "" {
			pont++
		}
		if pont > melhorPont && (fim != "" || ini != "") {
			melhorIni, melhorFim, melhorPont = ini, fim, pont
		}
	}
	return melhorIni, melhorFim
}

// valorDepois devolve a linha seguinte a um rótulo (comparação sem acento e sem ":").
func valorDepois(txt string, rotulos ...string) string {
	ls := strings.Split(txt, "\n")
	for i, l := range ls {
		s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(semAcento(l)), ":"))
		for _, r := range rotulos {
			if s == r && i+1 < len(ls) {
				return strings.TrimSpace(ls[i+1])
			}
			if strings.HasPrefix(s, r+":") {
				return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(string([]rune(l)[len([]rune(r)):])), ": "))
			}
		}
	}
	return ""
}

// ================= CEBRASPE (dados internos do site) =================

func coletarCebraspe() ([]*Concurso, error) {
	var grupos []struct {
		Fase    string `json:"faseEvento"`
		Eventos []struct {
			Nome string `json:"eventoNomeAbreviado"`
			URL  string `json:"eventoURL"`
		} `json:"eventos"`
	}
	if err := baixarJSON("https://apis.cebraspe.org.br/cebraspe/eventos/tipo/concursos/", &grupos); err != nil {
		return nil, err
	}
	var urls []string
	for _, g := range grupos {
		f := semAcento(g.Fase)
		if strings.Contains(f, "novo") || strings.Contains(f, "inscri") {
			for _, e := range g.Eventos {
				urls = append(urls, e.URL)
			}
		}
	}
	var mu sync.Mutex
	var out []*Concurso
	paralelo(urls, 4, func(id string) {
		var d struct {
			Abrev    string `json:"eventoNomeAbreviado"`
			Completo string `json:"eventoNomeCompleto"`
			Vagas    any    `json:"eventoTotalVagas"`
			Salario  string `json:"strEventoSalarioMaximo"`
			Periodo  string `json:"periodoInscricao"`
			Cargos   []struct {
				Area string `json:"area"`
			} `json:"eventoCargos"`
		}
		if baixarJSON("https://apis.cebraspe.org.br/cebraspe/eventos/"+url.PathEscape(id), &d) != nil {
			return
		}
		link := "https://www.cebraspe.org.br/concursos/" + id
		nome := d.Completo
		if nome == "" {
			nome = d.Abrev
		}
		c := &Concurso{fonte: "banca", Banca: "Cebraspe", Titulo: expandirSigla(tituloBonito(nome)), Orgao: expandirSigla(tituloBonito(d.Abrev)), LinkInscricao: link, LinkEdital: link}
		c.InscInicio, c.InscFim = periodoInscricao(d.Periodo)
		if d.Vagas != nil {
			c.Vagas = strings.TrimSuffix(fmt.Sprint(d.Vagas), ".0")
		}
		if strings.TrimSpace(strings.TrimPrefix(d.Salario, "R$")) != "" {
			c.Salario = "Até " + d.Salario
		}
		for _, cg := range d.Cargos {
			c.Cargos = append(c.Cargos, limparCargo(cg.Area))
		}
		c.UF = ufNoTexto(d.Abrev)
		c.Fontes = []Fonte{{"Site da banca Cebraspe", link}}
		mu.Lock()
		out = append(out, c)
		mu.Unlock()
	})
	return out, nil
}

var reCargoNum = regexp.MustCompile(`(?i)^cargo\s*\d+\s*:\s*`)

func limparCargo(s string) string {
	s = reCargoNum.ReplaceAllString(strings.TrimSpace(s), "")
	return tituloBonito(s)
}

// ================= INSTITUTO AOCP (dados internos do site) =================

func coletarAOCP() ([]*Concurso, error) {
	var out []*Concurso
	var ultimoErr error
	for _, st := range []string{"SUBSCRIBE", "NEW"} {
		var lista []map[string]any
		if err := baixarJSON("https://www.institutoaocp.org.br/api/concursos?status="+st, &lista); err != nil {
			ultimoErr = err
			continue
		}
		for _, x := range lista {
			txt := func(k string) string {
				if v, ok := x[k]; ok && v != nil {
					switch t := v.(type) {
					case string:
						return t
					case []any:
						var p []string
						for _, e := range t {
							p = append(p, fmt.Sprint(e))
						}
						return strings.Join(p, ", ")
					default:
						return fmt.Sprint(t)
					}
				}
				return ""
			}
			nome := txt("nome")
			chamada := txt("chamada")
			link := "https://www.institutoaocp.org.br/concursos/" + txt("id")
			c := &Concurso{fonte: "banca", Banca: "Instituto AOCP", Orgao: tituloBonito(nome), LinkInscricao: link}
			parte := chamada
			for _, sep := range []string{" – Divulgado", " - Divulgado", " – ", " - Inscri"} {
				if i := strings.Index(parte, sep); i > 0 {
					parte = parte[:i]
				}
			}
			c.Titulo = tituloBonito(nome) + " – " + strings.TrimSpace(parte)
			if txt("linkInscricao") != "" {
				c.LinkInscricao = txt("linkInscricao")
			}
			ini, fim := periodoInscricao(chamada)
			if d := txt("dataInscricao"); d != "" {
				_, fim = periodoInscricao(strings.Fields(d)[0])
			}
			if ini != "" && fim != "" && ini < fim {
				c.InscInicio = ini
			}
			c.InscFim = fim
			if d := txt("dataProva"); d != "" {
				c.Prova = dataProva(d, fim)
				c.ProvaTexto = d
			}
			c.Vagas = txt("vagas")
			if r := txt("remuneracao"); r != "" {
				c.Salario = r
			}
			if e := txt("escolaridades"); e != "" {
				for _, n := range strings.Split(e, ",") {
					if nv := nivelPorTexto(n); nv != "" {
						c.Niveis = juntarUnicos(c.Niveis, nv)
					}
				}
			}
			c.UF = ufNoTexto(nome)
			c.Descricao = chamada
			c.Fontes = []Fonte{{"Site da banca Instituto AOCP", link}}
			out = append(out, c)
		}
	}
	if len(out) == 0 && ultimoErr != nil {
		return nil, ultimoErr
	}
	return out, nil
}

// ================= VUNESP =================

var (
	reVuArt   = regexp.MustCompile(`(?s)<article class="course concurso[^"]*">(.*?)</article>`)
	reVuCod   = regexp.MustCompile(`(?s)class="ribbon">\s*<span>([^<]+)</span>`)
	reVuTit   = regexp.MustCompile(`(?s)<div class="titulo">(.*?)</div>`)
	reVuUF    = regexp.MustCompile(`(?s)<p class="course-address">(.*?)</p>`)
	reVuInfo  = regexp.MustCompile(`(?s)<div class="course-informations">\s*<p>(.*?)</p>`)
	reVuEsc   = regexp.MustCompile(`(?s)<p class="escolaridade">(.*?)</p>`)
	reVuVagas = regexp.MustCompile(`(?s)Vagas</span>\s*([\d.]+)`)
	reVuDe    = regexp.MustCompile(`apply from">\s*([^<]+?)\s*<`)
	reVuAte   = regexp.MustCompile(`apply to">\s*([^<]+?)\s*<`)
	reVuDesc  = regexp.MustCompile(`(?s)<div class="course-description[^"]*">\s*<p>(.*?)</p>`)
)

func coletarVunesp() ([]*Concurso, error) {
	var out []*Concurso
	var ultimoErr error
	for _, p := range []string{"inscricoes%20abertas", "proximos"} {
		h, err := baixar("https://www.vunesp.com.br/busca/concurso/" + p)
		if err != nil {
			ultimoErr = err
			continue
		}
		out = append(out, parseVunesp(h)...)
	}
	if len(out) == 0 && ultimoErr != nil {
		return nil, ultimoErr
	}
	return out, nil
}

func parseVunesp(h string) []*Concurso {
	var out []*Concurso
	for _, m := range reVuArt.FindAllStringSubmatch(h, -1) {
		b := m[1]
		pega := func(re *regexp.Regexp) string {
			if x := re.FindStringSubmatch(b); x != nil {
				return limpar(x[1])
			}
			return ""
		}
		cod := pega(reVuCod)
		if cod == "" {
			continue
		}
		link := "https://www.vunesp.com.br/" + cod
		org := pega(reVuTit)
		info := pega(reVuInfo)
		c := &Concurso{fonte: "banca", Banca: "Vunesp", Orgao: tituloBonito(org), LinkInscricao: link}
		c.Titulo = c.Orgao
		if info != "" {
			c.Titulo += " – " + tituloBonito(info)
		}
		c.UF = strings.ToUpper(pega(reVuUF))
		if !ufValida(c.UF) {
			c.UF = ""
		}
		if n := nivelPorTexto(pega(reVuEsc)); n != "" {
			c.Niveis = []string{n}
		}
		c.Vagas = pega(reVuVagas)
		de, ate := pega(reVuDe), pega(reVuAte)
		if de != "" || ate != "" {
			c.InscInicio, c.InscFim = periodoInscricao(de + " a " + ate)
		}
		c.Descricao = pega(reVuDesc)
		c.Fontes = []Fonte{{"Site da banca Vunesp", link}}
		out = append(out, c)
	}
	return out
}

// ================= FCC =================

var reFccBox = regexp.MustCompile(`(?s)<div class="textoInstituicao2">\s*<a href="([^"]+)">(.*?)</a>\s*</div>\s*<div class="textoConcurso2">\s*<a[^>]*>(.*?)</a>`)
var reFccPdf = regexp.MustCompile(`file=(https?://[^"&]+\.pdf)`)

func coletarFCC(cache *CacheDetalhes) ([]*Concurso, error) {
	type it struct{ link, org, conc string }
	var itens []it
	visto := map[string]bool{}
	var ultimoErr error
	for _, p := range []string{"concursoInscricaoAberta.html", "concursoNovo.html"} {
		h, err := baixar("https://www.concursosfcc.com.br/" + p)
		if err != nil {
			ultimoErr = err
			continue
		}
		for _, m := range reFccBox.FindAllStringSubmatch(h, -1) {
			l := strings.TrimSpace(m[1])
			if !visto[l] {
				visto[l] = true
				itens = append(itens, it{l, limpar(m[2]), limpar(m[3])})
			}
		}
	}
	if len(itens) == 0 && ultimoErr != nil {
		return nil, ultimoErr
	}
	var mu sync.Mutex
	var out []*Concurso
	paralelo(itens, 4, func(x it) {
		det, ok := cache.Pegar(x.link)
		if !ok {
			h, err := baixar(x.link)
			if err != nil {
				return
			}
			txt := paraTexto(h)
			det = &Detalhe{Extra: map[string]string{}}
			det.Extra["ini"], det.Extra["fim"] = periodoNoTexto(txt)
			det.Taxa = valorDepois(txt, "valor da inscricao")
			if i := strings.Index(txt, "Remuneração Inicial"); i >= 0 {
				trecho := txt[i:]
				if j := strings.Index(trecho, "\nCargo"); j > 0 {
					trecho = trecho[:j]
				}
				if v := maiorValor(trecho); v > 0 {
					det.Salario = fmt.Sprintf("Até R$ %s", formatarReais(v))
				}
				if j := strings.Index(txt[i:], "\nCargo"); j > 0 {
					resto := txt[i+j+len("\nCargo"):]
					if k := strings.Index(resto, "\nSeu navegador"); k > 0 {
						resto = resto[:k]
					}
					det.Extra["cargos"] = resto
				}
			}
			if m := reFccPdf.FindStringSubmatch(h); m != nil {
				det.Edital = m[1]
			}
			cache.Guardar(x.link, det)
		}
		c := &Concurso{fonte: "banca", Banca: "FCC", Orgao: x.org, Titulo: x.org + " – " + x.conc, LinkInscricao: x.link, LinkEdital: det.Edital}
		c.InscInicio, c.InscFim = det.Extra["ini"], det.Extra["fim"]
		c.Taxa, c.Salario = det.Taxa, det.Salario
		for _, l := range strings.Split(det.Extra["cargos"], "\n") {
			l = strings.Trim(strings.TrimSpace(l), ";.:")
			if l != "" && len(l) < 90 && !strings.HasSuffix(l, ":") && strings.ToUpper(l) != l {
				c.Cargos = append(c.Cargos, l)
			}
		}
		c.UF = ufNoTexto(x.org)
		c.Fontes = []Fonte{{"Site da banca FCC", x.link}}
		mu.Lock()
		out = append(out, c)
		mu.Unlock()
	})
	return out, nil
}

func formatarReais(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	inteiro, dec := s[:len(s)-3], s[len(s)-2:]
	var b strings.Builder
	for i, r := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return b.String() + "," + dec
}

// ================= CESGRANRIO =================

var reCesLink = regexp.MustCompile(`href="(https://www\.cesgranrio\.org\.br/concurso/[^"]+)"`)
var reTituloPag = regexp.MustCompile(`(?is)<title>(.*?)</title>`)

func coletarCesgranrio(cache *CacheDetalhes) ([]*Concurso, error) {
	h, err := baixar("https://www.cesgranrio.org.br/page_category/inscricoes-abertas/")
	if err != nil {
		return nil, err
	}
	var links []string
	visto := map[string]bool{}
	for _, m := range reCesLink.FindAllStringSubmatch(h, -1) {
		if !visto[m[1]] {
			visto[m[1]] = true
			links = append(links, m[1])
		}
	}
	var mu sync.Mutex
	var out []*Concurso
	paralelo(links, 4, func(l string) {
		det, ok := cache.Pegar(l)
		if !ok {
			hd, err := baixar(l)
			if err != nil {
				return
			}
			txt := paraTexto(hd)
			det = &Detalhe{Extra: map[string]string{}}
			if m := reTituloPag.FindStringSubmatch(hd); m != nil {
				t := limpar(m[1])
				for _, s := range []string{" – Cesgranrio", " - Cesgranrio"} {
					t = strings.TrimSuffix(t, s)
				}
				det.Instituto = t
			}
			det.Inscricao = valorDepois(txt, "inscricoes", "inscricao")
			det.Prova = valorDepois(txt, "provas", "prova")
			det.Vagas = valorDepois(txt, "vagas")
			det.Salario = valorDepois(txt, "salarios", "salario")
			det.Extra["niveis"] = valorDepois(txt, "niveis", "nivel")
			if i := strings.Index(det.Inscricao, "Taxa"); i > 0 {
				det.Taxa = strings.TrimSpace(strings.TrimPrefix(det.Inscricao[i:], "Taxa de inscrição:"))
				det.Inscricao = det.Inscricao[:i]
			}
			for _, linha := range strings.Split(txt, "\n") {
				if strings.Contains(linha, "organizado pela Cesgranrio") || strings.Contains(linha, "As inscrições") {
					det.Descricao = linha
					break
				}
			}
			cache.Guardar(l, det)
		}
		c := &Concurso{fonte: "banca", Banca: "Cesgranrio", Orgao: det.Instituto, Titulo: det.Instituto, LinkInscricao: l, Descricao: det.Descricao}
		c.InscInicio, c.InscFim = periodoInscricao(det.Inscricao)
		if det.Prova != "" {
			c.Prova = dataProva(det.Prova, c.InscFim)
			c.ProvaTexto = det.Prova
		}
		c.Vagas, c.Salario, c.Taxa = det.Vagas, strings.ReplaceAll(det.Salario, ", ", ","), det.Taxa
		if n := nivelPorTexto(det.Extra["niveis"]); n != "" {
			c.Niveis = []string{n}
		}
		c.UF = ufNoTexto(det.Instituto)
		c.Fontes = []Fonte{{"Site da banca Cesgranrio", l}}
		if c.Titulo == "" {
			return
		}
		mu.Lock()
		out = append(out, c)
		mu.Unlock()
	})
	return out, nil
}

// ================= varredura de todos os sites de bancas =================

// PaginaBanca guarda o que foi lido do site de uma banca (para conferir os concursos).
type PaginaBanca struct {
	Banca string
	URL   string
	Texto string // texto sem acento, minúsculo
	Links []ancora
	Itens []*Concurso
}

var especiais = []string{"cebraspe", "institutoaocp", "aocp.com.br", "vunesp", "concursosfcc", "cesgranrio", "selecao.net.br", "/index/abertos"}

func paginasParaVarrer(bancas []Banca) []Banca {
	var out []Banca
	visto := map[string]bool{}
	for _, b := range bancas {
		u, err := url.Parse(strings.TrimSpace(b.Site))
		if err != nil || u.Host == "" {
			continue
		}
		pula := false
		for _, e := range especiais {
			if strings.Contains(b.Site, e) {
				pula = true
			}
		}
		if pula {
			continue
		}
		// plataforma "/edital" (ACT): a página principal tem todas as abas
		if i := strings.Index(u.Path, "/edital"); i >= 0 {
			u.Path = u.Path[:i] + "/edital"
		}
		u.Fragment = ""
		chave := u.Host + u.Path + u.RawQuery
		if visto[chave] {
			continue
		}
		visto[chave] = true
		out = append(out, Banca{Nome: b.Nome, Site: u.String()})
	}
	return out
}

// varrerSitesBancas lê todos os sites (inclusive os especiais) uma vez e devolve
// os concursos achados pelo leitor genérico e as páginas para a conferência.
func varrerSitesBancas(prog func(string), bancas []Banca) ([]*Concurso, map[string]*PaginaBanca, int) {
	lista := paginasParaVarrer(bancas)
	// sites especiais e sem datas também entram para a conferência (presença do nome)
	extras := []Banca{
		{Nome: "Cebraspe", Site: "https://www.cebraspe.org.br/concursos/"},
		{Nome: "FGV", Site: "https://conhecimento.fgv.br/concursos"},
		{Nome: "FGV", Site: "https://conhecimento.fgv.br/concursos?page=1"},
		{Nome: "FCC", Site: "https://www.concursosfcc.com.br/concursoInscricaoAberta.html"},
		{Nome: "Cesgranrio", Site: "https://www.cesgranrio.org.br/page_category/inscricoes-abertas/"},
		{Nome: "Vunesp", Site: "https://www.vunesp.com.br/busca/concurso/inscricoes%20abertas"},
	}
	for _, e := range extras {
		lista = append(lista, Banca{Nome: e.Nome, Site: e.Site, Obs: "so-conferir"})
	}
	var mu sync.Mutex
	paginas := map[string]*PaginaBanca{}
	var out []*Concurso
	ok, feitos := 0, 0
	paralelo(lista, 24, func(b Banca) {
		h, err := baixarRapido(b.Site)
		mu.Lock()
		feitos++
		if feitos%20 == 0 || feitos == len(lista) {
			prog(fmt.Sprintf("Sites das bancas da sua lista: %d de %d", feitos, len(lista)))
		}
		mu.Unlock()
		if err != nil || len(h) < 200 {
			return
		}
		var itens []*Concurso
		if b.Obs != "so-conferir" {
			itens = lerListaGenerica(h, b.Site, b.Nome)
		}
		hl, _, ancs := linhasComPos(h)
		pg := &PaginaBanca{Banca: b.Nome, URL: b.Site, Texto: " " + reTodoEsp.ReplaceAllString(semAcento(limpar(hl)), " ") + " ", Links: ancs, Itens: itens}
		mu.Lock()
		ok++
		chave := chaveBanca(b.Nome)
		if ant, existe := paginas[chave]; existe {
			ant.Texto += pg.Texto
			ant.Links = append(ant.Links, pg.Links...)
			ant.Itens = append(ant.Itens, pg.Itens...)
		} else {
			paginas[chave] = pg
		}
		out = append(out, itens...)
		mu.Unlock()
	})
	sort.SliceStable(out, func(i, j int) bool { return out[i].InscFim < out[j].InscFim })
	// o mesmo concurso aparece mais de uma vez no site da mesma banca: fica um só (o título mais completo)
	unicos := map[string]*Concurso{}
	var limpos []*Concurso
	for _, c := range out {
		tk := tokensFortes(c)
		sort.Strings(tk)
		chave := chaveBanca(c.Banca) + "|" + strings.Join(tk, " ") + "|" + c.InscFim
		if len(tk) == 0 {
			chave = chaveBanca(c.Banca) + "|" + semAcento(c.Titulo) + "|" + c.InscFim
		}
		if ant, ok := unicos[chave]; ok {
			if len(c.Titulo) > len(ant.Titulo) && len(c.Titulo) < 140 {
				ant.Titulo = c.Titulo
			}
			continue
		}
		unicos[chave] = c
		limpos = append(limpos, c)
	}
	out = limpos
	return out, paginas, ok
}
