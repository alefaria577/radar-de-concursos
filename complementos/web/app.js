"use strict";

// ---------- configuração ----------
const CORES = {
  "Saúde": "#d6336c",
  "Educação": "#e8590c",
  "Segurança Pública": "#1c3faa",
  "Jurídica e Tribunais": "#7048e8",
  "Fiscal e Controle": "#0b7285",
  "Bancária": "#2b8a3e",
  "Tecnologia (TI)": "#1971c2",
  "Engenharia e Obras": "#a0522d",
  "Legislativa": "#9c36b5",
  "Militar": "#4d5d2a",
  "Assistência Social": "#c2255c",
  "Meio Ambiente e Agro": "#5c940d",
  "Operacional": "#868e96",
  "Administrativa": "#0ca678",
  "Conselhos Profissionais": "#5f3dc4",
  "Saneamento e Água": "#1098ad",
  "Estágio": "#f08c00",
  "Diversas áreas": "#495057",
  "Outras áreas": "#6c757d",
};
const NOMES_UF = {
  AC: "Acre", AL: "Alagoas", AP: "Amapá", AM: "Amazonas", BA: "Bahia", CE: "Ceará", DF: "Distrito Federal",
  ES: "Espírito Santo", GO: "Goiás", MA: "Maranhão", MT: "Mato Grosso", MS: "Mato Grosso do Sul",
  MG: "Minas Gerais", PA: "Pará", PB: "Paraíba", PR: "Paraná", PE: "Pernambuco", PI: "Piauí",
  RJ: "Rio de Janeiro", RN: "Rio Grande do Norte", RS: "Rio Grande do Sul", RO: "Rondônia", RR: "Roraima",
  SC: "Santa Catarina", SP: "São Paulo", SE: "Sergipe", TO: "Tocantins", BR: "Nacional / vários estados",
};
const FALTA = "Não possui essa informação no momento";
const POR_PAGINA = 60;

const $ = (s) => document.querySelector(s);
const el = (tag, attrs = {}, ...filhos) => {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") e.className = v;
    else if (k === "style") e.style.cssText = v;
    else if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else if (v !== undefined && v !== null) e.setAttribute(k, v);
  }
  for (const f of filhos.flat()) if (f !== null && f !== undefined && f !== false) e.append(f.nodeType ? f : document.createTextNode(String(f)));
  return e;
};
const svg = (d, t = 15) => {
  const s = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  s.setAttribute("viewBox", "0 0 24 24"); s.setAttribute("width", t); s.setAttribute("height", t);
  s.innerHTML = d;
  return s;
};
const IC = {
  local: '<path fill="none" stroke="currentColor" stroke-width="2" d="M12 21s7-6.2 7-11.5A7 7 0 0 0 5 9.5C5 14.8 12 21 12 21Z"/><circle cx="12" cy="9.5" r="2.5" fill="none" stroke="currentColor" stroke-width="2"/>',
  banca: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M3 9 12 4l9 5M5 9v9m4.7-9v9m4.6-9v9M19 9v9M3 20h18"/>',
  vagas: '<circle cx="9" cy="8" r="3.2" fill="none" stroke="currentColor" stroke-width="2"/><path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M3.5 19a5.5 5.5 0 0 1 11 0M16 5.2a3 3 0 0 1 0 5.6M18 19a5 5 0 0 0-2.5-4.3"/>',
  dinheiro: '<rect x="3" y="6" width="18" height="12" rx="2.5" fill="none" stroke="currentColor" stroke-width="2"/><circle cx="12" cy="12" r="2.6" fill="none" stroke="currentColor" stroke-width="2"/>',
  prova: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M7 3h7l5 5v13H7z"/><path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M14 3v5h5M10 13h6m-6 4h4"/>',
  cal: '<rect x="3.5" y="5" width="17" height="15.5" rx="2.5" fill="none" stroke="currentColor" stroke-width="2"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M8 3v4m8-4v4M3.5 10h17"/>',
  modo: '<rect x="3" y="4" width="18" height="12" rx="2" fill="none" stroke="currentColor" stroke-width="2"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M8 20h8m-4-4v4"/>',
  escola: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="m2 9 10-5 10 5-10 5z"/><path fill="none" stroke="currentColor" stroke-width="2" d="M6 11v5c3 2 9 2 12 0v-5"/>',
  link: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/>',
  taxa: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M4 4h16v16l-3-2-3 2-2-2-2 2-3-2-3 2z"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M8 9h8m-8 4h5"/>',
  cargo: '<rect x="3" y="7" width="18" height="13" rx="2" fill="none" stroke="currentColor" stroke-width="2"/><path fill="none" stroke="currentColor" stroke-width="2" d="M9 7V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2"/>',
  area: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z"/>',
  orgao: '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M4 20V8l8-4 8 4v12M9 20v-6h6v6"/>',
  info: '<circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="2"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M12 11v6M12 7.5v.5"/>',
};

// ---------- estado ----------
let dados = { concursos: [], fontes: [], atualizado: "" };
let filtrados = [];
let mostrando = POR_PAGINA;
const filtro = { busca: "", uf: "", cidade: "", situacao: "", posso: false, conferido: false, niveis: new Set(), semNivel: true, modal: new Set(), abrang: new Set(), amplos: true, areas: new Set(), banca: "", salario: 0, ordem: "fim" };

// ---------- datas ----------
const hojeISO = () => { const d = new Date(); return new Date(d.getFullYear(), d.getMonth(), d.getDate()); };
const paraData = (s) => { if (!s) return null; const [a, m, d] = s.split("-").map(Number); return new Date(a, m - 1, d); };
const fmt = (s) => { const d = paraData(s); return d ? d.toLocaleDateString("pt-BR") : ""; };
const fmtLongo = (s) => { const d = paraData(s); return d ? d.toLocaleDateString("pt-BR", { weekday: "short", day: "2-digit", month: "short", year: "numeric" }) : ""; };
const diasAte = (s) => { const d = paraData(s); return d ? Math.round((d - hojeISO()) / 86400000) : null; };

function situacao(c) {
  if (c.fase) return c.fase === "Banca definida" ? "banca" : "confirmado";
  const ini = diasAte(c.inscInicio);
  const fim = diasAte(c.inscFim);
  if (fim !== null && fim < 0) return "encerrado";
  if (ini !== null && ini > 0) return "breve";
  return "aberto";
}
function podeInscrever(c) { return situacao(c) === "aberto"; }

// ---------- carregar ----------
let REGIOES = {};
async function carregarRegioes() {
  try { REGIOES = (await (await fetch("regioes.json")).json()).estados || {}; } catch { REGIOES = {}; }
}
async function carregar() {
  if (!Object.keys(REGIOES).length) await carregarRegioes();
  try {
    const r = await fetch("/api/concursos");
    dados = await r.json();
  } catch { /* servidor ainda subindo */ }
  dados.concursos = (dados.concursos || []).filter((c) => situacao(c) !== "encerrado");
  montarOpcoes();
  aplicar();
  atualizarResumo();
  montarRodape();
}

function atualizarResumo() {
  const cs = dados.concursos;
  $("#nTotal").textContent = cs.length;
  $("#nAbertos").textContent = cs.filter((c) => situacao(c) === "aberto").length;
  $("#nBreve").textContent = cs.filter((c) => situacao(c) === "breve").length;
  $("#nConf").textContent = cs.filter((c) => c.fase).length;
  $("#atualizado").textContent = dados.parcial ? "Lista parcial · buscando…" : dados.atualizado ? "Atualizado em " + String(dados.atualizado).replace(/\/(\d{4})(?= )/, "") : "Ainda sem dados salvos";
}

function montarOpcoes() {
  const cs = dados.concursos;
  // estados
  const ufs = new Map();
  cs.forEach((c) => (c.estados && c.estados.length ? c.estados : [c.uf || "BR"]).forEach((u) => ufs.set(u, (ufs.get(u) || 0) + 1)));
  const selUF = $("#fEstado");
  const atualUF = selUF.value;
  selUF.replaceChildren(el("option", { value: "" }, "Todos"));
  [...ufs.keys()].sort((a, b) => (NOMES_UF[a] || a).localeCompare(NOMES_UF[b] || b)).forEach((u) =>
    selUF.append(el("option", { value: u }, `${NOMES_UF[u] || u} (${ufs.get(u)})`)));
  selUF.value = ufs.has(atualUF) ? atualUF : "";
  montarRegioes();
  montarCidades();
  // bancas
  const bancas = new Map();
  cs.forEach((c) => { const b = (c.banca || "").trim(); if (b) bancas.set(b, (bancas.get(b) || 0) + 1); });
  const selB = $("#fBanca");
  const atualB = selB.value;
  selB.replaceChildren(el("option", { value: "" }, "Todas"));
  [...bancas.keys()].sort((a, b) => a.localeCompare(b)).forEach((b) => selB.append(el("option", { value: b }, `${b} (${bancas.get(b)})`)));
  selB.value = bancas.has(atualB) ? atualB : "";
  // áreas
  const areas = new Map();
  cs.forEach((c) => (c.areas || []).forEach((a) => areas.set(a, (areas.get(a) || 0) + 1)));
  const box = $("#fArea");
  box.replaceChildren();
  [...areas.keys()].sort((a, b) => areas.get(b) - areas.get(a)).forEach((a) => {
    const b = el("button", { "data-v": a, style: `--cor:${CORES[a] || "#6c757d"}`, class: filtro.areas.has(a) ? "ativo" : "" },
      el("span", { class: "bolinha" }), a, el("span", { class: "qt" }, areas.get(a)));
    b.addEventListener("click", () => { alternar(filtro.areas, a); b.classList.toggle("ativo"); marcarPendente(); });
    box.append(b);
  });
}

