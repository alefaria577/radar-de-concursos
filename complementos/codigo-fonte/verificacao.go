package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Verificacao diz o quanto o concurso foi conferido em fonte oficial.
type Verificacao struct {
	Status string `json:"status"` // oficial | confirmado | divergente | encontrado | nao_encontrado | sem_site
	Texto  string `json:"texto"`
	URL    string `json:"url,omitempty"`
}

var palavrasGenericas = map[string]bool{
	"prefeitura": true, "camara": true, "municipio": true, "municipal": true, "concurso": true, "instituto": true,
	"secretaria": true, "estado": true, "estadual": true, "tribunal": true, "justica": true, "regional": true, "conselho": true,
	"federal": true, "policia": true, "militar": true, "civil": true, "corpo": true, "bombeiros": true, "bombeiro": true,
	"fundacao": true, "universidade": true, "servico": true, "autonomo": true, "agua": true, "esgoto": true, "vereadores": true,
	"nacional": true, "brasileiro": true, "brasileira": true, "publica": true, "publico": true, "geral": true, "superior": true,
	"empresa": true, "companhia": true, "agencia": true, "departamento": true, "previdencia": true, "social": true,
	"saude": true, "educacao": true, "administracao": true, "assembleia": true, "legislativa": true, "ministerio": true,
	"defensoria": true, "procuradoria": true, "consorcio": true, "intermunicipal": true, "hospital": true, "professor": true,
	"cargos": true, "diversos": true, "edital": true, "abertura": true, "seletivo": true, "processo": true, "simplificado": true,
}

// tokensFortes devolve as palavras que identificam o órgão (ex.: nome da cidade).
func tokensFortes(c *Concurso) []string {
	var out []string
	temLonga := false
	for w := range tokensNome(c) {
		if palavrasGenericas[w] || len(w) < 3 {
			continue
		}
		out = append(out, w)
		if len(w) >= 4 {
			temLonga = true
		}
	}
	if !temLonga {
		return nil
	}
	return out
}

func contemPalavra(texto, w string) bool {
	i := 0
	for {
		k := strings.Index(texto[i:], w)
		if k < 0 {
			return false
		}
		p := i + k
		antes := p == 0 || !letraOuNum(texto[p-1])
		depois := p+len(w) >= len(texto) || !letraOuNum(texto[p+len(w)])
		if antes && depois {
			return true
		}
		i = p + 1
	}
}

func letraOuNum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b >= 0x80
}

var reHrefConc = regexp.MustCompile(`concurso|edital|informac|inscri|ver/|detalhe|\?|id=|\d`)

// conferir marca a verificação de cada concurso usando as páginas lidas das bancas.
func conferir(lista []*Concurso, paginas map[string]*PaginaBanca, dir *Diretorio) {
	for _, c := range lista {
		if c.Verif.Status == "oficial" || c.Verif.Status == "confirmado" || c.Verif.Status == "divergente" {
			continue
		}
		if vazio(c.Banca) || strings.Contains(c.Banca, "o próprio órgão") {
			c.Verif = Verificacao{"sem_site", "A banca não foi informada pelas fontes, então não deu para conferir no site dela.", ""}
			continue
		}
		pg := paginas[chaveBanca(c.Banca)]
		if pg == nil {
			if b := dir.procurar(c.Banca); b != nil {
				pg = paginas[chaveBanca(b.Nome)]
			}
		}
		if pg == nil {
			c.Verif = Verificacao{"sem_site", "O site da banca não foi lido nesta atualização (fora do ar, bloqueado ou banca fora da sua lista).", ""}
			continue
		}
		tk := tokensFortes(c)
		if len(tk) == 0 {
			c.Verif = Verificacao{"nao_encontrado", "O nome do órgão é muito genérico para conferir automaticamente no site da banca.", pg.URL}
			continue
		}
		achou := true
		for _, w := range tk {
			if !contemPalavra(pg.Texto, w) {
				achou = false
				break
			}
		}
		if !achou {
			c.Verif = Verificacao{"nao_encontrado", "Não achamos este concurso na página principal da banca. Ele pode estar em outra página do site.", pg.URL}
			continue
		}
		// link oficial: a âncora cujo texto tem as palavras do órgão
		link := ""
		for _, a := range pg.Links {
			t := " " + semAcento(a.txt) + " "
			ok := true
			for _, w := range tk {
				if !contemPalavra(t, w) {
					ok = false
					break
				}
			}
			if ok && reHrefConc.MatchString(strings.ToLower(a.href)) && !strings.HasPrefix(strings.ToLower(a.href), "javascript") {
				link = absoluto(pg.URL, a.href)
				break
			}
		}
		c.Verif = Verificacao{"encontrado", "O concurso aparece no site da banca. O site não mostra as datas para comparação, então confira o período lá.", pg.URL}
		if link != "" {
			c.Verif.URL = link
			if c.LinkInscricao == "" || c.LinkInscricao == c.SiteBanca {
				c.LinkInscricao = link
			}
		}
	}
}

// verificacaoDoGrupo é usada ao juntar fontes: compara as datas do site da banca com as dos sites de notícia.
func verificacaoDoGrupo(itens []*Concurso) Verificacao {
	var oficiais, outros []*Concurso
	for _, c := range itens {
		if c.fonte == "banca" {
			oficiais = append(oficiais, c)
		} else {
			outros = append(outros, c)
		}
	}
	if len(oficiais) == 0 {
		return Verificacao{}
	}
	of := oficiais[0]
	url := of.LinkInscricao
	if len(outros) == 0 {
		return Verificacao{"oficial", "Informações lidas diretamente do site da banca " + of.Banca + ".", url}
	}
	var difs []string
	iguais := 0
	for _, o := range outros {
		if o.InscFim == "" || of.InscFim == "" {
			continue
		}
		if o.InscFim == of.InscFim {
			iguais++
		} else {
			difs = append(difs, fmt.Sprintf("%s informa %s", nomeFonte(o), dataBR(o.InscFim)))
		}
	}
	if len(difs) > 0 {
		return Verificacao{"divergente", fmt.Sprintf("Fim das inscrições no site da banca: %s. Mas %s (pode ser prorrogação). Vale a data da banca.", dataBR(of.InscFim), strings.Join(difs, "; ")), url}
	}
	if iguais > 0 {
		return Verificacao{"confirmado", fmt.Sprintf("As datas do site da banca %s conferem com as de %d outro(s) site(s).", of.Banca, iguais), url}
	}
	return Verificacao{"oficial", "Informações lidas diretamente do site da banca " + of.Banca + ".", url}
}

func nomeFonte(c *Concurso) string {
	if len(c.Fontes) > 0 {
		return c.Fontes[0].Nome
	}
	return "outro site"
}

func dataBR(s string) string {
	if len(s) != 10 {
		return s
	}
	return s[8:10] + "/" + s[5:7] + "/" + s[0:4]
}
