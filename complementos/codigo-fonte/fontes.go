package main

import (
	"compress/gzip"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------- HTTP ----------

var cliente = &http.Client{Timeout: 40 * time.Second}

func baixarDireto(u string) (string, error) {
	var ultimoErr error
	for tentativa := 0; tentativa < 2; tentativa++ {
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.6")
		resp, err := cliente.Do(req)
		if err != nil {
			ultimoErr = err
			time.Sleep(time.Second)
			continue
		}
		var r io.Reader = resp.Body
		if resp.Header.Get("Content-Encoding") == "gzip" {
			if gz, e := gzip.NewReader(resp.Body); e == nil {
				r = gz
			}
		}
		b, err := io.ReadAll(io.LimitReader(r, 12<<20))
		resp.Body.Close()
		if err != nil {
			ultimoErr = err
			continue
		}
		if resp.StatusCode >= 400 {
			ultimoErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			if resp.StatusCode == 404 || resp.StatusCode == 403 || resp.StatusCode == 401 || resp.StatusCode == 429 {
				break
			}
			time.Sleep(time.Second)
			continue
		}
		return converterLatin1(string(b), resp.Header.Get("Content-Type")), nil
	}
	return "", ultimoErr
}

// ---------- acesso com plano B (sites que bloqueiam programas) ----------

var (
	muMetodo    sync.Mutex
	metodoHost  = map[string]int{} // 0 = direto, 1 = curl do Windows, 2 = Edge invisível
	nomesMetodo = []string{"direto", "curl do Windows", "Edge invisível"}
)

func bloqueado(h string) bool {
	if len(h) < 300 {
		return true
	}
	ini := h
	if len(ini) > 6000 {
		ini = ini[:6000]
	}
	for _, x := range []string{"Just a moment...", "cf-browser-verification", "challenge-platform", "Attention Required! | Cloudflare", "cf_chl_opt", "Access denied | ", "captcha-delivery"} {
		if strings.Contains(ini, x) {
			return true
		}
	}
	return false
}

// baixar tenta direto; se o site recusar, tenta pelo curl do Windows e depois pelo Edge invisível.
// Lembra qual jeito funcionou para cada site.
func baixar(u string) (string, error) {
	host := u
	if pu, err := url.Parse(u); err == nil {
		host = pu.Host
	}
	muMetodo.Lock()
	ini := metodoHost[host]
	muMetodo.Unlock()
	var ultimo error
	for m := ini; m < 3; m++ {
		var h string
		var err error
		switch m {
		case 0:
			h, err = baixarDireto(u)
		case 1:
			h, err = baixarCurl(u)
		case 2:
			h, err = baixarEdge(u)
			h = tirarPre(h)
		}
		if err == nil && !bloqueado(h) {
			if m != ini {
				muMetodo.Lock()
				metodoHost[host] = m
				muMetodo.Unlock()
				log.Printf("%s: usando %s", host, nomesMetodo[m])
			}
			return h, nil
		}
		if err == nil {
			err = fmt.Errorf("o site bloqueou o acesso")
		}
		log.Printf("%s (%s): %v", host, nomesMetodo[m], err)
		if strings.Contains(err.Error(), "HTTP 404") {
			return "", err
		}
		ultimo = err
	}
	return "", ultimo
}

// separarStatus lê a saída do curl com o código HTTP no final.
func separarStatus(out string) (string, error) {
	i := strings.LastIndex(out, "\n@@STATUS@@")
	if i < 0 {
		return out, nil
	}
	cod := strings.TrimSpace(out[i+len("\n@@STATUS@@"):])
	corpo := out[:i]
	if strings.HasPrefix(cod, "4") || strings.HasPrefix(cod, "5") {
		return "", fmt.Errorf("HTTP %s", cod)
	}
	return corpo, nil
}

var rePre = regexp.MustCompile(`(?s)^\s*<html[^>]*>.*?<pre[^>]*>(.*)</pre>`)

// tirarPre: o Edge mostra JSON dentro de <pre>.
func tirarPre(h string) string {
	if m := rePre.FindStringSubmatch(h); m != nil && len(h) < len(m[1])+3000 {
		return html.UnescapeString(m[1])
	}
	return h
}

// converterLatin1 trata páginas antigas em ISO-8859-1.
func converterLatin1(s, ctype string) string {
	ct := strings.ToLower(ctype)
	meta := strings.ToLower(s[:min(len(s), 2000)])
	if strings.Contains(ct, "8859-1") || strings.Contains(ct, "windows-1252") ||
		(!strings.Contains(ct, "utf-8") && (strings.Contains(meta, "iso-8859-1") || strings.Contains(meta, "windows-1252"))) {
		rs := make([]rune, len(s))
		for i := 0; i < len(s); i++ {
			rs[i] = rune(s[i])
		}
		return string(rs)
	}
	return s
}

func absoluto(base, href string) string {
	b, err := url.Parse(base)
	if err != nil {
		return href
	}
	r, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return href
	}
	return b.ResolveReference(r).String()
}

