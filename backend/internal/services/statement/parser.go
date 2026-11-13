// Package statement lê extratos bancários (OFX e CSV), normaliza as descrições
// e sugere como cada linha deve virar lançamento no Hi-Finance.
package statement

import (
	"bytes"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Transacao é uma linha lida do extrato, antes de qualquer sugestão.
type Transacao struct {
	Chave         string
	Data          string // YYYY-MM-DD
	ValorCentavos int64  // negativo = saída
	Descricao     string
}

// Extrato é o resultado da leitura de um arquivo.
type Extrato struct {
	Formato            string
	Banco              string
	Conta              string
	PeriodoInicio      string
	PeriodoFim         string
	SaldoFinalCentavos *int64
	Transacoes         []Transacao
}

var bancosPorCodigo = map[string]string{
	"260": "Nubank", "1": "Banco do Brasil", "341": "Itaú", "237": "Bradesco",
	"33": "Santander", "104": "Caixa", "77": "Inter", "336": "C6 Bank",
	"323": "Mercado Pago", "290": "PagBank", "380": "PicPay", "212": "Banco Original",
	"748": "Sicredi", "756": "Sicoob",
}

// Ler detecta o formato pelo conteúdo/extensão e devolve o extrato.
func Ler(nomeArquivo string, dados []byte) (*Extrato, error) {
	texto := paraUTF8(dados)
	texto = strings.TrimPrefix(texto, "\ufeff")
	ext := strings.ToLower(filepath.Ext(nomeArquivo))

	var (
		ex  *Extrato
		err error
	)
	upper := strings.ToUpper(texto)
	switch {
	case ext == ".ofx" || strings.Contains(upper, "<OFX>") || strings.HasPrefix(strings.TrimSpace(upper), "OFXHEADER"):
		ex, err = lerOFX(texto)
	case ext == ".csv" || ext == ".txt":
		ex, err = lerCSV(texto)
	default:
		return nil, errors.New("formato não suportado: envie um arquivo .ofx ou .csv")
	}
	if err != nil {
		return nil, err
	}
	if len(ex.Transacoes) == 0 {
		return nil, errors.New("nenhuma transação encontrada no arquivo")
	}

	// Nubank: NU_<conta>_<inicio>_<fim>.csv
	if m := regexp.MustCompile(`(?i)^NU_(\d+)_`).FindStringSubmatch(filepath.Base(nomeArquivo)); m != nil {
		if ex.Banco == "" {
			ex.Banco = "Nubank"
		}
		if ex.Conta == "" {
			ex.Conta = m[1]
		}
	}

	garantirChavesUnicas(ex.Transacoes)
	preencherPeriodo(ex)
	return ex, nil
}

// ---------- OFX ----------

var (
	reLedger = regexp.MustCompile(`(?is)<LEDGERBAL>(.*?)</LEDGERBAL>`)
)

func tagOFX(bloco, tag string) string {
	re := regexp.MustCompile(`(?i)<` + tag + `>([^<\r\n]*)`)
	if m := re.FindStringSubmatch(bloco); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func lerOFX(texto string) (*Extrato, error) {
	ext := &Extrato{Formato: "ofx"}

	codigo := strings.TrimLeft(tagOFX(texto, "BANKID"), "0")
	if nome, ok := bancosPorCodigo[codigo]; ok {
		ext.Banco = nome
	} else if org := tagOFX(texto, "ORG"); org != "" {
		ext.Banco = org
	}
	ext.Conta = somenteDigitos(tagOFX(texto, "ACCTID"))
	ext.PeriodoInicio = dataOFX(tagOFX(texto, "DTSTART"))
	ext.PeriodoFim = dataOFX(tagOFX(texto, "DTEND"))

	if m := reLedger.FindStringSubmatch(texto); m != nil {
		if v, err := ParseValor(tagOFX(m[1], "BALAMT"), true); err == nil {
			ext.SaldoFinalCentavos = &v
		}
	}

	// Os blocos podem não ter tag de fechamento (SGML), então recortamos manualmente.
	partes := regexp.MustCompile(`(?i)<STMTTRN>`).Split(texto, -1)
	for _, bloco := range partes[1:] {
		if i := strings.Index(strings.ToUpper(bloco), "</BANKTRANLIST>"); i >= 0 {
			bloco = bloco[:i]
		}
		data := dataOFX(tagOFX(bloco, "DTPOSTED"))
		valor, err := ParseValor(tagOFX(bloco, "TRNAMT"), true)
		if data == "" || err != nil {
			continue
		}
		desc := tagOFX(bloco, "MEMO")
		if nome := tagOFX(bloco, "NAME"); nome != "" && !strings.Contains(strings.ToUpper(desc), strings.ToUpper(nome)) {
			if desc == "" {
				desc = nome
			} else {
				desc = nome + " - " + desc
			}
		}
		desc = desfazerEntidades(desc)
		t := Transacao{Data: data, ValorCentavos: valor, Descricao: desc}
		if id := tagOFX(bloco, "FITID"); id != "" {
			t.Chave = "id:" + id
		}
		ext.Transacoes = append(ext.Transacoes, t)
	}
	return ext, nil
}

func dataOFX(v string) string {
	if len(v) < 8 {
		return ""
	}
	d := v[:8]
	if _, err := strconv.Atoi(d); err != nil {
		return ""
	}
	return d[:4] + "-" + d[4:6] + "-" + d[6:8]
}

func desfazerEntidades(s string) string {
	r := strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'")
	return r.Replace(s)
}

// ---------- CSV ----------

var (
	colData      = []string{"data", "date", "dt", "data lancamento", "data do lancamento", "data movimento"}
	colValor     = []string{"valor", "amount", "value", "quantia", "valor (r$)", "valor r$"}
	colDescricao = []string{"descricao", "description", "title", "historico", "lancamento", "memo", "detalhes", "estabelecimento"}
	colID        = []string{"identificador", "id", "fitid", "codigo", "documento"}
	colEntrada   = []string{"entrada", "credito", "entradas", "creditos", "credito (r$)"}
	colSaida     = []string{"saida", "debito", "saidas", "debitos", "debito (r$)"}
)

func lerCSV(texto string) (*Extrato, error) {
	linhas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")

	// Alguns bancos colocam linhas de cabeçalho antes da tabela; procura a linha de títulos.
	inicio, sep := -1, ','
	for i, l := range linhas {
		if i > 30 {
			break
		}
		for _, s := range []rune{';', ',', '\t'} {
			cols := strings.Split(l, string(s))
			if len(cols) < 2 {
				continue
			}
			if indice(cols, colData) >= 0 && (indice(cols, colValor) >= 0 || indice(cols, colEntrada) >= 0) {
				inicio, sep = i, s
				break
			}
		}
		if inicio >= 0 {
			break
		}
	}
	if inicio < 0 {
		return nil, errors.New("não encontrei as colunas de data e valor no CSV")
	}

	r := csv.NewReader(strings.NewReader(strings.Join(linhas[inicio:], "\n")))
	r.Comma = sep
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	registros, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}

	cab := registros[0]
	iData, iValor, iDesc, iID := indice(cab, colData), indice(cab, colValor), indice(cab, colDescricao), indice(cab, colID)
	iEnt, iSai := indice(cab, colEntrada), indice(cab, colSaida)
	decimalPonto := sep == ','

	ext := &Extrato{Formato: "csv"}
	for _, reg := range registros[1:] {
		pega := func(i int) string {
			if i >= 0 && i < len(reg) {
				return strings.TrimSpace(reg[i])
			}
			return ""
		}
		data := ParseData(pega(iData))
		if data == "" {
			continue
		}
		var valor int64
		if iValor >= 0 {
			v, err := ParseValor(pega(iValor), decimalPonto)
			if err != nil {
				continue
			}
			valor = v
		} else {
			ent, _ := ParseValor(pega(iEnt), decimalPonto)
			sai, _ := ParseValor(pega(iSai), decimalPonto)
			valor = abs(ent) - abs(sai)
		}
		if valor == 0 {
			continue
		}
		t := Transacao{Data: data, ValorCentavos: valor, Descricao: pega(iDesc)}
		if id := pega(iID); id != "" {
			t.Chave = "id:" + id
		}
		ext.Transacoes = append(ext.Transacoes, t)
	}
	return ext, nil
}

func indice(cab []string, nomes []string) int {
	for i, c := range cab {
		n := normalizar(strings.Trim(c, `"' `))
		for _, nome := range nomes {
			if n == nome {
				return i
			}
		}
	}
	return -1
}

// ---------- Helpers públicos ----------

// ParseData aceita dd/mm/aaaa, dd-mm-aaaa, aaaa-mm-dd e dd/mm/aa.
func ParseData(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 10 && v[4] == '-' && v[7] == '-' {
		return v[:10]
	}
	p := strings.FieldsFunc(v, func(r rune) bool { return r == '/' || r == '-' || r == '.' })
	if len(p) < 3 {
		return ""
	}
	d, e1 := strconv.Atoi(p[0])
	m, e2 := strconv.Atoi(p[1])
	ano := strings.Fields(p[2])[0]
	a, e3 := strconv.Atoi(ano)
	if e1 != nil || e2 != nil || e3 != nil || d < 1 || d > 31 || m < 1 || m > 12 {
		return ""
	}
	if a < 100 {
		a += 2000
	}
	return fmt.Sprintf("%04d-%02d-%02d", a, m, d)
}

// ParseValor converte "1.234,56", "-1234.56", "R$ 12,00" ou "(12,00)" em centavos.
// decimalPonto indica o separador preferido quando só há um tipo de separador.
func ParseValor(v string, decimalPonto bool) (int64, error) {
	s := strings.TrimSpace(v)
	s = strings.ReplaceAll(s, "R$", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, errors.New("valor vazio")
	}
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg, s = true, s[1:len(s)-1]
	}
	if strings.HasSuffix(s, "-") {
		neg, s = true, strings.TrimSuffix(s, "-")
	}
	if strings.HasPrefix(s, "-") {
		neg, s = !neg, s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}

	ponto, virgula := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
	var inteiro, frac string
	switch {
	case ponto >= 0 && virgula >= 0:
		dec := ponto
		milhar := ","
		if virgula > ponto {
			dec, milhar = virgula, "."
		}
		inteiro, frac = strings.ReplaceAll(s[:dec], milhar, ""), s[dec+1:]
	case virgula >= 0:
		if !decimalPonto || len(s)-virgula-1 <= 2 {
			inteiro, frac = strings.ReplaceAll(s[:virgula], ",", ""), s[virgula+1:]
		} else {
			inteiro = strings.ReplaceAll(s, ",", "")
		}
	case ponto >= 0:
		if decimalPonto || len(s)-ponto-1 <= 2 {
			inteiro, frac = strings.ReplaceAll(s[:ponto], ".", ""), s[ponto+1:]
		} else {
			inteiro = strings.ReplaceAll(s, ".", "")
		}
	default:
		inteiro = s
	}
	if inteiro == "" {
		inteiro = "0"
	}
	for len(frac) < 2 {
		frac += "0"
	}
	frac = frac[:2]
	i, err := strconv.ParseInt(inteiro, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido: %q", v)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido: %q", v)
	}
	total := i*100 + f
	if neg {
		total = -total
	}
	return total, nil
}

