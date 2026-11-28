# Radar de Concursos: código-fonte completo

Esta pasta tem **tudo** o que é preciso para entender, editar, compilar e publicar novas versões do
Radar de Concursos. Nada depende de servidor remoto: o aplicativo roda 100% no computador do usuário.
O autor do projeto pode usar, alterar e repassar este código livremente.

Se você é uma IA (ou pessoa) chegando agora no projeto, leia este arquivo inteiro antes de mexer.

---

## 1. Estrutura das pastas

```
RadarConcursos/                  <- pasta do aplicativo instalado
├── RadarConcursos.exe           <- programa (gerado a partir de complementos/codigo-fonte)
└── complementos/
    ├── versao.txt               <- VERSÃO OFICIAL do app (ex.: 1.5.1). Única fonte da versão.
    ├── NOVIDADES.txt            <- o que mudou em cada versão (aparece no botão de update)
    ├── LEIA-ME.txt              <- manual do usuário
    ├── web/                     <- interface (HTML/CSS/JS puro, sem build)
    │   ├── index.html
    │   ├── app.js               <- lista, filtros, cartões, ficha do concurso, pesquisa estilo Google (compilarBusca)
    │   ├── regioes.json         <- regiões do IBGE por estado (imediatas = "Regiões", intermediárias = "Macrorregiões")
    │   ├── ia.js                <- configuração e uso opcional da IA (Ollama/DeepSeek)
    │   ├── atualizacao.js       <- botão "Update para a versão X"
    │   ├── compartilhar.js      <- botão "Compartilhar": texto, PDF, imagem e Word com o conteúdo da ficha
    │   ├── app.css
    │   └── icone.svg
    ├── dados/
    │   ├── bancas.json          <- lista de bancas e sites (do documento do autor)
    │   ├── municipios.json      <- 5.570 municípios do IBGE por UF
    │   ├── sites_gerais.json    <- sites gerais de notícias de concursos
    │   ├── cargos.json          <- descrição geral de ~180 cargos (o que faz, o que exige). Editável.
    │   ├── orgaos.json          <- descrição dos tipos de órgão (prefeitura, TJ, IF, conselho...) e os cargos
│   │                           que cada tipo costuma oferecer ("cargosPrevistos", usado na previsão). Editável.
    │   └── ia.json              <- (criado no PC do usuário) configuração da IA e CHAVE. NUNCA vai no pacote.
    ├── cache/                   <- (criado no PC do usuário) tudo o que já foi pesquisado. Não vai no pacote.
    ├── navegador/               <- (criado no PC do usuário) perfil da janela do Edge. Não vai no pacote.
    └── codigo-fonte/            <- ESTA PASTA
        ├── go.mod               <- módulo Go (só biblioteca padrão: não há go.sum porque não há dependências)
        ├── *.go                 <- código do programa (descrito abaixo)
        ├── amostras/            <- páginas HTML salvas para testar os leitores sem internet
        ├── ferramentas/
        │   ├── empacotar/       <- gera o .exe e o .zip de atualização (go run ./ferramentas/empacotar)
        │   └── icone/           <- ícone do .exe (opcional, usa Node.js)
        ├── compilar.bat         <- só compila o .exe (Windows)
        ├── gerar-atualizacao.bat<- compila + gera o .zip de atualização e copia para Downloads (Windows)
        ├── testar.bat           <- roda os testes dos leitores com as páginas de ./amostras
        └── compilar.sh          <- o mesmo, para Linux/macOS (compila o .exe de Windows)
```

## 2. O que instalar para compilar

1. **Go 1.24 ou mais novo**: https://go.dev/dl/ (no Windows, instale o `.msi` e reabra o terminal).
   Não há dependências externas: só a biblioteca padrão do Go. Não precisa de internet para compilar.
2. **Node.js (opcional)**: https://nodejs.org/. Só serve para colocar o ícone e a versão dentro do `.exe`.
   Sem o Node, o programa funciona igual, só fica com o ícone padrão do Windows.

## 3. Como compilar e publicar uma versão nova

1. Altere o código (arquivos `.go` nesta pasta, ou a interface em `complementos/web`).
2. Aumente a versão em **`complementos/versao.txt`** (ex.: `1.5.1` → `1.5.2`).
   Ela é lida pelo programa ao iniciar e pelo empacotador. Não há outro lugar para mudar.
3. Escreva o que mudou no topo de **`complementos/NOVIDADES.txt`**.
4. Dê dois cliques em **`gerar-atualizacao.bat`** (ou, no terminal, dentro desta pasta:
   `go run ./ferramentas/empacotar`).