// paralelo executa f para cada item com no máximo n ao mesmo tempo.
func paralelo[T any](itens []T, n int, f func(T)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, n)
	for _, it := range itens {
		wg.Add(1)
		sem <- struct{}{}
		go func(x T) {
			defer wg.Done()
			defer func() { <-sem; recover() }()
			f(x)
		}(it)
	}
	wg.Wait()
}

// valorRotulo pega o valor que aparece na linha seguinte a um rótulo num texto.
func valorRotulo(txt, rotulo string) string {
	linhas := strings.Split(txt, "\n")
	r := semAcento(rotulo)
	for i, l := range linhas {
		if semAcento(strings.TrimSpace(l)) == r && i+1 < len(linhas) {
			return strings.TrimSpace(linhas[i+1])
		}
	}
	return ""
}

// ================= QCONCURSOS =================

const qcBase = "https://www.qconcursos.com"

var (
	reQcLink   = regexp.MustCompile(`href="(/questoes-de-concursos/concursos/[^"?#]+)"`)
	reQcTitulo = regexp.MustCompile(`(?s)<h2 class="q-type">.*?<span class="q-title">(.*?)</span>`)
	reQcTitle  = regexp.MustCompile(`<span class="q-title">([^<]*)</span>`)
	reQcDesc   = regexp.MustCompile(`(?s)<p class="q-description">(.*?)</p>`)
	reQcUF     = regexp.MustCompile(` - ([A-Z]{2}) - (?:\d{4})`)
	reQcTotal  = regexp.MustCompile(`Foram encontrados <strong>(\d+)</strong>`)
	reQcEdital = regexp.MustCompile(`</p>","(https?://[^"]+)"`)
	reVagasNum = regexp.MustCompile(`(?i)(\d[\d.]*)\s+vagas?`)
)

func coletarQconcursos(prog func(string), cache *CacheDetalhes, parcial func([]*Concurso)) ([]*Concurso, error) {
	type item struct {
		c   *Concurso
		url string
	}
	var itens []item
	vistos := map[string]bool{}
	var erroLista error
	var muL sync.Mutex
	for _, sit := range []int{4, 3} { // 4 = inscrições abertas, 3 = edital publicado
		nomeSit := map[int]string{4: "inscrições abertas", 3: "editais publicados"}[sit]
		prog("Qconcursos: lendo a lista de " + nomeSit)
		urlPag := func(pg int) string {
			return fmt.Sprintf("%s/questoes-de-concursos/concursos?by_situation%%5B%%5D=%d&page=%d", qcBase, sit, pg)
		}
		h, err := baixar(urlPag(1))
		if err != nil {
			erroLista = err
			continue
		}
		paginas := map[int][]*Concurso{1: parseQcLista(h)}
		totalPag := 1
		if m := reQcTotal.FindStringSubmatch(h); m != nil {
			n, _ := strconv.Atoi(m[1])
			totalPag = min(40, (n+19)/20)
		}
		var resto []int
		for pg := 2; pg <= totalPag; pg++ {
			resto = append(resto, pg)
		}
		paralelo(resto, 2, func(pg int) {
			hp, err := baixar(urlPag(pg))
			if err != nil {
				return
			}
			l := parseQcLista(hp)
			muL.Lock()
			paginas[pg] = l
			muL.Unlock()
		})
		for pg := 1; pg <= totalPag; pg++ {
			for _, c := range paginas[pg] {
				link := c.Fontes[0].URL
				if vistos[link] {
					continue
				}
				vistos[link] = true
				itens = append(itens, item{c, link})
			}
		}
	}
	if parcial != nil && len(itens) > 0 {
		var l []*Concurso
		for _, it := range itens {
			x := *it.c
			if m := reQcUF.FindStringSubmatch(x.Titulo); m != nil {
				x.UF = m[1]
				x.Orgao = strings.TrimSpace(x.Titulo[:strings.Index(x.Titulo, m[0])])
			}
			l = append(l, &x)
		}
		parcial(l)
	}
	if len(itens) == 0 && erroLista != nil {
		return nil, erroLista
	}
	// detalhes de cada concurso
	total := len(itens)
	var mu sync.Mutex
	feitos := 0
	falhasSeguidas := 0
	paralelo(itens, 4, func(it item) {
		det, ok := cache.Pegar(it.url)
		if !ok {
			// se o site começou a bloquear, para de insistir (evita piorar o bloqueio)
			mu.Lock()
			desistiu := falhasSeguidas >= 6
			mu.Unlock()
			if !desistiu {
				time.Sleep(250 * time.Millisecond)
				h, err := baixar(it.url)
				mu.Lock()
				if err == nil {
					falhasSeguidas = 0
				} else {
					falhasSeguidas++
				}
				mu.Unlock()
				if err == nil {
					det = parseQcDetalhe(h)
					cache.Guardar(it.url, det)
				}
			}
			if det == nil {
				// usa o detalhe antigo, mesmo vencido, se existir
				det = cache.PegarQualquer(it.url)
			}
		}
		mu.Lock()
		feitos++
		if feitos%10 == 0 || feitos == total {
			prog(fmt.Sprintf("Qconcursos: detalhes %d de %d", feitos, total))
		}
		mu.Unlock()
		if det != nil {
			aplicarQcDetalhe(it.c, det)
		}
	})
	out := make([]*Concurso, 0, len(itens))
	for _, it := range itens {
		c := it.c
		if m := reQcUF.FindStringSubmatch(c.Titulo); m != nil {
			c.UF = m[1]
			c.Orgao = strings.TrimSpace(c.Titulo[:strings.Index(c.Titulo, m[0])])
		} else if i := strings.Index(c.Titulo, " - 20"); i > 0 {
			c.Orgao = strings.TrimSpace(c.Titulo[:i])
		}
		out = append(out, c)
	}
	return out, nil
}

