package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// versao: a fonte oficial é complementos/versao.txt (lida ao iniciar). Este valor só vale se o arquivo faltar.
var versao = "1.5.1"

const porta = 47913

var (
	pastaApp       string // pasta "complementos"
	pastaCache     string
	diretorio      *Diretorio
	listaBancasSel []bancaSelecao
)

// ---------- cache de detalhes ----------

type itemCache struct {
	Quando  time.Time `json:"quando"`
	Detalhe *Detalhe  `json:"detalhe"`
}

type CacheDetalhes struct {
	mu    sync.Mutex
	Itens map[string]itemCache `json:"itens"`
}

func (c *CacheDetalhes) Pegar(u string) (*Detalhe, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.Itens[u]
	if !ok || time.Since(it.Quando) > idadeMaxCache || it.Detalhe == nil || it.Detalhe.V < versaoDetalhe {
		return nil, false
	}
	return it.Detalhe, true
}

func (c *CacheDetalhes) PegarQualquer(u string) *Detalhe {
	c.mu.Lock()
	defer c.mu.Unlock()
	if it, ok := c.Itens[u]; ok {
		return it.Detalhe
	}
	return nil
}

func (c *CacheDetalhes) Guardar(u string, d *Detalhe) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Itens[u] = itemCache{time.Now(), d}
}

func (c *CacheDetalhes) salvar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.Itens {
		if time.Since(v.Quando) > 72*time.Hour {
			delete(c.Itens, k)
		}
	}
	b, _ := json.Marshal(c)
	os.WriteFile(filepath.Join(pastaCache, "detalhes.json"), b, 0644)
}

var cacheDet = &CacheDetalhes{Itens: map[string]itemCache{}}

// ---------- estado ----------

type StatusFonte struct {
	Nome string `json:"nome"`
	OK   bool   `json:"ok"`
	Qtde int    `json:"qtde"`
	Erro string `json:"erro,omitempty"`
}

type Base struct {
	Versao     string        `json:"versao"`
	Quando     time.Time     `json:"quando"`
	Parcial    bool          `json:"parcial"`
	Atualizado string        `json:"atualizado"`
	Concursos  []*Concurso   `json:"concursos"`
	Fontes     []StatusFonte `json:"fontes"`
}

var (
	muBase      sync.RWMutex
	base        = &Base{}
	atualizando bool
	progresso   string
	muProg      sync.Mutex
	ultimoPing  = time.Now()
	jaConectou  bool
	versaoBase  int
	fechandoEm  time.Time
)

func setProg(s string) {
	muProg.Lock()
	progresso = s
	muProg.Unlock()
}

func atualizar() { atualizarCom(false) }

var idadeMaxCache = 12 * time.Hour