// cidades de um concurso: as das fontes + as lidas no edital (vagas e provas), no estado escolhido
function ufsDe(c) {
  const s = new Set(c.estados && c.estados.length ? c.estados : [c.uf || "BR"]);
  (c.cidadesVaga || []).forEach((x) => x.uf && s.add(x.uf));
  return [...s];
}
function cidadesDe(c, uf) {
  const vaga = new Set(), prova = new Set();
  const ufC = (c.estados && c.estados.length === 1) ? c.estados[0] : c.uf;
  if (!uf || ufC === uf) (c.cidades || []).forEach((n) => vaga.add(n));
  (c.cidadesVaga || []).forEach((x) => { if (!uf || x.uf === uf) vaga.add(x.nome); });
  (c.cidadesProva || []).forEach((x) => { if (!uf || x.uf === uf) prova.add(x.nome); });
  return { vaga, prova };
}
// por que um concurso entrou no filtro de município
function motivoCidade(c) {
  if (!filtro.cidade && filtro.regiao) {
    const { vaga, prova } = cidadesDe(c, filtro.uf);
    const v = [...vaga].filter((cd) => filtro.regiao._set.has(semAcento(cd)));
    if (v.length) { c._cidRegiao = v; return "regiao"; }
    const p = [...prova].filter((cd) => filtro.regiao._set.has(semAcento(cd)));
    if (p.length && filtro.provaCidade) { c._cidRegiao = p; return "regiao-prova"; }
    return "amplo";
  }
  if (!filtro.cidade) return null;
  const { vaga, prova } = cidadesDe(c, filtro.uf);
  if (vaga.has(filtro.cidade)) return (c.cidades || []).includes(filtro.cidade) ? null : "vaga";
  if (prova.has(filtro.cidade) && filtro.provaCidade) return "prova";
  return "amplo";
}

// regiões (IBGE) do estado escolhido: "menores" (Grande São Paulo, Baixada Santista...) e "maiores" (macrorregiões)
function regiaoEscolhida() {
  const uf = $("#fEstado").value, v = $("#fRegiao").value;
  if (!uf || !v || !REGIOES[uf]) return null;
  const [tipo, i] = v.split(":");
  const r = (REGIOES[uf][tipo] || [])[Number(i)];
  if (!r) return null;
  if (!r._set) r._set = new Set(r.cidades.map(semAcento));
  return r;
}
function montarRegioes() {
  const uf = $("#fEstado").value;
  const sel = $("#fRegiao");
  const atual = sel.value;
  const reg = REGIOES[uf];
  if (!uf || !reg) {
    sel.replaceChildren(el("option", { value: "" }, uf ? "Sem regiões para este estado" : "Escolha um estado"));
    sel.disabled = true;
    return;
  }
  sel.disabled = false;
  // quantos concursos têm vaga (cidade citada) em cada região
  const cidadesComVaga = new Map();
  dados.concursos.forEach((c) => {
    if (!ufsDe(c).includes(uf)) return;
    cidadesDe(c, uf).vaga.forEach((cd) => { const k = semAcento(cd); cidadesComVaga.set(k, (cidadesComVaga.get(k) || new Set()).add(c)); });
  });
  const conta = (r) => { const s = new Set(); r.cidades.forEach((cd) => (cidadesComVaga.get(semAcento(cd)) || []).forEach((c) => s.add(c))); return s.size; };
  sel.replaceChildren(el("option", { value: "" }, "Todas as regiões"));
  [["menores", "Regiões"], ["maiores", "Macrorregiões (maiores)"]].forEach(([tipo, rot]) => {
    if (!(reg[tipo] || []).length) return;
    const g = el("optgroup", { label: rot });
    reg[tipo].forEach((r, i) => {
      const n = conta(r);
      g.append(el("option", { value: `${tipo}:${i}`, title: r.cidades.join(", ") }, `${r.nome} (${n})`));
    });
    sel.append(g);
  });
  sel.value = [...sel.querySelectorAll("option")].some((o) => o.value === atual) ? atual : "";
}

function montarCidades() {
  const uf = $("#fEstado").value;
  const sel = $("#fCidade");
  const atual = sel.value;
  const cidades = new Map();
  const reg = regiaoEscolhida();
  dados.concursos.forEach((c) => {
    if (uf && !ufsDe(c).includes(uf)) return;
    const { vaga, prova } = cidadesDe(c, uf);
    new Set([...vaga, ...prova]).forEach((cd) => { if (!reg || reg._set.has(semAcento(cd))) cidades.set(cd, (cidades.get(cd) || 0) + 1); });
  });
  sel.replaceChildren(el("option", { value: "" }, reg ? "Todos da região" : uf ? "Todos" : "Todos (escolha um estado)"));
  [...cidades.keys()].sort((a, b) => a.localeCompare(b)).forEach((cd) => sel.append(el("option", { value: cd }, `${cd} (${cidades.get(cd)})`)));
  sel.value = cidades.has(atual) ? atual : "";
}

// ---------- filtros ----------
function alternar(set, v) { set.has(v) ? set.delete(v) : set.add(v); }
function marcarPendente() { $("#btnFiltrar").classList.add("pulsar"); }

function lerFiltros() {
  filtro.busca = $("#fBusca").value.trim();
  filtro.uf = $("#fEstado").value;
  filtro.cidade = $("#fCidade").value;
  filtro.regiao = regiaoEscolhida();
  filtro.amplos = $("#fIncluirAmplos").checked;
  filtro.provaCidade = $("#fIncluirProva").checked;
  filtro.posso = $("#fPosso").checked;
  filtro.conferido = $("#fConferido").checked;
  filtro.semNivel = $("#fSemNivel").checked;
  filtro.banca = $("#fBanca").value;
  filtro.salario = Number($("#fSalario").value);
  filtro.ordem = $("#fOrdem").value;
}

const semAcento = (s) => (s || "").normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase();

function aplicar() {
  lerFiltros();
  $("#btnFiltrar").classList.remove("pulsar");
  const busca = compilarBusca(filtro.busca);
  $("#buscaErro") && $("#buscaErro").remove();
  if (busca && busca.erro) $(".campo-busca").after(el("div", { class: "busca-erro", id: "buscaErro" }, busca.erro));
  // estados onde existe um município com o nome escolhido (quando o filtro de estado está em "Todos")
  const ufsDaCidade = [];
  if (filtro.cidade && !filtro.uf) {
    const k = semAcento(filtro.cidade);
    dados.concursos.forEach((c) => {
      const ufC = (c.estados && c.estados.length === 1) ? c.estados[0] : c.uf;
      if ((c.cidades || []).some((n) => semAcento(n) === k) && ufC && !ufsDaCidade.includes(ufC)) ufsDaCidade.push(ufC);
      [...(c.cidadesVaga || []), ...(c.cidadesProva || [])].forEach((x) => { if (semAcento(x.nome) === k && !ufsDaCidade.includes(x.uf)) ufsDaCidade.push(x.uf); });
    });
  }
  filtrados = dados.concursos.filter((c) => {
    const sit = situacao(c);
    if (filtro.situacao && sit !== filtro.situacao) return false;
    if (filtro.posso && !podeInscrever(c)) return false;
    if (filtro.conferido && !["oficial", "confirmado", "encontrado", "divergente"].includes((c.verificacao || {}).status)) return false;
    const estados = ufsDe(c);
    if (filtro.uf && !estados.includes(filtro.uf) && !(filtro.amplos && c.abrangencia === "Nacional" && estados.includes("BR"))) return false;
    if (filtro.cidade) {
      const { vaga, prova } = cidadesDe(c, filtro.uf);
      // o município filtra pelo LOCAL DA VAGA; local de prova só conta se a opção estiver marcada
      const naCidade = vaga.has(filtro.cidade) || (filtro.provaCidade && prova.has(filtro.cidade));
      // sem estado escolhido: o estado é o da própria cidade (ex.: "São Paulo" -> SP), nunca "qualquer estado"
      const ufsAlvo = filtro.uf ? [filtro.uf] : ufsDaCidade;
      const amplo = filtro.amplos && c.abrangencia && c.abrangencia !== "Municipal" && (estados.some((u) => ufsAlvo.includes(u)) || (c.abrangencia === "Nacional" && estados.includes("BR")));
      if (!naCidade && !amplo) return false;
    }
    if (filtro.regiao && !filtro.cidade) {
      const { vaga, prova } = cidadesDe(c, filtro.uf);
      const R = filtro.regiao._set;
      const naRegiao = [...vaga].some((cd) => R.has(semAcento(cd))) || (filtro.provaCidade && [...prova].some((cd) => R.has(semAcento(cd))));
      const amplo = filtro.amplos && c.abrangencia && c.abrangencia !== "Municipal" && (estados.includes(filtro.uf) || (c.abrangencia === "Nacional" && estados.includes("BR")));
      if (!naRegiao && !amplo) return false;
    }
    if (filtro.abrang.size && !filtro.abrang.has(c.abrangencia)) return false;
    if (filtro.niveis.size) {
      const ns = c.niveis || [];
      if (!ns.length) { if (!filtro.semNivel) return false; }
      else if (!ns.some((n) => filtro.niveis.has(n))) return false;
    }
    if (filtro.modal.size && !filtro.modal.has(c.modalidade)) return false;
    if (filtro.areas.size && !(c.areas || []).some((a) => filtro.areas.has(a))) return false;
    if (filtro.banca && c.banca !== filtro.banca) return false;
    if (filtro.salario && !(c.salarioMax >= filtro.salario)) return false;
    if (busca && busca.teste && !busca.teste(camposBusca(c))) return false;
    return true;
  });
  const chaveFim = (c) => c.inscFim || (c.inscInicio ? "9998" : "9999");
  const ord = {
    fim: (a, b) => chaveFim(a).localeCompare(chaveFim(b)),
    salario: (a, b) => (b.salarioMax || 0) - (a.salarioMax || 0),
    vagas: (a, b) => numVagas(b) - numVagas(a),
    prova: (a, b) => (a.prova || "9999").localeCompare(b.prova || "9999"),
  }[filtro.ordem];
  const ORDEM_FASE = { "Banca definida": 0, "Edital iminente": 1, "Autorizado": 2, "Confirmado": 3, "Solicitado": 4, "Previsto": 5 };
  const grupo = (c) => (c.fase ? 1 : 0);
  filtrados.sort((a, b) => grupo(a) - grupo(b) || (a.fase && b.fase && filtro.ordem === "fim" ? (ORDEM_FASE[a.fase] ?? 9) - (ORDEM_FASE[b.fase] ?? 9) : 0) || ord(a, b) || chaveFim(a).localeCompare(chaveFim(b)));
  mostrando = POR_PAGINA;
  desenharLista();
  desenharAtivos();
}
const numVagas = (c) => { const m = String(c.vagas || "").replace(/\./g, "").match(/\d+/); return m ? Number(m[0]) : 0; };