func parseQcLista(h string) []*Concurso {
	var out []*Concurso
	blocos := strings.Split(h, `class="q-contest-item `)
	for _, b := range blocos[1:] {
		lm := reQcLink.FindStringSubmatch(b)
		if lm == nil {
			continue
		}
		link := qcBase + lm[1]
		c := &Concurso{fonte: "qc"}
		if t := reQcTitulo.FindStringSubmatch(b); t != nil {
			c.Titulo = limpar(t[1])
		}
		for _, t := range reQcTitle.FindAllStringSubmatch(b, -1) {
			l := limpar(t[1])
			switch {
			case strings.Contains(l, "Inscrições abertas até"):
				_, c.InscFim = periodoInscricao(l)
			case strings.HasPrefix(l, "Salário"):
				c.Salario = strings.Replace(strings.Replace(l, "R$ R$", "R$", 1), "Salário até R$", "Até R$", 1)
			default:
				if m := reVagasNum.FindStringSubmatch(l); m != nil {
					c.Vagas = m[1]
				}
			}
		}
		if d := reQcDesc.FindStringSubmatch(b); d != nil {
			c.Descricao = limpar(d[1])
		}
		c.Fontes = []Fonte{{"Qconcursos", link}}
		out = append(out, c)
	}
	return out
}

// Detalhe guardado em cache (só texto, já interpretado).
type Detalhe struct {
	Banca     string            `json:"banca"`
	Instituto string            `json:"instituto"`
	Status    string            `json:"status"`
	Vagas     string            `json:"vagas"`
	Salario   string            `json:"salario"`
	Inscricao string            `json:"inscricao"`
	Taxa      string            `json:"taxa"`
	Prova     string            `json:"prova"`
	Locais    []string          `json:"locais"`
	Descricao string            `json:"descricao"`
	Edital    string            `json:"edital"`
	Extra     map[string]string `json:"extra,omitempty"`
	Texto     string            `json:"texto,omitempty"` // texto completo da matéria (para achar cargos, especialidades e atribuições)
	V         int               `json:"v,omitempty"`     // versão do leitor (ver versaoDetalhe)
}

func parseQcDetalhe(h string) *Detalhe {
	d := &Detalhe{}
	if m := reQcEdital.FindStringSubmatch(h); m != nil {
		d.Edital = strings.ReplaceAll(m[1], `\/`, `/`)
	}
	txt := paraTexto(h)
	d.Banca = valorRotulo(txt, "Banca")
	d.Instituto = valorRotulo(txt, "Instituto")
	d.Status = valorRotulo(txt, "Status")
	d.Vagas = valorRotulo(txt, "Quantidade total de vagas:")
	d.Salario = valorRotulo(txt, "Salário:")
	d.Inscricao = valorRotulo(txt, "Data da inscrição:")
	d.Taxa = valorRotulo(txt, "Taxa de inscrição:")
	d.Prova = valorRotulo(txt, "Data da prova:")
	if i := strings.Index(txt, "Local com vaga disponível:\n"); i >= 0 {
		resto := txt[i+len("Local com vaga disponível:\n"):]
		if j := strings.Index(resto, "Informação geral"); j >= 0 {
			resto = resto[:j]
		}
		for _, l := range strings.Split(resto, "\n") {
			if l = strings.TrimSpace(l); l != "" && len(d.Locais) < 60 {
				d.Locais = append(d.Locais, l)
			}
		}
	}
	if i := strings.Index(txt, "Confira as informações gerais do concurso\n"); i >= 0 {
		resto := txt[i+len("Confira as informações gerais do concurso\n"):]
		for _, fim := range []string{"Comece a estudar", "Status do concurso"} {
			if j := strings.Index(resto, fim); j >= 0 {
				resto = resto[:j]
			}
		}
		d.Descricao = strings.TrimSpace(resto)
	}
	// só o texto do próprio concurso (a página tem listas de outros concursos)
	d.Texto = d.Descricao
	if len(d.Texto) > 30000 {
		d.Texto = d.Texto[:30000]
	}
	d.V = versaoDetalhe
	return d
}