// ---------- internos ----------

func garantirChavesUnicas(ts []Transacao) {
	vistos := map[string]int{}
	for i := range ts {
		if ts[i].Chave == "" {
			h := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%s", ts[i].Data, ts[i].ValorCentavos, normalizar(ts[i].Descricao))))
			ts[i].Chave = "h:" + hex.EncodeToString(h[:12])
		}
		base := ts[i].Chave
		vistos[base]++
		if n := vistos[base]; n > 1 {
			ts[i].Chave = fmt.Sprintf("%s#%d", base, n)
		}
		if len(ts[i].Chave) > 120 {
			h := sha1.Sum([]byte(ts[i].Chave))
			ts[i].Chave = "h:" + hex.EncodeToString(h[:])
		}
	}
}

func preencherPeriodo(e *Extrato) {
	datas := make([]string, 0, len(e.Transacoes))
	for _, t := range e.Transacoes {
		datas = append(datas, t.Data)
	}
	sort.Strings(datas)
	if e.PeriodoInicio == "" || e.PeriodoInicio > datas[0] {
		e.PeriodoInicio = datas[0]
	}
	if e.PeriodoFim == "" || e.PeriodoFim < datas[len(datas)-1] {
		e.PeriodoFim = datas[len(datas)-1]
	}
}

