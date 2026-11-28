package main

// Leitor simples de texto de PDF (sem bibliotecas externas).
// Suporta: objetos comuns e em "object streams", FlateDecode, fontes simples
// (WinAnsi) e fontes Type0/Identity-H com tabela ToUnicode — o caso dos editais
// gerados pelo Word, LibreOffice e pela maioria dos sistemas das bancas.

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

type objPDF struct {
	dict   string
	stream []byte
}

type docPDF struct {
	objs map[int]*objPDF
}

var (
	reObj    = regexp.MustCompile(`(?s)(\d+)\s+0\s+obj\b(.*?)endobj`)
	reRef    = regexp.MustCompile(`^\s*(\d+)\s+0\s+R`)
	reLength = regexp.MustCompile(`/Length\s+(\d+)(\s+0\s+R)?`)
)

func lerPDF(dados []byte) *docPDF {
	d := &docPDF{objs: map[int]*objPDF{}}
	for _, m := range reObj.FindAllSubmatchIndex(dados, -1) {
		n, _ := strconv.Atoi(string(dados[m[2]:m[3]]))
		corpo := dados[m[4]:m[5]]
		o := &objPDF{}
		if i := bytes.Index(corpo, []byte("stream")); i >= 0 && bytes.Contains(corpo[:i], []byte("<<")) {
			o.dict = string(corpo[:i])
			ini := i + len("stream")
			if ini < len(corpo) && corpo[ini] == '\r' {
				ini++
			}
			if ini < len(corpo) && corpo[ini] == '\n' {
				ini++
			}
			fim := bytes.LastIndex(corpo, []byte("endstream"))
			if fim > ini {
				o.stream = corpo[ini:fim]
			}
		} else {
			o.dict = string(corpo)
		}
		d.objs[n] = o
	}
	// objetos dentro de object streams
	for _, o := range d.objs {
		if !strings.Contains(o.dict, "/ObjStm") {
			continue
		}
		dec := d.decodificar(o)
		nn := numDict(o.dict, "/N")
		first := numDict(o.dict, "/First")
		if dec == nil || first <= 0 || first > len(dec) {
			continue
		}
		cab := strings.Fields(string(dec[:first]))
		type par struct{ num, off int }
		var ps []par
		for i := 0; i+1 < len(cab) && len(ps) < nn; i += 2 {
			a, _ := strconv.Atoi(cab[i])
			b, _ := strconv.Atoi(cab[i+1])
			ps = append(ps, par{a, b})
		}
		for i, p := range ps {
			ini := first + p.off
			fim := len(dec)
			if i+1 < len(ps) {
				fim = first + ps[i+1].off
			}
			if ini < 0 || ini > len(dec) || fim > len(dec) || fim < ini {
				continue
			}
			if _, existe := d.objs[p.num]; !existe {
				d.objs[p.num] = &objPDF{dict: string(dec[ini:fim])}
			}
		}
	}
	return d
}

