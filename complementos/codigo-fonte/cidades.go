package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// CidadeUF é um município com o estado.
type CidadeUF struct {
	Nome string `json:"nome"`
	UF   string `json:"uf"`
}

// ---------- índice de municípios por palavras ----------

type nomeMun struct {
	tokens []string // sem acento, minúsculas
	nome   string
	ufs    []string
}

var indicePorPrimeira map[string][]nomeMun

var conectores = map[string]bool{"de": true, "do": true, "da": true, "dos": true, "das": true, "d": true, "e": true}

// nomes de município que também são palavras comuns em editais
var municipiosAmbiguos = map[string]bool{
	"uniao": true, "alianca": true, "esperanca": true, "liberdade": true, "progresso": true, "saude": true,
	"verdade": true, "central": true, "cristal": true, "pedreira": true, "barra": true, "mata": true, "ouro": true,
	"prata": true, "paraiso": true, "bonito": true, "formosa": true, "independencia": true, "harmonia": true,
	"triunfo": true, "salvador": false, "porto": true, "planalto": true, "bandeirantes": true, "palmeira": true,
	"floresta": true, "areia": true, "serrinha": true, "anta": true, "nova": true, "vera": true, "marilia": false,
	"cidade": true, "estado": true, "edital": true, "sede": true, "campos": true, "pontal": true, "cachoeira": true,
	"esplanada": true, "sobral": false, "guarda": true, "concordia": true, "boa vista": false, "jardim": true,
	"lagoa": true, "cascavel": false, "fortaleza": false, "aurora": true, "colina": true, "remanso": true,
	"jacare": true, "selvas": true, "redencao": true, "itapecerica": false, "lucena": true, "mirante": true,
	"oriente": true, "ocidente": true, "abreu": true, "assis": false, "brasil": true, "brasilia": false,
	"bom jesus": false, "goias": true, "para": true, "amapa": true, "acre": true, "parana": true, "tocantins": true,
	"maranhao": true, "piaui": true, "sergipe": true, "alagoas": true, "rondonia": true, "roraima": true,
	"pernambuco": true, "paraiba": true, "bahia": true, "amazonas": true, "rio grande": true, "candido": true,
	"marques": true, "meridiano": true, "registro": true, "vigia": true, "modelo": true, "fenix": true, "franca": false, "coronel": true, "general": true, "inscricao": true, "classificacao": true, "presidente": true, "itaporanga": false, "luz": true, "paz": true, "cruz": true, "gloria": true,
}

func prepararIndiceCidades() {
	indicePorPrimeira = map[string][]nomeMun{}
	for k, ufs := range indiceMunicipio {
		toks := strings.FieldsFunc(k, func(r rune) bool { return r == ' ' || r == '-' || r == '\'' })
		if len(toks) == 0 {
			continue
		}
		if len(toks) == 1 && (len(toks[0]) < 4 || municipiosAmbiguos[toks[0]]) {
			continue
		}
		if municipiosAmbiguos[k] {
			continue
		}
		indicePorPrimeira[toks[0]] = append(indicePorPrimeira[toks[0]], nomeMun{toks, nomeMunicipio[k], ufs})
	}
	// nomes mais longos primeiro ("São José dos Campos" antes de "São José")
	for k := range indicePorPrimeira {
		l := indicePorPrimeira[k]
		sort.Slice(l, func(i, j int) bool { return len(l[i].tokens) > len(l[j].tokens) })
	}
}

type tokenTxt struct {
	norm string
	cap  bool // começa com maiúscula
	ini  int  // posição (para olhar o contexto)
}

var reContextoVaga = regexp.MustCompile(`lotac|lotad|vaga|comarca|polo|unidade|regional|circunscric|delegacia|localidade|cadastro de reserva|cadastro reserva|microrregi|campus|distribuid|exercicio|atuacao|area de atuacao|municipio de lotacao|sede de trabalho`)
var reContextoProva = regexp.MustCompile(`prova|aplicac|aplicad|realizac|realizad|exame|avaliacao`)