// MesPredominante devolve o mês (YYYY-MM) com mais transações.
func (e *Extrato) MesPredominante() string {
	cont := map[string]int{}
	melhor := ""
	for _, t := range e.Transacoes {
		m := t.Data[:7]
		cont[m]++
		if cont[m] > cont[melhor] || (cont[m] == cont[melhor] && m > melhor) {
			melhor = m
		}
	}
	return melhor
}

// paraUTF8 converte arquivos em Windows-1252/Latin-1 (comuns em bancos brasileiros).
func paraUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	cp1252 := map[byte]rune{0x80: '€', 0x8A: 'Š', 0x8C: 'Œ', 0x91: '‘', 0x92: '’', 0x93: '“', 0x94: '”', 0x96: '–', 0x97: '—', 0x9A: 'š', 0x9C: 'œ'}
	var buf bytes.Buffer
	for _, c := range b {
		if r, ok := cp1252[c]; ok {
			buf.WriteRune(r)
		} else {
			buf.WriteRune(rune(c))
		}
	}
	return buf.String()
}

func somenteDigitos(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizar remove acentos, deixa minúsculo e colapsa espaços.
func normalizar(s string) string {
	return strings.Join(strings.Fields(semAcento.Replace(strings.ToLower(s))), " ")
}

var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
