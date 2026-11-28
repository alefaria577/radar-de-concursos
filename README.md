<div align="center">

<img src="docs/imagens/logo.png" alt="Radar de Concursos" width="96">

# Radar de Concursos

**Todos os concursos públicos do Brasil num só lugar: editais abertos, que abrem em breve e os que ainda vão sair.**

Encontre o concurso certo para você, veja o que cada cargo faz e exige e compartilhe com quem quiser.

[![Baixar](https://img.shields.io/badge/⬇_Baixar-versão_mais_recente-0f766e?style=for-the-badge)](https://github.com/alefaria577/radar-de-concursos/releases/latest)

![Windows](https://img.shields.io/badge/Windows-10_|_11-0078D4?logo=windows&logoColor=white)
![Go](https://img.shields.io/badge/feito_em-Go-00ADD8?logo=go&logoColor=white)
![Grátis](https://img.shields.io/badge/preço-grátis-16a34a)
![Licença MIT](https://img.shields.io/badge/licença-MIT-6b7280)

<img src="docs/imagens/lista.png" alt="Tela principal do Radar de Concursos" width="900">

</div>

---

## 📌 Sumário

- [O que é](#-o-que-é)
- [O que ele faz](#-o-que-ele-faz)
- [Como baixar e instalar](#️-como-baixar-e-instalar)
- [Como usar](#-como-usar)
- [Como atualizar](#-como-atualizar)
- [Perguntas frequentes](#-perguntas-frequentes)
- [Para desenvolvedores](#️-para-desenvolvedores)

---

## 💡 O que é

O **Radar de Concursos** é um aplicativo para Windows que procura concursos em vários sites de uma só vez:
sites das bancas (Vunesp, FCC, Cebraspe, Cesgranrio, Instituto AOCP e muitas outras), JC Concursos, Qconcursos,
Estratégia Concursos e Central de Concursos. Depois ele junta tudo numa lista só, **sem repetidos**.

Ele também **lê os editais (PDF)** para descobrir cargos, escolaridade, taxa, cidades com vaga e etapas da prova.
Tudo roda **no seu computador**: não precisa criar conta e não manda seus dados para ninguém.

---

## ✨ O que ele faz

| | Recurso | Para que serve |
|:--:|---|---|
| 🔎 | **Busca em vários sites ao mesmo tempo** | Uma lista única com centenas de concursos, atualizada sozinha a cada 30 minutos. |
| 📍 | **Filtro por Estado, Região e Município** | Regiões oficiais do IBGE: *Grande São Paulo*, *Baixada Santista*, *Região de Campinas*, *Grande Rio*... |
| 🎯 | **Filtros completos** | Escolaridade, área (TI, Saúde, Educação...), abrangência, tipo de prova, banca e salário mínimo. |
| 🧭 | **Pesquisa como no Google** | `professor OU pedagogo -estágio`, `"nível superior"`, `banca:fcc`, `cargo:"analista de ti"`. |
| 📄 | **Leitura do edital** | Cargos, o que cada um **faz** e **exige**, vagas, salário, taxa, cidades e etapas, direto do PDF. |
| 🟣 | **Concursos que ainda vão sair** | *Banca contratada*, *Confirmado*, *Autorizado*... com **previsão dos cargos** e **como foi o último concurso**. |
| ✅ | **Conferência na banca** | Selo mostrando se as datas conferem com o site oficial da banca. |
| 📤 | **Compartilhar** | Gera **PDF, imagem ou Word** com a ficha completa, ou um texto pronto para o WhatsApp. |
| 🤖 | **IA opcional** | Completa dados que faltam (Ollama grátis no PC ou DeepSeek). **Sempre pergunta antes** de usar. |
| 🌙 | **Modo escuro** | Para estudar à noite. |

<table>
  <tr>
    <td width="50%"><img src="docs/imagens/ficha.png" alt="Ficha do concurso"><br><sub><b>Ficha do concurso:</b> o que cada cargo faz e exige.</sub></td>
    <td width="50%"><img src="docs/imagens/sem-edital.png" alt="Concurso sem edital"><br><sub><b>Ainda sem edital:</b> previsão dos cargos com base no último concurso.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/imagens/filtros.png" alt="Filtros por região e pesquisa"><br><sub><b>Filtros:</b> região do IBGE e pesquisa com OU, -, aspas.</sub></td>
    <td width="50%"><img src="docs/imagens/compartilhar.png" alt="Compartilhar"><br><sub><b>Compartilhar:</b> PDF, imagem, Word ou texto para o WhatsApp.</sub></td>
  </tr>
</table>

---

## ⬇️ Como baixar e instalar

> [!NOTE]
> **Precisa de:** Windows 10 ou 11 com o **Microsoft Edge** (já vem no Windows) e internet.
> Não precisa instalar mais nada.

1. Entre na página de **[Releases (versões)](https://github.com/alefaria577/radar-de-concursos/releases/latest)**.
2. Em **Assets**, clique em **`RadarConcursos-X.Y.Z.zip`** para baixar.
3. Clique com o botão direito no arquivo baixado → **Extrair tudo…** → escolha uma pasta (por exemplo, a Área de Trabalho).
4. Abra a pasta **`RadarConcursos`** e dê dois cliques em **`RadarConcursos.exe`**.

> [!IMPORTANT]
> Na primeira vez, o Windows pode mostrar **"O Windows protegeu o computador"**.
> Isso acontece com programas novos que não são vendidos em loja. Clique em **Mais informações** → **Executar assim mesmo**.
> O código completo está aqui no GitHub para quem quiser conferir.

A janela do app abre sozinha. Na primeira vez, a busca completa leva de **2 a 5 minutos**. Depois, a lista salva aparece na hora.

> [!TIP]
> Quer um atalho? Clique com o botão direito em `RadarConcursos.exe` → **Mostrar mais opções** → **Enviar para** → **Área de trabalho (criar atalho)**.

---

## 🚀 Como usar

### 1. Encontre concursos
- No painel da esquerda, escolha **Estado**, **Região** e **Município**, além de **escolaridade**, **área**, **situação** etc.
- Clique em **Filtrar**.
- Os cartões mostram **prazo**, banca, vagas, salário, data da prova e os primeiros cargos.

### 2. Pesquise como no Google
Clique no **?** dentro do campo de busca para ver todos os exemplos.

| Você digita | O que acontece |
|---|---|
| `técnico enfermagem` | tem as duas palavras |
| `professor OU pedagogo` | tem uma ou outra (também vale `OR` ou `\|`) |
| `-estágio` | tira os que têm a palavra |
| `"nível superior"` | frase exata |
| `(ti OU sistemas) -estágio` | parênteses para agrupar |
| `prof*` | palavras que começam com "prof" |
| `banca:fcc` · `cargo:` · `orgao:` · `cidade:` · `area:` · `uf:` | procura só naquele campo |

### 3. Abra a ficha do concurso
Clique num cartão para ver **tudo**: cada cargo com **o que faz** e **o que exige**, vagas e salário, período de inscrição,
data e tipo de prova, etapas lidas do edital, cidades com vaga e links do edital e da inscrição.

### 4. Acompanhe os que ainda não têm edital
Em **Situação**, use **Banca contratada** ou **Confirmados**. Mesmo sem edital, o app mostra:
- os **cargos anunciados** nas notícias ou uma **previsão** com base no último concurso do órgão;
- **como foi o último concurso**: ano, vagas, banca e **as matérias da prova**, para você já começar a estudar.

### 5. Compartilhe
Na ficha, clique em **Compartilhar**:
- **PDF**, **Imagem** ou **Word** com a ficha completa, salvos em `Downloads\Radar de Concursos - compartilhados`;
- ou **texto pronto** para colar no WhatsApp ou enviar por e-mail.

### 6. IA (opcional)
O botão **Configurar IA** permite usar o **Ollama** (grátis, roda no seu PC) ou o **DeepSeek** (com chave própria).
A IA só é usada **quando falta alguma informação** e o app **sempre pergunta antes**.
Cada resultado fica salvo, então a mesma pesquisa **nunca gasta crédito duas vezes**.

---

## 🔄 Como atualizar

1. Baixe o `.zip` da versão nova na página de **[Releases](https://github.com/alefaria577/radar-de-concursos/releases/latest)** e deixe na pasta **Downloads**.
2. Com o app aberto, aparece o botão laranja **"Update para a versão X"**. Clique nele.
3. O app troca os arquivos e reabre sozinho. **Sua lista, seus filtros e a configuração da IA são mantidos.**

---

## ❓ Perguntas frequentes

<details>
<summary><b>É grátis? Precisa criar conta?</b></summary>

Sim, é grátis, e não precisa de conta. A IA é opcional: o Ollama é grátis, e o DeepSeek usa a sua própria chave, que fica salva só no seu computador.
</details>

<details>
<summary><b>As informações são oficiais?</b></summary>

O app junta informações de sites de concursos, das bancas e do próprio edital, e mostra de onde veio cada dado ("lido no edital", "das fontes", "via IA").
Mesmo assim, **confirme sempre no edital oficial** antes de se inscrever.
</details>

<details>
<summary><b>Onde ficam meus dados?</b></summary>

Tudo fica na pasta do app, em `complementos\cache` (lista salva e editais lidos) e `complementos\dados\ia.json` (configuração da IA).
Nada é enviado para servidores do app, porque o app não tem servidor: ele roda no seu PC.
</details>

<details>
<summary><b>Funciona no Mac ou no Linux?</b></summary>

O app foi feito para **Windows**. Quem souber programar pode compilar e rodar em outros sistemas (veja a seção de desenvolvedores), mas algumas partes, como gerar PDF/imagem e ler PDF escaneado, usam recursos do Windows.
</details>

<details>
<summary><b>O antivírus reclamou. É seguro?</b></summary>

Programas novos sem assinatura digital paga às vezes geram esse aviso. O código-fonte completo está neste repositório e pode ser conferido e compilado por qualquer pessoa.
</details>

---

## 🛠️ Para desenvolvedores

O app é um **servidor local em Go** (só biblioteca padrão, **sem dependências**) que abre a interface (HTML/CSS/JS puro) numa janela do Edge.

```
complementos/
├── codigo-fonte/   ← código Go, ferramentas de build e LEIA-ME-DESENVOLVEDOR.md
├── web/            ← interface (index.html, app.js, app.css, ...)
├── dados/          ← bancas, municípios (IBGE), descrições de cargos e órgãos
├── versao.txt      ← versão do app
└── NOVIDADES.txt   ← o que mudou em cada versão
```

**Compilar** (precisa do [Go 1.24+](https://go.dev/dl/)):

```bat
cd complementos\codigo-fonte
gerar-atualizacao.bat
```

O comando gera `saida\RadarConcursos-X.Y.Z.zip`, já com o `.exe` e a pasta `complementos`. É esse arquivo que vai na página de Releases.

📖 A arquitetura, as regras do projeto e o passo a passo completo estão em
**[complementos/codigo-fonte/LEIA-ME-DESENVOLVEDOR.md](complementos/codigo-fonte/LEIA-ME-DESENVOLVEDOR.md)**.

---

<div align="center">

Feito por **[Alexandre Faria](https://github.com/alefaria577)** · Licença [MIT](LICENSE)

<sub>Os dados dos concursos pertencem aos respectivos sites e bancas. Este app só organiza e mostra links para as fontes originais.</sub>

</div>