function desenharAtivos() {
  const box = $("#ativos");
  box.replaceChildren();
  const add = (t) => box.append(el("span", {}, t));
  if (filtro.busca) add(`“${filtro.busca}”`);
  if (filtro.uf) add(NOMES_UF[filtro.uf] || filtro.uf);
  if (filtro.regiao && !filtro.cidade) add("Região: " + filtro.regiao.nome + (filtro.amplos ? " (+ estaduais/nacionais do estado)" : ""));
  if (filtro.cidade) add("Vagas em " + filtro.cidade + (filtro.amplos ? " (+ estaduais/nacionais do estado)" : "") + (filtro.provaCidade ? " (+ só prova na cidade)" : ""));
  filtro.abrang.forEach((a) => add("Abrangência " + a.toLowerCase()));
  if (filtro.situacao) add({ aberto: "Inscrições abertas", breve: "Abrem em breve", banca: "Banca definida e contratada (sem data)", confirmado: "Confirmados (sem data)" }[filtro.situacao]);
  if (filtro.posso) add("Posso me inscrever hoje");
  if (filtro.conferido) add("Conferidos na banca");
  filtro.niveis.forEach((n) => add("Nível " + n));
  filtro.modal.forEach((m) => add(m));
  filtro.areas.forEach((a) => add(a));
  if (filtro.banca) add("Banca " + filtro.banca);
  if (filtro.salario) add("Salário a partir de R$ " + filtro.salario.toLocaleString("pt-BR"));
  const n = filtrados.length;
  $("#tituloRes").textContent = n === 1 ? "1 concurso encontrado" : `${n.toLocaleString("pt-BR")} concursos encontrados`;
  const textosOrdem = { fim: "Ordenados pela data de encerramento das inscrições: os que acabam primeiro aparecem antes.", salario: "Ordenados pelo maior salário informado.", vagas: "Ordenados pela quantidade de vagas.", prova: "Ordenados pela data da prova." };
  $("#subRes").textContent = textosOrdem[filtro.ordem];
}

// ---------- verificação ----------
const SELOS = {
  oficial: ["Dado oficial da banca", '<path fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" d="m5 12.5 4.5 4.5L19 7.5"/>'],
  confirmado: ["Confirmado na banca", '<path fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" d="m2.5 12.5 4 4L13 10m-1 6.5 1 0L21.5 8"/>'],
  encontrado: ["Encontrado no site da banca", '<circle cx="11" cy="11" r="6.5" fill="none" stroke="currentColor" stroke-width="2.2"/><path stroke="currentColor" stroke-width="2.2" stroke-linecap="round" d="m20 20-4-4"/>'],
  divergente: ["Datas divergentes", '<path fill="none" stroke="currentColor" stroke-width="2.2" stroke-linejoin="round" d="M12 3 2 20h20z"/><path stroke="currentColor" stroke-width="2.2" stroke-linecap="round" d="M12 10v4m0 3v.5"/>'],
  nao_encontrado: ["Não conferido na banca", '<circle cx="12" cy="12" r="8.5" fill="none" stroke="currentColor" stroke-width="2"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M9.5 9.5a2.6 2.6 0 1 1 3.5 2.4c-.6.3-1 .8-1 1.5v.4M12 17v.3"/>'],
  sem_site: ["Não conferido na banca", '<circle cx="12" cy="12" r="8.5" fill="none" stroke="currentColor" stroke-width="2"/><path stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M9.5 9.5a2.6 2.6 0 1 1 3.5 2.4c-.6.3-1 .8-1 1.5v.4M12 17v.3"/>'],
};
function selo(c) {
  const st = (c.verificacao || {}).status || "sem_site";
  const [txt, ic] = SELOS[st] || SELOS.sem_site;
  return el("span", { class: "selo " + st, title: (c.verificacao || {}).texto || "" }, svg(ic, 12), txt);
}

// ---------- lista ----------
function corDe(c) { return CORES[(c.areas || [])[0]] || "#0f766e"; }

const NOME_FASE = {
  "Banca definida": "Banca definida e contratada",
  "Edital iminente": "Confirmado · edital em breve",
  "Autorizado": "Confirmado · autorizado",
  "Confirmado": "Apenas confirmado",
  "Solicitado": "Solicitado",
  "Previsto": "Previsto",
};
const nomeFase = (f) => NOME_FASE[f] || f;
const DICA_FASE = {
  "Edital iminente": "Notícias indicam que o edital está para sair",
  "Banca definida": "A banca já foi escolhida/contratada: sinal forte de edital em breve",
  "Autorizado": "Autorizado oficialmente (portaria, decreto ou lei)",
  "Confirmado": "O órgão anunciou o concurso, mas o edital ainda não saiu",
  "Solicitado": "O órgão pediu autorização e aguarda aprovação",
  "Previsto": "Há expectativa de novo concurso, sem pedido oficial",
};
function blocoPrazo(c) {
  const sit = situacao(c);
  if (c.fase) {
    return el("div", { class: "prazo " + sit, title: DICA_FASE[c.fase] || "" },
      el("div", { class: "grande" }, nomeFase(c.fase)),
      el("div", { class: "peq" }, "Ainda sem edital e sem datas"));
  }
  if (sit === "breve") {
    const d = diasAte(c.inscInicio);
    return el("div", { class: "prazo breve" },
      el("div", { class: "grande" }, d === 1 ? "Abre amanhã" : `Abre em ${d} dias`),
      el("div", { class: "peq" }, `Inscrições de ${fmt(c.inscInicio)}${c.inscFim ? " a " + fmt(c.inscFim) : ""}`));
  }
  if (!c.inscFim) {
    return el("div", { class: "prazo tranquilo" }, el("div", { class: "grande" }, "Inscrições abertas"), el("div", { class: "peq" }, "Fim não informado"));
  }
  const d = diasAte(c.inscFim);
  const classe = d <= 3 ? "urgente" : d <= 10 ? "logo" : "tranquilo";
  const txt = d === 0 ? "Encerra hoje" : d === 1 ? "Encerra amanhã" : `Encerra em ${d} dias`;
  return el("div", { class: "prazo " + classe }, el("div", { class: "grande" }, txt), el("div", { class: "peq" }, "Até " + fmt(c.inscFim)));
}

function textoLocal(c) {
  let cid = (c.cidades || []);
  if (!cid.length && (c.cidadesVaga || []).length) cid = c.cidadesVaga.map((x) => x.nome);
  const ufs = c.estados && c.estados.length ? c.estados : (c.uf ? [c.uf] : []);
  if (cid.length === 1) return `${cid[0]}${ufs.length === 1 ? " – " + ufs[0] : ""}`;
  if (cid.length > 1) return `${cid.length} cidades${ufs.length === 1 ? " – " + (NOMES_UF[ufs[0]] || ufs[0]) : ""}`;
  if (ufs.length === 1) return NOMES_UF[ufs[0]] || ufs[0];
  if (ufs.length > 1) return `${ufs.length} estados`;
  return "Nacional / local não informado";
}

