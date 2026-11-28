package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------- configuração ----------

type ConfigIA struct {
	Provedor    string `json:"provedor"` // "" | ollama | deepseek
	OllamaURL   string `json:"ollamaURL"`
	Modelo      string `json:"modelo"`
	DeepseekKey string `json:"deepseekKey"`
}

var (
	muIA     sync.Mutex
	configIA = ConfigIA{OllamaURL: "http://127.0.0.1:11434"}
)

func arquivoConfigIA() string { return filepath.Join(pastaApp, "dados", "ia.json") }

func carregarConfigIA() {
	if b, err := os.ReadFile(arquivoConfigIA()); err == nil {
		json.Unmarshal(b, &configIA)
	}
	if configIA.OllamaURL == "" {
		configIA.OllamaURL = "http://127.0.0.1:11434"
	}
}

func salvarConfigIA() {
	b, _ := json.MarshalIndent(configIA, "", "  ")
	os.WriteFile(arquivoConfigIA(), b, 0600)
}

func nomeIA() string {
	switch configIA.Provedor {
	case "ollama":
		return "Ollama (" + configIA.Modelo + ", no seu computador)"
	case "deepseek":
		m := configIA.Modelo
		if m == "" {
			m = "deepseek-chat"
		}
		return "DeepSeek (" + m + ")"
	}
	return ""
}

var clienteIA = &http.Client{Timeout: 180 * time.Second}

// perguntarIA envia o texto e devolve a resposta (JSON em texto).
func perguntarIA(sistema, usuario string) (string, error) {
	muIA.Lock()
	cfg := configIA
	muIA.Unlock()
	switch cfg.Provedor {
	case "ollama":
		corpo := map[string]any{
			"model":    cfg.Modelo,
			"stream":   false,
			"format":   "json",
			"options":  map[string]any{"temperature": 0},
			"messages": []map[string]string{{"role": "system", "content": sistema}, {"role": "user", "content": usuario}},
		}
		b, _ := json.Marshal(corpo)
		resp, err := clienteIA.Post(strings.TrimRight(cfg.OllamaURL, "/")+"/api/chat", "application/json", bytes.NewReader(b))
		if err != nil {
			return "", fmt.Errorf("não consegui falar com o Ollama (%v). Ele está aberto?", err)
		}
		defer resp.Body.Close()
		var r struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&r)
		if r.Error != "" {
			return "", fmt.Errorf("Ollama: %s", r.Error)
		}
		return r.Message.Content, nil
	case "deepseek":
		modelo := cfg.Modelo
		if modelo == "" {
			modelo = "deepseek-chat"
		}
		corpo := map[string]any{
			"model":           modelo,
			"temperature":     0,
			"response_format": map[string]string{"type": "json_object"},
			"messages":        []map[string]string{{"role": "system", "content": sistema}, {"role": "user", "content": usuario}},
		}
		b, _ := json.Marshal(corpo)
		req, _ := http.NewRequest("POST", "https://api.deepseek.com/chat/completions", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+cfg.DeepseekKey)
		resp, err := clienteIA.Do(req)
		if err != nil {
			return "", fmt.Errorf("não consegui falar com a DeepSeek: %v", err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			msg := string(raw)
			if len(msg) > 200 {
				msg = msg[:200]
			}
			return "", fmt.Errorf("DeepSeek respondeu %d: %s", resp.StatusCode, msg)
		}
		var r struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		json.Unmarshal(raw, &r)
		if len(r.Choices) == 0 {
			return "", fmt.Errorf("DeepSeek não devolveu resposta")
		}
		return r.Choices[0].Message.Content, nil
	}
	return "", fmt.Errorf("nenhuma IA configurada")
}

func modelosOllama(base string) ([]string, error) {
	if base == "" {
		base = "http://127.0.0.1:11434"
	}
	c := &http.Client{Timeout: 5 * time.Second}
	resp, err := c.Get(strings.TrimRight(base, "/") + "/api/tags")
	if err != nil {
		return nil, fmt.Errorf("o Ollama não respondeu em %s. Abra o Ollama e tente de novo", base)
	}
	defer resp.Body.Close()
	var r struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	json.NewDecoder(resp.Body).Decode(&r)
	var out []string
	for _, m := range r.Models {
		out = append(out, m.Name)
	}
	return out, nil
}

