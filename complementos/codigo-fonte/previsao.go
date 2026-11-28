package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Previsão de cargos para concursos ainda SEM edital (Banca contratada, Confirmado, Autorizado...).
//
// Ordem de preferência:
//  1. cargos anunciados na NOTÍCIA da confirmação (texto e quadro-resumo do JC / matéria da Central);
//  2. cargos do ÚLTIMO CONCURSO do mesmo órgão (as matérias quase sempre contam "como foi a última seleção");
//  3. cargos que esse TIPO de órgão costuma oferecer (dados/orgaos.json, campo "cargosPrevistos"),
//     filtrados pela escolaridade e pelas palavras da manchete ("oficiais", "guardas", "servidores"...).
// Quando o edital sai, o concurso passa para a lista principal e tudo isso é trocado pelo que está no edital.

const versaoNoticia = 1 // aumente para reler as notícias guardadas quando o leitor mudar

// NoticiaLida: o que foi aproveitado da matéria sobre um concurso previsto.
type NoticiaLida struct {
	V             int               `json:"v"`
	Quando        time.Time         `json:"quando"`
	Atual         []CargoInfo       `json:"atual,omitempty"`    // cargos do NOVO concurso citados na matéria
	Anterior      []CargoInfo       `json:"anterior,omitempty"` // cargos do último concurso
	Ultimo        string            `json:"ultimo,omitempty"`   // "O último concurso ocorreu em 2023, com 44 vagas... banca Idib"
	ProvaAnterior []string          `json:"prova,omitempty"`    // "Língua portuguesa – 10 questões"
	Quadro        map[string]string `json:"quadro,omitempty"`   // quadro-resumo do JC: cargos, organizadora, cidades...
}

// ---------- cache das notícias (cache/noticias.json) ----------

var (
	muNoticias    sync.Mutex
	cacheNoticias map[string]*NoticiaLida
)

func carregarNoticias() {
	muNoticias.Lock()
	defer muNoticias.Unlock()
	if cacheNoticias != nil {
		return
	}
	cacheNoticias = map[string]*NoticiaLida{}
	if b, err := os.ReadFile(filepath.Join(pastaCache, "noticias.json")); err == nil {
		json.Unmarshal(b, &cacheNoticias)
	}
}

func salvarNoticias() {
	muNoticias.Lock()
	defer muNoticias.Unlock()
	for k, v := range cacheNoticias {
		if v == nil || time.Since(v.Quando) > 45*24*time.Hour {
			delete(cacheNoticias, k)
		}
	}
	b, _ := json.Marshal(cacheNoticias)
	os.WriteFile(filepath.Join(pastaCache, "noticias.json"), b, 0644)
}

// lerNoticiasJC baixa (uma vez) a matéria de cada concurso previsto do JC e guarda o que foi lido.
func lerNoticiasJC(lista []*Concurso, prog func(string)) {
	carregarNoticias()
	var pendentes []*Concurso
	for _, c := range lista {
		if c.FaseLink == "" || !strings.HasPrefix(c.FaseLink, jcBase) {
			continue
		}
		muNoticias.Lock()
		n := cacheNoticias[c.FaseLink]
		muNoticias.Unlock()
		if n != nil && n.V == versaoNoticia {
			c.noticia = n
			continue
		}
		pendentes = append(pendentes, c)
	}
	if len(pendentes) > 0 {
		prog("Lendo as notícias dos concursos confirmados (cargos e último concurso)...")
	}
	paralelo(pendentes, 6, func(c *Concurso) {
		h, err := baixar(c.FaseLink)
		if err != nil {
			return
		}
		n := lerNoticiaJC(h)
		muNoticias.Lock()
		cacheNoticias[c.FaseLink] = n
		muNoticias.Unlock()
		c.noticia = n
	})
	if len(pendentes) > 0 {
		salvarNoticias()
	}
}

