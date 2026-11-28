// Coloca o ícone e as informações de versão no RadarConcursos.exe (opcional: o programa funciona sem isso).
// Uso: node icone.cjs <caminho do RadarConcursos.exe> <versão, ex.: 1.5.1>
// Precisa uma vez:  npm install   (dentro desta pasta)
const ResEdit = require('resedit');
const PE = require('pe-library');
const fs = require('fs');
const path = require('path');

const arqExe = process.argv[2];
const versao = (process.argv[3] || '1.0.0').split('.').map((n) => parseInt(n, 10) || 0);
while (versao.length < 4) versao.push(0);
if (!arqExe || !fs.existsSync(arqExe)) {
  console.error('Informe o caminho do .exe. Ex.: node icone.cjs ../../saida/RadarConcursos.exe 1.5.1');
  process.exit(1);
}
const exe = PE.NtExecutable.from(fs.readFileSync(arqExe), { ignoreCert: true });
const res = PE.NtExecutableResource.from(exe);
const ico = ResEdit.Data.IconFile.from(fs.readFileSync(path.join(__dirname, 'icone.ico')));
ResEdit.Resource.IconGroupEntry.replaceIconsForResource(res.entries, 1, 1046, ico.icons.map((i) => i.data));
const vi = ResEdit.Resource.VersionInfo.createEmpty();
vi.setFileVersion(versao[0], versao[1], versao[2], versao[3], 1046);
vi.setProductVersion(versao[0], versao[1], versao[2], versao[3], 1046);
vi.setStringValues({ lang: 1046, codepage: 1200 }, {
  FileDescription: 'Radar de Concursos', ProductName: 'Radar de Concursos', CompanyName: 'Radar de Concursos',
  OriginalFilename: 'RadarConcursos.exe', LegalCopyright: 'Uso pessoal',
});
vi.outputToResourceEntries(res.entries);
res.outputResource(exe);
fs.writeFileSync(arqExe, Buffer.from(exe.generate()));
console.log('Ícone e versão aplicados em', arqExe);