var (
	reAntesNaoCidade  = regexp.MustCompile(`(estado|governo|constituicao|universidade|tribunal de justica|tribunal de contas|justica|assembleia legislativa|conselho regional[a-z ]*|conselho[a-z ]*|imprensa oficial|diario oficial|policia (civil|militar)|ministerio publico|defensoria publica|procuradoria geral|horario( oficial)?|fuso)( d[aeo]s?)?\s*$`)
	reDepoisNaoCidade = regexp.MustCompile(`^\s*:\s*\S|^\s*,\s*(19|20)\d\d|^\s*\(?(19|20)\d\d\)?[.,]`)
	reMarcaCidade     = regexp.MustCompile(`(municipio|cidade|capital|comarca|regional|polo|unidade|sede)( d[aeo]s?)?\s*$|\bem\s*$|\bnas? (cidades?|municipios?) d[aeo]s? [a-z ,]*$`)
	reUFColada        = regexp.MustCompile(`^\s*[/\-–(]\s*[A-Z]{2}\b|^\s*\(capital\)|^\s*-\s*capital`)
	nomeDeEstado      = map[string]bool{"sao paulo": true, "rio de janeiro": true, "amapa": true, "para": true, "goias": true, "acre": true,
		"amazonas": true, "parana": true, "tocantins": true, "maranhao": true, "piaui": true, "sergipe": true, "alagoas": true,
		"rondonia": true, "roraima": true, "pernambuco": true, "paraiba": true, "bahia": true, "espirito santo": true}
)

// fraseDe devolve a frase (ou item numerado) do edital onde está a posição p.
func fraseDe(t string, p int) string {
	ini := max(0, p-350)
	comeco := ini
	antes := t[ini:p]
	for _, sep := range []string{". ", ".\n", ";\n", "\n\n", ":\n"} {
		if k := strings.LastIndex(antes, sep); k >= 0 && ini+k+len(sep) > comeco {
			comeco = ini + k + len(sep)
		}
	}
	fim := min(len(t), p+350)
	resto := t[p:fim]
	corte := len(resto)
	for _, sep := range []string{". ", ".\n", ";\n", "\n\n"} {
		if k := strings.Index(resto, sep); k >= 0 && k < corte {
			corte = k
		}
	}
	return t[comeco : p+corte]
}

var reContextoEndereco = regexp.MustCompile(`\brua\b|avenida|\bav\.|\bcep\b|telefone|\bfone\b|cnpj|e-mail|email|horario de atendimento|sede da (banca|fundacao|instituto|organizadora)|endereco|caixa postal|bairro|\bsala\b|andar|n[ºo°] ?\d{2,}`)

func tokenizar(t string) []tokenTxt {
	var out []tokenTxt
	var b strings.Builder
	ini := -1
	flush := func(fim int) {
		if b.Len() > 0 {
			w := b.String()
			rs := []rune(w)
			out = append(out, tokenTxt{semAcento(w), unicode.IsUpper(rs[0]), ini})
			b.Reset()
		}
		ini = -1
	}
	for i, r := range t {
		if unicode.IsLetter(r) || (r == '\'' && b.Len() > 0) {
			if ini < 0 {
				ini = i
			}
			b.WriteRune(r)
		} else {
			flush(i)
			// "/SP", "- SP" vira um token também (para identificar o estado)
		}
	}
	flush(len(t))
	return out
}