var (
	reQuadroJC       = regexp.MustCompile(`(?s)<strong>\s*([^<:]{3,40}?)\s*:\s*</strong>(.*?)(?:<br\s*/?>|</p>)`)
	reUltimoTit      = regexp.MustCompile(`(?i)^.{0,60}?(saiba como foi|como foi (o|a) [úu]ltim|relembre|[úu]ltim[oa]s? (concurso|sele[çc][ãa]o|edital|certame|processo seletivo)s?\b)`)
	reUltimoFrase    = regexp.MustCompile(`(?i)^(\S+\s+){0,3}[úu]ltim[oa]s? (concurso|sele[çc][ãa]o|edital|certame|processo seletivo)[^.]{0,120}\b(ocorreu|foi realizad|aconteceu|em (19|20)\d\d|h[áa] (mais de )?\d+)`)
	reAnoNot         = regexp.MustCompile(`\b(19|20)\d\d\b`)
	reQuestoesNot    = regexp.MustCompile(`(?i)^(.{3,90}?)\s*[-–:]\s*(\d{1,3})\s*quest`)
	reLinhaNumero    = regexp.MustCompile(`(?i)^(.{2,120}?)\s*[:–—-]\s*(\d{1,5}|cr|cadastro reserva)(?:\s*\+\s*(?:cr|r|cadastro reserva))?\s*(?:vagas?|cadastros?)?\s*[.;]?$`)
	reCabecalhoNot   = regexp.MustCompile(`(?i)^(?:e |já |por fim,?\s*|no caso d[eoa]s?\s*|para\s+|em\s+)+(.{3,90}?)\s*[:,]?\s*$`)
	reNumItem        = regexp.MustCompile(`\s*[-–:(]\s*\d.*$`)
	reCabecalhoLista = regexp.MustCompile(`cargo|carreira|funco|seguintes|nivel|ensino|vagas|oportunidades|especialidade|area`)
	reLeiaTambem     = regexp.MustCompile(`(?i)^(leia tamb[ée]m|veja tamb[ée]m|saiba mais)\b`)
	reProsaCargo     = regexp.MustCompile(`(?i)(?:para\s+(?:o|os|a|as)\s+(?:cargos?|carreiras?|fun[çc][õo]es|fun[çc][ãa]o|empregos?|postos?)\s+de|(?:cargos?|carreiras?)\s+de|vagas?\s+(?:para|de)(?:\s+(?:o|os|a|as)\s+(?:cargos?|carreiras?)\s+de)?|cadastros?\s+(?:reserva\s+)?para|oportunidades\s+(?:para|de)|sele[çc][ãa]o\s+(?:para|de)|edital\s+(?:para|de)|oferta\s+(?:ser[áa]\s+|foi\s+)?de\s+[^.]{0,40}?\s+para)\s+([^.;()?!]{3,220})`)
	reSepLista       = regexp.MustCompile(`(?i)\s*(?:,|;|\s+e\s+|\s+ou\s+|\s+al[ée]m de\s+)\s*`)
	reCorteProsa     = regexp.MustCompile(`(?i)\s+(com|na|nas|no|nos|em|que|para|lota[çc][ãa]o|sendo|cujo|cuja|de n[íi]vel|n[íi]vel|nos n[íi]veis|dos n[íi]veis|das [áa]reas|entre|at[ée]|al[ée]m|conforme|onde|pelo|pela|j[áa]|ainda|mais|tamb[ée]m)\b.*$`)
	reNumExtenso     = regexp.MustCompile(`(?i)^(\d{1,5}|uma?|duas|dois|tr[êe]s|quatro|cinco|seis|sete|oito|nove|dez|cem|mil)\s+(vagas?|cadastros?)?\s*(de|para)?\s*`)
)