// modelosDeepseek pergunta à DeepSeek quais modelos a sua conta pode usar.
func modelosDeepseek(chave string) ([]string, error) {
	if chave == "" || chave == "••••" {
		muIA.Lock()
		chave = configIA.DeepseekKey
		muIA.Unlock()
	}
	if chave == "" {
		return nil, fmt.Errorf("coloque a chave da API para carregar os modelos")
	}
	req, _ := http.NewRequest("GET", "https://api.deepseek.com/models", nil)
	req.Header.Set("Authorization", "Bearer "+chave)
	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("não consegui falar com a DeepSeek: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("a DeepSeek recusou a chave (confira se foi copiada inteira)")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("a DeepSeek respondeu %d", resp.StatusCode)
	}
	var r struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&r)
	var out []string
	for _, m := range r.Data {
		out = append(out, m.ID)
	}
	return out, nil
}

// ---------- o que falta ----------

var nomesCampos = map[string]string{
	"banca": "banca organizadora", "inscInicio": "início das inscrições", "inscFim": "fim das inscrições",
	"prova": "data da prova", "linkInscricao": "link de inscrição", "linkEdital": "edital",
	"niveis": "escolaridade exigida", "vagas": "número de vagas", "salario": "salário", "taxa": "taxa de inscrição", "cargos": "cargos oferecidos", "tipo": "tipo de seleção",
}

func camposFaltando(c *Concurso) []string {
	if c.Fase != "" {
		return nil // confirmado sem edital: não há o que pesquisar ainda
	}
	var f []string
	if vazio(c.Banca) || strings.Contains(c.Banca, "o próprio órgão") {
		f = append(f, "banca")
	}
	if c.InscInicio == "" {
		f = append(f, "inscInicio")
	}
	if c.InscFim == "" {
		f = append(f, "inscFim")
	}
	if c.Prova == "" {
		f = append(f, "prova")
	}
	if c.LinkInscricao == "" {
		f = append(f, "linkInscricao")
	}
	if c.LinkEdital == "" {
		f = append(f, "linkEdital")
	}
	if len(c.Niveis) == 0 || c.NivelInferido {
		f = append(f, "niveis")
	}
	if vazio(c.Vagas) {
		f = append(f, "vagas")
	}
	if c.SalarioMax == 0 {
		f = append(f, "salario")
	}
	if vazio(c.Taxa) {
		f = append(f, "taxa")
	}
	if len(c.Cargos) == 0 && len(c.CargosInfo) == 0 {
		f = append(f, "cargos")
	}
	return f
}

// ---------- busca na internet ----------

var (
	reDDG      = regexp.MustCompile(`(?s)class="result__a"[^>]*href="([^"]+)"`)
	reBing     = regexp.MustCompile(`(?s)<li class="b_algo".*?<a[^>]+href="(https?://[^"]+)"`)
	bloqueados = []string{"facebook.", "instagram.", "youtube.", "twitter.", "x.com", "tiktok.", "linkedin.", "pinterest.", "reddit.", "duckduckgo.", "bing.com", "google."}
)

func buscarWeb(consulta string) []string {
	var links []string
	add := func(u string) {
		for _, b := range bloqueados {
			if strings.Contains(u, b) {
				return
			}
		}
		for _, x := range links {
			if x == u {
				return
			}
		}
		links = append(links, u)
	}
	if h, err := baixar("https://html.duckduckgo.com/html/?kl=br-pt&q=" + url.QueryEscape(consulta)); err == nil {
		for _, m := range reDDG.FindAllStringSubmatch(h, -1) {
			u := limpar(m[1])
			if pu, err := url.Parse(u); err == nil && pu.Query().Get("uddg") != "" {
				u = pu.Query().Get("uddg")
			}
			if strings.HasPrefix(u, "//") {
				u = "https:" + u
			}
			if strings.HasPrefix(u, "http") {
				add(u)
			}
		}
	}
	if len(links) < 3 {
		if h, err := baixar("https://www.bing.com/search?setlang=pt-BR&cc=BR&q=" + url.QueryEscape(consulta)); err == nil {
			for _, m := range reBing.FindAllStringSubmatch(h, -1) {
				add(limpar(m[1]))
			}
		}
	}
	return links
}

