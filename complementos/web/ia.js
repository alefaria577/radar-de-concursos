"use strict";
// Recursos de IA: só são usados quando falta informação e sempre com a confirmação do usuário.
(function () {
  const { el, svg, $ } = window.RC;
  const ICONE_IA = '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M12 3l1.8 4.7L18.5 9.5l-4.7 1.8L12 16l-1.8-4.7L5.5 9.5l4.7-1.8z"/>';
  const CAMPOS_IMPORTANTES = ["banca", "prova", "linkInscricao", "inscInicio", "inscFim", "niveis"];
  let cfg = { provedor: "" }, nome = "", nomes = {}, faltando = {}, pesquisados = {};

  async function lerConfig() {
    try {
      const r = await (await fetch("/api/ia/config")).json();
      cfg = r.config || {}; nome = r.nome || "";
    } catch {}
    const b = $("#btnIA");
    b.classList.toggle("ligada", !!cfg.provedor);
    $("#txtIA").textContent = cfg.provedor ? (cfg.provedor === "ollama" ? "IA: Ollama" : "IA: DeepSeek") : "Configurar IA";
  }
  async function lerFaltando() {
    try {
      const r = await (await fetch("/api/ia/faltando")).json();
      faltando = r.faltando || {}; nomes = r.nomes || {}; pesquisados = r.pesquisados || {};
    } catch {}
  }

  // ---------- modal genérico ----------
  function abrirModal(...filhos) {
    $("#modal").replaceChildren(...filhos);
    $("#modalFundo").hidden = false;
  }
  function fecharModal() { $("#modalFundo").hidden = true; }
  $("#modalFundo").addEventListener("click", (e) => { if (e.target.id === "modalFundo") fecharModal(); });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") fecharModal(); });

  // ---------- configuração ----------
  async function abrirConfig() {
    await lerConfig();
    let prov = cfg.provedor || "";
    const opcoes = el("div", { class: "opcoes-ia" });
    const corpo = el("div");
    const msg = el("div", { class: "msg" });
    const desenharOpcoes = () => {
      opcoes.replaceChildren(
        ...[["", "Nenhuma", "Não usar IA"], ["ollama", "Ollama", "Grátis, no seu PC"], ["deepseek", "DeepSeek", "Pela internet, com chave"]].map(([v, t, d]) => {
          const b = el("button", { type: "button", class: prov === v ? "ativo" : "" }, el("b", {}, t), el("small", {}, d));
          b.addEventListener("click", () => { prov = v; desenharOpcoes(); desenharCorpo(); });
          return b;
        }));
    };
    const urlOllama = el("input", { type: "text", value: cfg.ollamaURL || "http://127.0.0.1:11434" });
    const selModelo = el("select");
    const chave = el("input", { type: "password", placeholder: "sk-...", value: cfg.deepseekKey || "" });
    const modeloDS = el("select");
    const modeloDSOutro = el("input", { type: "text", placeholder: "ou digite o nome do modelo", style: "margin-top:8px" });
    const bCarregarDS = el("button", { class: "secundario", type: "button", style: "padding:0 12px;height:38px;white-space:nowrap" }, "Carregar modelos");
    async function carregarModelosDS() {
      modeloDS.replaceChildren(el("option", { value: "" }, "Carregando modelos da sua conta…"));
      msg.className = "msg"; msg.textContent = "";
      try {
        const r = await (await fetch("/api/ia/modelos?prov=deepseek&chave=" + encodeURIComponent(chave.value.trim()))).json();
        if (r.erro) { modeloDS.replaceChildren(el("option", { value: "" }, "—")); msg.className = "msg erro"; msg.textContent = r.erro; return; }
        const ms = r.modelos || [];
        modeloDS.replaceChildren(...ms.map((m) => el("option", { value: m }, m)));
        const atual = cfg.provedor === "deepseek" ? cfg.modelo : "";
        if (atual && ms.includes(atual)) modeloDS.value = atual;
        else if (atual) modeloDSOutro.value = atual;
        msg.className = "msg ok"; msg.textContent = `${ms.length} modelo(s) disponível(is) na sua conta.`;
      } catch { modeloDS.replaceChildren(el("option", { value: "" }, "—")); }
    }
    bCarregarDS.addEventListener("click", carregarModelosDS);
    chave.addEventListener("change", carregarModelosDS);
    async function carregarModelos() {
      selModelo.replaceChildren(el("option", { value: "" }, "Carregando modelos…"));
      try {
        const r = await (await fetch("/api/ia/modelos?url=" + encodeURIComponent(urlOllama.value))).json();
        if (r.erro) { selModelo.replaceChildren(el("option", { value: "" }, "Ollama não encontrado")); msg.className = "msg erro"; msg.textContent = r.erro; return; }
        selModelo.replaceChildren(...(r.modelos || []).map((m) => el("option", { value: m }, m)));
        if (!r.modelos || !r.modelos.length) { msg.className = "msg erro"; msg.textContent = "Nenhum modelo instalado no Ollama. Instale um, por exemplo: ollama pull llama3.1"; }
        if (cfg.modelo && r.modelos.includes(cfg.modelo)) selModelo.value = cfg.modelo;
      } catch { selModelo.replaceChildren(el("option", { value: "" }, "Ollama não encontrado")); }
    }
    const desenharCorpo = () => {
      msg.textContent = "";
      if (prov === "ollama") {
        corpo.replaceChildren(
          el("div", { class: "linha-form" }, el("label", {}, "Endereço do Ollama"), urlOllama),
          el("div", { class: "linha-form" }, el("label", {}, "Modelo"), selModelo),
          el("p", { style: "font-size:12.5px" }, "Modelos maiores (ex.: llama3.1:8b, qwen2.5:7b) leem melhor as páginas. O Ollama precisa estar aberto."));
        carregarModelos();
      } else if (prov === "deepseek") {
        corpo.replaceChildren(
          el("div", { class: "linha-form" }, el("label", {}, "Chave da API DeepSeek"), chave),
          el("div", { class: "linha-form" }, el("label", {}, "Modelo (versões disponíveis na sua conta)"),
            el("div", { style: "display:flex;gap:8px" }, modeloDS, bCarregarDS), modeloDSOutro),
          el("p", { style: "font-size:12.5px" }, "A chave fica salva só no seu computador, na pasta complementos\\dados."));
        if (chave.value) carregarModelosDS(); else modeloDS.replaceChildren(el("option", { value: "" }, "Coloque a chave e clique em Carregar modelos"));
      } else {
        corpo.replaceChildren(el("p", {}, "Sem IA, o app continua funcionando normalmente: só não completa sozinho as informações que faltarem."));
      }
    };
    const montarCfg = () => ({
      provedor: prov,
      ollamaURL: urlOllama.value.trim(),
      modelo: prov === "ollama" ? selModelo.value : prov === "deepseek" ? (modeloDSOutro.value.trim() || modeloDS.value) : "",
      deepseekKey: chave.value.trim(),
    });
    const bTestar = el("button", { class: "secundario", style: "padding:0 14px" }, "Salvar e testar");
    bTestar.addEventListener("click", async () => {
      await fetch("/api/ia/config", { method: "POST", body: JSON.stringify(montarCfg()) });
      msg.className = "msg"; msg.textContent = "Testando…";
      const r = await (await fetch("/api/ia/testar")).json();
      if (r.ok) { msg.className = "msg ok"; msg.textContent = "Funcionou! A IA respondeu."; } else { msg.className = "msg erro"; msg.textContent = r.erro; }
      lerConfig();
    });
    const bSalvar = el("button", { class: "botao-roxo" }, "Salvar");
    bSalvar.addEventListener("click", async () => {
      await fetch("/api/ia/config", { method: "POST", body: JSON.stringify(montarCfg()) });
      await lerConfig(); fecharModal();
    });
    const bCancelar = el("button", { class: "secundario", style: "padding:0 14px" }, "Cancelar");
    bCancelar.addEventListener("click", fecharModal);
    desenharOpcoes(); desenharCorpo();
    abrirModal(
      el("h2", {}, svg(ICONE_IA, 20), "Configurar IA"),
      el("p", {}, "A IA só é usada quando faltar alguma informação de um concurso, e o app sempre pergunta antes. Ela lê páginas encontradas na internet, e o app só aceita um dado se o trecho de onde ele saiu existir de verdade na página."),
      opcoes, corpo, msg,
      el("div", { class: "rodape-modal" }, bCancelar, prov ? bTestar : null, bSalvar));
  }
  $("#btnIA").addEventListener("click", abrirConfig);

  // ---------- caixa "o que falta" no detalhe ----------
  window.montarFalta = async function (c) {
    const box = $("#pFalta");
    if (!Object.keys(faltando).length) await lerFaltando();
    const f = (faltando[c.id] || []).filter((x) => !(c.ia && c.ia[x]));
    if (!f.length) { box.hidden = true; return; }
    box.hidden = false;
    const lista = f.map((x) => nomes[x] || x).join(", ");
    const res = el("div", { class: "resultado" });
    const ja = pesquisados[c.id];
    const jaCompleto = ja && ja.completo;
    const bPesq = el("button", { class: jaCompleto ? "secundario" : "botao-roxo", style: jaCompleto ? "padding:0 14px" : "" }, svg(ICONE_IA, 15),
      !cfg.provedor ? "Configurar IA para pesquisar" : jaCompleto ? "Pesquisar de novo (gasta créditos)" : "Pesquisar com IA");
    bPesq.addEventListener("click", () => {
      if (!cfg.provedor) { abrirConfig(); return; }
      confirmar([c], f, !!jaCompleto);
    });
    if (jaCompleto) {
      res.append(el("div", {}, `A IA já pesquisou este concurso em ${ja.quando}` + (ja.achou ? ` e encontrou ${ja.achou} informação(ões) (marcadas com “via IA”).` : ".") +
        " O que continua faltando não estava escrito nas páginas encontradas. Para não gastar créditos à toa, ela não pesquisa de novo sozinha."));
    }
    box.replaceChildren(
      el("h4", {}, svg(ICONE_IA, 15), `Faltam ${f.length} informação(ões) nas fontes`),
      el("div", {}, lista + "."),
      el("div", { style: "margin-top:6px;font-size:12.5px" }, "Antes de mostrar “não possui essa informação”, o app já procurou nos sites de concursos e no site da banca. Se quiser, a IA pode pesquisar na internet."),
      el("div", { class: "acoes-falta" }, bPesq), res);
  };

  // ---------- confirmação antes de usar ----------
  function confirmar(lista, camposUm, forcar) {
    const n = lista.length;
    const tempo = cfg.provedor === "ollama" ? Math.ceil(n * 40 / 60) : Math.ceil(n * 15 / 60);
    const bSim = el("button", { class: "botao-roxo" }, svg(ICONE_IA, 15), "Sim, pesquisar");
    const bNao = el("button", { class: "secundario", style: "padding:0 14px" }, "Agora não");
    bNao.addEventListener("click", fecharModal);
    bSim.addEventListener("click", async () => {
      fecharModal();
      const r = await (await fetch("/api/ia/completar", { method: "POST", body: JSON.stringify({ ids: lista.map((c) => c.id), forcar: !!forcar }) })).json();
      if (r.erro) { alertaIA(r.erro); return; }
      acompanhar();
    });
    abrirModal(
      el("h2", {}, svg(ICONE_IA, 20), "Usar IA para completar?"),
      el("p", {}, n === 1
        ? `Vou pesquisar na internet sobre “${lista[0].titulo}” e usar ${nome} para tentar encontrar: ${camposUm.map((x) => nomes[x] || x).join(", ")}.`
        : `Vou pesquisar na internet sobre ${n} concursos e usar ${nome} para tentar completar as informações que faltam.`),
      el("ul", {},
        el("li", {}, "Só preenche o que está faltando; nada que veio dos sites oficiais é trocado."),
        el("li", {}, "Cada dado só é aceito se o trecho de onde saiu existir na página encontrada."),
        el("li", {}, "Os dados aparecem marcados com “via IA” e o link da página usada."),
        el("li", {}, forcar ? "Este concurso já foi pesquisado antes; esta nova pesquisa vai gastar créditos de novo." : "Concursos que a IA já pesquisou antes são pulados (sem gastar créditos). O resultado fica salvo."),
        el("li", {}, `Tempo estimado: cerca de ${tempo} minuto(s). Dá para cancelar a qualquer momento.`)),
      el("div", { class: "rodape-modal" }, bNao, bSim));
  }

  // ---------- depois de atualizar: oferecer completar ----------
  window.iaAposAtualizar = async function () {
    // enquanto os editais estão sendo lidos, muita coisa que falta ainda vai ser preenchida de graça pelo edital:
    // espera terminar antes de sugerir a IA
    try {
      const st = await (await fetch("/api/status")).json();
      if (st.atualizando || (st.editais && st.editais.rodando)) {
        $("#avisoIA").hidden = true;
        clearTimeout(window._esperaIA);
        window._esperaIA = setTimeout(window.iaAposAtualizar, 30000);
        return;
      }
    } catch {}
    await lerFaltando();
    const cs = window.RC.dados.concursos || [];
    const pend = cs.filter((c) => (faltando[c.id] || []).some((x) => CAMPOS_IMPORTANTES.includes(x)) && !(pesquisados[c.id] && pesquisados[c.id].completo));
    const aviso = $("#avisoIA");
    if (!pend.length) { aviso.hidden = true; return; }
    const abertos = pend.filter((c) => window.RC.situacao(c) === "aberto");
    const b = el("button", { class: "botao-roxo" }, svg(ICONE_IA, 14), cfg.provedor ? "Completar com IA…" : "Configurar IA…");
    b.addEventListener("click", () => cfg.provedor ? escolherLote(pend, abertos) : abrirConfig());
    const fechar = el("button", { class: "secundario", style: "padding:0 12px;height:32px;margin-left:0" }, "Agora não");
    fechar.addEventListener("click", () => { aviso.hidden = true; });
    aviso.replaceChildren(svg(ICONE_IA, 16), el("span", { class: "txt" }, `${pend.length} concursos ainda estão sem alguma informação importante (banca, datas, prova, escolaridade ou link), mesmo depois de ler os editais, e nunca foram pesquisados pela IA. ${Object.values(pesquisados).filter((x) => x.completo).length} já pesquisados continuam salvos e não serão pesquisados de novo.`), b, fechar);
    aviso.hidden = false;
  };

  function escolherLote(pend, abertos) {
    const filtradosIds = new Set((window.RC.filtrados || []).map((c) => c.id));
    const naTela = pend.filter((c) => filtradosIds.has(c.id));
    const ops = [
      ["abertos", `Só os que estão com inscrições abertas (${abertos.length})`, abertos],
      ["tela", `Só os que aparecem com os filtros atuais (${naTela.length})`, naTela],
      ["todos", `Todos os que têm informação faltando (${pend.length})`, pend],
    ];
    let escolha = "abertos";
    const box = el("div", { class: "escolhas" }, ops.map(([v, t]) => {
      const r = el("input", { type: "radio", name: "lote", value: v });
      if (v === escolha) r.checked = true;
      r.addEventListener("change", () => { escolha = v; });
      return el("label", {}, r, el("span", {}, t));
    }));
    const bOk = el("button", { class: "botao-roxo" }, "Continuar");
    bOk.addEventListener("click", () => {
      const lista = ops.find((o) => o[0] === escolha)[2].slice(0, 60);
      if (!lista.length) { fecharModal(); return; }
      confirmar(lista, []);
    });
    const bNao = el("button", { class: "secundario", style: "padding:0 14px" }, "Cancelar");
    bNao.addEventListener("click", fecharModal);
    abrirModal(el("h2", {}, svg(ICONE_IA, 20), "Completar com IA"), el("p", {}, "Quais concursos a IA deve pesquisar? (no máximo 60 por vez)"), box, el("div", { class: "rodape-modal" }, bNao, bOk));
  }

  // ---------- progresso ----------
  let acompanhando = false;
  async function acompanhar() {
    if (acompanhando) return;
    acompanhando = true;
    const aviso = $("#avisoIA");
    const barra = el("i", { style: "width:0%" });
    const txt = el("span", { class: "txt" }, "Preparando pesquisa…");
    const bCanc = el("button", { class: "secundario", style: "padding:0 12px;height:32px" }, "Cancelar");
    bCanc.addEventListener("click", () => fetch("/api/ia/cancelar"));
    aviso.replaceChildren(svg(ICONE_IA, 16), el("span", { class: "barrinha" }, barra), txt, bCanc);
    aviso.hidden = false;
    let st;
    while (true) {
      try { st = await (await fetch("/api/ia/status")).json(); } catch { break; }
      const pct = st.total ? Math.round(100 * st.feitos / st.total) : 0;
      barra.style.width = pct + "%";
      txt.textContent = `IA: ${st.feitos} de ${st.total}${st.progresso ? " · " + st.progresso : ""}`;
      if (!st.rodando) break;
      await new Promise((r) => setTimeout(r, 1200));
    }
    acompanhando = false;
    // resumo
    const res = Object.values(st.resultados || {});
    const preenchidos = res.reduce((s, r) => s + Object.keys(r.campos || {}).filter((k) => k !== "naoConcurso").length, 0);
    const naoConc = res.filter((r) => r.campos && r.campos.naoConcurso).length;
    const rejeitados = res.reduce((s, r) => s + (r.rejeitados || []).length, 0);
    const erros = res.filter((r) => r.erro).map((r) => r.erro);
    const fechar = el("button", { class: "secundario", style: "padding:0 12px;height:32px" }, "Fechar");
    fechar.addEventListener("click", () => { aviso.hidden = true; });
    aviso.replaceChildren(svg(ICONE_IA, 16), el("span", { class: "txt" },
      `Pesquisa concluída: ${preenchidos} informação(ões) preenchida(s)` +
      (st.pulados ? `, ${st.pulados} concurso(s) pulado(s) por já terem sido pesquisados (sem gastar créditos)` : "") +
      (rejeitados ? `, ${rejeitados} descartada(s) por não estarem escritas na página` : "") +
      (naoConc ? `. ${naoConc} item(ns) saiu(saíram) da lista porque o edital é de seleção de ALUNOS (não é concurso para trabalhar)` : "") +
      (erros.length ? `. Aviso: ${erros[erros.length - 1]}` : ".")), fechar);
    faltando = {};
    await window.RC.carregar();
    await lerFaltando();
    // reabre o detalhe se estava aberto
    const aberto = document.querySelector("#painel.ativo");
    if (aberto && res.length === 1) {
      const id = Object.keys(st.resultados)[0];
      const c = (window.RC.dados.concursos || []).find((x) => x.id === id);
      if (c) window.RC.abrirPainel(c);
      else { document.querySelector("#btnFechar").click(); alertaIA("Este item saiu da lista: a pesquisa mostrou que ele é uma seleção de ALUNOS (ingresso em curso), e não um concurso para trabalhar."); }
    }
  }

  function alertaIA(t) {
    const ok = el("button", { class: "botao-roxo" }, "Entendi");
    ok.addEventListener("click", fecharModal);
    abrirModal(el("h2", {}, svg(ICONE_IA, 20), "IA"), el("p", {}, t), el("div", { class: "rodape-modal" }, ok));
  }

  // ---------- etapas com IA ----------
  window.botaoEtapasIA = function (c, box) {
    const poucas = !(c.etapas && c.etapas.length >= 2) || !c.modalidadeFonte;
    if (!poucas || c.modalidadeFonte === "edital-ia") return;
    const b = el("button", { class: "botao-roxo", style: "margin-top:10px" }, svg(ICONE_IA, 14), cfg.provedor ? "Ler as etapas do edital com IA" : "Configurar IA para ler o edital");
    b.addEventListener("click", () => {
      if (!cfg.provedor) { abrirConfig(); return; }
      const bSim = el("button", { class: "botao-roxo" }, "Sim, ler o edital");
      const bNao = el("button", { class: "secundario", style: "padding:0 14px" }, "Agora não");
      bNao.addEventListener("click", fecharModal);
      bSim.addEventListener("click", async () => {
        fecharModal();
        b.disabled = true; b.textContent = "Lendo o edital com IA…";
        const r = await (await fetch("/api/ia/etapas?id=" + encodeURIComponent(c.id))).json();
        if (r.erro) { b.disabled = false; b.textContent = "Tentar de novo"; alertaIA(r.erro); return; }
        await window.RC.carregar();
        const novo = (window.RC.dados.concursos || []).find((x) => x.id === c.id);
        if (novo) window.RC.abrirPainel(novo);
      });
      abrirModal(el("h2", {}, svg(ICONE_IA, 20), "Ler o edital com IA?"),
        el("p", {}, `Vou baixar o edital de “${c.titulo}” e pedir para ${nome} montar a tabela de etapas (tipo de prova, caráter e pontuação).`),
        el("ul", {}, el("li", {}, "Cada etapa só é aceita se a IA copiar o trecho exato do edital que a comprova."), el("li", {}, "O resultado fica salvo: este edital não será lido de novo (não gasta créditos outra vez).")),
        el("div", { class: "rodape-modal" }, bNao, bSim));
    });
    box.append(b);
  };

  lerConfig();
  lerFaltando();
  fetch("/api/ia/status").then((r) => r.json()).then((s) => { if (s.rodando) acompanhar(); }).catch(() => {});
})();