// lerNoticiaJC lê a página de uma notícia do JC: o texto da matéria e o quadro "Resumo do Concurso".
func lerNoticiaJC(h string) *NoticiaLida {
	art := ""
	if i := strings.Index(h, `class="artigo_texto`); i > 0 {
		fim := len(h)
		if j := strings.Index(h[i:], `concurso_box`); j > 0 {
			fim = i + j
		} else if j := strings.Index(h[i:], `<footer`); j > 0 {
			fim = i + j
		}
		art = textoArtigo("<div " + h[i:min(fim, i+60000)])
	}
	quadro := map[string]string{}
	if i := strings.Index(h, `concurso_box`); i > 0 {
		trecho := h[i:min(len(h), i+6000)]
		if j := strings.Index(trecho, "</p>"); j > 0 {
			trecho = trecho[:j+4]
		}
		for _, m := range reQuadroJC.FindAllStringSubmatch(trecho, -1) {
			v := limpar(m[2])
			if v == "" || strings.EqualFold(v, "Não definido") || strings.EqualFold(v, "Nao definido") {
				continue
			}
			quadro[semAcento(strings.TrimSpace(m[1]))] = v
		}
	}
	n := analisarNoticia(art)
	if len(quadro) > 0 {
		n.Quadro = quadro
	}
	return n
}

// analisarNoticia separa a matéria em "novo concurso" e "último concurso" e acha os cargos de cada parte.
func analisarNoticia(art string) *NoticiaLida {
	n := &NoticiaLida{V: versaoNoticia, Quando: time.Now()}
	if art == "" {
		return n
	}
	var linhas []string
	pular := 0
	for _, l := range strings.Split(art, "\n") {
		l = strings.TrimSpace(l)
		if reLeiaTambem.MatchString(l) {
			pular = 5 // as próximas linhas são manchetes de outras notícias
			continue
		}
		if pular > 0 {
			// manchete: curta e sem ponto final
			if len(l) < 170 && !strings.HasSuffix(l, ".") && !strings.HasSuffix(l, ":") {
				pular--
				continue
			}
			pular = 0
		}
		if l != "" {
			linhas = append(linhas, l)
		}
	}
	corte := len(linhas)
	for i, l := range linhas {
		if (len(l) < 130 && reUltimoTit.MatchString(l)) || reUltimoFrase.MatchString(l) {
			corte = i
			break
		}
	}
	atual, anterior := linhas[:corte], linhas[corte:]
	n.Atual = cargosNaNoticia(atual)
	if len(anterior) > 0 {
		n.Anterior = cargosNaNoticia(anterior)
		// resumo do último concurso: a frase com o ano
		for _, l := range anterior[:min(len(anterior), 4)] {
			if reAnoNot.MatchString(l) && len(l) > 40 {
				n.Ultimo = resumirFrases(l, 380)
				break
			}
		}
		// como foi a prova (matérias do JC: "língua portuguesa - 10 questões")
		for _, l := range anterior {
			if m := reQuestoesNot.FindStringSubmatch(reMarcadores.ReplaceAllString(l, "")); m != nil && len(n.ProvaAnterior) < 15 {
				n.ProvaAnterior = append(n.ProvaAnterior, maiusculaInicial(strings.TrimSpace(m[1]))+" – "+m[2]+" questões")
			}
		}
	}
	return n
}

