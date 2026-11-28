"use strict";
// Detecta uma versão nova do aplicativo (zip na pasta Downloads) e instala com um clique.
(function () {
  const { el, $ } = window.RC;
  let nova = null;

  async function verificar(agora) {
    try {
      const r = await (await fetch("/api/app/atualizacao" + (agora ? "?agora=1" : ""))).json();
      nova = r.nova;
      const b = $("#btnUpdate");
      if (nova) { $("#txtUpdate").textContent = "Update para a versão " + nova.versao; b.hidden = false; }
      else b.hidden = true;
    } catch {}
  }

  function modal(...filhos) {
    $("#modal").replaceChildren(...filhos);
    $("#modalFundo").hidden = false;
  }
  const fechar = () => { $("#modalFundo").hidden = true; };

  $("#btnUpdate").addEventListener("click", () => {
    if (!nova) return;
    const bSim = el("button", { class: "botao-update", style: "animation:none" }, "Atualizar agora");
    const bNao = el("button", { class: "secundario", style: "padding:0 14px" }, "Depois");
    bNao.addEventListener("click", fechar);
    bSim.addEventListener("click", instalar);
    modal(
      el("h2", {}, "Versão " + nova.versao + " disponível"),
      el("p", {}, "Encontrei a versão nova em: " + nova.arquivo),
      nova.novidades ? el("div", { class: "novidades" }, nova.novidades) : null,
      el("p", { style: "font-size:12.5px;margin-top:12px" }, "Tudo o que já foi pesquisado (lista salva, detalhes, resultados da IA e sua configuração) é mantido. O aplicativo reabre sozinho em alguns segundos."),
      el("div", { class: "rodape-modal" }, bNao, bSim));
  });

  async function instalar() {
    fechar();
    const alvo = nova.versao;
    const tela = el("div", { class: "tela-atualizando" }, el("div", {}, el("div", { class: "roda" }), el("h2", {}, "Atualizando para a versão " + alvo + "…"), el("p", {}, "Não feche a janela. Ela recarrega sozinha.")));
    document.body.append(tela);
    let r;
    try { r = await (await fetch("/api/app/instalar", { method: "POST" })).json(); } catch { r = { ok: true }; }
    if (r.erro) {
      tela.remove();
      const ok = el("button", { class: "botao-roxo" }, "Entendi");
      ok.addEventListener("click", fechar);
      modal(el("h2", {}, "Não deu para atualizar"), el("p", {}, r.erro), el("div", { class: "rodape-modal" }, ok));
      return;
    }
    // espera a versão nova responder e recarrega a tela
    for (let i = 0; i < 120; i++) {
      await new Promise((ok) => setTimeout(ok, 1000));
      try {
        const st = await (await fetch("/api/status", { cache: "no-store" })).json();
        if (st.versao === alvo) { location.reload(); return; }
      } catch {}
    }
    tela.querySelector("p").textContent = "Está demorando. Feche e abra o aplicativo de novo.";
  }

  verificar(true);
  setInterval(() => verificar(false), 60000);
})();