// cidadesNoEdital acha os municípios citados no edital, separando cidades com vagas e cidades de prova.
func cidadesNoEdital(txt string, ufsConcurso []string) (vagas, provas []CidadeUF) {
	if indicePorPrimeira == nil {
		prepararIndiceCidades()
	}
	toks := tokenizar(txt)
	ufOk := map[string]bool{}
	for _, u := range ufsConcurso {
		if u != "" && u != "BR" {
			ufOk[u] = true
		}
	}
	contaV := map[string]int{}
	contaP := map[string]int{}
	ufDe := map[string]string{}
	nomeDe := map[string]string{}
	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		if !tk.cap {
			continue
		}
		cands := indicePorPrimeira[tk.norm]
		if len(cands) == 0 {
			continue
		}
		for _, cand := range cands {
			n := len(cand.tokens)
			if i+n > len(toks) {
				continue
			}
			ok := true
			for k := 0; k < n; k++ {
				t2 := toks[i+k]
				if t2.norm != cand.tokens[k] {
					ok = false
					break
				}
				// palavras principais do nome com maiúscula ("São José dos Campos")
				if !conectores[t2.norm] && !t2.cap {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			// estado: "/SP", "- SP", "(SP)" logo depois, ou o estado do concurso
			uf := ""
			if i+n < len(toks) {
				prox := strings.ToUpper(toks[i+n].norm)
				if len(prox) == 2 && ufValida(prox) {
					entre := txt[toks[i+n-1].ini:toks[i+n].ini]
					if len(entre) < 40 && strings.ContainsAny(entre[len(toks[i+n-1].norm):], "/-(–") {
						for _, u := range cand.ufs {
							if u == prox {
								uf = u
							}
						}
					}
				}
			}
			if uf == "" {
				for _, u := range cand.ufs {
					if ufOk[u] {
						uf = u
					}
				}
			}
			if uf == "" && len(ufOk) == 0 && len(cand.ufs) == 1 {
				uf = cand.ufs[0]
			}
			if uf == "" {
				break
			}
			// falsos positivos: "Estado de São Paulo", "São Paulo: Cortez, 2011" (bibliografia),
			// "horário de Brasília", "Tribunal de Justiça de São Paulo"
			antes := semAcento(txt[max(0, tk.ini-45):tk.ini])
			fimNome := toks[i+n-1].ini + len(toks[i+n-1].norm)
			depois := txt[min(len(txt), fimNome):min(len(txt), fimNome+25)]
			if reAntesNaoCidade.MatchString(antes) || reDepoisNaoCidade.MatchString(depois) {
				i += n - 1
				break
			}
			// nome de cidade igual ao de estado (São Paulo, Rio de Janeiro) só vale com "/SP", "município de", "capital"...
			if nomeDeEstado[semAcento(cand.nome)] && !reMarcaCidade.MatchString(antes) && !reUFColada.MatchString(depois) {
				i += n - 1
				break
			}
			// a frase onde a cidade aparece decide se é cidade de vaga ou de prova
			cs := semAcento(fraseDe(txt, tk.ini))
			// endereço (rua, CEP, telefone...) logo em volta, dentro da mesma frase: ignora
			frase := fraseDe(txt, tk.ini)
			if pf := strings.Index(frase, txt[tk.ini:min(len(txt), tk.ini+len(cand.nome))]); pf >= 0 {
				perto := frase[max(0, pf-70):min(len(frase), pf+len(cand.nome)+70)]
				if reContextoEndereco.MatchString(semAcento(perto)) {
					break
				}
			}
			chave := semAcento(cand.nome) + "|" + uf
			ufDe[chave], nomeDe[chave] = uf, cand.nome
			ehProva := reContextoProva.MatchString(cs)
			ehVaga := reContextoVaga.MatchString(cs)
			if ehProva && ehVaga {
				// "vagas ... prova" na mesma frase: decide pela palavra mais perto da cidade
				pos := strings.Index(cs, semAcento(cand.nome))
				dp, dv := distMaisPerto(cs, reContextoProva, pos), distMaisPerto(cs, reContextoVaga, pos)
				ehProva, ehVaga = dp <= dv, dv < dp
			}
			if ehProva {
				contaP[chave]++
			}
			if ehVaga {
				contaV[chave]++
			}
			i += n - 1
			break
		}
	}
	montar := func(m map[string]int) []CidadeUF {
		var out []CidadeUF
		for k := range m {
			out = append(out, CidadeUF{nomeDe[k], ufDe[k]})
		}
		sort.Slice(out, func(i, j int) bool {
			if m[semAcento(out[i].Nome)+"|"+out[i].UF] != m[semAcento(out[j].Nome)+"|"+out[j].UF] {
				return m[semAcento(out[i].Nome)+"|"+out[i].UF] > m[semAcento(out[j].Nome)+"|"+out[j].UF]
			}
			return out[i].Nome < out[j].Nome
		})
		if len(out) > 400 {
			out = out[:400]
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Nome < out[j].Nome })
		return out
	}
	return montar(contaV), montar(contaP)
}

