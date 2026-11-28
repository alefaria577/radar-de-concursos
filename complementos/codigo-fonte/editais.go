package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Leitura dos editais (PDF) em segundo plano. Cada edital é lido uma vez e fica guardado.

type registroEdital struct {
	OCR     bool           `json:"ocr,omitempty"` // já tentou ler com OCR (PDF escaneado)
	PDF     string         `json:"pdf"`
	Analise *AnaliseEdital `json:"analise"`
	Quando  time.Time      `json:"quando"`
	Erro    string         `json:"erro,omitempty"`
}

var (
	muEditais     sync.Mutex
	cacheEditais  = map[string]*registroEdital{} // chave do concurso -> registro
	statusEditais = struct {
		Rodando bool `json:"rodando"`
		Total   int  `json:"total"`
		Feitos  int  `json:"feitos"`
		Lidos   int  `json:"lidos"`
	}{}
)

func arquivoEditais() string { return filepath.Join(pastaCache, "editais.json") }

func carregarEditais() {
	if b, err := os.ReadFile(arquivoEditais()); err == nil {
		json.Unmarshal(b, &cacheEditais)
	}
}

func salvarEditais() {
	muEditais.Lock()
	b, _ := json.Marshal(cacheEditais)
	muEditais.Unlock()
	os.WriteFile(arquivoEditais(), b, 0644)
}

func chaveEdital(c *Concurso) string { return chaveIA(c) }

// aplicarEditais coloca as etapas e a modalidade lidas do edital em cada concurso.
func aplicarEditais(lista []*Concurso) {
	muEditais.Lock()
	defer muEditais.Unlock()
	defer func() {
		// resumo do concurso (órgão, cargos, o que faz cada profissional) para TODOS os concursos
		for _, c := range lista {
			if c.Fase != "" {
				montarResumo(c, nil)
				continue
			}
			var det []CargoInfo
			if r := cacheEditais[chaveEdital(c)]; r != nil && r.Analise != nil && r.Analise.Info != nil {
				det = append(det, r.Analise.Info.CargosDet...)
				ordenarCargos(det)
			}
			montarResumo(c, det)
		}
	}()
	for _, c := range lista {
		r := cacheEditais[chaveEdital(c)]
		if r == nil || r.Analise == nil {
			continue
		}
		a := r.Analise
		if a.NaoConcurso != "" {
			c.naoEConcurso = true
		}
		if len(a.Etapas) > 0 {
			c.Etapas = a.Etapas
		}
		if a.Modalidade != "" {
			c.Modalidade = a.Modalidade
			c.ModalidadeFonte = "edital"
			if a.ViaIA {
				c.ModalidadeFonte = "edital-ia"
			}
			c.ModalidadeTrecho = a.Trecho
		}
		c.EditalPDF = r.PDF
		if len(a.CidadesVaga) > 0 {
			c.CidadesVaga = a.CidadesVaga
		}
		if len(a.CidadesProva) > 0 {
			c.CidadesProva = a.CidadesProva
		}
		if inf := a.Info; inf != nil {
			if c.DoEdital == nil {
				c.DoEdital = map[string]string{}
			}
			if len(inf.Niveis) > 0 && (len(c.Niveis) == 0 || c.NivelInferido) {
				c.Niveis = inf.Niveis
				c.NivelInferido = false
				c.DoEdital["niveis"] = inf.NiveisTrecho
			}
			if inf.Taxa != "" && vazio(c.Taxa) {
				c.Taxa = inf.Taxa
				c.DoEdital["taxa"] = inf.TaxaTrecho
			}
			if len(inf.Cargos) > 0 && len(c.Cargos) == 0 {
				c.Cargos = inf.Cargos
				c.DoEdital["cargos"] = "quadro de cargos do edital"
			}
			if len(c.DoEdital) == 0 {
				c.DoEdital = nil
			}
		}
		definirAbrangencia(c)
		// concurso municipal: as vagas são no próprio município (outras cidades citadas no edital não contam)
		if c.Abrangencia == "Municipal" && len(c.Cidades) > 0 && len(c.CidadesVaga) > 0 {
			var f []CidadeUF
			for _, cv := range c.CidadesVaga {
				for _, cd := range c.Cidades {
					if semAcento(cd) == semAcento(cv.Nome) {
						f = append(f, cv)
					}
				}
			}
			c.CidadesVaga = f
		}
		if c.LinkEdital == "" {
			c.LinkEdital = r.PDF
		}
	}
}