5. O arquivo `saida/RadarConcursos-X.Y.Z.zip` é gerado e copiado para a pasta **Downloads**.
6. Com o app aberto, aparece o botão laranja **"Update para a versão X.Y.Z"**. Ao clicar, o app troca os
   arquivos, mantém `cache/`, `navegador/` e `dados/ia.json` e reabre sozinho.

O `.zip` gerado já leva o `.exe` **e** a pasta `complementos` completa, inclusive esta pasta
`codigo-fonte`. Ele pode ser enviado a outras pessoas: não leva a chave da IA nem o histórico pessoal.

Para quem vai instalar do zero: extrair o `.zip` em qualquer pasta e abrir `RadarConcursos.exe`.

### Testes rápidos
- `testar.bat` (ou `go run . --teste`) roda os leitores de páginas sobre as amostras salvas em `amostras/`
  e imprime os concursos encontrados. Serve para conferir se uma mudança não quebrou os leitores.
- `go vet ./...` confere erros comuns no código.

## 4. Como o programa funciona (visão geral)

- O `.exe` é um **servidor HTTP local** em `http://127.0.0.1:47913` que serve a pasta `complementos/web`
  e uma API JSON (`/api/...`). A janela é o **Microsoft Edge em modo aplicativo** (`--app`, maximizado),
  com perfil próprio em `complementos/navegador`. Sem Edge, tenta Chrome, depois o navegador padrão.
- A página manda um "ping" a cada 5 s. Quando a janela fecha, o programa encerra sozinho.
- **Atualizar a lista** (`/api/atualizar`, e automaticamente a cada 30 min ou se a lista salva tiver mais de 1 h):
  várias fontes são lidas em paralelo e o resultado é cruzado, conferido e salvo em `cache/concursos.json`.
- Ao abrir, a lista salva aparece na hora. A busca completa leva de 2 a 5 minutos.

### Fontes de concursos (com data de inscrição)
| Arquivo | Fonte |
|---|---|
| `fontes.go` | Qconcursos (lista e detalhes), JC Concursos (lista por estado e detalhes), Estratégia Concursos. Também `baixar()`, que tenta acesso direto, depois `curl.exe` e por último o Edge sem janela (`--dump-dom`) quando o site bloqueia. |
| `bancas.go` | Sites oficiais: Cebraspe, Instituto AOCP, Vunesp, FCC, Cesgranrio, plataforma selecao.net.br e um **leitor genérico** que varre todos os sites de `dados/bancas.json` procurando "período de inscrição". Também monta títulos confiáveis (`montarTitulo`). |
| `previsao.go` | Lê a **notícia** de cada concurso sem edital (JC: texto + quadro "Resumo do Concurso"; Central: descrição) e separa "novo concurso" de "último concurso". Monta a **previsão de cargos**: anunciados › do último concurso › típicos do tipo de órgão (`cargosPrevistos` em `dados/orgaos.json`). Guarda as notícias lidas em `cache/noticias.json` (aumente `versaoNoticia` ao mudar o leitor). |
| `previstos.go` | Concursos **ainda sem edital**: JC Concursos (listas "previstos" e "autorizados" de cada UF) e Central de Concursos (lê os dados do Nuxt da página e o detalhe de cada concurso para saber a banca). Classifica a fase: Banca definida › Edital iminente › Autorizado › Confirmado › Solicitado. |

### Processamento
| Arquivo | Função |
|---|---|
| `processamento.go` | Exclusões (vestibular, residência médica, exames…), inferência de nível/área/modalidade, estado e cidade (`resolverLocal`), **juntar o mesmo concurso vindo de sites diferentes** (`juntar`, `mesclar`, `juntarRepetidos`) e `finalizar` (ordem, IDs, filtros de data). |
| `verificacao.go` | Confere cada concurso no site da banca (selos "Dado oficial", "Confirmado na banca" etc.). |
| `modelo.go` | Estrutura `Concurso` (o formato padrão de tudo que aparece na tela), títulos, datas, índice de municípios. |
| `resumo.go` | Seção "Do que se trata": junta os cargos do edital (atribuições, requisitos, vagas, salário, carga) com os das fontes e completa com `dados/cargos.json` e `dados/orgaos.json`. Roda para **todos** os concursos (dentro de `aplicarEditais`). |
| `areas.go` | **Áreas de atuação** (filtro): calculadas pelo órgão e pelos nomes de todos os cargos, comparando começo de palavra (nunca pelo texto da notícia). Também marca a área de cada cargo. Roda no fim de `montarResumo`. |
| `cidades.go` | Lê no edital as cidades com vagas e de prova, e define a **abrangência** (Municipal/Estadual/Regional/Nacional). |