func numDict(dict, chave string) int {
	re := regexp.MustCompile(regexp.QuoteMeta(chave) + `\s+(\d+)`)
	if m := re.FindStringSubmatch(dict); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

func (d *docPDF) decodificar(o *objPDF) []byte {
	if o.stream == nil {
		return nil
	}
	s := o.stream
	if m := reLength.FindStringSubmatch(o.dict); m != nil && m[2] == "" {
		if n, _ := strconv.Atoi(m[1]); n > 0 && n <= len(s) {
			s = s[:n]
		}
	}
	if strings.Contains(o.dict, "/FlateDecode") || strings.Contains(o.dict, "/Fl ") || strings.Contains(o.dict, "/Fl/") {
		r, err := zlib.NewReader(bytes.NewReader(s))
		if err != nil {
			return nil
		}
		b, _ := io.ReadAll(io.LimitReader(r, 30<<20))
		return b
	}
	if strings.Contains(o.dict, "/Filter") {
		return nil // outros filtros (imagens etc.) não interessam
	}
	return s
}

// resolver devolve o texto do valor: se for referência "N 0 R", busca o objeto.
func (d *docPDF) resolver(v string) (string, *objPDF) {
	if m := reRef.FindStringSubmatch(v); m != nil {
		n, _ := strconv.Atoi(m[1])
		if o := d.objs[n]; o != nil {
			return o.dict, o
		}
	}
	return v, nil
}

// valorChave pega o valor de uma chave num dicionário (ref, dict aninhado, array ou nome).
func valorChave(dict, chave string) string {
	i := strings.Index(dict, chave)
	for i >= 0 {
		depois := i + len(chave)
		if depois < len(dict) && (isLetra(dict[depois])) {
			j := strings.Index(dict[depois:], chave)
			if j < 0 {
				return ""
			}
			i = depois + j
			continue
		}
		break
	}
	if i < 0 {
		return ""
	}
	r := strings.TrimLeft(dict[i+len(chave):], " \r\n\t")
	if strings.HasPrefix(r, "<<") {
		prof := 0
		for k := 0; k+1 < len(r); k++ {
			if r[k] == '<' && r[k+1] == '<' {
				prof++
				k++
			} else if r[k] == '>' && r[k+1] == '>' {
				prof--
				k++
				if prof == 0 {
					return r[:k+1]
				}
			}
		}
		return r
	}
	if strings.HasPrefix(r, "[") {
		if k := strings.Index(r, "]"); k >= 0 {
			return r[:k+1]
		}
	}
	if m := reRef.FindString(r); m != "" {
		return m
	}
	f := regexp.MustCompile(`^/?[^\s/<>\[\]()]+`).FindString(r)
	return f
}

func isLetra(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// ---------- fontes ----------

type fontePDF struct {
	doisBytes bool
	mapa      map[int]string
}

var reBfchar = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
var reBfrange = regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(<[0-9A-Fa-f]+>|\[[^\]]*\])`)

func hexParaTexto(h string) string {
	var u []uint16
	for i := 0; i+4 <= len(h); i += 4 {
		v, _ := strconv.ParseUint(h[i:i+4], 16, 16)
		u = append(u, uint16(v))
	}
	if len(h)%4 != 0 && len(h) <= 2 {
		v, _ := strconv.ParseUint(h, 16, 16)
		return string(rune(v))
	}
	return string(utf16.Decode(u))
}

func lerCMap(cm string) map[int]string {
	m := map[int]string{}
	for _, bloco := range strings.Split(cm, "beginbfchar")[1:] {
		bloco = strings.Split(bloco, "endbfchar")[0]
		for _, x := range reBfchar.FindAllStringSubmatch(bloco, -1) {
			c, _ := strconv.ParseInt(x[1], 16, 32)
			m[int(c)] = hexParaTexto(x[2])
		}
	}
	for _, bloco := range strings.Split(cm, "beginbfrange")[1:] {
		bloco = strings.Split(bloco, "endbfrange")[0]
		for _, x := range reBfrange.FindAllStringSubmatch(bloco, -1) {
			a, _ := strconv.ParseInt(x[1], 16, 32)
			b, _ := strconv.ParseInt(x[2], 16, 32)
			if b-a > 5000 {
				continue
			}
			if strings.HasPrefix(x[3], "<") {
				base := strings.Trim(x[3], "<>")
				bv, _ := strconv.ParseInt(base, 16, 32)
				for c := a; c <= b; c++ {
					m[int(c)] = string(rune(bv + (c - a)))
				}
			} else {
				itens := regexp.MustCompile(`<([0-9A-Fa-f]+)>`).FindAllStringSubmatch(x[3], -1)
				for k, it := range itens {
					m[int(a)+k] = hexParaTexto(it[1])
				}
			}
		}
	}
	return m
}

var winAnsi = map[byte]rune{0x80: '€', 0x82: '‚', 0x84: '„', 0x85: '…', 0x91: '\'', 0x92: '\'', 0x93: '"', 0x94: '"', 0x95: '•', 0x96: '–', 0x97: '—', 0x99: '™'}

func (d *docPDF) fonte(dictFonte string) *fontePDF {
	f := &fontePDF{}
	if strings.Contains(dictFonte, "/Type0") || strings.Contains(dictFonte, "/Identity-H") {
		f.doisBytes = true
	}
	if tu := valorChave(dictFonte, "/ToUnicode"); tu != "" {
		if _, o := d.resolver(tu); o != nil {
			if b := d.decodificar(o); b != nil {
				f.mapa = lerCMap(string(b))
			}
		}
	}
	return f
}

func (f *fontePDF) texto(b []byte) string {
	var s strings.Builder
	if f.doisBytes {
		for i := 0; i+1 < len(b); i += 2 {
			c := int(b[i])<<8 | int(b[i+1])
			if t, ok := f.mapa[c]; ok {
				s.WriteString(t)
			}
		}
		return s.String()
	}
	for _, c := range b {
		if f.mapa != nil {
			if t, ok := f.mapa[int(c)]; ok {
				s.WriteString(t)
				continue
			}
		}
		if r, ok := winAnsi[c]; ok {
			s.WriteRune(r)
		} else {
			s.WriteRune(rune(c)) // Latin-1 / WinAnsi
		}
	}
	return s.String()
}

// ---------- páginas ----------

func (d *docPDF) paginas() []string {
	var raiz string
	for _, o := range d.objs {
		if strings.Contains(o.dict, "/Type/Catalog") || strings.Contains(o.dict, "/Type /Catalog") {
			raiz = valorChave(o.dict, "/Pages")
			break
		}
	}
	var out []string
	visto := map[string]bool{}
	var andar func(ref string, herdado string)
	andar = func(ref string, herdado string) {
		if visto[ref] || len(out) > 400 {
			return
		}
		visto[ref] = true
		dict, _ := d.resolver(ref)
		if r := valorChave(dict, "/Resources"); r != "" {
			herdado = r
		}
		if kids := valorChave(dict, "/Kids"); kids != "" {
			for _, m := range regexp.MustCompile(`(\d+)\s+0\s+R`).FindAllString(kids, -1) {
				andar(m, herdado)
			}
			return
		}
		out = append(out, d.textoPagina(dict, herdado))
	}
	if raiz != "" {
		andar(raiz, "")
	}
	return out
}

func (d *docPDF) textoPagina(dictPag, recursos string) string {
	recDict, _ := d.resolver(recursos)
	fontesDict, _ := d.resolver(valorChave(recDict, "/Font"))
	fontes := map[string]*fontePDF{}
	for _, m := range regexp.MustCompile(`/([A-Za-z0-9_.+-]+)\s+(\d+\s+0\s+R)`).FindAllStringSubmatch(fontesDict, -1) {
		fd, _ := d.resolver(m[2])
		fontes[m[1]] = d.fonte(fd)
	}
	cont := valorChave(dictPag, "/Contents")
	var dados []byte
	for _, r := range regexp.MustCompile(`(\d+)\s+0\s+R`).FindAllString(cont, -1) {
		if _, o := d.resolver(r); o != nil {
			dados = append(dados, d.decodificar(o)...)
			dados = append(dados, '\n')
		}
	}
	return interpretar(dados, fontes)
}

// interpretar percorre os operadores de texto do conteúdo da página.
func interpretar(c []byte, fontes map[string]*fontePDF) string {
	var out strings.Builder
	f := &fontePDF{}
	var pilha []string // operandos
	var strs [][]byte
	var nums []float64
	i := 0
	ultimoY := 0.0 // y da última linha escrita
	linhaY := 0.0  // y atual da matriz de texto
	novaLinha := func(y float64) {
		if out.Len() > 0 && (y-ultimoY > 2 || ultimoY-y > 2) {
			out.WriteString("\n")
		}
		ultimoY = y
	}
	for i < len(c) {
		ch := c[i]
		switch {
		case ch == '(':
			// string literal
			prof := 1
			var b []byte
			i++
			for i < len(c) && prof > 0 {
				x := c[i]
				if x == '\\' && i+1 < len(c) {
					i++
					e := c[i]
					switch e {
					case 'n':
						b = append(b, '\n')
					case 'r':
						b = append(b, '\r')
					case 't':
						b = append(b, '\t')
					case '(', ')', '\\':
						b = append(b, e)
					case '\r', '\n':
					default:
						if e >= '0' && e <= '7' {
							v := 0
							k := 0
							for k < 3 && i < len(c) && c[i] >= '0' && c[i] <= '7' {
								v = v*8 + int(c[i]-'0')
								i++
								k++
							}
							i--
							b = append(b, byte(v))
						} else {
							b = append(b, e)
						}
					}
				} else if x == '(' {
					prof++
					b = append(b, x)
				} else if x == ')' {
					prof--
					if prof > 0 {
						b = append(b, x)
					}
				} else {
					b = append(b, x)
				}
				i++
			}
			strs = append(strs, b)
			continue
		case ch == '<' && i+1 < len(c) && c[i+1] != '<':
			j := bytes.IndexByte(c[i:], '>')
			if j < 0 {
				i = len(c)
				continue
			}
			hx := strings.Map(func(r rune) rune {
				if strings.ContainsRune("0123456789abcdefABCDEF", r) {
					return r
				}
				return -1
			}, string(c[i+1:i+j]))
			if len(hx)%2 == 1 {
				hx += "0"
			}
			var b []byte
			for k := 0; k+1 < len(hx); k += 2 {
				v, _ := strconv.ParseUint(hx[k:k+2], 16, 8)
				b = append(b, byte(v))
			}
			strs = append(strs, b)
			i += j + 1
			continue
		case ch == '[' || ch == ']':
			if ch == '[' {
				strs = nil
				nums = nil
			}
			i++
			continue
		case ch == '%':
			for i < len(c) && c[i] != '\n' && c[i] != '\r' {
				i++
			}
			continue
		case ch == ' ' || ch == '\n' || ch == '\r' || ch == '\t' || ch == '\f':
			i++
			continue
		}
		// token
		j := i
		for j < len(c) && !strings.ContainsRune(" \n\r\t\f()<>[]/%", rune(c[j])) {
			j++
		}
		if j == i {
			if c[i] == '/' {
				j = i + 1
				for j < len(c) && !strings.ContainsRune(" \n\r\t\f()<>[]/%", rune(c[j])) {
					j++
				}
				pilha = append(pilha, string(c[i:j]))
				i = j
				continue
			}
			i++
			continue
		}
		tok := string(c[i:j])
		i = j
		if v, err := strconv.ParseFloat(tok, 64); err == nil {
			pilha = append(pilha, tok)
			nums = append(nums, v)
			if len(strs) > 0 && v < -180 {
				strs = append(strs, []byte{0}) // espaço grande no TJ
			}
			continue
		}
		switch tok {
		case "Tf":
			for k := len(pilha) - 1; k >= 0; k-- {
				if strings.HasPrefix(pilha[k], "/") {
					if fo, ok := fontes[pilha[k][1:]]; ok {
						f = fo
					} else {
						f = &fontePDF{}
					}
					break
				}
			}
		case "Tj", "'", "\"", "TJ":
			if tok == "'" || tok == "\"" {
				linhaY -= 12
			}
			novaLinha(linhaY)
			for _, s := range strs {
				if len(s) == 1 && s[0] == 0 {
					out.WriteString(" ")
					continue
				}
				out.WriteString(f.texto(s))
			}
		case "Td", "TD":
			if len(nums) >= 2 {
				linhaY += nums[len(nums)-1]
			}
		case "Tm":
			if len(nums) >= 6 {
				linhaY = nums[len(nums)-1]
			}
		case "T*":
			linhaY -= 12
		case "BT":
			// o Word abre um bloco de texto por trecho; a posição vem do Tm/Td seguinte
		}
		pilha = pilha[:0]
		strs = nil
		nums = nil
	}
	return out.String()
}

// textoDoPDF devolve o texto de todas as páginas.
func textoDoPDF(dados []byte) string {
	if !bytes.HasPrefix(bytes.TrimLeft(dados, " \r\n\t"), []byte("%PDF")) {
		return ""
	}
	d := lerPDF(dados)
	pgs := d.paginas()
	var b strings.Builder
	for _, p := range pgs {
		b.WriteString(p)
		b.WriteString("\n\f\n")
	}
	t := b.String()
	// junta linhas quebradas e limpa espaços
	t = regexp.MustCompile(`[ \t]+`).ReplaceAllString(t, " ")
	t = regexp.MustCompile(`\n\s*\n+`).ReplaceAllString(t, "\n")
	return t
}

var _ = sort.Strings