function textoAbrang(c) {
  if (!c.abrangencia) return "";
  const ufs = ufsDe(c).filter((u) => u !== "BR");
  if (c.abrangencia === "Nacional") return ufs.length === 1 ? `Federal · ${ufs[0]}` : "Nacional";
  if (ufs.length === 1) return `${c.abrangencia} · ${ufs[0]}`;
  if (ufs.length > 1) return `${c.abrangencia} · ${ufs.join(", ")}`;
  return c.abrangencia;
}
const DICA_ABRANG = {
  Municipal: "Órgão de um município (prefeitura, câmara, autarquia municipal)",
  Estadual: "Órgão do estado: as vagas podem ser em várias cidades do estado",
  Regional: "Abrange uma região ou alguns estados",
  Nacional: "Órgão federal ou com vagas em vários estados (quando aparece \"Federal · UF\", as vagas são só nesse estado)",
};
function tagAbrang(c) {
  if (!c.abrangencia) return null;
  return el("span", { class: "tag abrang " + c.abrangencia.toLowerCase(), title: DICA_ABRANG[c.abrangencia] || "" }, textoAbrang(c));
}
function tagMotivo(c) {
  const m = motivoCidade(c);
  if (m === "vaga") return el("span", { class: "tag motivo", title: "Cidade citada no edital como local de vaga" }, "Vagas em " + filtro.cidade + " (edital)");
  if (m === "prova") return el("span", { class: "tag motivo prova", title: "O edital cita esta cidade só como local de PROVA: a vaga pode ser em outra cidade" }, "Só a prova em " + filtro.cidade);
  if (m === "regiao") {
    const l = c._cidRegiao || [];
    const txt = l.length <= 2 ? l.join(" e ") : `${l.slice(0, 2).join(", ")} +${l.length - 2}`;
    return el("span", { class: "tag motivo", title: "Cidades da região com vaga: " + l.join(", ") }, "Vagas em " + txt);
  }
  if (m === "regiao-prova") return el("span", { class: "tag motivo prova", title: "Na região, só a PROVA: " + (c._cidRegiao || []).join(", ") }, "Só a prova na região");
  if (m === "amplo") return el("span", { class: "tag motivo amplo", title: "Concurso " + (c.abrangencia || "").toLowerCase() + ": confira no edital se há vaga nesta cidade" }, "Vagas no estado – confira a cidade");
  return null;
}

function linhaCargos(c) {
  let ci = c.cargosInfo || [];
  // com filtro de área: primeiro os cargos daquela área (ex.: TI -> "Analista em TI" aparece antes de "Técnico Bancário")
  let daArea = 0;
  if (filtro.areas.size) {
    const na = ci.filter((x) => (x.areas || []).some((a) => filtro.areas.has(a)));
    daArea = na.length;
    if (daArea) ci = na.concat(ci.filter((x) => !na.includes(x)));
  }
  const l = ci.map((x) => x.nome);
  if (daArea && !c.fase) {
    const mostra = l.slice(0, Math.min(3, daArea)).join(" · ") + (daArea > 3 ? ` · +${daArea - 3}` : "");
    return el("div", { class: "c-cargos", title: l.join("\n") }, el("b", {}, `${daArea} de ${l.length} cargos na área: `), mostra);
  }
  if (!l.length) return c.cargosTipicos ? el("div", { class: "c-cargos vago" }, "Cargos não informados · costuma ter: " + c.cargosTipicos) : null;
  const mostra = l.slice(0, 3).join(" · ") + (l.length > 3 ? ` · +${l.length - 3}` : "");
  if (c.fase && c.previsaoBase && c.previsaoBase !== "noticia") {
    const rot = c.previsaoBase === "anterior" ? "Previsão (último concurso): " : "Previsão (cargos típicos): ";
    return el("div", { class: "c-cargos prev", title: l.join("\n") }, el("b", {}, rot), mostra);
  }
  const rot = c.fase ? (l.length === 1 ? "Cargo anunciado: " : `${l.length} cargos anunciados: `) : (l.length === 1 ? "Cargo: " : `${l.length} cargos: `);
  return el("div", { class: "c-cargos", title: l.join("\n") }, el("b", {}, rot), mostra);
}