// ---------- achar e baixar o PDF ----------

var (
	reHrefPDF = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*["']([^"']+)["'][^>]*>(.*?)</a>`)
	reEhPDF   = regexp.MustCompile(`(?i)\.pdf($|\?|#)|/download|arquivo|anexo|documento`)
)

func pontuarPDF(href, texto string) int {
	h := semAcento(href + " " + texto)
	if !strings.Contains(strings.ToLower(href), ".pdf") && !reEhPDF.MatchString(href) {
		return -100
	}
	p := 0
	if strings.Contains(strings.ToLower(href), ".pdf") {
		p += 2
	}
	if strings.Contains(h, "edital") {
		p += 3
	}
	if strings.Contains(h, "abertura") || strings.Contains(h, "normativo") || strings.Contains(h, "01/20") || strings.Contains(h, "edital-1") || strings.Contains(h, "edital_01") || strings.Contains(h, "edital n 1") || strings.Contains(h, "edital no 1") {
		p += 3
	}
	for _, ruim := range []string{"retifica", "resultado", "gabarito", "convoca", "homolog", "classifica", "recurso", "isencao", "prova ", "caderno", "local", "aviso", "comunicado", "errata", "extrato", "deferid", "inscritos"} {
		if strings.Contains(h, ruim) {
			p -= 3
		}
	}
	return p
}

func acharPDF(c *Concurso) string {
	var paginas []string
	add := func(u string) {
		if u == "" {
			return
		}
		for _, x := range paginas {
			if x == u {
				return
			}
		}
		paginas = append(paginas, u)
	}
	for _, u := range []string{c.LinkEdital, c.LinkInscricao, c.Verif.URL} {
		if strings.Contains(strings.ToLower(u), ".pdf") {
			return u
		}
	}
	add(c.LinkEdital)
	add(c.LinkInscricao)
	add(c.Verif.URL)
	for _, f := range c.Fontes {
		add(f.URL)
	}
	melhor, pont := "", 2
	for i, p := range paginas {
		if i >= 4 {
			break
		}
		h, err := baixarRapido(p)
		if err != nil {
			continue
		}
		for _, m := range reHrefPDF.FindAllStringSubmatch(h, -1) {
			href := strings.TrimSpace(m[1])
			if strings.HasPrefix(strings.ToLower(href), "javascript") {
				// JC: javascript:PDFObject.embed('/media/...pdf')
				if k := regexp.MustCompile(`'([^']+\.pdf)'`).FindStringSubmatch(href); k != nil {
					href = k[1]
				} else {
					continue
				}
			}
			if v := regexp.MustCompile(`file=(https?://[^"&]+\.pdf)`).FindStringSubmatch(href); v != nil {
				href = v[1]
			}
			s := pontuarPDF(href, limpar(m[2]))
			if s > pont {
				melhor, pont = absoluto(p, href), s
			}
		}
		if melhor != "" && pont >= 6 {
			break
		}
	}
	return melhor
}

var clientePDF = &http.Client{Timeout: 60 * time.Second}

func baixarBytes(u string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36")
	resp, err := clientePDF.Do(req)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode < 400 {
			b, e := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
			if e == nil && len(b) > 100 && strings.HasPrefix(string(b[:5]), "%PDF") {
				return b, nil
			}
		}
	}
	// plano B: curl do Windows
	if s, e := baixarCurl(u); e == nil && strings.HasPrefix(s, "%PDF") {
		return []byte(s), nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("o link não é um PDF")
}

const versaoAnalise = 6

func ufsDoConcurso(c *Concurso) []string {
	var u []string
	if c.UF != "" && c.UF != "BR" {
		u = append(u, c.UF)
	}
	for _, e := range c.Estados {
		if e != "" && e != "BR" && e != c.UF {
			u = append(u, e)
		}
	}
	return u
}

// texto do edital guardado compactado, para reanalisar sem baixar de novo
func arquivoTextoEdital(pdf string) string {
	h := sha1.Sum([]byte(pdf))
	return filepath.Join(pastaCache, "editais_txt", hex.EncodeToString(h[:8])+".txt.gz")
}

func guardarTextoEdital(pdf, txt string) {
	os.MkdirAll(filepath.Join(pastaCache, "editais_txt"), 0755)
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte(txt))
	w.Close()
	os.WriteFile(arquivoTextoEdital(pdf), b.Bytes(), 0644)
}