// trechosRelevantes pega as partes da página que falam do concurso.
func trechosRelevantes(txt string, tokens []string, limite int) string {
	ls := strings.Split(txt, "\n")
	chaves := []string{"inscri", "prova", "banca", "organiz", "edital", "vaga", "salari", "remunera", "taxa", "escolaridade", "nivel", "ensino", "cargo"}
	var b strings.Builder
	usado := map[int]bool{}
	for i, l := range ls {
		s := semAcento(l)
		rel := false
		for _, k := range chaves {
			if strings.Contains(s, k) {
				rel = true
				break
			}
		}
		if !rel {
			continue
		}
		for j := max(0, i-1); j <= min(len(ls)-1, i+1); j++ {
			if !usado[j] && len(ls[j]) < 600 {
				usado[j] = true
				b.WriteString(ls[j])
				b.WriteString("\n")
			}
		}
		if b.Len() > limite {
			break
		}
	}
	_ = tokens
	return b.String()
}

// ---------- pesquisa de um concurso ----------

type resultadoIA struct {
	Campos  map[string]string `json:"campos"`
	Fontes  map[string]string `json:"fontes"`
	Rejeit  []string          `json:"rejeitados"`
	Erro    string            `json:"erro,omitempty"`
	FalhaIA bool              `json:"falhaIA,omitempty"` // erro de conexão/configuração: não conta como pesquisado
	Tentou  []string          `json:"tentou,omitempty"`  // campos que faltavam quando pesquisou
	Quando  string            `json:"quando"`
}

const promptSistema = `Você extrai dados de concursos públicos brasileiros a partir de trechos de páginas da internet.
Regras obrigatórias:
- Use SOMENTE informações escritas nos trechos fornecidos. Nunca invente nem deduza.
- Só responda sobre o concurso indicado (mesmo órgão e mesmo edital/ano). Ignore outros concursos.
- Para cada dado encontrado, copie o trecho EXATO (até 200 caracteres) de onde tirou, e o número da fonte.
- Se não encontrar um dado, não o inclua.
- Datas no formato DD/MM/AAAA.
Responda apenas com JSON neste formato:
{"dados":{"campo":{"valor":"...","fonte":1,"trecho":"..."}}}
Campos possíveis: banca, inscInicio, inscFim, prova, linkInscricao, linkEdital, niveis, vagas, salario, taxa, cargos.
No campo "cargos", liste os nomes dos cargos oferecidos separados por ponto e vírgula (ex.: "Professor de Matemática; Assistente em Administração").
Responda SEMPRE o campo "tipo": "concurso" (seleção para contratar servidores/funcionários: há cargos, salário ou remuneração)
ou "selecao_alunos" (seleção de alunos/estudantes para cursos, matrícula, sorteio de vagas em cursos), com o trecho que comprova.
Se houver um texto de EDITAL entre as fontes, ele é a fonte mais confiável.`