func aplicarQcDetalhe(c *Concurso, d *Detalhe) {
	if !vazio(d.Banca) {
		c.Banca = d.Banca
	}
	if !vazio(d.Vagas) {
		c.Vagas = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(d.Vagas, "vagas"), "vaga"))
	}
	if !vazio(d.Salario) {
		c.Salario = d.Salario
	}
	if !vazio(d.Inscricao) {
		ini, fim := periodoInscricao(d.Inscricao)
		if ini != "" {
			c.InscInicio = ini
		}
		if fim != "" {
			c.InscFim = fim
		}
	}
	if !vazio(d.Taxa) {
		c.Taxa = d.Taxa
	}
	if !vazio(d.Prova) {
		c.ProvaTexto = d.Prova
		c.Prova = dataProva(d.Prova, c.InscFim)
	}
	for _, l := range d.Locais {
		if uf := ufPorNome(l); uf != "" {
			c.Estados = juntarUnicos(c.Estados, uf)
		} else if !strings.EqualFold(l, "Nacional") && !strings.EqualFold(l, "Brasil") {
			c.Cidades = juntarUnicos(c.Cidades, l)
		}
	}
	if d.Descricao != "" {
		c.Descricao = d.Descricao
	}
	if d.Edital != "" {
		c.LinkEdital = d.Edital
	}
	if det := cargosDoTextoFonte(d.Texto); len(det) > len(c.CargosDet) {
		c.CargosDet = det
	}
}

// ================= JC CONCURSOS =================

const jcBase = "https://jcconcursos.com.br"

var (
	reJcItem   = regexp.MustCompile(`(?s)<a href="(/concurso/[^"]+)"><h2[^>]*>\s*(.*?)\s*(?:&nbsp;)?\s*<span class="badge[^"]*">([^<]+)</span>`)
	reJcLinha  = regexp.MustCompile(`(?s)<strong>\s*([^<:]+?)\s*:?\s*</strong>\s*</td>\s*<td[^>]*>(.*?)</td>`)
	reJcAgenda = regexp.MustCompile(`(?s)<b>([^<]+)</b>\s*</td>\s*<td[^>]*>\s*([^<]*?)\s*</td>`)
	reJcAnexo  = regexp.MustCompile(`href="(/media/uploads/anexos/[^"]+)"`)
	reJcCidade = regexp.MustCompile(`([^,]+?)\s*-\s*([A-Z]{2})\b`)
)

var ufsJC = []string{"nacional", "ac", "al", "ap", "am", "ba", "ce", "df", "es", "go", "ma", "mt", "ms", "mg", "pa", "pb", "pr", "pe", "pi", "rj", "rn", "rs", "ro", "rr", "sc", "sp", "se", "to"}

func coletarJC(prog func(string), cache *CacheDetalhes) ([]*Concurso, error) {
	type item struct {
		c   *Concurso
		url string
	}
	var mu sync.Mutex
	var itens []item
	vistos := map[string]bool{}
	erros := 0
	prog("JC Concursos: lendo listas por estado")
	paralelo(ufsJC, 6, func(uf string) {
		h, err := baixar(jcBase + "/concursos/inscricoes-abertas/" + uf)
		if err != nil {
			mu.Lock()
			erros++
			mu.Unlock()
			return
		}
		for _, m := range reJcItem.FindAllStringSubmatch(h, -1) {
			link := jcBase + m[1]
			mu.Lock()
			if !vistos[link] {
				vistos[link] = true
				c := &Concurso{fonte: "jc", Titulo: limpar(m[2])}
				if uf != "nacional" {
					c.UF = strings.ToUpper(uf)
				}
				c.Fontes = []Fonte{{"JC Concursos", link}}
				itens = append(itens, item{c, link})
			}
			mu.Unlock()
		}
	})
	if len(itens) == 0 && erros > 0 {
		return nil, fmt.Errorf("não foi possível acessar o site")
	}
	total := len(itens)
	feitos := 0
	paralelo(itens, 10, func(it item) {
		det, ok := cache.Pegar(it.url)
		if !ok {
			h, err := baixar(it.url)
			if err == nil {
				det = parseJcDetalhe(h)
				cache.Guardar(it.url, det)
			}
		}
		mu.Lock()
		feitos++
		if feitos%10 == 0 || feitos == total {
			prog(fmt.Sprintf("JC Concursos: detalhes %d de %d", feitos, total))
		}
		mu.Unlock()
		if det != nil {
			aplicarJcDetalhe(it.c, det)
		}
	})
	out := make([]*Concurso, 0, len(itens))
	for _, it := range itens {
		out = append(out, it.c)
	}
	return out, nil
}