// cargosNaNoticia junta três leitores: tabelas e listas (cargosDoTextoFonte), listas "nome - N vagas"
// com cabeçalho ("Para analista, na capital:"), e frases ("para os cargos de analista e assistente judiciário").
func cargosNaNoticia(linhas []string) []CargoInfo {
	if len(linhas) == 0 {
		return nil
	}
	var out []CargoInfo
	visto := map[string]bool{}
	add := func(ci CargoInfo) {
		ci.Nome = sanearNomeNoticia(ci.Nome)
		if ci.Nome == "" {
			return
		}
		ci.Nome = limparNomeCargo(ci.Nome)
		k := semAcento(ci.Nome)
		if len(k) < 4 || visto[k] || !nomeCargoValido(ci.Nome) || len(strings.Fields(k)) > 10 {
			return
		}
		// mesmo cargo sem a especialidade já listado com ela (ou vice-versa): fica o mais completo
		for i, o := range out {
			ko := semAcento(o.Nome)
			if strings.HasPrefix(k, ko+" – ") {
				out[i] = ci
				visto[k] = true
				return
			}
			if strings.HasPrefix(ko, k+" – ") {
				return
			}
		}
		visto[k] = true
		out = append(out, ci)
	}
	for _, ci := range cargosDoTextoFonte(strings.Join(linhas, "\n")) {
		add(ci)
	}
	// listas com cabeçalho
	base, nivel := "", ""
	emLista := false // depois de "para os seguintes cargos:" / "Para nível superior:" vêm itens sem número
	for _, l := range linhas {
		l = strings.TrimSpace(reMarcadores.ReplaceAllString(l, ""))
		kl := semAcento(l)
		if strings.HasSuffix(l, ":") || (len(l) < 70 && reCabecalhoNot.MatchString(l) && strings.HasPrefix(kl, "para ")) {
			base = ""
			emLista = strings.HasSuffix(l, ":") && reCabecalhoLista.MatchString(kl) && !strings.Contains(kl, "quest") && !strings.Contains(kl, "etapa") && !strings.Contains(kl, "beneficio") && !strings.Contains(kl, "conteudo")
			if m := reNivelProsa.FindString(l); m != "" {
				nivel = maiusculaInicial(m)
			} else if strings.Contains(kl, "questoes") || strings.Contains(kl, "prova") || strings.Contains(kl, "beneficio") {
				nivel = ""
			}
			if m := reCabecalhoNot.FindStringSubmatch(l); m != nil {
				cab := strings.TrimSpace(strings.SplitN(m[1], ",", 2)[0])
				kc := semAcento(cab)
				if cabecaCargo(kc) || cargoNaBase(cab) != nil {
					base = capitalizarCargo(reCorteProsa.ReplaceAllString(cab, ""))
				}
			}
			continue
		}
		m := reLinhaNumero.FindStringSubmatch(l)
		if m == nil {
			if emLista {
				item := strings.TrimSpace(strings.TrimSuffix(strings.TrimRight(l, ";,. "), " e"))
				item = strings.TrimRight(item, ";,. ")
				item = strings.TrimSpace(reNumItem.ReplaceAllString(item, ""))
				ki := semAcento(item)
				if len(item) > 100 || len(strings.Fields(ki)) > 10 {
					emLista = false
					continue
				}
				if (cabecaCargo(ki) || cargoNaBase(item) != nil) && !reVerboAtrib.MatchString(ki) {
					b, a := separarArea(item)
					ci := CargoInfo{Nome: b, Area: a}
					if a != "" {
						ci.Nome = b + " – " + a
					}
					if nivel != "" {
						ci.Requisito, ci.ReqFonte = nivel, "fonte"
					}
					add(ci)
				}
			}
			continue
		}
		nome := strings.TrimSpace(m[1])
		kn := semAcento(nome)
		if strings.Contains(kn, "quest") || strings.Contains(kn, "prova") || reAnoNot.MatchString(nome) {
			continue
		}
		reconhecido := cabecaCargo(kn) || cargoNaBase(nome) != nil
		ci := CargoInfo{Vagas: strings.ToUpper(m[2])}
		if strings.HasPrefix(semAcento(ci.Vagas), "cadastro") {
			ci.Vagas = "CR"
		}
		switch {
		case base != "" && (kn == "sem especialidade" || kn == "geral"):
			ci.Nome = base
		case base != "" && !strings.HasPrefix(kn, semAcento(base)) && !(reconhecido && cargoNaBase(nome) != nil && cargoNaBase(nome) != cargoNaBase(base)):
			ci.Nome, ci.Area = base+" – "+maiusculaInicial(nome), maiusculaInicial(nome)
		case reconhecido:
			b, a := separarArea(nome)
			ci.Nome, ci.Area = b, a
			if a != "" {
				ci.Nome = b + " – " + a
			}
		default:
			continue
		}
		if nivel != "" {
			ci.Requisito, ci.ReqFonte = nivel, "fonte"
		}
		add(ci)
	}
	// frases
	for _, par := range linhas {
		nivelFrase := ""
		if m := reNivelProsa.FindString(par); m != "" {
			nivelFrase = maiusculaInicial(m)
		}
		for _, m := range reProsaCargo.FindAllStringSubmatch(par, -1) {
			for _, pedaco := range reSepLista.Split(m[1], -1) {
				p := strings.TrimSpace(reNumExtenso.ReplaceAllString(strings.TrimSpace(pedaco), ""))
				for _, pre := range []string{"o cargo de ", "a carreira de ", "os cargos de ", "provimento efetivo de ", "provimento de ", "nível superior de ", "nível médio de "} {
					if strings.HasPrefix(strings.ToLower(p), pre) {
						p = p[len(pre):]
					}
				}
				p = reCorteProsa.ReplaceAllString(p, "")
				p = strings.Trim(p, " “”\"'.-–:")
				kp := semAcento(p)
				if len(kp) < 4 || len(strings.Fields(kp)) > 6 || strings.HasPrefix(kp, "nivel") || strings.HasPrefix(kp, "ensino") ||
					strings.HasPrefix(kp, "cargos") || strings.HasPrefix(kp, "diversos") || strings.HasPrefix(kp, "preench") || strings.HasPrefix(kp, "formar") ||
					strings.HasPrefix(kp, "nova") || strings.HasPrefix(kp, "novo") || strings.HasPrefix(kp, "todos") || strings.HasPrefix(kp, "servidores") {
					continue
				}
				if !cabecaCargo(kp) && cargoNaBase(p) == nil {
					continue
				}
				if cargoNaBase(p) == nil && reVerboAtrib.MatchString(kp) {
					continue
				}
				ci := CargoInfo{Nome: capitalizarCargo(p)}
				if nivelFrase != "" {
					ci.Requisito, ci.ReqFonte = nivelFrase, "fonte"
				}
				add(ci)
			}
		}
	}
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

// aplicarNoticia passa para o concurso o que a notícia trouxe (banca, cidades, vagas, cargos).
func aplicarNoticia(c *Concurso) {
	n := c.noticia
	if n == nil {
		return
	}
	q := n.Quadro
	if v := q["organizadora"]; v != "" && vazio(c.Banca) && len(v) <= 45 && !strings.ContainsAny(v, "–") && !strings.Contains(semAcento(v), "providenc") {
		v = strings.TrimPrefix(strings.TrimPrefix(v, "www."), "WWW.")
		c.Banca = v
	}
	if v := q["cidades"]; v != "" && len(c.Cidades) == 0 {
		for _, m := range reJcCidade.FindAllStringSubmatch(v, -1) {
			c.Cidades = juntarUnicos(c.Cidades, strings.TrimSpace(m[1]))
		}
	}
	if v := q["vagas"]; v != "" && vazio(c.Vagas) {
		c.Vagas = v
	}
	if v := q["faixa de salario"]; v != "" && vazio(c.Salario) {
		c.Salario = v
	}
	if v := q["cargos"]; v != "" && len(c.Cargos) == 0 {
		c.Cargos = juntarUnicos(nil, strings.Split(v, ",")...)
	}
	if len(n.Atual) > len(c.CargosDet) {
		c.CargosDet = n.Atual
	}
	c.CargosAnteriores = n.Anterior
	c.UltimoConcurso = n.Ultimo
	c.ProvaAnterior = n.ProvaAnterior
}

// ---------- previsão pelo tipo de órgão ----------

type cargoPrevisto struct {
	Nome  string `json:"nome"`
	Nivel string `json:"nivel"`
}

// generico: cargo sem especialidade que não diz quase nada ("Técnico", "Analista", "Professor")
func cargoGenerico(nome string) bool {
	k := semAcento(strings.TrimSpace(nome))
	switch k {
	case "tecnico", "tecnicos", "analista", "analistas", "assistente", "auxiliar", "agente", "professor", "professores", "medico",
		"fiscal", "oficial", "oficiais", "especialista", "engenheiro", "tecnico de nivel superior", "nivel superior", "nivel medio":
		return true
	}
	return false
}

// pistasDoTitulo: raízes dos nomes de cargo citados no título/manchete ("oficiais" -> "oficia", "guardas" -> "guarda")
func pistasDoTitulo(c *Concurso) []string {
	var out []string
	visto := map[string]bool{}
	for _, w := range strings.Fields(strings.NewReplacer("-", " ", ",", " ", ":", " ", ";", " ", "(", " ", ")", " ", "–", " ").Replace(semAcento(c.Titulo + " " + c.FaseTexto))) {
		for _, f := range []string{w, strings.TrimSuffix(w, "s"), strings.TrimSuffix(w, "es"), strings.TrimSuffix(w, "is") + "l"} {
			if len(f) >= 4 && cabecaCargo(f) && f != "agente" && f != "tecnico" && f != "auxiliar" && f != "assistente" && f != "especialista" {
				r := f
				if len(r) > 6 {
					r = r[:6]
				}
				if !visto[r] {
					visto[r] = true
					out = append(out, r)
				}
				break
			}
		}
	}
	return out
}

// filtrarPorPistas fica só com os cargos citados no título/manchete (quando há algum citado).
// Devolve nil quando o título cita um cargo que não está na lista.
func filtrarPorPistas(c *Concurso, l []CargoInfo) []CargoInfo {
	pistas := pistasDoTitulo(c)
	if len(pistas) == 0 {
		return l
	}
	var f []CargoInfo
	for _, ci := range l {
		k := " " + semAcento(ci.Nome)
		for _, p := range pistas {
			if strings.Contains(k, " "+p) {
				f = append(f, ci)
				break
			}
		}
	}
	return f
}

// previsaoPorTipo escolhe, entre os cargos típicos do tipo de órgão, os que combinam com a manchete e a escolaridade.
func previsaoPorTipo(c *Concurso, o *baseOrgao) []CargoInfo {
	if o == nil || len(o.CargosPrevistos) == 0 {
		return nil
	}
	pistas := " " + strings.Join(strings.Fields(strings.NewReplacer("-", " ", ",", " ", ":", " ", ";", " ", "(", " ", ")", " ").Replace(semAcento(c.Titulo+" "+c.FaseTexto))), " ") + " "
	l := o.CargosPrevistos
	// a manchete cita um cargo ("oficiais", "soldados", "professor", "guardas"): fica só ele
	var citados []cargoPrevisto
	for _, cp := range l {
		w := strings.Fields(semAcento(cp.Nome))
		if len(w) == 0 {
			continue
		}
		raiz := w[0]
		if len(raiz) > 6 {
			raiz = raiz[:6]
		}
		if strings.Contains(pistas, " "+raiz) {
			citados = append(citados, cp)
		}
	}
	if len(citados) > 0 {
		l = citados
	} else if strings.Contains(pistas, " servidores ") {
		// "seleção de servidores": tira os membros (juiz, promotor, defensor, delegado não entram)
		var s []cargoPrevisto
		for _, cp := range l {
			k := semAcento(cp.Nome)
			if !strings.HasPrefix(k, "juiz") && !strings.HasPrefix(k, "promotor") && !strings.HasPrefix(k, "defensor") {
				s = append(s, cp)
			}
		}
		l = s
	}
	// escolaridade informada pela notícia
	if len(c.Niveis) > 0 && !c.NivelInferido {
		quer := map[string]bool{}
		for _, nv := range c.Niveis {
			quer[nv] = true
			if nv == "Médio" {
				quer["Técnico"] = true
			}
			if nv == "Técnico" {
				quer["Médio"] = true
			}
		}
		var f []cargoPrevisto
		for _, cp := range l {
			if quer[cp.Nivel] {
				f = append(f, cp)
			}
		}
		if len(f) > 0 {
			l = f
		}
	}
	var out []CargoInfo
	for _, cp := range l {
		ci := CargoInfo{Nome: cp.Nome, Origem: "tipico"}
		if cp.Nivel != "" {
			ci.Requisito, ci.ReqFonte = "Nível "+strings.ToLower(cp.Nivel)+" (previsão)", "geral"
			if b := descricaoCargo(cp.Nome); b != nil && b.Requisito != "" {
				ci.Requisito = b.Requisito
			}
		}
		out = append(out, ci)
	}
	return out
}

// completarPrevisao: para concursos sem edital, garante uma lista de cargos para o candidato avaliar.
// Chamada dentro de montarResumo, antes de completar as descrições.
func completarPrevisao(c *Concurso, lista []CargoInfo, o *baseOrgao) []CargoInfo {
	c.PrevisaoBase = ""
	if c.Fase == "" {
		return lista
	}
	for i := range lista {
		if lista[i].Origem == "" {
			lista[i].Origem = "noticia"
		}
	}
	especificos := 0
	for _, ci := range lista {
		if !cargoGenerico(ci.Nome) {
			especificos++
		}
	}
	if especificos > 0 {
		c.PrevisaoBase = "noticia"
		return lista
	}
	// nada específico na notícia: usa o último concurso do órgão
	if len(c.CargosAnteriores) > 0 {
		var l []CargoInfo
		for _, ci := range c.CargosAnteriores {
			ci.Origem = "anterior"
			if ci.Vagas != "" {
				ci.Vagas = "" // eram as vagas do concurso passado
			}
			ci.Salario = ""
			l = append(l, ci)
		}
		// se a notícia citou um cargo genérico ("Analista"), fica só o que combina com ele
		if len(lista) > 0 {
			var f []CargoInfo
			for _, ci := range l {
				kc := semAcento(ci.Nome)
				for _, g := range lista {
					if strings.HasPrefix(kc, strings.TrimSuffix(semAcento(g.Nome), "s")) {
						f = append(f, ci)
						break
					}
				}
			}
			if len(f) > 0 {
				l = f
			}
		}
		if f := filtrarPorPistas(c, l); len(f) > 0 {
			c.PrevisaoBase = "anterior"
			return f
		}
	}
	if p := previsaoPorTipo(c, o); len(p) > 0 {
		// mantém o genérico da notícia se não houver um típico que o detalhe
		c.PrevisaoBase = "tipico"
		if len(lista) > 0 {
			var f []CargoInfo
			for _, ci := range p {
				kc := semAcento(ci.Nome)
				for _, g := range lista {
					if strings.HasPrefix(kc, strings.TrimSuffix(semAcento(g.Nome), "s")) {
						f = append(f, ci)
						break
					}
				}
			}
			if len(f) == 0 {
				c.PrevisaoBase = "noticia"
				return lista
			}
			p = f
		}
		return p
	}
	if len(lista) > 0 {
		c.PrevisaoBase = "noticia"
	}
	return lista
}

// ordemOrigem: para mostrar primeiro o que é mais confiável
func ordenarPorOrigem(l []CargoInfo) {
	peso := map[string]int{"": 0, "noticia": 1, "anterior": 2, "tipico": 3}
	sort.SliceStable(l, func(i, j int) bool { return peso[l[i].Origem] < peso[l[j].Origem] })
}

var (
	reNumeroInicio = regexp.MustCompile(`^\s*\d{1,3}\s*[.)\-–]\s*`)
	reHorasNome    = regexp.MustCompile(`(?i)\s*[-–]?\s*\d{1,2}\s*(h|hs|horas?)\b.*$`)
	cortaNomeNot   = map[string]bool{"ser": true, "sera": true, "serao": true, "sao": true, "foi": true, "foram": true, "deve": true, "devem": true, "contara": true, "poderao": true, "podera": true, "pode": true, "ja": true, "esta": true, "estao": true, "possuir": true, "tera": true, "terao": true, "fica": true, "ficam": true, "distribuidas": true, "distribuidos": true, "destinadas": true, "destinados": true, "criada": true, "criado": true, "necessario": true, "exigida": true, "exigido": true, "ocorreu": true, "nao": true, "constando": true, "estava": true, "seguinte": true, "conta": true, "contam": true, "contar": true, "sendo": true, "unificando": true, "oferecidas": true, "oferecida": true, "tem": true, "teve": true, "havera": true, "para": true, "nivel": true}
	inicioNomeNot  = map[string]bool{"para": true, "o": true, "os": true, "a": true, "as": true, "cargo": true, "cargos": true, "de": true, "da": true, "do": true, "na": true, "no": true, "funcao": true, "funcoes": true, "area": true, "carreira": true, "carreiras": true, "caso": true}
	fimNomeNot     = map[string]bool{"a": true, "o": true, "as": true, "os": true, "e": true, "de": true, "da": true, "do": true, "que": true, "em": true, "com": true, "area": true}
)

// sanearNomeNoticia limpa nomes tirados de frases: "Delegado é Necessário Possuir" -> "Delegado",
// "Ensino Médio/técnico – Técnico em estradas" -> "Técnico em estradas", "Enfermeiro 30 Horas" -> "Enfermeiro".
func sanearNomeNoticia(n string) string {
	if p := strings.SplitN(n, " – ", 2); len(p) == 2 {
		k := semAcento(p[0])
		if strings.HasPrefix(k, "ensino") || strings.HasPrefix(k, "nivel") || strings.HasPrefix(k, "niveis") {
			n = p[1]
		}
	}
	n = reHorasNome.ReplaceAllString(n, "")
	n = reNumeroInicio.ReplaceAllString(n, "")
	if p := strings.SplitN(n, " - ", 2); len(p) == 2 {
		k := semAcento(p[1])
		if strings.HasPrefix(k, "fundamental") || strings.HasPrefix(k, "funamental") || strings.HasPrefix(k, "medio") || strings.HasPrefix(k, "superior") || strings.HasPrefix(k, "ensino") || strings.HasPrefix(k, "nivel") {
			n = p[0]
		}
	}
	if kn := " " + semAcento(n) + " "; strings.Contains(kn, " de estado ") || strings.Contains(kn, " governador") || strings.Contains(kn, " prefeito") || strings.Contains(kn, " presidente") {
		return ""
	}
	ws := strings.Fields(n)
	for len(ws) > 1 && inicioNomeNot[semAcento(ws[0])] {
		ws = ws[1:]
	}
	for i, w := range ws {
		if i > 0 && cortaNomeNot[semAcento(strings.Trim(w, ".,;:"))] {
			ws = ws[:i]
			break
		}
	}
	for len(ws) > 1 && fimNomeNot[semAcento(ws[len(ws)-1])] {
		ws = ws[:len(ws)-1]
	}
	if len(ws) == 0 {
		return ""
	}
	k := semAcento(ws[0])
	if cortaNomeNot[k] || k == "nivel" || k == "niveis" || k == "ensino" || strings.HasPrefix(k, "medio") || strings.HasPrefix(k, "fundamental") || k == "superior" || k == "cargos" {
		return ""
	}
	out := strings.Join(ws, " ")
	if strings.ToUpper(out) == out && len(out) > 5 {
		out = capitalizarCargo(out)
	}
	return out
}