func lerTextoGuardado(pdf string) string {
	b, err := os.ReadFile(arquivoTextoEdital(pdf))
	if err != nil {
		return ""
	}
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	t, _ := io.ReadAll(r)
	return string(t)
}

func analisarTexto(c *Concurso, pdf, txt string) *AnaliseEdital {
	a := analisarEdital(txt)
	a.PDF = pdf
	a.Quando = time.Now().Format("02/01/2006 15:04")
	a.Versao = versaoAnalise
	a.CidadesVaga, a.CidadesProva = cidadesNoEdital(txt, ufsDoConcurso(c))
	a.Info = infoDoEdital(txt)
	a.NaoConcurso = motivoNaoConcurso(txt)
	return a
}

// lerEdital acha, baixa e analisa o edital de um concurso.
// Se já existe um registro antigo (análise de versão anterior), reaproveita o texto guardado.
func lerEdital(c *Concurso, antigo *registroEdital) *registroEdital {
	if antigo != nil && antigo.PDF != "" {
		if txt := lerTextoGuardado(antigo.PDF); txt != "" {
			r := &registroEdital{PDF: antigo.PDF, Quando: time.Now()}
			a := analisarTexto(c, antigo.PDF, txt)
			if antigo.Analise != nil && antigo.Analise.ViaIA {
				// etapas lidas pela IA continuam valendo; só acrescenta as cidades
				ia := *antigo.Analise
				ia.CidadesVaga, ia.CidadesProva, ia.Versao, ia.Info = a.CidadesVaga, a.CidadesProva, versaoAnalise, a.Info
				a = &ia
			}
			r.Analise = a
			return r
		}
	}
	r := &registroEdital{Quando: time.Now()}
	pdf := ""
	if antigo != nil && antigo.PDF != "" {
		pdf = antigo.PDF
	} else {
		pdf = acharPDF(c)
	}
	if pdf == "" {
		r.Erro = "Não encontrei o PDF do edital nos links do concurso."
		return r
	}
	r.PDF = pdf
	b, err := baixarBytes(pdf)
	if err != nil {
		r.Erro = "Não consegui baixar o edital: " + err.Error()
		if antigo != nil && antigo.Analise != nil {
			// mantém o que já tinha; tenta de novo mais tarde
			x := *antigo
			x.Quando = time.Now()
			x.Erro = r.Erro
			return &x
		}
		return r
	}
	txt := textoDoPDF(b)
	if len(strings.TrimSpace(txt)) < 200 {
		// PDF escaneado (só imagem): lê com o reconhecimento de texto (OCR) do próprio Windows
		r.OCR = true
		t, err := ocrComFila(b)
		if err != nil || len(strings.TrimSpace(t)) < 200 {
			r.Erro = "O PDF do edital é uma imagem escaneada e não foi possível ler o texto."
			if err != nil {
				r.Erro += " (" + err.Error() + ")"
				log.Printf("OCR de %s: %v", pdf, err)
			}
			return r
		}
		txt = t
	}
	guardarTextoEdital(pdf, txt)
	a := analisarTexto(c, pdf, txt)
	a.ViaOCR = r.OCR
	if antigo != nil && antigo.Analise != nil && antigo.Analise.ViaIA {
		ia := *antigo.Analise
		ia.CidadesVaga, ia.CidadesProva, ia.Versao, ia.Info = a.CidadesVaga, a.CidadesProva, versaoAnalise, a.Info
		a = &ia
	}
	r.Analise = a
	return r
}