func distMaisPerto(s string, re *regexp.Regexp, pos int) int {
	melhor := 1 << 30
	if pos < 0 {
		pos = 0
	}
	for _, m := range re.FindAllStringIndex(s, -1) {
		d := m[0] - pos
		if d < 0 {
			d = -d
		}
		if d < melhor {
			melhor = d
		}
	}
	return melhor
}

// ---------- abrangência ----------

var palavrasOrgao = map[string]bool{"prefeitura": true, "camara": true, "municipio": true, "municipal": true, "guarda": true,
	"vereadores": true, "procurador": true, "procuradoria": true, "cidade": true, "saude": true, "concurso": true, "processo": true,
	"seletivo": true, "publico": true, "edital": true, "professores": true, "servico": true, "autarquia": true, "instituto": true, "previdencia": true}

// cidadeNoTitulo acha um município citado no título/órgão ("Guarda de Salvador", "PGM Apucarana PR").
func cidadeNoTitulo(t, ufConc string) (CidadeUF, bool) {
	if indicePorPrimeira == nil {
		prepararIndiceCidades()
	}
	toks := tokenizar(t)
	for i := 0; i < len(toks); i++ {
		if !toks[i].cap {
			continue
		}
		for _, cand := range indicePorPrimeira[toks[i].norm] {
			n := len(cand.tokens)
			if i+n > len(toks) {
				continue
			}
			ok := true
			for k := 0; k < n; k++ {
				if toks[i+k].norm != cand.tokens[k] || (!conectores[toks[i+k].norm] && !toks[i+k].cap) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			uf := ""
			if i+n < len(toks) {
				prox := strings.ToUpper(toks[i+n].norm)
				for _, u := range cand.ufs {
					if u == prox && len(toks[i+n].norm) == 2 {
						uf = u
					}
				}
			}
			// parte de um nome próprio ("José Pedro de Oliveira", "Vale do Itajaí"): ignora,
			// a não ser que venha com o estado colado ("Recife/PE")
			if uf == "" {
				j := i - 1
				for j >= 0 && conectores[toks[j].norm] {
					j--
				}
				if j >= 0 && toks[j].cap && !palavrasOrgao[toks[j].norm] {
					w := t[toks[j].ini:]
					if k := strings.IndexAny(w, " -–/(),"); k > 0 {
						w = w[:k]
					}
					if strings.ToUpper(w) != w { // sigla em maiúsculas (FJPO, ISS) pode
						break
					}
				}
			}
			if uf == "" && ufConc != "" {
				for _, u := range cand.ufs {
					if u == ufConc {
						uf = u
					}
				}
				if uf == "" {
					break // a cidade com esse nome é de outro estado
				}
			}
			if uf == "" && len(cand.ufs) == 1 {
				uf = cand.ufs[0]
			}
			if uf != "" {
				return CidadeUF{cand.nome, uf}, true
			}
			break
		}
	}
	return CidadeUF{}, false
}

var (
	reFederal          = regexp.MustCompile(`federal|nacional|\bbrasil\b|ministerio|\binss\b|\bibge\b|correios|petrobras|transpetro|caixa economica|banco do brasil|\bbnb\b|\bbasa\b|bndes|marinha|exercito|aeronautica|camara dos deputados|senado|receita federal|\bpf\b|\bprf\b|\bagu\b|\bcgu\b|\btcu\b|\bstf\b|\bstj\b|\btst\b|\bstm\b|\btse\b|ebserh|\bcnu\b|unificado|anvisa|anatel|aneel|anac|antt|antaq|\bans\b|ancine|\binb\b|abdi|embrapa|fiocruz|dataprev|serpro|conab|funai|ibama|icmbio|incra|dnit|banco central|\bbcb\b|\bcvm\b|susep|previc|abin|itamaraty|\bmre\b|\bdpu\b|\bmpu\b|\bmpf\b|\bmpt\b|\bcade\b|\binpi\b|\binmetro\b`)
	reMunicipal        = regexp.MustCompile(`prefeitura|camara municipal|camara de vereadores|\bcamara de\b|municipio d|municipal|saae|samae|servico autonomo|guarda civil municipal|guarda municipal|instituto de previdencia (do|dos) (municipio|servidores municipais)|\bipm\b|\bipsm\b|autarquia municipal|fundacao municipal|hospital municipal|emdurb|semae|daae|dae\b`)
	reEstadualRegional = regexp.MustCompile(`\btrf\b|\btrt\b|\btre\b|tribunal regional|regiao|\bif[a-z]{1,4}\b|instituto federal|universidade federal|\buf[a-z]{1,4}\b|conselho regional|\bcr[a-z]{1,3}\b`)
)

var reOrgaoEstadual = regexp.MustCompile(`\btj\b|tribunal|\btc[em]\b|\bpm\b|\bpc\b|policia|bombeiro|sefaz|secretaria de estado|\bestado d|assembleia|\bdpe\b|defensoria|\bmp[a-z]{0,2}\b|ministerio publico|\bpge\b|\buf[a-z]{1,4}\b|\bif[a-z]{1,4}\b|universidade|\bcr[a-z]{1,3}\b|\bcau\b|\bcre[a-z]{0,4}\b|\bcor[ea]n\b|conselho|\bjunta comercial|\bjuc[a-z]{1,4}\b|\bhemo[a-z]+|\bfhemig|\bdetr|\bagencia (estadual|reguladora)|\bfapes?[a-z]?\b|detran|\btr[tef]\b|sabesp|cedae|copasa|sanepar|emater|metro\b|trensurb|banestes|banrisul|\bsesa\b|\bseduc\b|\bsead\b|\bsaeb\b`)
var reMunicipalExtra = regexp.MustCompile(`\bcamara\b|\bguarda\b|\biss\b|\bipsm\b|\bpgm\b|\bsemae\b|\bsme\b|\bsms\b|procuradoria (geral )?do municipio`)

// definirAbrangencia: Municipal (um município), Estadual (dentro de um estado), Regional ou Nacional (vários estados / órgão federal).
func definirAbrangencia(c *Concurso) {
	o := " " + semAcento(c.Orgao+" "+c.Titulo) + " "
	ufs := map[string]bool{}
	for _, u := range c.Estados {
		if u != "" && u != "BR" {
			ufs[u] = true
		}
	}
	if c.UF != "" && c.UF != "BR" {
		ufs[c.UF] = true
	}
	for _, cv := range c.CidadesVaga {
		ufs[cv.UF] = true
	}
	federal := reFederal.MatchString(o) && !reEstadualRegional.MatchString(o)
	estadual := reOrgaoEstadual.MatchString(o) || strings.Contains(o, "camara dos deputados") || strings.Contains(o, "camara legislativa")
	municipal := (reMunicipal.MatchString(o) || (reMunicipalExtra.MatchString(o) && !estadual)) && !strings.Contains(o, "intermunicipal")
	cidadeNoNome := false
	if len(c.Cidades) == 1 {
		cidadeNoNome = strings.Contains(o, " "+semAcento(c.Cidades[0])+" ") || strings.Contains(o, " "+semAcento(c.Cidades[0]))
	}
	switch {
	case len(ufs) >= 10:
		c.Abrangencia = "Nacional"
	case municipal && len(ufs) <= 1 && !strings.Contains(o, "camara dos deputados") && !strings.Contains(o, "camara legislativa"):
		c.Abrangencia = "Municipal"
	case strings.Contains(o, "consorcio") || strings.Contains(o, "intermunicipal"):
		c.Abrangencia = "Regional"
	case federal:
		c.Abrangencia = "Nacional"
	case len(ufs) >= 2:
		// alguns estados (conselho regional, TRF/TRT de uma região, órgão de 2 a 9 estados)
		c.Abrangencia = "Regional"
	case len(ufs) == 1 && (cidadeNoNome || len(c.Cidades) == 1) && !estadual && len(c.CidadesVaga) <= 1:
		c.Abrangencia = "Municipal" // órgão municipal com o nome da cidade ("Setec Campinas", "PGM Apucarana")
	case len(ufs) == 1:
		c.Abrangencia = "Estadual"
	default:
		c.Abrangencia = "" // sem estado e sem pista: não chuta
	}
	// municipal com uma cidade só: se o edital mostrou cidades, fica com elas
	if c.Abrangencia == "Municipal" && len(c.Cidades) == 0 && len(c.CidadesVaga) == 1 {
		c.Cidades = []string{c.CidadesVaga[0].Nome}
	}
}