function cartao(c) {
  const sit = situacao(c);
  const info = [];
  info.push(el("span", {}, svg(IC.banca, 14), "Banca: ", el("b", {}, c.banca || (c.fase === "Banca definida" ? "contratada (veja a notícia)" : c.fase ? "a definir" : "não informada"))));
  if (c.vagas) info.push(el("span", {}, svg(IC.vagas, 14), el("b", {}, c.vagas), " vagas"));
  if (c.salarioMax) info.push(el("span", {}, svg(IC.dinheiro, 14), "Até ", el("b", {}, "R$ " + c.salarioMax.toLocaleString("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 }))));
  info.push(el("span", {}, svg(IC.prova, 14), "Prova: ", el("b", {}, c.prova ? fmt(c.prova) : "a definir")));
  if (!c.fase) info.push(el("span", { title: c.modalidadeFonte ? "Lido no edital" : "Estimado (o edital ainda não foi lido)" }, svg(IC.modo, 14), c.modalidade || "Presencial", c.modalidadeFonte ? el("b", { class: "mini-edital" }, "edital") : ""));
  if (c.niveis && c.niveis.length) info.push(el("span", { class: "niveis" }, c.niveis.map((n) => el("i", {}, n))));
  const card = el("button", { class: "cartao" + (c.fase ? " sem-data" : ""), style: `--cor:${corDe(c)}`, type: "button" },
    el("div", {},
      el("div", { class: "c-tags" }, tagAbrang(c), tagMotivo(c), (c.areas || []).slice(0, 4).map((a) => el("span", { class: "tag", style: `--cor:${CORES[a] || "#6c757d"}` }, a))),
      el("h3", { class: "c-titulo" }, c.titulo),
      el("div", { class: "c-local" }, svg(IC.local, 13), textoLocal(c), c.orgao && c.orgao !== c.titulo && !c.titulo.startsWith(c.orgao) ? " · " + c.orgao : ""),
      linhaCargos(c)),
    el("div", { class: "c-lado" },
      blocoPrazo(c),
      el("span", { class: "status " + sit }, el("i", { class: "ponto" }), sit === "aberto" ? "Inscrições abertas" : c.fase ? "Sem edital ainda" : "Edital publicado"),
      c.fase ? null : selo(c)),
    el("div", { class: "c-info" }, info));
  card.addEventListener("click", () => abrirPainel(c));
  return card;
}

function desenharLista() {
  const lista = $("#lista");
  lista.replaceChildren();
  $("#vazio").hidden = filtrados.length > 0 || !dados.atualizado;
  filtrados.slice(0, mostrando).forEach((c) => lista.append(cartao(c)));
  if (filtrados.length > mostrando) {
    const b = el("button", { class: "secundario mais", style: "padding:0 22px" }, `Mostrar mais ${Math.min(POR_PAGINA, filtrados.length - mostrando)} concursos`);
    b.addEventListener("click", () => { mostrando += POR_PAGINA; desenharLista(); });
    lista.append(b);
  }
  if (!dados.concursos.length && !dados.atualizado) {
    lista.append(el("div", { class: "carregando" }, [1, 2, 3, 4, 5].map(() => el("div", { class: "esqueleto" }))));
  }
}

function montarRodape() {
  const r = $("#rodape");
  r.replaceChildren(el("span", {}, "Fontes desta atualização:"));
  (dados.fontes || []).forEach((f) => r.append(el("span", { class: "fonte-st" + (f.ok ? "" : " erro"), title: f.erro || "" }, el("i"), `${f.nome}${f.ok ? ` · ${f.qtde}` : " · sem resposta"}`)));
}

// ---------- painel ----------
function abrirLink(u) { if (u) fetch("/api/abrir?url=" + encodeURIComponent(u)).catch(() => window.open(u, "_blank")); }
const link = (u, texto) => { const a = el("a", { title: u }, texto || u); a.addEventListener("click", (e) => { e.preventDefault(); abrirLink(u); }); return a; };
const falta = () => el("span", { class: "falta" }, FALTA);

// ---------- "Do que se trata": órgão, cargos, o que faz cada profissional e o que é exigido ----------
const IC_PESSOA = '<circle cx="12" cy="8" r="3.5" fill="none" stroke="currentColor" stroke-width="2"/><path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M5 20a7 7 0 0 1 14 0"/>';
const IC_PREDIO = '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" d="M4 20V6l8-3 8 3v14M9 20v-5h6v5M8 9h1m3 0h1m3 0h1M8 12.5h1m3 0h1m3 0h1"/>';
function seloFonte(f) {
  if (f === "edital") return el("span", { class: "sf edital", title: "Lido no edital deste concurso" }, "do edital");
  if (f === "fonte") return el("span", { class: "sf fonte", title: "Lido na página do concurso nos sites de concursos (resumo do edital)" }, "das fontes");
  if (f === "geral") return el("span", { class: "sf geral", title: "Descrição geral de quem exerce esse cargo no serviço público. Confira as atribuições exatas no edital." }, "descrição geral");
  return null;
}
// de onde veio o cargo de um concurso que ainda não tem edital
function seloOrigem(o) {
  if (o === "noticia") return el("span", { class: "sf fonte", title: "Cargo citado na notícia da confirmação. O edital ainda pode mudar." }, "anunciado");
  if (o === "anterior") return el("span", { class: "sf anterior", title: "Cargo oferecido no último concurso deste órgão. É uma previsão: o novo edital pode mudar." }, "último concurso");
  if (o === "tipico") return el("span", { class: "sf previsao", title: "Cargo que esse tipo de órgão costuma oferecer. É uma previsão: o novo edital pode mudar." }, "previsão");
  return null;
}
const TEXTO_PREVISAO = {
  noticia: ["Cargos anunciados", "Estes cargos foram citados nas notícias sobre o concurso. Ainda não são oficiais: quando o edital sair, esta lista é trocada pelos cargos do edital."],
  anterior: ["Previsão de cargos – com base no último concurso", "As notícias ainda não disseram quais cargos o novo concurso terá. Estes foram os cargos do último concurso deste órgão: os novos editais costumam repetir boa parte deles. Quando o edital sair, a lista é atualizada sozinha."],
  tipico: ["Previsão de cargos – com base no tipo de órgão", "Ainda não há informação dos cargos deste concurso nem do anterior. Estes são os cargos que esse tipo de órgão costuma oferecer (filtrados pela escolaridade e pela manchete). Quando o edital sair, a lista é atualizada sozinha."],
};
function desenharResumo(c) {
  const box = $("#pResumo");
  const cargos = c.cargosInfo || [];
  const partes = [];
  partes.push(el("h3", { class: "rc-tit" }, "Do que se trata"));
  // órgão
  if (c.sobreOrgao) {
    partes.push(el("div", { class: "rc-orgao" }, svg(IC_PREDIO, 18),
      el("div", {}, el("b", {}, c.orgao || c.titulo), el("p", {}, c.sobreOrgao))));
  }
  // para quem é (resumo rápido)
  const chips = [];
  if (c.niveis && c.niveis.length) chips.push(["Escolaridade", c.niveis.join(", ")]);
  if (cargos.length) chips.push([c.fase && c.previsaoBase !== "noticia" ? "Cargos (previsão)" : "Cargos", String(cargos.length)]);
  if (c.vagas) chips.push(["Vagas", c.vagas]);
  if (c.salario) chips.push(["Salário", c.salario.replace(/^De /, "")]);
  if (c.abrangencia) chips.push(["Onde", textoAbrang(c)]);
  if (chips.length) partes.push(el("div", { class: "rc-chips" }, chips.map(([k, v]) => el("span", { class: "rc-chip" }, el("i", {}, k), v))));
  // cargos
  if (cargos.length) {
    const lista = el("div", { class: "rc-cargos" });
    const MOSTRA = 4;
    const item = (ci, aberto) => {
      const meta = [];
      if (ci.vagas) meta.push(el("span", {}, svg(IC.vagas, 12), ci.vagas === "CR" ? "Cadastro reserva" : ci.vagas + (ci.vagas === "1" ? " vaga" : " vagas")));
      if (ci.salario) meta.push(el("span", {}, svg(IC.dinheiro, 12), ci.salario));
      if (ci.carga) meta.push(el("span", {}, svg(IC.cal, 12), ci.carga));
      const d = el("details", { class: "rc-cargo" },
        el("summary", {}, el("span", { class: "rc-nome" }, svg(IC_PESSOA, 15), ci.nome, c.fase ? seloOrigem(ci.origem) : null), el("span", { class: "rc-meta" }, meta)),
        ci.atribuicoes ? el("div", { class: "rc-bloco" }, el("div", { class: "rc-rot" }, "O que faz ", seloFonte(ci.atribFonte)), el("p", {}, ci.atribuicoes)) : el("div", { class: "rc-bloco" }, el("p", { class: "falta" }, "O edital ainda não foi lido para este cargo; veja o edital oficial.")),
        ci.requisito ? el("div", { class: "rc-bloco" }, el("div", { class: "rc-rot" }, "O que exigem ", seloFonte(ci.reqFonte)), el("p", {}, ci.requisito)) : null);
      if (aberto) d.open = true;
      return d;
    };
    cargos.slice(0, MOSTRA).forEach((ci, i) => lista.append(item(ci, i === 0 || cargos.length <= 2)));
    if (cargos.length > MOSTRA) {
      const b = el("button", { class: "secundario rc-mais" }, `Ver os outros ${cargos.length - MOSTRA} cargos`);
      b.addEventListener("click", () => { cargos.slice(MOSTRA).forEach((ci) => lista.insertBefore(item(ci, false), b)); b.remove(); });
      lista.append(b);
    }
    const tp = c.fase ? TEXTO_PREVISAO[c.previsaoBase || "noticia"] : null;
    if (tp) partes.push(el("div", { class: "rc-prev " + (c.previsaoBase || "noticia") }, el("b", {}, tp[0]), el("p", {}, tp[1])));
    partes.push(el("div", { class: "rc-sub" }, `Cargos (${cargos.length}) – clique para ver o que faz cada um`), lista);
    if (cargos.some((ci) => ci.atribFonte === "geral" || ci.reqFonte === "geral")) {
      partes.push(el("p", { class: "rc-nota" }, "“Descrição geral” = explicação de como esse cargo costuma ser no serviço público (com a área/especialidade, quando informada). As atribuições e exigências exatas estão no edital."));
    }
  } else {
    const txt = [];
    txt.push(el("p", {}, el("b", {}, "As fontes e o edital ainda não informaram os cargos deste concurso. ")));
    if (c.cargosTipicos) txt.push(el("p", {}, "Esse tipo de órgão costuma abrir vagas para: ", el("b", {}, c.cargosTipicos), "."));
    if (c.descricao) txt.push(el("p", {}, "Resumo das fontes: ", c.descricao.length > 400 ? c.descricao.slice(0, 400) + "…" : c.descricao));
    txt.push(el("p", { class: "rc-nota" }, c.linkEdital ? "Abra o edital (botão “Ver edital”) para ver os cargos. " : "", "Você também pode pedir para a IA procurar os cargos (botão “Pesquisar com IA”, se estiver configurada)."));
    partes.push(el("div", { class: "rc-vazio" }, txt));
  }
  // como foi o último concurso (ajuda a começar a estudar antes do edital)
  if (c.fase && (c.ultimoConcurso || (c.provaAnterior && c.provaAnterior.length))) {
    const ult = [el("div", { class: "rc-sub" }, "Como foi o último concurso")];
    if (c.ultimoConcurso) ult.push(el("p", {}, c.ultimoConcurso));
    if (c.provaAnterior && c.provaAnterior.length) {
      ult.push(el("div", { class: "rc-rot" }, "Matérias da última prova"));
      ult.push(el("ul", {}, c.provaAnterior.map((x) => el("li", {}, x))));
      ult.push(el("p", { class: "rc-nota" }, "Bom ponto de partida para estudar: os editais novos costumam cobrar matérias parecidas."));
    }
    partes.push(el("div", { class: "rc-ultimo" }, ult));
  }
  box.replaceChildren(...partes);
}

function nomesCid(l) {
  const ufs = new Set(l.map((x) => x.uf));
  return l.map((x) => ufs.size > 1 ? `${x.nome}/${x.uf}` : x.nome).join(", ");
}

// ficha de um concurso apenas confirmado (sem edital e sem datas)
function abrirPainelConfirmado(c) {
  const p = $("#painel");
  const bNot = el("button", { class: "principal" }, svg(IC.link, 15), "Ver a notícia da confirmação");
  if (c.faseLink) bNot.addEventListener("click", () => abrirLink(c.faseLink)); else bNot.disabled = true;
  const bEd = el("button", {}, svg(IC.prova, 15), "Edital ainda não saiu");
  bEd.disabled = true;
  $("#pBotoes").replaceChildren(bNot, bEd);
  const caixa = $("#pVerif");
  const sit = situacao(c);
  caixa.className = "caixa-verif fase-" + sit;
  caixa.replaceChildren(el("span", { class: "selo fase-" + sit }, nomeFase(c.fase)),
    el("div", {}, el("b", {}, sit === "banca" ? "A banca já foi definida e contratada, mas o edital ainda não saiu: não há datas de inscrição. " : "Ainda não há edital nem datas de inscrição. "), c.descricao || DICA_FASE[c.fase] || "",
      el("div", { style: "margin-top:6px" }, "Quando o edital sair, ele aparece automaticamente como “Em breve” ou “Abertas” após uma atualização."),
      c.faseTexto ? el("div", { style: "margin-top:6px" }, "Última notícia: ", c.faseLink ? link(c.faseLink, c.faseTexto) : c.faseTexto) : null));
  $("#pFalta").hidden = true;
  desenharResumo(c);
  const ufs = c.estados && c.estados.length ? c.estados : (c.uf && c.uf !== "BR" ? [c.uf] : []);
  const nada = (t) => el("span", { class: "falta" }, t);
  const linhas = [
    ["Órgão / instituição", IC.orgao, c.orgao || c.titulo],
    ["Fase", IC.info, el("span", {}, nomeFase(c.fase), el("small", {}, DICA_FASE[c.fase] || ""))],
    ["Banca organizadora", IC.banca, c.banca || nada(c.fase === "Banca definida" ? "Definida (veja a notícia)" : "Ainda não definida")],
    ["Período de inscrição", IC.cal, nada("Ainda não definido – depende do edital")],
    ["Data da prova", IC.prova, nada("Ainda não definida")],
    ["Escolaridade", IC.escola, c.niveis && c.niveis.length ? el("span", {}, c.niveis.join(", "), el("small", {}, "Previsão das notícias; confirme quando o edital sair")) : nada("Ainda não informada")],
    ["Vagas previstas", IC.vagas, c.vagas || nada("A definir")],
    ["Salário previsto", IC.dinheiro, c.salario || nada("A definir")],
    ["Cargos previstos", IC.cargo, (c.cargosInfo || []).length ? el("span", {}, c.cargosInfo.slice(0, 8).map((x) => x.nome).join(", ") + (c.cargosInfo.length > 8 ? ` e mais ${c.cargosInfo.length - 8}` : ""), el("small", {}, c.previsaoBase === "anterior" ? "Previsão pelo último concurso do órgão" : c.previsaoBase === "tipico" ? "Previsão pelo tipo de órgão" : "Citados nas notícias")) : nada("A definir")],
    ["Áreas", IC.area, (c.areas || []).join(", ")],
    ["Abrangência", IC.local, c.abrangencia ? el("span", {}, textoAbrang(c), el("small", {}, DICA_ABRANG[c.abrangencia] || "")) : null],
    ["Estado(s)", IC.local, ufs.length ? ufs.map((u) => NOMES_UF[u] || u).join(", ") : "Nacional / a definir"],
  ].filter((l) => l[2] != null);
  $("#pFicha").replaceChildren(...linhas.map(([rot, ic, v]) => el("div", { class: "linha" }, el("dt", {}, svg(ic, 14), rot), el("dd", {}, v))));
  $("#pEtapas").replaceChildren();
  $("#pDesc").textContent = "";
  $("#pDescTit").hidden = true;
  $("#pFontes").replaceChildren(...(c.fontes || []).map((f) => el("li", {}, el("b", {}, f.nome + ": "), link(f.url))));
  p.classList.add("ativo");
  p.setAttribute("aria-hidden", "false");
  $("#fundoPainel").classList.add("ativo");
  p.querySelector(".painel-corpo").scrollTop = 0;
}

function abrirPainel(c) {
  const p = $("#painel");
  p.style.setProperty("--cor", corDe(c));
  $("#pTags").replaceChildren(...(c.areas || []).map((a) => el("span", { class: "tag", style: `--cor:${CORES[a] || "#6c757d"}` }, a)));
  $("#pTitulo").textContent = c.titulo;
  const sit = situacao(c);
  $("#pStatus").replaceChildren(blocoPrazo(c), el("span", { class: "status " + sit, style: "align-self:center" }, el("i", { class: "ponto" }),
    sit === "aberto" ? "Você já pode se inscrever" : sit === "banca" ? "Banca contratada – edital deve sair em breve (ainda sem datas)" : sit === "confirmado" ? "Concurso confirmado – ainda não tem edital nem datas" : "Edital publicado – inscrições ainda não abriram"));
  if (c.fase) { abrirPainelConfirmado(c); return; }

  const bInsc = el("button", { class: "principal" }, svg(IC.link, 15), "Ir para a inscrição");
  if (c.linkInscricao) bInsc.addEventListener("click", () => abrirLink(c.linkInscricao)); else bInsc.disabled = true;
  const bEd = el("button", {}, svg(IC.prova, 15), "Ver edital");
  if (c.linkEdital) bEd.addEventListener("click", () => abrirLink(c.linkEdital)); else bEd.disabled = true;
  const bBanca = el("button", {}, svg(IC.banca, 15), "Site da banca");
  if (c.siteBanca) bBanca.addEventListener("click", () => abrirLink(c.siteBanca)); else bBanca.disabled = true;
  $("#pBotoes").replaceChildren(bInsc, bEd, bBanca);
  const v = c.verificacao || {};
  const st = v.status || "sem_site";
  const caixa = $("#pVerif");
  caixa.className = "caixa-verif " + st;
  caixa.replaceChildren(el("span", { class: "selo " + st }, svg((SELOS[st] || SELOS.sem_site)[1], 12), (SELOS[st] || SELOS.sem_site)[0]),
    el("div", {}, v.texto || "Não foi possível conferir este concurso no site da banca.", v.url ? el("div", { style: "margin-top:4px" }, link(v.url, "Abrir no site da banca")) : null));
  if (window.montarFalta) window.montarFalta(c);
  desenharResumo(c);

  const periodo = () => {
    if (!c.inscInicio && !c.inscFim) return falta();
    const partes = [];
    if (c.inscInicio) partes.push("de " + fmtLongo(c.inscInicio));
    if (c.inscFim) partes.push("até " + fmtLongo(c.inscFim));
    const s = el("span", {}, partes.join(" "));
    if (!c.inscInicio) s.append(el("small", {}, "Data de abertura não informada pelas fontes"));
    return s;
  };
  const ufs = c.estados && c.estados.length ? c.estados : (c.uf && c.uf !== "BR" ? [c.uf] : []);
  const linhas = [
    ["Órgão / instituição", IC.orgao, c.orgao || c.titulo],
    ["Banca organizadora", IC.banca, c.banca],
    ["Situação", IC.info, sit === "aberto" ? "Inscrições abertas" : "Edital publicado (inscrições em breve)"],
    ["Período de inscrição", IC.cal, periodo()],
    ["Data da prova", IC.prova, c.prova ? el("span", {}, fmtLongo(c.prova), c.provaTexto && !/^\d/.test(c.provaTexto) ? el("small", {}, c.provaTexto) : null) : null],
    ["Tipo de prova", IC.modo, c.modalidade ? el("span", {}, c.modalidade,
      c.modalidadeFonte
        ? el("small", {}, (c.modalidadeFonte === "edital-ia" ? "Lido no edital com ajuda da IA" : "Lido no edital") + (c.modalidadeTrecho ? `: “${c.modalidadeTrecho}”` : ""))
        : el("small", {}, "Estimado pela notícia; o edital ainda não foi lido (as etapas aparecem abaixo quando for)")) : null],
    ["Escolaridade exigida", IC.escola, c.niveis && c.niveis.length ? el("span", {}, c.niveis.join(", "), c.nivelInferido ? el("small", {}, "Estimado pelos cargos citados; confirme no edital") : null) : null],
    ["Vagas", IC.vagas, c.vagas],
    ["Salário", IC.dinheiro, c.salario],
    ["Taxa de inscrição", IC.taxa, c.taxa],
    ["Cargos", IC.cargo, c.cargos && c.cargos.length ? c.cargos.join(", ") : null],
    ["Áreas", IC.area, (c.areas || []).join(", ")],
    ["Estado(s)", IC.local, ufs.length ? ufs.map((u) => NOMES_UF[u] || u).join(", ") : null],
    ["Abrangência", IC.local, c.abrangencia ? el("span", {}, textoAbrang(c), el("small", {}, DICA_ABRANG[c.abrangencia] || "")) : null],
    ["Município(s)", IC.local, c.cidades && c.cidades.length ? c.cidades.join(", ") : null],
    ["Cidades com vagas (edital)", IC.local, (c.cidadesVaga || []).length ? el("span", {}, nomesCid(c.cidadesVaga), el("small", {}, "Lidas no edital; a lista completa pode estar em anexo")) : null],
    ["Cidades de prova (edital)", IC.local, (c.cidadesProva || []).length ? nomesCid(c.cidadesProva) : null],
    ["Link de inscrição", IC.link, c.linkInscricao ? el("span", {}, link(c.linkInscricao), c.linkInscricao === c.siteBanca ? el("small", {}, "Página da banca – procure este concurso na lista de inscrições abertas") : null) : null],
    ["Edital", IC.prova, c.linkEdital ? link(c.linkEdital) : null],
    ["Site da banca", IC.banca, c.siteBanca ? link(c.siteBanca) : null],
  ];
  const campoDe = { "Banca organizadora": "banca", "Período de inscrição": "inscFim", "Data da prova": "prova", "Escolaridade exigida": "niveis", "Vagas": "vagas", "Salário": "salario", "Taxa de inscrição": "taxa", "Link de inscrição": "linkInscricao", "Edital": "linkEdital" };
  const campoEdital = { "Escolaridade exigida": "niveis", "Taxa de inscrição": "taxa", "Cargos": "cargos" };
  const marcaEdital = (rot) => {
    const k = campoEdital[rot];
    const tr = k && (c.doEdital || {})[k];
    if (tr === undefined || tr === null) return null;
    const t = el("span", { class: "do-edital", title: tr ? "Lido no edital: “" + tr + "”" : "Lido no edital" }, "lido no edital");
    if (c.editalPDF) t.addEventListener("click", () => abrirLink(c.editalPDF));
    return t;
  };
  const marcaIA = (rot) => {
    const ia = c.ia || {};
    const k = campoDe[rot];
    const f = k && (ia[k] || (k === "inscFim" && ia.inscInicio));
    if (!f) return null;
    const t = el("span", { class: "via-ia", title: "Preenchido com ajuda da IA a partir de: " + f }, "via IA");
    t.addEventListener("click", () => abrirLink(f));
    return t;
  };
  const opcionais = new Set(["Cidades com vagas (edital)", "Cidades de prova (edital)", "Município(s)"]);
  $("#pFicha").replaceChildren(...linhas.filter(([rot, , v]) => v != null || !opcionais.has(rot) || (rot === "Município(s)" && !(c.cidadesVaga || []).length && c.abrangencia === "Municipal")).map(([rot, ic, v]) =>
    el("div", { class: "linha" }, el("dt", {}, svg(ic, 14), rot), el("dd", {}, v === null || v === undefined || v === "" ? falta() : v, marcaIA(rot), marcaEdital(rot)))));
  $("#pDesc").textContent = c.descricao || "";
  $("#pDescTit").hidden = !c.descricao;
  desenharEtapas(c);
  $("#pFontes").replaceChildren(...(c.fontes || []).map((f) => el("li", {}, el("b", {}, f.nome + ": "), link(f.url))));
  p.classList.add("ativo");
  p.setAttribute("aria-hidden", "false");
  $("#fundoPainel").classList.add("ativo");
  p.querySelector(".painel-corpo").scrollTop = 0;
}
const IC_ETAPA = '<path fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" d="M5 6h14M5 12h14M5 18h9"/>';
function corModal(m) {
  if (!m) return "";
  if (/online/i.test(m) && !/envio/i.test(m)) return "on";
  if (/presencial/i.test(m)) return "pres";
  return "doc";
}
let infoEditais = {};
async function desenharEtapas(c) {
  const box = $("#pEtapas");
  const etapas = c.etapas || [];
  if (etapas.length) {
    const tab = el("table", { class: "etapas" },
      el("thead", {}, el("tr", {}, el("th", {}, "Etapa"), el("th", {}, "Como funciona"), el("th", {}, "Caráter"), el("th", { class: "num" }, "Pontuação"))),
      el("tbody", {}, etapas.map((e, i) => el("tr", {},
        el("td", {}, el("b", {}, `${i + 1}. ${e.nome}`)),
        el("td", {}, e.modalidade ? el("span", { class: "modal-etapa " + corModal(e.modalidade) }, e.modalidade) : el("span", { class: "falta" }, "não informado"), e.detalhe ? el("div", { class: "det" }, e.detalhe) : null),
        el("td", {}, e.carater || "—"),
        el("td", { class: "num" }, e.pontos || "—")))));
    const fonte = el("div", { class: "fonte-etapas" }, c.modalidadeFonte === "edital-ia" ? "Lido no edital com ajuda da IA (cada etapa conferida com um trecho do edital). " : "Lido automaticamente no edital. ",
      c.editalPDF ? link(c.editalPDF, "Abrir o edital") : null, " · Confirme sempre no edital oficial.");
    box.replaceChildren(tab, fonte);
  } else {
    try { infoEditais = await (await fetch("/api/editais")).json(); } catch {}
    const inf = infoEditais[c.id];
    const txt = inf && inf.erro ? inf.erro : "O edital deste concurso ainda está na fila de leitura. As etapas aparecem aqui quando ele for lido.";
    box.replaceChildren(el("div", { class: "etapas-vazio" }, el("div", {}, txt), inf && inf.pdf ? el("div", { style: "margin-top:4px" }, link(inf.pdf, "Abrir o edital")) : null));
  }
  if (window.botaoEtapasIA) window.botaoEtapasIA(c, box);
}

function fecharPainel() {
  $("#painel").classList.remove("ativo");
  $("#painel").setAttribute("aria-hidden", "true");
  $("#fundoPainel").classList.remove("ativo");
}

// ---------- atualização ----------
let monitorando = false;
let versaoVista = -1;
async function monitorar() {
  if (monitorando) return;
  monitorando = true;
  const btn = $("#btnAtualizar");
  let estava = false;
  while (true) {
    let st;
    try { st = await (await fetch("/api/status")).json(); } catch { await esperar(1500); continue; }
    if (st.atualizando) {
      estava = true;
      if (versaoVista !== -1 && st.versaoBase !== versaoVista) { versaoVista = st.versaoBase; await carregar(); }
      versaoVista = st.versaoBase;
      btn.disabled = true; btn.classList.add("girando"); btn.querySelector("span").textContent = "Buscando…";
      $("#barra").classList.add("ativa");
      $("#avisoProg").classList.add("ativo");
      $("#avisoProg").textContent = (st.progresso || "Buscando concursos…") + (dados.parcial
        ? "  ·  Lista parcial: os concursos vão aparecendo conforme cada site termina."
        : dados.concursos.length ? "  ·  Você pode continuar usando a lista enquanto isso." : "  ·  A primeira busca leva alguns minutos; a lista aparece aos poucos.");
    } else {
      btn.disabled = false; btn.classList.remove("girando"); btn.querySelector("span").textContent = "Atualizar";
      $("#barra").classList.remove("ativa");
      if (st.progresso) { $("#avisoProg").textContent = st.progresso; $("#avisoProg").classList.add("ativo"); }
      else $("#avisoProg").classList.remove("ativo");
      if (estava) { await carregar(); if (window.iaAposAtualizar) window.iaAposAtualizar(); }
      break;
    }
    await esperar(1200);
  }
  monitorando = false;
}
const esperar = (ms) => new Promise((r) => setTimeout(r, ms));

// leitura dos editais em segundo plano: mostra o andamento e atualiza a lista aos poucos
let versaoEditais = -1;
async function acompanharEditais() {
  let st;
  try { st = await (await fetch("/api/status")).json(); } catch { return; }
  const ed = st.editais || {};
  const aviso = $("#avisoProg");
  if (!st.atualizando) {
    if (ed.rodando) {
      aviso.classList.add("ativo");
      aviso.textContent = `Lendo os editais para identificar etapas e tipo de prova: ${ed.feitos} de ${ed.total}  ·  A lista continua disponível; cada edital é lido uma vez só.`;
    } else if (aviso.textContent.startsWith("Lendo os editais")) {
      aviso.classList.remove("ativo");
    }
  }
  if (versaoEditais !== -1 && st.versaoBase !== versaoEditais && !st.atualizando) await carregar();
  versaoEditais = st.versaoBase;
}
setInterval(acompanharEditais, 4000);

// ---------- eventos ----------
function ligar() {
  $("#btnFiltrar").addEventListener("click", aplicar);
  $("#fBusca").addEventListener("keydown", (e) => { if (e.key === "Enter") aplicar(); });
  ["#fBusca", "#fCidade", "#fPosso", "#fConferido", "#fSemNivel", "#fBanca", "#fSalario", "#fIncluirAmplos", "#fIncluirProva"].forEach((s) => $(s).addEventListener("input", marcarPendente));
  $("#fEstado").addEventListener("change", () => { $("#fRegiao").value = ""; montarRegioes(); montarCidades(); marcarPendente(); });
  $("#fRegiao").addEventListener("change", () => { montarCidades(); $("#fCidade").value = ""; marcarPendente(); });
  $("#btnAjudaBusca").addEventListener("click", () => { const b = $("#ajudaBusca"); b.hidden = !b.hidden; $("#btnAjudaBusca").classList.toggle("ativo", !b.hidden); });
  $("#fOrdem").addEventListener("change", aplicar);
  document.querySelectorAll("#fSituacao button").forEach((b) => b.addEventListener("click", () => {
    document.querySelectorAll("#fSituacao button").forEach((x) => x.classList.remove("ativo"));
    b.classList.add("ativo"); filtro.situacao = b.dataset.v; marcarPendente();
  }));
  const chips = (sel, set) => document.querySelectorAll(sel + " button").forEach((b) => b.addEventListener("click", () => { alternar(set, b.dataset.v); b.classList.toggle("ativo"); marcarPendente(); }));
  chips("#fNivel", filtro.niveis);
  chips("#fModal", filtro.modal);
  chips("#fAbrang", filtro.abrang);
  $("#btnLimpar").addEventListener("click", () => {
    $("#fBusca").value = ""; $("#fEstado").value = ""; montarRegioes(); montarCidades(); $("#fCidade").value = "";
    $("#fPosso").checked = false; $("#fConferido").checked = false; $("#fSemNivel").checked = true; $("#fBanca").value = ""; $("#fSalario").value = "0";
    filtro.situacao = ""; filtro.niveis.clear(); filtro.modal.clear(); filtro.areas.clear(); filtro.abrang.clear(); $("#fIncluirAmplos").checked = true; $("#fIncluirProva").checked = false;
    document.querySelectorAll(".chips button, #fSituacao button").forEach((b) => b.classList.remove("ativo"));
    document.querySelector('#fSituacao button[data-v=""]').classList.add("ativo");
    aplicar();
  });
  $("#btnAtualizar").addEventListener("click", async () => { await fetch("/api/atualizar"); setTimeout(monitorar, 300); });
  $("#btnFechar").addEventListener("click", fecharPainel);
  $("#fundoPainel").addEventListener("click", fecharPainel);
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") fecharPainel(); });
  $("#btnTema").addEventListener("click", () => {
    const novo = document.documentElement.dataset.tema === "escuro" ? "claro" : "escuro";
    document.documentElement.dataset.tema = novo;
    try { localStorage.setItem("tema", novo); } catch {}
  });
}

window.RC = { get dados() { return dados; }, get filtrados() { return filtrados; }, abrirPainel, carregar, abrirLink, el, svg, $, fmt, situacao, aplicar, link };

(function iniciar() {
  try {
    const t = localStorage.getItem("tema") || (matchMedia("(prefers-color-scheme: dark)").matches ? "escuro" : "claro");
    document.documentElement.dataset.tema = t;
  } catch {}
  ligar();
  desenharLista();
  carregar().then(monitorar);
  setInterval(() => fetch("/api/ping").catch(() => {}), 5000);
  addEventListener("pagehide", () => { try { navigator.sendBeacon("/api/fechar"); } catch {} });
  fetch("/api/ping").catch(() => {});
  // verifica a cada 2 minutos se há atualização automática em andamento
  setInterval(monitorar, 120000);
})();


// ---------- pesquisa estilo Google ----------
// técnico enfermagem      -> as duas palavras (E implícito; "E"/"AND"/"&" também funcionam)
// professor OU pedagogo   -> uma ou outra ("OU", "OR" ou "|")
// -estágio                -> exclui
// "nível superior"        -> frase exata
// (ti OU sistemas) -est*  -> parênteses e prefixo com *
// banca:fcc cargo:"analista de ti" orgao: cidade: area: uf:
// As palavras valem pelo COMEÇO da palavra: "prof" acha "professor", "pm" não acha "empresa".
// Palavras de até 3 letras valem só inteiras ("ti" não acha "titular"); com * viram começo ("ti*").
const CAMPOS_BUSCA = { banca: "banca", cargo: "cargo", cargos: "cargo", orgao: "orgao", cidade: "cidade", municipio: "cidade", area: "area", uf: "uf", estado: "uf", titulo: "titulo", nivel: "nivel" };

function normBusca(s) {
  return " " + semAcento(s).replace(/[^a-z0-9]+/g, " ").trim() + " ";
}
// siglas comuns: "tribunal regional" acha "TRT 5 BA", "policia militar" acha "PM SP" e vice-versa
const SIGLAS_BUSCA = {
  trt: "tribunal regional do trabalho", trf: "tribunal regional federal", tre: "tribunal regional eleitoral", tj: "tribunal de justica",
  tjm: "tribunal de justica militar", tce: "tribunal de contas do estado", tcm: "tribunal de contas do municipio", tcu: "tribunal de contas da uniao",
  stj: "superior tribunal de justica", stf: "supremo tribunal federal", tst: "tribunal superior do trabalho", tse: "tribunal superior eleitoral",
  mp: "ministerio publico", mpe: "ministerio publico estadual", mpf: "ministerio publico federal", mpt: "ministerio publico do trabalho", mpu: "ministerio publico da uniao",
  dpe: "defensoria publica", dpu: "defensoria publica da uniao", pge: "procuradoria geral do estado", pgm: "procuradoria geral do municipio", agu: "advocacia geral da uniao",
  pm: "policia militar", pc: "policia civil", pf: "policia federal", prf: "policia rodoviaria federal", pp: "policia penal", cbm: "corpo de bombeiros militar",
  gcm: "guarda civil municipal", gm: "guarda municipal", inss: "instituto nacional do seguro social", ibge: "instituto brasileiro de geografia e estatistica",
  sefaz: "secretaria da fazenda", seduc: "secretaria de educacao", detran: "departamento de transito", saae: "servico autonomo de agua e esgoto",
  ebserh: "empresa brasileira de servicos hospitalares", bb: "banco do brasil", cef: "caixa economica federal", bacen: "banco central",
  if: "instituto federal", uf: "universidade federal", ti: "tecnologia da informacao", acs: "agente comunitario de saude", ace: "agente de combate as endemias",
};
const EXPANSOES_BUSCA = Object.entries(SIGLAS_BUSCA).map(([sg, ext]) => [new RegExp(`(^| )${sg}( |\\d|$)`), ext, new RegExp(`(^| )${ext}( |$)`), sg]);
function comSiglas(t) {
  let extra = "";
  EXPANSOES_BUSCA.forEach(([reSg, ext, reExt, sg]) => {
    if (reSg.test(t)) extra += " " + ext;
    else if (reExt.test(t)) extra += " " + sg;
  });
  return extra ? t + extra + " " : t;
}
function camposBusca(c) {
  if (c._campos) return c._campos;
  const cargos = [...(c.cargos || []), ...(c.cargosInfo || []).map((x) => x.nome + " " + (x.area || ""))].join(" | ");
  const cidades = [...(c.cidades || []), ...(c.cidadesVaga || []).map((x) => x.nome), ...(c.cidadesProva || []).map((x) => x.nome)].join(" | ");
  const ufs = [...ufsDe(c), ...(c.estados || [])].map((u) => u + " " + (NOMES_UF[u] || "")).join(" ");
  const f = {
    titulo: normBusca(c.titulo),
    banca: normBusca(c.banca),
    cargo: normBusca(cargos),
    orgao: comSiglas(normBusca((c.orgao || "") + " " + c.titulo)),
    cidade: normBusca(cidades),
    area: normBusca((c.areas || []).join(" | ")),
    uf: normBusca(ufs),
    nivel: normBusca((c.niveis || []).join(" ")),
  };
  f.tudo = comSiglas(normBusca([c.titulo, c.orgao, c.banca, cargos, cidades, (c.areas || []).join(" "), (c.niveis || []).join(" "), ufs, c.descricao, c.faseTexto].join(" | ")));
  c._campos = f;
  return f;
}

function compilarBusca(q) {
  q = (q || "").trim();
  if (!q) return null;
  // "-(" nega o grupo inteiro
  q = q.replace(/(^|\s)-\(/g, "$1 \u0001 (");
  // 1) separa em pedaços: ( ) "frase" -palavra campo:valor OU E
  const toks = [];
  const re = /\s*(?:(\()|(\))|(\u0001)|(-)?(?:([\p{L}]+):)?(?:"([^"]*)"?|([^\s()"\u0001]+)))/uy;
  let m;
  while (re.lastIndex < q.length && (m = re.exec(q))) {
    if (m[1]) { toks.push({ t: "(" }); continue; }
    if (m[2]) { toks.push({ t: ")" }); continue; }
    if (m[3]) { toks.push({ t: "NAO" }); continue; }
    const neg = !!m[4];
    const campo = m[5] ? CAMPOS_BUSCA[semAcento(m[5])] : null;
    let palavra = m[6] !== undefined ? m[6] : (m[7] || "");
    if (m[5] && !campo) palavra = m[5] + " " + palavra; // "abc:" que não é campo vale como texto
    if (m[7] !== undefined && !m[5] && !neg) {
      const k = m[7].toLowerCase();
      if (k === "ou" || k === "or" || k === "|") { toks.push({ t: "OU" }); continue; }
      if (k === "e" || k === "and" || k === "&" || k === "+") { toks.push({ t: "E" }); continue; }
    }
    toks.push({ t: "termo", neg, campo, texto: palavra.replace(/\*/g, ""), prefixo: /\*$/.test(palavra) });
  }
  let i = 0, erro = "";
  // cada palavra vale pelo COMEÇO da palavra no texto; frase = palavras seguidas
  const termo = (tk) => {
    const txt = normBusca(tk.texto).trim();
    if (!txt) return () => true;
    // palavra curta ("ti", "pm", "mp") só vale inteira, a não ser com * ("ti*")
    const agulha = " " + txt + (txt.length <= 3 && !tk.prefixo ? " " : "");
    const f = (campos) => (tk.campo ? campos[tk.campo] : campos.tudo).includes(agulha);
    return tk.neg ? (c) => !f(c) : f;
  };
  // gramática igual à do Google: o OU liga mais forte que o E
  //   "enfermeiro OU enfermagem -tecnico" = (enfermeiro OU enfermagem) E NÃO tecnico
  //   e  := ou (E? ou)*      ou := un (OU un)*      un := NÃO un | ( e ) | termo
  const parseE = () => {
    const partes = [];
    while (i < toks.length && toks[i].t !== ")") {
      if (toks[i].t === "E" || toks[i].t === "OU") { i++; continue; } // OU solto no começo: ignora
      partes.push(parseOu());
    }
    if (!partes.length) return () => true;
    return partes.length === 1 ? partes[0] : (c) => partes.every((p) => p(c));
  };
  const parseOu = () => {
    const partes = [parseUn()];
    while (i < toks.length && toks[i].t === "OU") {
      i++;
      if (i >= toks.length || toks[i].t === ")" || toks[i].t === "E" || toks[i].t === "OU") break;
      partes.push(parseUn());
    }
    return partes.length === 1 ? partes[0] : (c) => partes.some((p) => p(c));
  };
  const parseUn = () => {
    const tk = toks[i++];
    if (tk.t === "NAO") { if (i >= toks.length) return () => true; const p = parseUn(); return (c) => !p(c); }
    if (tk.t === "(") {
      const p = parseE();
      if (toks[i] && toks[i].t === ")") i++; else erro = "Faltou fechar um parêntese – a pesquisa foi feita assim mesmo.";
      return p;
    }
    return termo(tk);
  };
  let teste = parseE();
  while (i < toks.length) { // ")" sobrando
    erro = "Parêntese fechado sem abrir – foi ignorado."; i++;
    const resto = parseE(); const antes = teste; teste = (c) => antes(c) && resto(c);
  }
  return { teste, erro };
}