func atualizarCom(manual bool) {
	muProg.Lock()
	if atualizando {
		muProg.Unlock()
		return
	}
	atualizando = true
	progresso = "Iniciando busca..."
	muProg.Unlock()
	defer func() {
		muProg.Lock()
		atualizando = false
		muProg.Unlock()
		if r := recover(); r != nil {
			log.Println("erro na atualização:", r)
		}
	}()

	var mu sync.Mutex
	var todos []*Concurso
	var status []StatusFonte
	muBase.RLock()
	semLista := len(base.Concursos) == 0 || base.Parcial
	muBase.RUnlock()
	provisorios := map[string][]*Concurso{}
	var muPub sync.Mutex
	terminou := false
	// publica uma lista parcial enquanto as outras fontes ainda estão sendo lidas
	publicarParcial := func() {
		if !semLista {
			return
		}
		muPub.Lock()
		defer muPub.Unlock()
		if terminou {
			return
		}
		mu.Lock()
		var copia []*Concurso
		for _, c := range todos {
			x := *c
			copia = append(copia, &x)
		}
		for _, l := range provisorios {
			for _, c := range l {
				x := *c
				copia = append(copia, &x)
			}
		}
		st := append([]StatusFonte{}, status...)
		mu.Unlock()
		if len(copia) == 0 {
			return
		}
		final := finalizar(copia, diretorio, nil)
		muBase.Lock()
		base = &Base{Parcial: true, Atualizado: "buscando agora…", Concursos: final, Fontes: st}
		muBase.Unlock()
		muProg.Lock()
		versaoBase++
		muProg.Unlock()
	}
	registrar := func(nome string, lista []*Concurso, err error) {
		chaveF := strings.SplitN(nome, " (", 2)[0]
		usouGuardada := ""
		if err == nil && len(lista) > 0 {
			guardarFonte(chaveF, lista)
		} else if g, quando := lerFonteGuardada(chaveF); len(g) > 0 {
			// o site não respondeu agora: usa a última lista boa dele (o que já encerrou sai pela data)
			lista = g
			usouGuardada = quando
		}
		mu.Lock()
		s := StatusFonte{Nome: nome, OK: err == nil, Qtde: len(lista)}
		if err != nil {
			s.Erro = err.Error()
			log.Printf("fonte %s falhou: %v", nome, err)
		}
		if usouGuardada != "" {
			s.Nome = nome + " · usando a lista de " + usouGuardada
		}
		status = append(status, s)
		todos = append(todos, lista...)
		delete(provisorios, nome)
		mu.Unlock()
		go publicarParcial()
	}
	if manual {
		idadeMaxCache = 90 * time.Minute // ao apertar Atualizar, relê os detalhes recentes
	} else {
		idadeMaxCache = 24 * time.Hour
	}
	var paginas map[string]*PaginaBanca
	var confirmados []*Concurso
	var wg sync.WaitGroup
	wg.Add(11)
	go func() {
		defer wg.Done()
		defer func() { recover() }()
		const nome = "Concursos confirmados, ainda sem edital (JC Concursos e Central de Concursos)"
		l, err := coletarConfirmados(setProg)
		usou := ""
		if err == nil && len(l) > 0 {
			guardarFonte("confirmados", l)
		} else if g, quando := lerFonteGuardada("confirmados"); len(g) > 0 {
			l, usou = g, quando
		}
		mu.Lock()
		s := StatusFonte{Nome: nome, OK: err == nil, Qtde: len(l)}
		if err != nil {
			s.Erro = err.Error()
			log.Printf("fonte confirmados falhou: %v", err)
		}
		if usou != "" {
			s.Nome = nome + " · usando a lista de " + usou
		}
		status = append(status, s)
		confirmados = l
		mu.Unlock()
	}()
	especial := func(nome string, f func() ([]*Concurso, error)) {
		go func() {
			defer wg.Done()
			defer func() { recover() }()
			l, err := f()
			registrar(nome, l, err)
		}()
	}
	especial("Cebraspe (site oficial)", coletarCebraspe)
	especial("Instituto AOCP (site oficial)", coletarAOCP)
	especial("Vunesp (site oficial)", coletarVunesp)
	especial("FCC (site oficial)", func() ([]*Concurso, error) { return coletarFCC(cacheDet) })
	especial("Cesgranrio (site oficial)", func() ([]*Concurso, error) { return coletarCesgranrio(cacheDet) })
	go func() {
		defer wg.Done()
		defer func() { recover() }()
		l, pgs, ok := varrerSitesBancas(setProg, diretorio.bancas)
		mu.Lock()
		paginas = pgs
		mu.Unlock()
		var err error
		if ok == 0 {
			err = fmt.Errorf("nenhum site respondeu")
		}
		registrar(fmt.Sprintf("Outros sites de bancas da sua lista (%d responderam)", ok), l, err)
	}()
	go func() {
		defer wg.Done()
		l, err := coletarQconcursos(setProg, cacheDet, func(p []*Concurso) {
			mu.Lock()
			provisorios["Qconcursos"] = p
			mu.Unlock()
			go publicarParcial()
		})
		registrar("Qconcursos", l, err)
	}()
	go func() {
		defer wg.Done()
		l, err := coletarJC(setProg, cacheDet)
		registrar("JC Concursos", l, err)
	}()
	go func() {
		defer wg.Done()
		l, err := coletarEstrategia(setProg)
		registrar("Estratégia Concursos", l, err)
	}()
	go func() {
		defer wg.Done()
		l, ok, err := coletarBancas(setProg, listaBancasSel)
		nome := fmt.Sprintf("Bancas da plataforma selecao.net.br (%d de %d responderam)", ok, len(listaBancasSel))
		registrar(nome, l, err)
	}()
	wg.Wait()
	setProg("Cruzando informações entre os sites...")
	cacheDet.salvar()

	algumOK := false
	for _, s := range status {
		if s.OK && s.Qtde > 0 {
			algumOK = true
		}
	}
	if !algumOK {
		muBase.Lock()
		base.Fontes = status
		muBase.Unlock()
		setProg("Não foi possível acessar os sites. Verifique a internet.")
		return
	}
	setProg("Conferindo cada concurso no site da banca...")
	final := finalizar(todos, diretorio, paginas)
	final = append(final, finalizarConfirmados(confirmados, final)...)
	nova := &Base{Versao: versao, Quando: time.Now(), Atualizado: time.Now().Format("02/01/2006 às 15:04"), Concursos: final, Fontes: status}
	muPub.Lock()
	terminou = true
	muBase.Lock()
	base = nova
	muBase.Unlock()
	muPub.Unlock()
	muProg.Lock()
	versaoBase++
	muProg.Unlock()
	if b, err := json.Marshal(nova); err == nil {
		os.WriteFile(filepath.Join(pastaCache, "concursos.json"), b, 0644)
	}
	setProg("")
	go lerEditaisSegundoPlano()
}