func parseJcDetalhe(h string) *Detalhe {
	d := &Detalhe{Extra: map[string]string{}}
	for _, m := range reJcLinha.FindAllStringSubmatch(h, -1) {
		rot := semAcento(strings.TrimSpace(m[1]))
		d.Extra[rot] = limpar(m[2])
	}
	for _, m := range reJcAgenda.FindAllStringSubmatch(h, -1) {
		rot := semAcento(strings.TrimSpace(m[1]))
		if strings.Contains(m[2], "/") {
			d.Extra["agenda:"+rot] = strings.TrimSpace(m[2])
		}
	}
	if m := reJcAnexo.FindStringSubmatch(h); m != nil {
		d.Edital = jcBase + m[1]
	}
	d.V = versaoDetalhe
	// texto completo da matéria (cargos, especialidades, atribuições)
	if i := strings.Index(h, `class="artigo_texto`); i > 0 {
		fim := len(h)
		if j := strings.Index(h[i:], `class="anexos_concursos`); j > 0 {
			fim = i + j
		} else if j := strings.Index(h[i:], `<footer`); j > 0 {
			fim = i + j
		}
		d.Texto = textoArtigo("<div " + h[i:min(fim, i+40000)])
	}
	// primeiro parágrafo do resumo
	if i := strings.Index(h, `class="artigo_texto`); i > 0 {
		trecho := h[i:min(len(h), i+20000)]
		if j := strings.Index(trecho, "<p"); j > 0 {
			if k := strings.Index(trecho[j:], "</p>"); k > 0 {
				d.Descricao = limpar(trecho[j : j+k])
			}
		}
	}
	return d
}

func aplicarJcDetalhe(c *Concurso, d *Detalhe) {
	e := d.Extra
	if v := e["orgao"]; v != "" {
		c.Orgao = v
	}
	if v := e["n vagas"]; !vazio(v) {
		c.Vagas = v
	} else if v := e["no vagas"]; !vazio(v) {
		c.Vagas = v
	}
	if v := e["taxa de inscricao"]; !vazio(v) {
		c.Taxa = v
	}
	if v := e["cargos"]; v != "" {
		c.Cargos = juntarUnicos(nil, strings.Split(v, ",")...)
	}
	if v := e["areas de atuacao"]; v != "" {
		for _, a := range strings.Split(v, ",") {
			if ar := areaJC(a); ar != "" {
				c.Areas = juntarUnicos(c.Areas, ar)
			}
		}
	}
	if v := e["escolaridade"]; v != "" {
		for _, n := range strings.Split(v, ",") {
			if nv := nivelPorTexto(n); nv != "" {
				c.Niveis = juntarUnicos(c.Niveis, nv)
			}
		}
	}
	if v := e["faixa de salario"]; !vazio(v) {
		c.Salario = v
	}
	if v := e["organizadora"]; !vazio(v) {
		c.Banca = v
	}
	if v := e["estados com vagas"]; v != "" {
		for _, uf := range strings.Split(v, ",") {
			if uf = strings.TrimSpace(uf); ufValida(uf) {
				c.Estados = juntarUnicos(c.Estados, strings.ToUpper(uf))
			}
		}
	}
	if v := e["cidades"]; v != "" {
		for _, m := range reJcCidade.FindAllStringSubmatch(v, -1) {
			c.Cidades = juntarUnicos(c.Cidades, strings.TrimSpace(m[1]))
		}
	}
	if v := e["agenda:abertura das inscricoes"]; v != "" {
		c.InscInicio, _ = periodoInscricao(v + " a " + v)
	}
	if v := e["agenda:encerramento das inscricoes"]; v != "" {
		_, c.InscFim = periodoInscricao(v)
	}
	if v := e["agenda:prova"]; v != "" {
		c.ProvaTexto = v
		c.Prova = dataProva(v, c.InscFim)
	}
	if d.Edital != "" {
		c.LinkEdital = d.Edital
	}
	if d.Descricao != "" {
		c.Descricao = d.Descricao
	}
	if det := cargosDoTextoFonte(d.Texto); len(det) > len(c.CargosDet) {
		c.CargosDet = det
	}
	if len(c.Estados) == 1 {
		c.UF = c.Estados[0]
	}
}

