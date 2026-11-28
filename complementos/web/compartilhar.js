// ---------- compartilhar um concurso ----------
// Botão "Compartilhar" na ficha do concurso. Gera, com o MESMO conteúdo da ficha (cargos com o que faz e o que
// exige, datas, etapas, último concurso, fontes...):
//   • texto pronto para WhatsApp/e-mail (copiar ou abrir no WhatsApp);
//   • PDF, imagem (PNG) ou Word (.doc), salvos em Downloads\Radar de Concursos - compartilhados.
(function () {
  let atual = null; // concurso aberto na ficha
  const original = window.abrirPainel;
  window.abrirPainel = function (c) { atual = c; return original.apply(this, arguments); };

  const ICONE = '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" d="M4 12v7a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-7M16 6l-4-4-4 4M12 2v13"/>';
  const btn = el("button", { class: "compartilhar", id: "btnCompartilhar", title: "Compartilhar este concurso (texto, PDF, imagem ou Word)" }, svg(ICONE, 16), "Compartilhar");
  $("#painelTopo").append(btn);
  btn.addEventListener("click", () => atual && abrirCompartilhar(atual));

  const modal = (...filhos) => { $("#modal").replaceChildren(...filhos); $("#modalFundo").hidden = false; };
  const fecharModal = () => { $("#modalFundo").hidden = true; };

  // ---------- texto (WhatsApp / e-mail) ----------
  const dataBR = (s) => { const d = paraData(s); return d ? d.toLocaleDateString("pt-BR") : ""; };
  const corta = (s, n) => (s && s.length > n ? s.slice(0, n).replace(/\s+\S*$/, "") + "…" : s || "");
  const SIT = {
    aberto: "✅ Inscrições abertas",
    breve: "🟡 Edital publicado – inscrições ainda vão abrir",
    banca: "🟣 Banca contratada – edital deve sair em breve (ainda sem datas)",
    confirmado: "🟣 Concurso confirmado – ainda sem edital e sem datas",
    encerrado: "⚪ Inscrições encerradas",
  };
  function locais(c) {
    const l = [];
    if (c.abrangencia) l.push(c.abrangencia);
    const ufs = (c.estados && c.estados.length ? c.estados : [c.uf]).filter((u) => u && u !== "BR");
    if (ufs.length) l.push(ufs.map((u) => NOMES_UF[u] || u).join(", "));
    const cid = [...new Set([...(c.cidades || []), ...(c.cidadesVaga || []).map((x) => x.nome)])];
    if (cid.length) l.push(cid.length > 10 ? cid.slice(0, 10).join(", ") + ` e mais ${cid.length - 10} cidades` : cid.join(", "));
    return l.join(" · ");
  }
  function textoResumo(c) {
    const L = [];
    const linha = (rot, v) => { if (v) L.push(`${rot} ${v}`); };
    L.push(`*${c.titulo}*`);
    const sit = situacao(c);
    let s = SIT[sit] || "";
    if (sit === "aberto" && c.inscFim) s += ` até ${dataBR(c.inscFim)}`;
    if (c.fase && sit !== "banca") s += ` – fase: ${NOME_FASE[c.fase] || c.fase}`;
    if (s) L.push(s);
    L.push("");
    if (c.orgao && semAcento(c.orgao) !== semAcento(c.titulo)) linha("🏛️ *Órgão:*", c.orgao);
    linha("📍 *Local:*", locais(c));
    linha("🏢 *Banca:*", c.banca || (c.fase ? "a definir" : ""));
    linha("👥 *Vagas:*", c.vagas);
    linha("💰 *Salário:*", c.salario ? (/^(até|de|r\$\s*[\d.,]+\s*(a|até))/i.test(c.salario.trim()) || /até/i.test(c.salario) ? c.salario : "até " + c.salario) : "");
    linha("🎓 *Escolaridade:*", (c.niveis || []).join(", "));
    linha("💳 *Taxa de inscrição:*", c.taxa);
    if (c.inscInicio || c.inscFim) linha("📝 *Inscrições:*", [c.inscInicio ? "de " + dataBR(c.inscInicio) : "", c.inscFim ? "até " + dataBR(c.inscFim) : ""].filter(Boolean).join(" "));
    linha("📅 *Prova:*", c.prova ? dataBR(c.prova) + (c.modalidade ? ` (${c.modalidade.toLowerCase()})` : "") : c.fase ? "a definir" : "");
    if (c.etapas && c.etapas.length) linha("🧩 *Etapas:*", c.etapas.map((e) => e.nome || e.tipo || "").filter(Boolean).join(" → "));
    if (c.sobreOrgao) { L.push(""); L.push("*Do que se trata*"); L.push(c.sobreOrgao); }
    const cargos = c.cargosInfo || [];
    if (cargos.length) {
      L.push("");
      const prev = c.fase && c.previsaoBase && c.previsaoBase !== "noticia";
      L.push(prev ? `*Cargos – previsão (${c.previsaoBase === "anterior" ? "com base no último concurso" : "cargos típicos do órgão"})*` : c.fase ? `*Cargos anunciados (${cargos.length})*` : `*Cargos (${cargos.length})*`);
      const MAX = 15;
      cargos.slice(0, MAX).forEach((ci) => {
        const meta = [ci.vagas ? `${ci.vagas} vaga${ci.vagas === "1" ? "" : "s"}` : "", ci.salario, ci.carga].filter(Boolean).join(" · ");
        L.push(`• *${ci.nome}*${meta ? " – " + meta : ""}`);
        if (ci.requisito) L.push(`   Exige: ${corta(ci.requisito, 180)}`);
        if (ci.atribuicoes) L.push(`   Faz: ${corta(ci.atribuicoes, 220)}`);
      });
      if (cargos.length > MAX) L.push(`… e mais ${cargos.length - MAX} cargos (veja o PDF/imagem completo).`);
    }
    if (c.fase && (c.ultimoConcurso || (c.provaAnterior || []).length)) {
      L.push(""); L.push("*Como foi o último concurso*");
      if (c.ultimoConcurso) L.push(c.ultimoConcurso);
      if ((c.provaAnterior || []).length) L.push("Matérias: " + c.provaAnterior.join("; "));
    }
    const links = [];
    if (c.linkEdital) links.push(["📄 Edital", c.linkEdital]);
    if (c.linkInscricao && c.linkInscricao !== c.linkEdital) links.push(["✍️ Inscrição", c.linkInscricao]);
    if (c.faseLink) links.push(["📰 Notícia", c.faseLink]);
    if (!links.length && c.fontes && c.fontes[0]) links.push(["🔗 Mais informações", c.fontes[0].url]);
    if (links.length) { L.push(""); links.forEach(([r, u]) => L.push(`${r}: ${u}`)); }
    L.push("");
    L.push(`_Resumo do Radar de Concursos em ${new Date().toLocaleDateString("pt-BR")}. Confirme sempre no edital oficial._`);
    return L.join("\n");
  }

  // ---------- página completa (mesmo conteúdo da ficha) ----------
  let cssApp = null;
  async function lerCSS() {
    if (cssApp === null) { try { cssApp = await (await fetch("app.css")).text(); } catch { cssApp = ""; } }
    return cssApp;
  }
  const CSS_EXPORTAR = `
html, body { height: auto !important; overflow: visible !important; background: #fff !important; }
body.exportar { display: block !important; margin: 0; padding: 22px; }
.exp-cab { display: flex; justify-content: space-between; align-items: center; font-size: 12px; color: #667085; margin: 0 2px 10px; }
.exp-cab b { color: #0f766e; font-size: 13.5px; }
.exp-painel { position: static !important; transform: none !important; width: auto !important; height: auto !important; box-shadow: none !important;
  border: 1px solid var(--borda); border-radius: 14px; overflow: hidden; display: block !important; background: var(--superficie); }
.exp-painel .painel-corpo { overflow: visible !important; }
.exp-painel details > summary { list-style: none; cursor: default; }
.exp-painel details > summary::-webkit-details-marker { display: none; }
.exp-painel .rc-cargo summary::after { display: none !important; }
.exp-links { margin-top: 18px; }
.exp-links ul { margin: 6px 0 0; padding-left: 18px; font-size: 12.5px; line-height: 1.6; word-break: break-all; }
.exp-links li b { word-break: normal; }
.exp-rodape { margin: 12px 2px 0; font-size: 11.5px; color: #667085; }
a { color: var(--marca-forte, #0f766e); }
@page { size: A4; margin: 11mm; }
@media print {
  body.exportar { padding: 0; }
  .exp-painel { border: 0; border-radius: 0; }
  .rc-cargo, .ficha .linha, .rc-prev, .rc-ultimo, .caixa-verif, .etapa { break-inside: avoid; }
  h3.sec, .rc-sub { break-after: avoid; }
}`;

  function linksDe(c) {
    const l = [];
    const add = (r, u) => { if (u && /^https?:/i.test(u) && !l.some((x) => x[1] === u)) l.push([r, u]); };
    add("Edital", c.linkEdital); add("Inscrição", c.linkInscricao); add("Site da banca", c.siteBanca); add("Notícia", c.faseLink);
    (c.fontes || []).forEach((f) => add("Fonte: " + f.nome, f.url));
    return l;
  }

  async function paginaCompleta(c) {
    // mostra todos os cargos na ficha antes de copiar
    document.querySelectorAll("#painel .rc-mais").forEach((b) => b.click());
    const topo = $("#painelTopo").cloneNode(true);
    topo.removeAttribute("id");
    topo.querySelectorAll("button").forEach((b) => b.remove());
    const corpo = document.querySelector("#painel .painel-corpo").cloneNode(true);
    ["#pBotoes", "#pFalta"].forEach((s) => corpo.querySelector(s)?.remove());
    corpo.querySelectorAll("details").forEach((d) => d.setAttribute("open", ""));
    corpo.querySelectorAll("button, [hidden], script, .nao-exportar").forEach((e) => e.remove());
    corpo.querySelectorAll("a").forEach((a) => { const u = a.getAttribute("title") || a.getAttribute("href"); if (u && /^https?:/i.test(u)) a.setAttribute("href", u); });
    corpo.querySelectorAll("[id]").forEach((e) => e.removeAttribute("id"));
    const links = linksDe(c);
    const secLinks = links.length ? `<section class="exp-links"><h3 class="sec">Links</h3><ul>${links.map(([r, u]) => `<li><b>${esc(r)}:</b> <a href="${esc(u)}">${esc(u)}</a></li>`).join("")}</ul></section>` : "";
    const cor = getComputedStyle($("#painel")).getPropertyValue("--cor") || "";
    const css = await lerCSS();
    const hoje = new Date().toLocaleDateString("pt-BR");
    return `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>${esc(c.titulo)}</title><style>${css}${CSS_EXPORTAR}</style></head>
<body class="exportar"><div class="exp-cab"><b>Radar de Concursos</b><span>Resumo do concurso · gerado em ${hoje}</span></div>
<div class="painel exp-painel" style="--cor:${esc(cor.trim())}">${topo.outerHTML}<div class="painel-corpo">${corpo.innerHTML}${secLinks}</div></div>
<div class="exp-rodape">As informações foram reunidas automaticamente de sites de concursos, notícias e do edital. Confirme sempre no edital oficial antes de se inscrever.</div>
</body></html>`;
  }
  const esc = (s) => String(s || "").replace(/[&<>"]/g, (ch) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[ch]));

  // desenha a página num quadro invisível (para medir a altura e para o Word)
  function quadro(html, largura) {
    return new Promise((ok) => {
      const f = el("iframe", { style: `position:fixed;left:-10000px;top:0;width:${largura}px;height:600px;border:0;visibility:hidden` });
      document.body.append(f);
      f.addEventListener("load", () => setTimeout(() => ok(f), 150), { once: true });
      f.srcdoc = html;
    });
  }

  // Word não entende variáveis de CSS nem flex: copia o estilo calculado de cada elemento para o próprio elemento
  const PROPS_WORD = ["color", "background-color", "font-size", "font-weight", "font-style", "text-align", "text-transform", "line-height",
    "border-top", "border-bottom", "border-left", "border-right", "padding-top", "padding-bottom", "padding-left", "padding-right",
    "margin-top", "margin-bottom", "border-radius"];
  async function htmlWord(html) {
    const f = await quadro(html, 760);
    const doc = f.contentDocument;
    const todos = [doc.body, ...doc.body.querySelectorAll("*")].filter((e) => !e.closest("svg") && e.tagName !== "STYLE");
    // 1) copia o estilo calculado (com o CSS do app ainda carregado)
    const estilos = todos.map((e) => { const cs = f.contentWindow.getComputedStyle(e); return PROPS_WORD.map((p) => { const v = cs.getPropertyValue(p); return v && !/^(0px|none|normal|start|rgba\(0, 0, 0, 0\)|0px none.*|auto)$/.test(v) ? `${p}:${v}` : ""; }).filter(Boolean).join(";"); });
    const lado = todos.map((e) => /flex|grid|inline-block/.test(f.contentWindow.getComputedStyle(e).display));
    const linhaFlex = todos.map((e) => { const d = f.contentWindow.getComputedStyle(e).display; return (d === "flex" || d === "inline-flex" || d === "grid") && f.contentWindow.getComputedStyle(e).flexDirection !== "column"; });
    // 2) aplica no próprio elemento e separa os itens que ficavam lado a lado (o Word não entende flex)
    todos.forEach((e, i) => {
      e.removeAttribute("class"); e.removeAttribute("id");
      if (estilos[i]) e.setAttribute("style", estilos[i] + ";font-family:'Segoe UI',Calibri,Arial,sans-serif");
      if (linhaFlex[i]) [...e.children].slice(0, -1).forEach((filho) => filho.after(doc.createTextNode("\u00a0\u00a0\u00a0")));
      else if (lado[i] && e.nextElementSibling) e.after(doc.createTextNode("\u00a0"));
    });
    doc.querySelectorAll("svg, style, .exp-cab span").forEach((e) => e.remove());
    // as linhas da ficha (rótulo | valor) viram tabela, que o Word mostra bem
    doc.querySelectorAll("dl").forEach((dl) => {
      const t = doc.createElement("table");
      t.setAttribute("style", "border-collapse:collapse;width:100%;margin:8px 0");
      [...dl.children].forEach((ln) => {
        const dt = ln.querySelector("dt"), dd = ln.querySelector("dd");
        if (!dt || !dd) return;
        const tr = doc.createElement("tr");
        const a = doc.createElement("td"), b = doc.createElement("td");
        a.innerHTML = dt.innerHTML; b.innerHTML = dd.innerHTML;
        a.setAttribute("style", "border:1px solid #e4e7ec;padding:6px 8px;background:#f5f7f9;font-weight:600;width:32%;vertical-align:top;font-family:'Segoe UI',Calibri,Arial,sans-serif;font-size:10pt");
        b.setAttribute("style", "border:1px solid #e4e7ec;padding:6px 8px;vertical-align:top;font-family:'Segoe UI',Calibri,Arial,sans-serif;font-size:10pt");
        tr.append(a, b); t.append(tr);
      });
      dl.replaceWith(t);
    });
    doc.querySelectorAll("summary").forEach((s) => { const d = doc.createElement("div"); d.setAttribute("style", (s.getAttribute("style") || "") + ";font-weight:600"); d.innerHTML = s.innerHTML; s.replaceWith(d); });
    doc.querySelectorAll("details").forEach((s) => { const d = doc.createElement("div"); d.setAttribute("style", s.getAttribute("style") || ""); d.innerHTML = s.innerHTML; s.replaceWith(d); });
    const corpo = doc.body.innerHTML;
    f.remove();
    return `<html xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:w="urn:schemas-microsoft-com:office:word" xmlns="http://www.w3.org/TR/REC-html40">
<head><meta charset="utf-8"><title>${esc(atual.titulo)}</title>
<!--[if gte mso 9]><xml><w:WordDocument><w:View>Print</w:View><w:Zoom>100</w:Zoom></w:WordDocument></xml><![endif]-->
<style>@page { size: 21cm 29.7cm; margin: 1.8cm; } body { font-family: 'Segoe UI', Calibri, Arial, sans-serif; font-size: 10.5pt; } p { margin: 4px 0; } a { color: #0f766e; }</style>
</head><body>${corpo}</body></html>`;
  }

  async function gerar(formato, c, msg, acoes) {
    msg.className = "msg"; msg.textContent = { pdf: "Gerando o PDF…", png: "Gerando a imagem…", doc: "Gerando o arquivo do Word…" }[formato];
    acoes.replaceChildren();
    try {
      let html = await paginaCompleta(c);
      let largura = 900, altura = 0;
      if (formato === "png") {
        const f = await quadro(html, largura);
        altura = Math.ceil(f.contentDocument.documentElement.scrollHeight) + 8;
        f.remove();
      }
      if (formato === "doc") html = await htmlWord(html);
      const r = await fetch("/api/exportar", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ formato, nome: c.titulo, html, largura, altura }) });
      const j = await r.json();
      if (!j.ok) throw new Error(j.erro || "falhou");
      msg.className = "msg ok";
      msg.replaceChildren("Pronto! Salvo em Downloads › Radar de Concursos - compartilhados › ", el("b", {}, j.arquivo), ". A pasta foi aberta com o arquivo selecionado: é só arrastar para o WhatsApp ou o e-mail.");
      const bPasta = el("button", { class: "secundario" }, "Mostrar na pasta");
      bPasta.addEventListener("click", () => fetch("/api/abrirpasta?arquivo=" + encodeURIComponent(j.arquivo)));
      acoes.append(bPasta);
      if (navigator.canShare) {
        try {
          const blob = await (await fetch("/api/exportado?arquivo=" + encodeURIComponent(j.arquivo))).blob();
          const tipo = { pdf: "application/pdf", png: "image/png", doc: "application/msword" }[formato];
          const arq = new File([blob], j.arquivo, { type: tipo });
          if (navigator.canShare({ files: [arq] })) {
            const bEnv = el("button", { class: "primario" }, "Enviar…");
            bEnv.title = "Abre o compartilhamento do Windows (WhatsApp, e-mail, Teams…)";
            bEnv.addEventListener("click", () => navigator.share({ files: [arq], title: c.titulo }).catch(() => {}));
            acoes.append(bEnv);
          }
        } catch { /* sem compartilhamento do Windows: fica só a pasta */ }
      }
    } catch (e) {
      // sem Edge/Chrome para gerar: PDF pela impressão; Word baixando o arquivo
      if (formato === "pdf") {
        const f = await quadro(await paginaCompleta(c), 900);
        f.contentWindow.print();
        setTimeout(() => f.remove(), 60000);
        msg.className = "msg"; msg.textContent = "Escolha “Salvar como PDF” na janela de impressão.";
      } else if (formato === "doc") {
        const html = await htmlWord(await paginaCompleta(c));
        const a = el("a", { href: URL.createObjectURL(new Blob(["﻿" + html], { type: "application/msword" })), download: c.titulo.replace(/[\\/:*?"<>|]+/g, " ") + ".doc" });
        document.body.append(a); a.click(); a.remove();
        msg.className = "msg"; msg.textContent = "Arquivo do Word baixado (pasta Downloads).";
      } else {
        msg.className = "msg erro"; msg.textContent = "Não consegui gerar a imagem: " + e.message;
      }
    }
  }

  function abrirCompartilhar(c) {
    const texto = textoResumo(c);
    const area = el("textarea", { class: "comp-texto", spellcheck: "false" });
    area.value = texto;
    const msgT = el("div", { class: "msg" });
    const bCopiar = el("button", {}, "Copiar texto");
    bCopiar.addEventListener("click", async () => {
      try { await navigator.clipboard.writeText(area.value); } catch { area.select(); document.execCommand("copy"); }
      msgT.className = "msg ok"; msgT.textContent = "Texto copiado. Cole no WhatsApp, Telegram ou e-mail.";
    });
    const bZap = el("button", { class: "zap" }, "Abrir no WhatsApp");
    bZap.addEventListener("click", () => abrirLink("https://wa.me/?text=" + encodeURIComponent(area.value)));
    const bEmail = el("button", {}, "E-mail");
    bEmail.addEventListener("click", () => abrirLink("mailto:?subject=" + encodeURIComponent("Concurso: " + c.titulo) + "&body=" + encodeURIComponent(area.value.replace(/[*_]/g, "").slice(0, 1800))));

    const msgA = el("div", { class: "msg" });
    const acoes = el("div", { class: "comp-acoes" });
    const arq = (formato, titulo, desc) => {
      const b = el("button", { class: "comp-arq" }, el("b", {}, titulo), el("span", {}, desc));
      b.addEventListener("click", async () => {
        document.querySelectorAll(".comp-arq").forEach((x) => (x.disabled = true));
        await gerar(formato, c, msgA, acoes);
        document.querySelectorAll(".comp-arq").forEach((x) => (x.disabled = false));
      });
      return b;
    };
    const fechar = el("button", { class: "comp-fechar" }, "Fechar");
    fechar.addEventListener("click", fecharModal);
    modal(
      el("h2", {}, svg(ICONE, 20), "Compartilhar concurso"),
      el("p", {}, el("b", {}, c.titulo)),
      el("div", { class: "comp-sec" }, "Arquivo completo"),
      el("p", { class: "comp-desc" }, "Igual à ficha do app: todos os cargos com o que faz e o que exige, datas, etapas, último concurso e links."),
      el("div", { class: "comp-arqs" },
        arq("pdf", "PDF", "Bom para enviar e imprimir"),
        arq("png", "Imagem", "Abre direto no WhatsApp"),
        arq("doc", "Word", "Para editar antes de enviar")),
      msgA, acoes,
      el("div", { class: "comp-sec" }, "Texto resumido"),
      el("p", { class: "comp-desc" }, "Para colar no WhatsApp, Telegram ou e-mail. Você pode editar antes de enviar."),
      area,
      el("div", { class: "comp-botoes" }, bCopiar, bZap, bEmail),
      msgT,
      el("div", { class: "rodape-modal" }, fechar));
  }
  window.textoResumoConcurso = textoResumo;
})();