// ---------- última lista boa de cada fonte ----------

type itemGuardado struct {
	Fonte string    `json:"fonte"`
	C     *Concurso `json:"c"`
}

func arquivoFonte(nome string) string {
	n := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, semAcento(nome))
	return filepath.Join(pastaCache, "fonte_"+n+".json")
}

func guardarFonte(nome string, lista []*Concurso) {
	var g []itemGuardado
	for _, c := range lista {
		g = append(g, itemGuardado{c.fonte, c})
	}
	if b, err := json.Marshal(g); err == nil {
		os.WriteFile(arquivoFonte(nome), b, 0644)
	}
}

func lerFonteGuardada(nome string) ([]*Concurso, string) {
	arq := arquivoFonte(nome)
	st, err := os.Stat(arq)
	if err != nil || time.Since(st.ModTime()) > 5*24*time.Hour {
		return nil, ""
	}
	b, err := os.ReadFile(arq)
	if err != nil {
		return nil, ""
	}
	var g []itemGuardado
	if json.Unmarshal(b, &g) != nil {
		return nil, ""
	}
	var out []*Concurso
	for _, x := range g {
		if x.C != nil {
			x.C.fonte = x.Fonte
			out = append(out, x.C)
		}
	}
	return out, st.ModTime().Format("02/01 às 15:04")
}