// precisaLerEdital: sem registro, ou com erro há mais de 3 dias (o edital pode ter sido publicado depois).
func precisaLerEdital(c *Concurso) bool {
	if c.Fase != "" {
		return false // ainda não tem edital
	}
	muEditais.Lock()
	defer muEditais.Unlock()
	r := cacheEditais[chaveEdital(c)]
	if r == nil {
		return true
	}
	if r.Analise == nil && time.Since(r.Quando) > 12*time.Hour {
		return true
	}
	// edital escaneado lido antes de existir o OCR: tenta de novo agora
	if r.Analise == nil && !r.OCR && strings.Contains(r.Erro, "texto legível") {
		return true
	}
	// lido por uma versão antiga do app (sem cidades): reanalisa uma vez
	if r.Analise != nil && r.Analise.Versao < versaoAnalise && (r.Erro == "" || time.Since(r.Quando) > 12*time.Hour) {
		return true
	}
	return false
}

var muRodandoEditais sync.Mutex

// um OCR por vez (é pesado para o computador)
var muOCR sync.Mutex

func ocrComFila(b []byte) (string, error) {
	muOCR.Lock()
	defer muOCR.Unlock()
	return ocrPDF(b)
}

// lerEditaisSegundoPlano lê os editais que ainda não foram lidos, sem travar a lista.
func lerEditaisSegundoPlano() {
	if !muRodandoEditais.TryLock() {
		return
	}
	defer muRodandoEditais.Unlock()
	muBase.RLock()
	var fila []*Concurso
	for _, c := range base.Concursos {
		if precisaLerEdital(c) {
			x := *c
			fila = append(fila, &x)
		}
	}
	parcial := base.Parcial
	muBase.RUnlock()
	if parcial || len(fila) == 0 {
		return
	}
	// os que encerram antes vêm primeiro
	muEditais.Lock()
	statusEditais.Rodando, statusEditais.Total, statusEditais.Feitos, statusEditais.Lidos = true, len(fila), 0, 0
	muEditais.Unlock()
	var mu sync.Mutex
	ultimoPub := 0
	publicar := func(final bool) {
		muBase.Lock()
		aplicarEditais(base.Concursos)
		base.Concursos = removerNaoConcursos(base.Concursos)
		muBase.Unlock()
		muProg.Lock()
		versaoBase++
		muProg.Unlock()
		if final {
			salvarEditais()
			muBase.RLock()
			if b, err := json.Marshal(base); err == nil {
				os.WriteFile(filepath.Join(pastaCache, "concursos.json"), b, 0644)
			}
			muBase.RUnlock()
		}
	}
	paralelo(fila, 4, func(c *Concurso) {
		muEditais.Lock()
		antigo := cacheEditais[chaveEdital(c)]
		muEditais.Unlock()
		r := lerEdital(c, antigo)
		muEditais.Lock()
		cacheEditais[chaveEdital(c)] = r
		statusEditais.Feitos++
		if r.Analise != nil {
			statusEditais.Lidos++
		}
		feitos := statusEditais.Feitos
		muEditais.Unlock()
		mu.Lock()
		if feitos-ultimoPub >= 15 {
			ultimoPub = feitos
			mu.Unlock()
			publicar(false)
			salvarEditais()
		} else {
			mu.Unlock()
		}
	})
	publicar(true)
	muEditais.Lock()
	statusEditais.Rodando = false
	muEditais.Unlock()
}

// ---------- leitura das etapas com IA (opcional, com confirmação) ----------

const promptEtapas = `Você lê editais de concursos públicos brasileiros.
Extraia do texto as ETAPAS do processo seletivo (prova objetiva, discursiva, prática, títulos, entrevista, TAF, avaliação psicológica etc.).
Para cada etapa diga: nome, modalidade ("Online", "Presencial" ou "Envio de documentos"), caráter (eliminatório/classificatório), pontos (ex.: "até 25 pontos"), detalhe curto (ex.: "60 questões, feita em casa") e copie o trecho EXATO do edital (até 200 caracteres) que comprova a modalidade ou a existência da etapa.
Diga também a modalidade geral da prova principal ("Online", "Presencial", "Híbrida" ou "Sem prova") com o trecho exato.
Use SOMENTE o que está escrito. Não invente. Se algo não estiver no texto, deixe vazio.
Responda apenas JSON: {"modalidade":{"valor":"","trecho":""},"etapas":[{"nome":"","modalidade":"","carater":"","pontos":"","detalhe":"","trecho":""}]}`

var palavrasEtapa = []string{"etapa", "fase", "prova objetiva", "discursiva", "pratica", "titulos", "entrevista", "aptidao fisica", "psicolog", "on-line", "online", "telepresencial", "presencial", "remot", "pontos", "questoes", "carater", "curso de formacao", "investigacao social", "exame medico", "curricular"}