func pesquisarComIA(c *Concurso, prog func(string)) *resultadoIA {
	res := &resultadoIA{Campos: map[string]string{}, Fontes: map[string]string{}, Quando: time.Now().Format("02/01/2006 15:04")}
	falta := camposFaltando(c)
	res.Tentou = falta
	if len(falta) == 0 {
		return res
	}
	ano := ""
	if len(c.InscFim) >= 4 {
		ano = c.InscFim[:4]
	} else {
		ano = fmt.Sprint(time.Now().Year())
	}
	nome := c.Orgao
	if nome == "" {
		nome = c.Titulo
	}
	consulta := fmt.Sprintf("concurso público %s %s edital cargos vagas inscrições", nome, ano)
	if c.UF != "" && c.UF != "BR" {
		consulta += " " + c.UF
	}
	prog("Pesquisando na internet: " + nome)
	links := buscarWeb(consulta)
	// inclui as páginas que já conhecemos
	for _, f := range c.Fontes {
		links = append([]string{f.URL}, links...)
	}
	tk := tokensFortes(c)
	type pagina struct {
		url, texto string
	}
	var pags []pagina
	// 1º: o próprio edital (texto já guardado no computador, sem gastar internet)
	if c.EditalPDF != "" {
		if txt := lerTextoGuardado(c.EditalPDF); txt != "" {
			if tr := trechosRelevantes(txt, nil, 9000); tr != "" {
				pags = append(pags, pagina{c.EditalPDF, tr})
			}
		}
	}
	for _, l := range links {
		if l == c.EditalPDF {
			continue
		}
		if len(pags) >= 6 {
			break
		}
		prog(fmt.Sprintf("Lendo página %d: %s", len(pags)+1, l))
		h, err := baixarRapido(l)
		if err != nil {
			continue
		}
		txt := paraTexto(h)
		st := " " + semAcento(txt) + " "
		ok := len(tk) == 0
		for _, w := range tk {
			if contemPalavra(st, w) {
				ok = true
			} else {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		tr := trechosRelevantes(txt, tk, 3500)
		if tr == "" {
			continue
		}
		pags = append(pags, pagina{l, tr})
	}
	if len(pags) == 0 {
		res.Erro = "Não encontrei páginas na internet que falem deste concurso."
		return res
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Concurso: %s\nÓrgão: %s\n", c.Titulo, nome)
	if c.UF != "" {
		fmt.Fprintf(&b, "Estado: %s\n", c.UF)
	}
	if c.InscFim != "" {
		fmt.Fprintf(&b, "Fim das inscrições já conhecido: %s\n", dataBR(c.InscFim))
	}
	var nomes []string
	for _, f := range falta {
		nomes = append(nomes, f+" ("+nomesCampos[f]+")")
	}
	fmt.Fprintf(&b, "Campos que faltam: %s\n", strings.Join(nomes, ", "))
	fmt.Fprintf(&b, "Responda também o campo tipo.\n\n")
	for i, p := range pags {
		fmt.Fprintf(&b, "=== FONTE %d: %s ===\n%s\n\n", i+1, p.url, p.texto)
	}
	prog("Perguntando para a IA (" + nomeIA() + ")…")
	resp, err := perguntarIA(promptSistema, b.String())
	if err != nil {
		res.Erro = err.Error()
		res.FalhaIA = true
		return res
	}
	var r struct {
		Dados map[string]struct {
			Valor  any    `json:"valor"`
			Fonte  any    `json:"fonte"`
			Trecho string `json:"trecho"`
		} `json:"dados"`
	}
	if i := strings.Index(resp, "{"); i > 0 {
		resp = resp[i:]
	}
	if err := json.Unmarshal([]byte(resp), &r); err != nil {
		res.Erro = "A IA respondeu num formato inesperado."
		return res
	}
	precisa := map[string]bool{}
	for _, f := range falta {
		precisa[f] = true
	}
	precisa["tipo"] = true
	for campo, d := range r.Dados {
		if !precisa[campo] {
			continue
		}
		valor := strings.TrimSpace(fmt.Sprint(d.Valor))
		n := 0
		fmt.Sscan(fmt.Sprint(d.Fonte), &n)
		if valor == "" || valor == "<nil>" || n < 1 || n > len(pags) {
			continue
		}
		// conferência: o trecho tem que existir na página e conter o valor
		fonteTxt := semAcento(reTodoEsp.ReplaceAllString(pags[n-1].texto, " "))
		trecho := semAcento(reTodoEsp.ReplaceAllString(d.Trecho, " "))
		if len(trecho) < 8 || !strings.Contains(fonteTxt, strings.TrimSpace(trecho)) {
			res.Rejeit = append(res.Rejeit, nomesCampos[campo]+" (trecho não encontrado na página)")
			continue
		}
		if campo == "tipo" {
			if strings.Contains(semAcento(valor), "alunos") {
				res.Campos["naoConcurso"] = "seleção de alunos"
				res.Fontes["naoConcurso"] = pags[n-1].url
			}
			continue
		}
		if campo == "inscInicio" && c.InscFim != "" {
			// início depois (ou no mesmo dia) do fim das inscrições: a IA pegou outra data
			if ini, _ := periodoInscricao(valor + " a " + valor); ini != "" && ini >= c.InscFim {
				res.Rejeit = append(res.Rejeit, nomesCampos[campo]+" (data não bate com o fim das inscrições)")
				continue
			}
		}
		if campo == "cargos" {
			// cada cargo precisa aparecer escrito na página
			var ok []string
			for _, x := range strings.FieldsFunc(valor, func(r rune) bool { return r == ';' || r == '\n' }) {
				x = strings.TrimSpace(x)
				if len(x) >= 4 && strings.Contains(fonteTxt, semAcento(x)) {
					ok = append(ok, x)
				}
			}
			if len(ok) == 0 {
				res.Rejeit = append(res.Rejeit, nomesCampos[campo]+" (cargos não aparecem na página)")
				continue
			}
			valor = strings.Join(ok, "; ")
		} else if !valorNoTrecho(campo, valor, d.Trecho) {
			res.Rejeit = append(res.Rejeit, nomesCampos[campo]+" (valor não aparece no trecho)")
			continue
		}
		res.Campos[campo] = valor
		res.Fontes[campo] = pags[n-1].url
	}
	return res
}

var reDigitos = regexp.MustCompile(`\d+`)

func valorNoTrecho(campo, valor, trecho string) bool {
	t := semAcento(trecho)
	switch campo {
	case "inscInicio", "inscFim", "prova":
		ds := extrairDatas(valor)
		if len(ds) == 0 {
			return false
		}
		for _, x := range extrairDatas(trecho) {
			if x.d == ds[0].d && x.m == ds[0].m {
				return true
			}
		}
		return false
	case "linkInscricao", "linkEdital":
		return strings.HasPrefix(valor, "http")
	case "vagas", "salario", "taxa":
		for _, n := range reDigitos.FindAllString(valor, -1) {
			if len(n) >= 2 && !strings.Contains(strings.ReplaceAll(t, ".", ""), strings.ReplaceAll(n, ".", "")) {
				return false
			}
		}
		return true
	default:
		v := semAcento(valor)
		for _, p := range strings.Fields(v) {
			if len(p) >= 4 && strings.Contains(t, strings.Trim(p, ",.;:()")) {
				return true
			}
		}
		return len(v) < 4 && strings.Contains(t, v)
	}
}

// ---------- aplicar e guardar ----------

var (
	muCacheIA sync.Mutex
	cacheIA   = map[string]*resultadoIA{} // id do concurso -> resultado
)

func arquivoCacheIA() string { return filepath.Join(pastaCache, "ia.json") }

func carregarCacheIA() {
	if b, err := os.ReadFile(arquivoCacheIA()); err == nil {
		json.Unmarshal(b, &cacheIA)
	}
}

func salvarCacheIA() {
	muCacheIA.Lock()
	b, _ := json.Marshal(cacheIA)
	muCacheIA.Unlock()
	os.WriteFile(arquivoCacheIA(), b, 0644)
}

func aplicarResultadoIA(c *Concurso, r *resultadoIA) {
	if r == nil {
		return
	}
	for campo, v := range r.Campos {
		fonte := r.Fontes[campo]
		aplicou := true
		switch campo {
		case "banca":
			if vazio(c.Banca) || strings.Contains(c.Banca, "o próprio órgão") {
				c.Banca = v
			} else {
				aplicou = false
			}
		case "inscInicio":
			if ini, _ := periodoInscricao(v + " a " + v); c.InscInicio == "" && (c.InscFim == "" || ini < c.InscFim) {
				c.InscInicio = ini
			} else {
				aplicou = false
			}
		case "inscFim":
			if c.InscFim == "" {
				_, c.InscFim = periodoInscricao(v)
			} else {
				aplicou = false
			}
		case "prova":
			if c.Prova == "" {
				c.Prova = dataProva(v, c.InscFim)
				c.ProvaTexto = v
			} else {
				aplicou = false
			}
		case "linkInscricao":
			if c.LinkInscricao == "" {
				c.LinkInscricao = v
			} else {
				aplicou = false
			}
		case "linkEdital":
			if c.LinkEdital == "" {
				c.LinkEdital = v
			} else {
				aplicou = false
			}
		case "niveis":
			var ns []string
			for _, p := range regexp.MustCompile(`[,;/e]+\s`).Split(v+" ", -1) {
				if n := nivelPorTexto(p); n != "" {
					ns = juntarUnicos(ns, n)
				}
			}
			if len(ns) > 0 && (len(c.Niveis) == 0 || c.NivelInferido) {
				c.Niveis, c.NivelInferido = ns, false
			} else {
				aplicou = false
			}
		case "vagas":
			if vazio(c.Vagas) {
				c.Vagas = v
			} else {
				aplicou = false
			}
		case "salario":
			if c.SalarioMax == 0 {
				c.Salario = v
				c.SalarioMax = maiorValor(v)
			} else {
				aplicou = false
			}
		case "taxa":
			if vazio(c.Taxa) {
				c.Taxa = v
			} else {
				aplicou = false
			}
		case "naoConcurso":
			c.naoEConcurso = true
		case "cargos":
			if len(c.Cargos) == 0 {
				for _, x := range strings.Split(v, ";") {
					if x = strings.TrimSpace(x); x != "" {
						c.Cargos = append(c.Cargos, x)
					}
				}
				montarResumo(c, c.CargosInfo)
			} else {
				aplicou = false
			}
		}
		if aplicou {
			if c.IA == nil {
				c.IA = map[string]string{}
			}
			c.IA[campo] = fonte
		}
	}
}

// chaveIA identifica o concurso de forma estável (não muda quando entra uma fonte nova).
func chaveIA(c *Concurso) string {
	var ts []string
	for w := range tokensNome(c) {
		ts = append(ts, w)
	}
	sort.Strings(ts)
	return strings.Join(ts, " ") + "|" + c.UF + "|" + c.InscFim
}

func resultadoSalvo(c *Concurso) *resultadoIA {
	k := chaveIA(c)
	if r, ok := cacheIA[k]; ok {
		return r
	}
	if r, ok := cacheIA[c.ID]; ok {
		return r
	}
	// o estado pode ter sido descoberto depois da pesquisa (antes "BR" ou vazio, agora "SC"):
	// procura a mesma pesquisa com outro estado
	p := strings.Split(k, "|")
	if len(p) == 3 && p[0] != "" {
		for _, uf := range []string{"BR", "", c.UF} {
			if r, ok := cacheIA[p[0]+"|"+uf+"|"+p[2]]; ok {
				return r
			}
		}
		for kk, r := range cacheIA {
			q := strings.Split(kk, "|")
			if len(q) == 3 && q[0] == p[0] && q[2] == p[2] && (q[1] == "" || q[1] == "BR" || p[1] == "" || p[1] == "BR") {
				return r
			}
		}
	}
	return nil
}

// jaPesquisado: a IA já procurou todos os campos que faltam hoje (não precisa gastar créditos de novo).
func jaPesquisado(c *Concurso) (*resultadoIA, bool) {
	muCacheIA.Lock()
	r := resultadoSalvo(c)
	muCacheIA.Unlock()
	if r == nil {
		return nil, false
	}
	tentou := map[string]bool{}
	for _, t := range r.Tentou {
		tentou[t] = true
	}
	if len(r.Tentou) == 0 { // pesquisas antigas: considera tudo tentado
		return r, true
	}
	for _, f := range camposFaltando(c) {
		if f == "cargos" && !tentou["cargos"] {
			continue // campo novo: não faz pesquisas antigas parecerem incompletas
		}
		if !tentou[f] {
			return r, false
		}
	}
	return r, true
}

// aplicarCacheIA reaproveita pesquisas feitas antes (só preenche o que continua faltando).
func aplicarCacheIA(lista []*Concurso) {
	muCacheIA.Lock()
	defer muCacheIA.Unlock()
	for _, c := range lista {
		if r := resultadoSalvo(c); r != nil {
			aplicarResultadoIA(c, r)
		}
	}
}

// ---------- tarefa em segundo plano ----------

type tarefaIA struct {
	Rodando   bool                    `json:"rodando"`
	Total     int                     `json:"total"`
	Feitos    int                     `json:"feitos"`
	Pulados   int                     `json:"pulados"`
	Progresso string                  `json:"progresso"`
	Cancelar  bool                    `json:"-"`
	Ultimos   map[string]*resultadoIA `json:"resultados"`
}

var (
	muTarefa sync.Mutex
	tarefa   = &tarefaIA{Ultimos: map[string]*resultadoIA{}}
)

func iniciarTarefaIA(ids []string, forcar bool) error {
	muTarefa.Lock()
	if tarefa.Rodando {
		muTarefa.Unlock()
		return fmt.Errorf("já existe uma pesquisa com IA em andamento")
	}
	if configIA.Provedor == "" {
		muTarefa.Unlock()
		return fmt.Errorf("configure uma IA primeiro (botão Configurar IA)")
	}
	tarefa = &tarefaIA{Rodando: true, Total: len(ids), Ultimos: map[string]*resultadoIA{}}
	muTarefa.Unlock()
	go func() {
		defer func() {
			muTarefa.Lock()
			tarefa.Rodando = false
			tarefa.Progresso = ""
			muTarefa.Unlock()
			salvarCacheIA()
			recover()
		}()
		for _, id := range ids {
			muTarefa.Lock()
			if tarefa.Cancelar {
				muTarefa.Unlock()
				return
			}
			muTarefa.Unlock()
			muBase.RLock()
			var c *Concurso
			for _, x := range base.Concursos {
				if x.ID == id {
					c = x
				}
			}
			muBase.RUnlock()
			if c == nil {
				continue
			}
			if _, ja := jaPesquisado(c); ja && !forcar {
				muTarefa.Lock()
				tarefa.Pulados++
				tarefa.Feitos++
				muTarefa.Unlock()
				continue
			}
			r := pesquisarComIA(c, func(s string) {
				muTarefa.Lock()
				tarefa.Progresso = s
				muTarefa.Unlock()
			})
			muCacheIA.Lock()
			if !r.FalhaIA { // guarda também quando não achou nada, para não gastar créditos de novo
				chave := chaveIA(c)
				if ant := resultadoSalvo(c); ant != nil && len(r.Campos) == 0 {
					// mantém o que já tinha sido encontrado antes
					ant.Tentou = juntarUnicos(ant.Tentou, r.Tentou...)
					ant.Quando = r.Quando
					r2 := *ant
					cacheIA[chave] = &r2
				} else {
					if ant != nil {
						for k, v := range ant.Campos {
							if _, tem := r.Campos[k]; !tem {
								r.Campos[k] = v
								r.Fontes[k] = ant.Fontes[k]
							}
						}
						r.Tentou = juntarUnicos(r.Tentou, ant.Tentou...)
					}
					cacheIA[chave] = r
				}
				delete(cacheIA, id)
			}
			muCacheIA.Unlock()
			muBase.Lock()
			aplicarResultadoIA(c, r)
			muBase.Unlock()
			muTarefa.Lock()
			tarefa.Feitos++
			tarefa.Ultimos[id] = r
			muTarefa.Unlock()
		}
		// tira o que a IA mostrou que não é concurso (ex.: seleção de alunos) e refaz o resumo
		muBase.Lock()
		base.Concursos = removerNaoConcursos(base.Concursos)
		muBase.Unlock()
		muProg.Lock()
		versaoBase++
		muProg.Unlock()
		// grava a lista com os dados novos
		muBase.RLock()
		if b, err := json.Marshal(base); err == nil {
			os.WriteFile(filepath.Join(pastaCache, "concursos.json"), b, 0644)
		}
		muBase.RUnlock()
	}()
	return nil
}