// ---------- servidor ----------

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func servidor(ln net.Listener) {
	mux := http.NewServeMux()
	web := http.FileServer(http.Dir(filepath.Join(pastaApp, "web")))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		web.ServeHTTP(w, r)
	}))
	mux.HandleFunc("/api/concursos", func(w http.ResponseWriter, r *http.Request) {
		muBase.RLock()
		defer muBase.RUnlock()
		jsonResp(w, base)
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		muProg.Lock()
		defer muProg.Unlock()
		muBase.RLock()
		at := base.Atualizado
		n := len(base.Concursos)
		muBase.RUnlock()
		muEditais.Lock()
		ed := statusEditais
		muEditais.Unlock()
		jsonResp(w, map[string]any{"atualizando": atualizando, "progresso": progresso, "atualizado": at, "total": n, "versao": versao, "versaoBase": versaoBase, "editais": ed})
	})
	mux.HandleFunc("/api/atualizar", func(w http.ResponseWriter, r *http.Request) {
		go atualizarCom(true)
		jsonResp(w, map[string]bool{"ok": true})
	})
	// ----- IA -----
	mux.HandleFunc("/api/ia/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var c ConfigIA
			if json.NewDecoder(r.Body).Decode(&c) == nil {
				muIA.Lock()
				if c.DeepseekKey == "••••" {
					c.DeepseekKey = configIA.DeepseekKey
				}
				configIA = c
				salvarConfigIA()
				muIA.Unlock()
			}
		}
		muIA.Lock()
		c := configIA
		muIA.Unlock()
		if c.DeepseekKey != "" {
			c.DeepseekKey = "••••"
		}
		jsonResp(w, map[string]any{"config": c, "nome": nomeIA()})
	})
	mux.HandleFunc("/api/ia/modelos", func(w http.ResponseWriter, r *http.Request) {
		var ms []string
		var err error
		if r.URL.Query().Get("prov") == "deepseek" {
			ms, err = modelosDeepseek(r.URL.Query().Get("chave"))
		} else {
			ms, err = modelosOllama(r.URL.Query().Get("url"))
		}
		if err != nil {
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		jsonResp(w, map[string]any{"modelos": ms})
	})
	mux.HandleFunc("/api/ia/testar", func(w http.ResponseWriter, r *http.Request) {
		resp, err := perguntarIA("Responda apenas com JSON.", `Responda {"ok":true}`)
		if err != nil {
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		jsonResp(w, map[string]any{"ok": true, "resposta": resp})
	})
	mux.HandleFunc("/api/ia/completar", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IDs    []string `json:"ids"`
			Forcar bool     `json:"forcar"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if err := iniciarTarefaIA(req.IDs, req.Forcar); err != nil {
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		jsonResp(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/ia/etapas", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		muBase.RLock()
		var c *Concurso
		for _, x := range base.Concursos {
			if x.ID == id {
				c = x
			}
		}
		muBase.RUnlock()
		if c == nil {
			jsonResp(w, map[string]any{"erro": "concurso não encontrado"})
			return
		}
		x := *c
		if _, err := lerEtapasComIA(&x); err != nil {
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		muBase.Lock()
		aplicarEditais([]*Concurso{c})
		base.Concursos = removerNaoConcursos(base.Concursos)
		muBase.Unlock()
		muProg.Lock()
		versaoBase++
		muProg.Unlock()
		jsonResp(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/editais", func(w http.ResponseWriter, r *http.Request) {
		muBase.RLock()
		type par struct{ id, chave string }
		var ps []par
		for _, c := range base.Concursos {
			ps = append(ps, par{c.ID, chaveEdital(c)})
		}
		muBase.RUnlock()
		muEditais.Lock()
		defer muEditais.Unlock()
		out := map[string]any{}
		for _, p := range ps {
			c := struct{ ID string }{p.id}
			if reg := cacheEditais[p.chave]; reg != nil {
				out[c.ID] = map[string]any{"pdf": reg.PDF, "erro": reg.Erro, "lido": reg.Analise != nil, "viaIA": reg.Analise != nil && reg.Analise.ViaIA}
			}
		}
		jsonResp(w, out)
	})
	mux.HandleFunc("/api/ia/status", func(w http.ResponseWriter, r *http.Request) {
		muTarefa.Lock()
		defer muTarefa.Unlock()
		jsonResp(w, tarefa)
	})
	mux.HandleFunc("/api/ia/cancelar", func(w http.ResponseWriter, r *http.Request) {
		muTarefa.Lock()
		tarefa.Cancelar = true
		muTarefa.Unlock()
		jsonResp(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/ia/faltando", func(w http.ResponseWriter, r *http.Request) {
		muBase.RLock()
		defer muBase.RUnlock()
		out := map[string][]string{}
		pesq := map[string]any{}
		for _, c := range base.Concursos {
			out[c.ID] = camposFaltando(c)
			if r, ja := jaPesquisado(c); r != nil {
				pesq[c.ID] = map[string]any{"quando": r.Quando, "achou": len(r.Campos), "completo": ja}
			}
		}
		jsonResp(w, map[string]any{"faltando": out, "nomes": nomesCampos, "pesquisados": pesq})
	})
	// ----- atualização do próprio aplicativo -----
	mux.HandleFunc("/api/app/atualizacao", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("agora") == "1" {
			procurarAtualizacao()
		}
		muAtual.Lock()
		defer muAtual.Unlock()
		jsonResp(w, map[string]any{"versaoAtual": versao, "nova": atualizacao})
	})
	mux.HandleFunc("/api/app/instalar", func(w http.ResponseWriter, r *http.Request) {
		muAtual.Lock()
		a := atualizacao
		muAtual.Unlock()
		if a == nil {
			jsonResp(w, map[string]any{"erro": "nenhuma versão nova encontrada"})
			return
		}
		if err := instalarAtualizacao(a.Arquivo); err != nil {
			jsonResp(w, map[string]any{"erro": err.Error()})
			return
		}
		jsonResp(w, map[string]any{"ok": true, "versao": a.Versao})
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		muProg.Lock()
		ultimoPing = time.Now()
		jaConectou = true
		muProg.Unlock()
		jsonResp(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/abrir", func(w http.ResponseWriter, r *http.Request) {
		u := r.URL.Query().Get("url")
		if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
			abrirNoNavegador(u)
		}
		jsonResp(w, map[string]bool{"ok": true})
	})
	registrarExportar(mux)
	mux.HandleFunc("/api/fechar", func(w http.ResponseWriter, r *http.Request) {
		// a janela avisou que foi fechada; se não voltar em alguns segundos, o programa encerra
		muProg.Lock()
		fechandoEm = time.Now()
		muProg.Unlock()
		jsonResp(w, map[string]bool{"ok": true})
	})
	http.Serve(ln, mux)
}

// ---------- início ----------

func acharComplementos() string {
	exe, err := os.Executable()
	if err == nil {
		if real, e := filepath.EvalSymlinks(exe); e == nil {
			exe = real
		}
		p := filepath.Join(filepath.Dir(exe), "complementos")
		if st, e := os.Stat(p); e == nil && st.IsDir() {
			return p
		}
	}
	wd, _ := os.Getwd()
	// rodando pelo código-fonte (go run . dentro de complementos/codigo-fonte): usa a pasta de cima
	if pai := filepath.Dir(wd); filepath.Base(pai) == "complementos" {
		if _, e := os.Stat(filepath.Join(pai, "web")); e == nil {
			return pai
		}
	}
	return filepath.Join(wd, "complementos")
}

func carregarDados() {
	var bj struct {
		Bancas []Banca `json:"bancas"`
	}
	if b, err := os.ReadFile(filepath.Join(pastaApp, "dados", "bancas.json")); err == nil {
		json.Unmarshal(b, &bj)
	}
	diretorio = novoDiretorio(bj.Bancas)
	listaBancasSel = bancasSelecao(bj.Bancas)
	mun := map[string][]string{}
	if b, err := os.ReadFile(filepath.Join(pastaApp, "dados", "municipios.json")); err == nil {
		json.Unmarshal(b, &mun)
	}
	prepararMunicipios(mun)
	carregarBasesResumo()
	carregarConfigIA()
	carregarCacheIA()
	carregarEditais()
	if b, err := os.ReadFile(filepath.Join(pastaCache, "detalhes.json")); err == nil {
		json.Unmarshal(b, cacheDet)
		if cacheDet.Itens == nil {
			cacheDet.Itens = map[string]itemCache{}
		}
	}
	if b, err := os.ReadFile(filepath.Join(pastaCache, "concursos.json")); err == nil {
		var bs Base
		if json.Unmarshal(b, &bs) == nil {
			for _, c := range bs.Concursos {
				definirAbrangencia(c)
			}
			aplicarEditais(bs.Concursos)
			bs.Concursos = removerNaoConcursos(bs.Concursos)
			base = &bs
		}
	}
}

func main() {
	pastaApp = acharComplementos()
	if b, err := os.ReadFile(filepath.Join(pastaApp, "versao.txt")); err == nil {
		if v := strings.TrimSpace(string(b)); v != "" {
			versao = v
		}
	}
	pastaCache = filepath.Join(pastaApp, "cache")
	os.MkdirAll(pastaCache, 0755)
	arqLog := filepath.Join(pastaCache, "registro.log")
	if st, err := os.Stat(arqLog); err == nil && st.Size() > 2<<20 {
		os.Rename(arqLog, arqLog+".antigo")
	}
	if f, err := os.OpenFile(arqLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
		log.SetOutput(f)
	}

	if len(os.Args) > 1 && os.Args[1] == "--teste" {
		modoTeste()
		return
	}

	endereco := fmt.Sprintf("http://127.0.0.1:%d/", porta)
	reiniciando := len(os.Args) > 1 && os.Args[1] == "--reiniciar"
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	for i := 0; err != nil && reiniciando && i < 40; i++ {
		time.Sleep(250 * time.Millisecond) // espera a versão antiga liberar a porta
		ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	}
	if err != nil {
		// já existe um aberto: só abre outra janela
		abrirJanela(endereco)
		return
	}
	ouvinte = ln
	go limparAntigo()
	carregarDados()
	go servidor(ln)
	// abre com a lista salva; só busca de novo se ela tiver mais de 1 hora
	muBase.RLock()
	precisa := len(base.Concursos) == 0 || base.Parcial || time.Since(base.Quando) > time.Hour || base.Versao != versao
	muBase.RUnlock()
	if precisa {
		go atualizar()
	} else {
		go lerEditaisSegundoPlano()
	}
	go verificarAtualizacoesLoop()
	go func() { // atualização automática a cada 30 minutos
		for range time.Tick(30 * time.Minute) {
			atualizar()
		}
	}()
	if reiniciando {
		muProg.Lock()
		ultimoPing = time.Now()
		jaConectou = true
		muProg.Unlock()
	} else {
		abrirJanela(endereco)
	}
	// encerra quando a janela for fechada
	for {
		time.Sleep(2 * time.Second)
		muProg.Lock()
		parado := time.Since(ultimoPing)
		con := jaConectou
		fechou := !fechandoEm.IsZero() && ultimoPing.Before(fechandoEm) && time.Since(fechandoEm) > 6*time.Second
		muProg.Unlock()
		if fechou || (con && parado > 3*time.Minute) || (!con && parado > 4*time.Minute) {
			cacheDet.salvar()
			os.Exit(0)
		}
	}
}