func areaJC(a string) string {
	s := semAcento(a)
	switch {
	case strings.Contains(s, "saude"):
		return "Saúde"
	case strings.Contains(s, "educa"):
		return "Educação"
	case strings.Contains(s, "policial") || strings.Contains(s, "seguranca"):
		return "Segurança Pública"
	case strings.Contains(s, "juridic") || strings.Contains(s, "tribun"):
		return "Jurídica e Tribunais"
	case strings.Contains(s, "fiscal") || strings.Contains(s, "control"):
		return "Fiscal e Controle"
	case strings.Contains(s, "banc"):
		return "Bancária"
	case strings.Contains(s, "administ"):
		return "Administrativa"
	case strings.Contains(s, "tecnolog") || strings.Contains(s, "informa"):
		return "Tecnologia (TI)"
	case strings.Contains(s, "engenh"):
		return "Engenharia e Obras"
	case strings.Contains(s, "legislat"):
		return "Legislativa"
	case strings.Contains(s, "milit"):
		return "Militar"
	case strings.Contains(s, "operac"):
		return "Operacional"
	case strings.Contains(s, "ambient") || strings.Contains(s, "agr"):
		return "Meio Ambiente e Agro"
	case strings.Contains(s, "social"):
		return "Assistência Social"
	}
	return ""
}

// ================= ESTRATÉGIA =================

var paginasEstrategia = []string{
	"https://concursos.estrategia.com/portal/concursos-abertos/",
	"https://concursos.estrategia.com/portal/concursos-abertos-prefeituras/",
	"https://cj.estrategia.com/portal/concursos-abertos-carreiras-juridicas/",
}

var (
	reCabecalho = regexp.MustCompile(`(?is)<(h2|h3)[^>]*>(.*?)</(?:h2|h3)>`)
	reHref      = regexp.MustCompile(`href="([^"]+)"`)
	reUFTraco   = regexp.MustCompile(`(?:–|-|&#8211;)\s*([A-Z]{2})\s*$`)
	reUFFinal   = regexp.MustCompile(`\b([A-Z]{2})$`)
	reTdTd      = regexp.MustCompile(`(?s)</td>\s*<td[^>]*>`)
	reStrong    = regexp.MustCompile(`(?i)</?(strong|b|em)>`)
)

func coletarEstrategia(prog func(string)) ([]*Concurso, error) {
	var mu sync.Mutex
	var out []*Concurso
	erros := 0
	prog("Estratégia: lendo listas de concursos abertos")
	paralelo(paginasEstrategia, 3, func(pag string) {
		h, err := baixar(pag)
		if err != nil {
			mu.Lock()
			erros++
			mu.Unlock()
			return
		}
		lista := parseEstrategia(h, pag)
		mu.Lock()
		out = append(out, lista...)
		mu.Unlock()
	})
	if len(out) == 0 && erros > 0 {
		return nil, fmt.Errorf("não foi possível acessar o site")
	}
	detalharEstrategia(out, prog)
	return out, nil
}

// detalharEstrategia lê a página de cada concurso no Estratégia (tabelas "Cargos | Vagas | Salário",
// atribuições), guardando em cache para não reler a cada atualização.
func detalharEstrategia(lista []*Concurso, prog func(string)) {
	var alvos []*Concurso
	for _, c := range lista {
		if len(c.Fontes) > 0 && strings.Contains(c.Fontes[0].URL, "/portal/concurso") {
			alvos = append(alvos, c)
		}
	}
	var mu sync.Mutex
	feitos, falhas := 0, 0
	paralelo(alvos, 4, func(c *Concurso) {
		u := c.Fontes[0].URL
		det, ok := cacheDet.Pegar(u)
		if !ok {
			mu.Lock()
			desistiu := falhas >= 8
			mu.Unlock()
			if !desistiu {
				time.Sleep(150 * time.Millisecond)
				if h, err := baixar(u); err == nil {
					det = parseEstrategiaDetalhe(h)
					cacheDet.Guardar(u, det)
				} else {
					mu.Lock()
					falhas++
					mu.Unlock()
				}
			}
			if det == nil {
				det = cacheDet.PegarQualquer(u)
			}
		}
		if det != nil {
			if d := cargosDoTextoFonte(det.Texto); len(d) > len(c.CargosDet) {
				c.CargosDet = d
			}
		}
		mu.Lock()
		feitos++
		if feitos%10 == 0 || feitos == len(alvos) {
			prog(fmt.Sprintf("Estratégia: cargos de cada concurso %d de %d", feitos, len(alvos)))
		}
		mu.Unlock()
	})
}

func parseEstrategiaDetalhe(h string) *Detalhe {
	d := &Detalhe{V: versaoDetalhe}
	ini := strings.Index(h, "<article")
	if ini < 0 {
		ini = 0
	}
	fim := len(h)
	if j := strings.Index(h[ini:], "</article>"); j > 0 {
		fim = ini + j
	}
	d.Texto = textoArtigo(h[ini:fim])
	if len(d.Texto) > 40000 {
		d.Texto = d.Texto[:40000]
	}
	return d
}