func trechosEdital(txt string, limite int) string {
	ls := strings.Split(txt, "\n")
	var b strings.Builder
	usado := map[int]bool{}
	for i, l := range ls {
		s := semAcento(l)
		ok := false
		for _, p := range palavrasEtapa {
			if strings.Contains(s, p) {
				ok = true
				break
			}
		}
		if !ok {
			continue
		}
		for j := max(0, i-1); j <= min(len(ls)-1, i+1); j++ {
			if !usado[j] {
				usado[j] = true
				b.WriteString(strings.TrimSpace(ls[j]))
				b.WriteString("\n")
			}
		}
		if b.Len() > limite {
			break
		}
	}
	return b.String()
}

func lerEtapasComIA(c *Concurso) (*registroEdital, error) {
	muEditais.Lock()
	ant := cacheEditais[chaveEdital(c)]
	muEditais.Unlock()
	pdf := ""
	if ant != nil {
		pdf = ant.PDF
	}
	if pdf == "" {
		pdf = acharPDF(c)
	}
	if pdf == "" {
		return nil, fmt.Errorf("não encontrei o PDF do edital deste concurso")
	}
	txt := lerTextoGuardado(pdf)
	if txt == "" {
		b, err := baixarBytes(pdf)
		if err != nil {
			return nil, fmt.Errorf("não consegui baixar o edital: %v", err)
		}
		txt = textoDoPDF(b)
		if len(strings.TrimSpace(txt)) < 200 {
			t, err := ocrComFila(b)
			if err != nil || len(strings.TrimSpace(t)) < 200 {
				return nil, fmt.Errorf("o PDF do edital é uma imagem escaneada e não foi possível ler o texto")
			}
			txt = t
		}
		guardarTextoEdital(pdf, txt)
	}
	trechos := trechosEdital(txt, 14000)
	resp, err := perguntarIA(promptEtapas, "Concurso: "+c.Titulo+"\n\nTRECHOS DO EDITAL:\n"+trechos)
	if err != nil {
		return nil, err
	}
	if i := strings.Index(resp, "{"); i > 0 {
		resp = resp[i:]
	}
	var r struct {
		Modalidade struct {
			Valor  string `json:"valor"`
			Trecho string `json:"trecho"`
		} `json:"modalidade"`
		Etapas []struct {
			Nome, Modalidade, Carater, Pontos, Detalhe, Trecho string
		} `json:"etapas"`
	}
	if err := json.Unmarshal([]byte(resp), &r); err != nil {
		return nil, fmt.Errorf("a IA respondeu num formato inesperado")
	}
	norm := normEdital(txt)
	confere := func(trecho string) bool {
		tr := normEdital(trecho)
		tr = strings.Trim(tr, " .…\"“”")
		return len(tr) >= 10 && strings.Contains(norm, tr)
	}
	a := &AnaliseEdital{PDF: pdf, Quando: time.Now().Format("02/01/2006 15:04"), ViaIA: true, Versao: versaoAnalise}
	a.CidadesVaga, a.CidadesProva = cidadesNoEdital(txt, ufsDoConcurso(c))
	a.Info = infoDoEdital(txt)
	for _, e := range r.Etapas {
		if e.Nome == "" || !confere(e.Trecho) {
			continue // descarta o que não está escrito no edital
		}
		a.Etapas = append(a.Etapas, Etapa{Nome: e.Nome, Modalidade: e.Modalidade, Carater: e.Carater, Pontos: e.Pontos, Detalhe: e.Detalhe})
	}
	if r.Modalidade.Valor != "" && confere(r.Modalidade.Trecho) {
		a.Modalidade = r.Modalidade.Valor
		a.Trecho = r.Modalidade.Trecho
	}
	if len(a.Etapas) == 0 && a.Modalidade == "" {
		return nil, fmt.Errorf("a IA não conseguiu comprovar as etapas com trechos do edital")
	}
	reg := &registroEdital{PDF: pdf, Analise: a, Quando: time.Now()}
	muEditais.Lock()
	cacheEditais[chaveEdital(c)] = reg
	muEditais.Unlock()
	salvarEditais()
	return reg, nil
}