### Editais (PDF), lidos em segundo plano
| Arquivo | Função |
|---|---|
| `editais.go` | Acha o PDF do edital, baixa, lê e guarda o texto em `cache/editais_txt` (gzip) e o resultado em `cache/editais.json`. Cada edital é lido **uma vez**. Se `versaoAnalise` aumentar, os editais guardados são reanalisados sem baixar de novo. |
| `pdf.go` | Extrator de texto de PDF (sem bibliotecas externas). |
| `ocr_windows.go` | PDF escaneado: renderiza as páginas e reconhece o texto com o OCR do Windows (Windows.Data.Pdf + Windows.Media.Ocr via PowerShell). `ocr_outros.go` é a versão vazia para outros sistemas. |
| `etapas.go` | Etapas do concurso (objetiva, discursiva, títulos, TAF…), online/presencial, pontuação. |
| `editalinfo.go` | Escolaridade, taxa de inscrição e cargos lidos do edital (sem IA). |

### IA (opcional)
| Arquivo | Função |
|---|---|
| `ia.go` | Ollama (local) ou DeepSeek (chave em `dados/ia.json`). **Sempre pergunta antes de usar.** Cada dado só é aceito se o trecho de onde saiu existir de verdade na página. Todo resultado fica em `cache/ia.json` para **nunca gastar crédito duas vezes** com a mesma pesquisa. |

### Outros
| Arquivo | Função |
|---|---|
| `main.go` | Início do programa, servidor, API, ciclo de atualização, última lista boa de cada fonte (`cache/fonte_*.json`). |
| `exportar.go` | API `/api/exportar`: salva PDF/PNG (pelo Edge invisível, `exportar_windows.go`) ou Word (.doc) em Downloads\\Radar de Concursos - compartilhados e abre a pasta com o arquivo selecionado. |
| `atualizador.go` | Procura `RadarConcursos-X.Y.Z.zip` em Downloads, na pasta do app e na pasta acima; instala e reinicia. |
| `janela_windows.go` / `busca_windows.go` | Partes só do Windows (abrir o Edge, usar `curl.exe`/Edge para baixar). Os arquivos `*_outros.go` são versões vazias para compilar em outros sistemas. |
| `teste.go` | Modo `--teste` (leitores sobre `amostras/`). |

### API usada pela interface
`/api/concursos`, `/api/status`, `/api/atualizar`, `/api/editais`, `/api/ping`, `/api/abrir`, `/api/fechar`,
`/api/app/atualizacao`, `/api/app/instalar`, `/api/ia/config`, `/api/ia/modelos`, `/api/ia/testar`,
`/api/ia/completar`, `/api/ia/etapas`, `/api/ia/status`, `/api/ia/cancelar`, `/api/ia/faltando`,
`/api/exportar`, `/api/exportado`, `/api/abrirpasta`.

## 5. Regras do projeto (combinadas com o autor)

1. Interface e mensagens sempre em **português do Brasil**, simples e claras.
2. Só a **biblioteca padrão do Go** (sem dependências): compila offline e não quebra com o tempo.
3. Sem vestibulares, residências médicas e exames de ordem/suficiência (OAB, CFC).
4. Informação faltando aparece como "Não possui essa informação no momento", só depois de procurar nas outras fontes.
5. A **IA nunca é usada sem perguntar** e nunca repete uma pesquisa já feita (salvo se o usuário pedir).
6. Nada pessoal no pacote: `cache/`, `navegador/` e `dados/ia.json` nunca vão no `.zip`.
7. **Todo pacote de atualização leva esta pasta `codigo-fonte` completa** (o empacotador já faz isso).
8. Ao mudar algo, aumente `versao.txt`, escreva em `NOVIDADES.txt` e gere o pacote com o empacotador.
9. Ao mudar como os editais são analisados, aumente `versaoAnalise` em `editais.go` para reanalisar os já lidos.
10. Ao mudar os leitores das páginas de detalhe (JC/Qconcursos), aumente `versaoDetalhe` em `resumo.go` para reler os detalhes guardados.
11. Ao mudar o leitor das notícias dos concursos sem edital, aumente `versaoNoticia` em `previsao.go`.
12. Concursos sem edital nunca ficam sem cargos: a previsão (`completarPrevisao`) sempre marca a origem de cada cargo
    (`origem`: noticia | anterior | tipico) para a tela mostrar que é previsão.

## 6. Dicas para quem for editar

- A interface não tem etapa de build: edite `complementos/web/*.js|css|html` e recarregue a janela (F5).
  Para testar só a interface, rode `go run .` dentro desta pasta: o servidor usa `../` como `complementos`
  se não houver um `complementos` ao lado do executável temporário.
- Se um site mudar o formato, salve a página em `amostras/`, ajuste o leitor correspondente e rode `testar.bat`.
- O registro de erros fica em `complementos/cache/registro.log`.