func parseEstrategia(h, pag string) []*Concurso {
	var out []*Concurso
	if i := strings.Index(h, "<article"); i > 0 {
		h = h[i:]
	}
	idx := reCabecalho.FindAllStringSubmatchIndex(h, -1)
	contextoH2 := ""
	prefeituras := strings.Contains(pag, "prefeituras")
	juridica := strings.Contains(pag, "juridicas")
	for k, m := range idx {
		tag := strings.ToLower(h[m[2]:m[3]])
		inner := h[m[4]:m[5]]
		texto := limpar(inner)
		if tag == "h2" {
			contextoH2 = texto
			continue
		}
		fimSeg := len(h)
		if k+1 < len(idx) {
			fimSeg = idx[k+1][0]
		}
		seg := h[m[1]:fimSeg]
		seg = reTdTd.ReplaceAllString(seg, " ")
		seg = reStrong.ReplaceAllString(seg, "")
		txt := paraTexto(seg)
		campos := map[string]string{}
		for _, l := range strings.Split(txt, "\n") {
			ls := semAcento(l)
			pega := func(chave string, prefixos ...string) {
				for _, p := range prefixos {
					if strings.HasPrefix(ls, p) {
						rs := []rune(l)
						v := ""
						if n := len([]rune(p)); n <= len(rs) {
							v = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(string(rs[n:])), ": "))
						}
						if _, ja := campos[chave]; !ja {
							campos[chave] = v
						}
						return
					}
				}
			}
			pega("banca", "banca")
			pega("insc", "periodo de inscricoes", "periodo de inscricao", "inscricoes", "inscricao")
			pega("prova", "data da prova", "data das provas", "provas", "prova")
			pega("vagas", "vagas")
			pega("salario", "salarios", "salario", "remuneracao")
		}
		if campos["insc"] == "" {
			continue
		}
		nome := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(texto, "Concursos "), "Concurso "))
		c := &Concurso{fonte: "est", Titulo: expandirSigla(nome)}
		if prefeituras {
			if !strings.Contains(semAcento(nome), "prefeitura") && !strings.Contains(semAcento(nome), "camara") {
				c.Orgao = "Prefeitura de " + nome
				c.Cidades = []string{nome}
				c.Titulo = "Prefeitura de " + nome
			} else {
				c.Orgao = nome
			}
			if mm := reUFTraco.FindStringSubmatch(html_unescape(contextoH2)); mm != nil {
				c.UF = mm[1]
			}
		} else {
			c.Orgao = nome
			if mm := reUFFinal.FindStringSubmatch(nome); mm != nil && ufValida(mm[1]) {
				c.UF = mm[1]
			}
			if ar := areaEstrategia(contextoH2); ar != "" {
				c.Areas = []string{ar}
			}
			if juridica {
				c.Areas = juntarUnicos(c.Areas, "Jurídica e Tribunais")
			}
		}
		if mm := reHref.FindStringSubmatch(inner); mm != nil {
			c.Fontes = []Fonte{{"Estratégia Concursos", absoluto(pag, mm[1])}}
		} else {
			c.Fontes = []Fonte{{"Estratégia Concursos", pag}}
		}
		c.Banca = strings.TrimSpace(campos["banca"])
		c.InscInicio, c.InscFim = periodoInscricao(campos["insc"])
		if p := campos["prova"]; p != "" && !vazio(p) {
			c.ProvaTexto = p
			c.Prova = dataProva(p, c.InscFim)
		}
		c.Vagas = campos["vagas"]
		c.Salario = campos["salario"]
		out = append(out, c)
	}
	return out
}

func html_unescape(s string) string { return limpar(s) }

var siglas = []struct{ de, para string }{
	{"PC ", "Polícia Civil "}, {"PM ", "Polícia Militar "}, {"PP ", "Polícia Penal "}, {"PF ", "Polícia Federal "},
	{"PRF ", "Polícia Rodoviária Federal "}, {"PRF", "Polícia Rodoviária Federal"}, {"PF", "Polícia Federal"},
	{"Bombeiro ", "Corpo de Bombeiros "}, {"CBM ", "Corpo de Bombeiros "}, {"TJ ", "Tribunal de Justiça "},
	{"TCE ", "Tribunal de Contas "}, {"MP ", "Ministério Público "}, {"DPE ", "Defensoria Pública "},
	{"PGE ", "Procuradoria-Geral do Estado "}, {"ALE ", "Assembleia Legislativa "}, {"SEFAZ ", "Secretaria da Fazenda "},
	{"SEDUC ", "Secretaria de Educação "}, {"SES ", "Secretaria de Saúde "},
}

// expandirSigla troca "PC PE" por "Polícia Civil PE" para ficar mais claro.
func expandirSigla(n string) string {
	for _, s := range siglas {
		if strings.HasPrefix(n, s.de) || n == strings.TrimSpace(s.de) {
			return s.para + strings.TrimPrefix(n, s.de)
		}
	}
	return n
}

func areaEstrategia(h2 string) string {
	s := semAcento(h2)
	switch {
	case strings.Contains(s, "policial") || strings.Contains(s, "seguranca"):
		return "Segurança Pública"
	case strings.Contains(s, "fiscal"):
		return "Fiscal e Controle"
	case strings.Contains(s, "controle"):
		return "Fiscal e Controle"
	case strings.Contains(s, "banc"):
		return "Bancária"
	case strings.Contains(s, "legislativ"):
		return "Legislativa"
	case strings.Contains(s, "conselho"):
		return "Conselhos Profissionais"
	case strings.Contains(s, "tribun") || strings.Contains(s, "defensor") || strings.Contains(s, "ministerio"):
		return "Jurídica e Tribunais"
	case strings.Contains(s, "saude"):
		return "Saúde"
	case strings.Contains(s, "milit"):
		return "Militar"
	case strings.Contains(s, "educa"):
		return "Educação"
	}
	return ""
}

// ================= BANCAS (plataforma selecao.net.br) =================

var (
	reSelItem   = regexp.MustCompile(`(?s)<li class="item">(.*?)</li>`)
	reSelH3     = regexp.MustCompile(`(?s)<h3>\s*<a href="([^"]+)"[^>]*>(.*?)</a>`)
	reSelInsc   = regexp.MustCompile(`(?s)Inscrições de\s*<b>([^<]+)</b>\s*a\s*<b>([^<]+)</b>`)
	reSelVagas  = regexp.MustCompile(`(?s)Quantidade de Vagas</span>\s*<b>([^<]+)</b>`)
	reSelTipo   = regexp.MustCompile(`(?s)<p class="tipo">(.*?)</p>`)
	reCidadeTit = regexp.MustCompile(`(?i)(?:prefeitura|c[âa]mara|munic[íi]pio|saae|samae|serviço autônomo[^-]*?|instituto de previd[êe]ncia[^-]*?|fundo|consórcio)\s+(?:municipal\s+)?(?:de\s+|do\s+|da\s+)?([A-ZÀ-Úa-zà-ú' ]+?)(?:\s*[-/(]|\s*$)`)
)

type bancaSelecao struct {
	Nome string
	Base string
}

func bancasSelecao(bancas []Banca) []bancaSelecao {
	var out []bancaSelecao
	visto := map[string]bool{}
	for _, b := range bancas {
		u, err := url.Parse(b.Site)
		if err != nil || u.Host == "" {
			continue
		}
		if strings.HasSuffix(u.Host, "selecao.net.br") || strings.Contains(b.Site, "/index/abertos") {
			base := u.Scheme + "://" + u.Host
			if !visto[base] {
				visto[base] = true
				out = append(out, bancaSelecao{b.Nome, base})
			}
		}
	}
	return out
}

func coletarBancas(prog func(string), lista []bancaSelecao) ([]*Concurso, int, error) {
	var mu sync.Mutex
	var out []*Concurso
	ok := 0
	feitos := 0
	paralelo(lista, 6, func(b bancaSelecao) {
		pag := b.Base + "/index/abertos/"
		h, err := baixar(pag)
		mu.Lock()
		feitos++
		prog(fmt.Sprintf("Sites das bancas: %d de %d", feitos, len(lista)))
		mu.Unlock()
		if err != nil {
			return
		}
		itens := parseSelecao(h, pag, b.Nome)
		mu.Lock()
		ok++
		out = append(out, itens...)
		mu.Unlock()
	})
	if ok == 0 && len(lista) > 0 {
		return nil, 0, fmt.Errorf("nenhum site de banca respondeu")
	}
	return out, ok, nil
}

func parseSelecao(h, pag, banca string) []*Concurso {
	var out []*Concurso
	for _, m := range reSelItem.FindAllStringSubmatch(h, -1) {
		b := m[1]
		t := reSelH3.FindStringSubmatch(b)
		ins := reSelInsc.FindStringSubmatch(b)
		if t == nil || ins == nil {
			continue
		}
		titulo := limpar(t[2])
		link := absoluto(pag, t[1])
		c := &Concurso{fonte: "banca", Banca: banca}
		// "Concurso Público - 01/2026 - PREFEITURA MUNICIPAL DE LOUVEIRA"
		partes := strings.Split(titulo, " - ")
		orgao := strings.TrimSpace(partes[len(partes)-1])
		c.Orgao = tituloBonito(orgao)
		tipo := ""
		if tp := reSelTipo.FindStringSubmatch(b); tp != nil {
			tipo = limpar(tp[1])
		}
		if tipo == "" {
			tipo = "Concurso"
		}
		if t, o, ok := montarTitulo([]string{titulo}, "", banca); ok {
			c.Titulo, c.Orgao = t, o
		} else {
			c.Titulo = c.Orgao
		}
		c.InscInicio, _ = periodoInscricao(ins[1] + " a " + ins[1])
		_, c.InscFim = periodoInscricao(ins[2])
		if v := reSelVagas.FindStringSubmatch(b); v != nil {
			c.Vagas = limpar(v[1])
		}
		c.LinkInscricao = link
		c.Fontes = []Fonte{{"Site da banca " + banca, link}}
		out = append(out, c)
	}
	return out
}
