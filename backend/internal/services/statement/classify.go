package statement

import (
	"regexp"
	"strings"
)

// Categorias padrão do Hi-Finance (mesmos nomes do seed de ExpenseCategory).
const (
	CatContas      = "Contas Fixas / Recorrentes"
	CatAvulsos     = "Gastos Avulsos / Compras"
	CatAssinaturas = "Assinaturas Fixas"
	CatAlimentacao = "Alimentação / Mercado"
	CatTransporte  = "Transporte / Locomoção"
	CatLazer       = "Lazer & Bem-estar"
	CatSaude       = "Saúde & Farmácia"
	CatEducacao    = "Educação & Cursos"
	CatTransferenc = "Pix / Transferências"
	CatFatura      = "Fatura do Cartão"
	CatTarifas     = "Tarifas & Impostos"
)

// CoresCategoriasNovas define a cor das categorias que a importação pode criar.
var CoresCategoriasNovas = map[string]string{
	CatTransferenc: "#64748b",
	CatFatura:      "#820ad1",
	CatTarifas:     "#9f1239",
}

// Descricao é a interpretação de uma descrição bruta do banco.
type Descricao struct {
	Natureza    string // compra_debito, pix_enviado, pix_recebido, transf_enviada, transf_recebida, fatura, boleto, debito_conta, investimento, resgate, estorno, tarifa, outros
	Contraparte string // quem recebeu/enviou
	Pessoa      bool   // contraparte é pessoa física (CPF mascarado)
	Limpa       string // descrição curta para exibir
}

var (
	reCPFMascarado = regexp.MustCompile(`•••\.\d{3}\.\d{3}-••|\*\*\*\.\d{3}\.\d{3}-\*\*`)
)

type padraoNatureza struct {
	prefixo  string
	natureza string
	rotulo   string
}

// Ordem importa: prefixos mais específicos primeiro.
var padroes = []padraoNatureza{
	{"transferencia enviada pelo pix", "pix_enviado", "Pix para"},
	{"transferencia recebida pelo pix", "pix_recebido", "Pix de"},
	{"pix enviado", "pix_enviado", "Pix para"},
	{"pix recebido", "pix_recebido", "Pix de"},
	{"transferencia enviada", "transf_enviada", "Transferência para"},
	{"transferencia recebida", "transf_recebida", "Transferência de"},
	{"compra no debito", "compra_debito", "Compra:"},
	{"compra no credito", "compra_debito", "Compra:"},
	{"pagamento de fatura", "fatura", "Pagamento de fatura"},
	{"pagamento da fatura", "fatura", "Pagamento de fatura"},
	{"pagamento de boleto efetuado", "boleto", "Boleto:"},
	{"pagamento de boleto", "boleto", "Boleto:"},
	{"pagamento de conta", "boleto", "Conta:"},
	{"debito em conta", "debito_conta", "Débito em conta"},
	{"debito automatico", "debito_conta", "Débito automático:"},
	{"aplicacao rdb", "investimento", "Aplicação"},
	{"aplicacao", "investimento", "Aplicação"},
	{"resgate rdb", "resgate", "Resgate"},
	{"resgate", "resgate", "Resgate"},
	{"dinheiro guardado", "investimento", "Dinheiro guardado"},
	{"dinheiro resgatado", "resgate", "Dinheiro resgatado"},
	{"estorno", "estorno", "Estorno:"},
	{"reembolso", "estorno", "Reembolso:"},
	{"tarifa", "tarifa", "Tarifa:"},
	{"iof", "tarifa", "IOF"},
	{"juros", "tarifa", "Juros"},
	{"saque", "saque", "Saque"},
}

// InterpretarDescricao extrai natureza e contraparte de descrições como
// "Transferência enviada pelo Pix - FULANO - •••.123.456-•• - BANCO ...".
func InterpretarDescricao(bruta string) Descricao {
	d := Descricao{Natureza: "outros"}
	partes := strings.Split(bruta, " - ")
	cabeca := normalizar(partes[0])

	rotulo := ""
	for _, p := range padroes {
		if strings.HasPrefix(cabeca, p.prefixo) {
			d.Natureza, rotulo = p.natureza, p.rotulo
			break
		}
	}

	switch {
	case len(partes) > 1:
		d.Contraparte = strings.TrimSpace(partes[1])
	case rotulo != "":
		if i := strings.Index(partes[0], ":"); i >= 0 {
			d.Contraparte = strings.TrimSpace(partes[0][i+1:])
		}
	default:
		d.Contraparte = strings.TrimSpace(bruta)
	}
	d.Pessoa = reCPFMascarado.MatchString(bruta)

	nome := tituloLegivel(d.Contraparte)
	switch {
	case rotulo == "":
		d.Limpa = nome
	case nome == "":
		d.Limpa = strings.TrimSuffix(rotulo, ":")
	default:
		d.Limpa = rotulo + " " + nome
	}
	if d.Limpa == "" {
		d.Limpa = strings.TrimSpace(bruta)
	}
	return d
}

// regra de palavra-chave → categoria. Termos terminados em "*" casam por prefixo.
var regrasCategoria = []struct {
	categoria string
	termos    []string
}{
	{CatAssinaturas, []string{"netflix", "spotify", "amazon prime", "primevideo", "prime video", "disney*", "hbo*", "max.com", "youtube*", "apple.com", "apple com", "google one", "google storage", "deezer", "globoplay", "paramount*", "crunchyroll", "claude.ai", "claude", "anthropic", "dl google", "google play", "openai", "chatgpt", "microsoft*", "xbox", "playstation plus", "icloud"}},
	{CatContas, []string{"enel", "cemig", "copel", "light", "sabesp", "cagece", "embasa", "compesa", "cedae", "coelba", "celpe", "cosern", "equatorial", "neoenergia", "energisa", "naturgy", "comgas", "claro", "vivo", "tim", "oi", "net servicos", "internet", "aluguel", "condominio", "iptu", "ipva", "seguro*", "brisanet", "desktop"}},
	{CatAlimentacao, []string{"ifood", "rappi", "supermerc*", "mercadinho", "atacad*", "assai", "carrefour", "extra", "pao de acucar", "padari*", "paodahora", "panific*", "restaurante*", "lanchonete*", "lanches", "burger*", "mcdonald*", "mc donalds", "bk", "pizza*", "acougue", "hortifruti", "sorvete*", "cafe*", "cafeteria", "bar e restaurante", "food*", "delivery"}},
	{CatTransporte, []string{"uber*", "99app", "99 tecnologia", "99pop", "cabify", "posto*", "combustive*", "shell", "ipiranga", "petrobras", "br mania", "estacionamento", "estapar", "metro", "cptm", "onibus", "sem parar", "veloe", "conectcar", "pedagio", "recarga bilhete", "top bilhete"}},
	{CatSaude, []string{"farmac*", "droga*", "drogasil", "pague menos", "raia", "panvel", "hospital*", "clinica*", "laboratorio*", "unimed", "hapvida", "odonto*", "dentista", "medic*", "otica*"}},
	{CatLazer, []string{"cinema*", "cinemark", "ingresso*", "sympla", "eventim", "steam*", "nintendo", "academia*", "smartfit", "smart fit", "bluefit", "show*", "parque*", "airbnb", "booking", "hotel*", "decolar"}},
	{CatEducacao, []string{"udemy", "alura", "coursera", "escola*", "faculdade*", "universidade*", "curso*", "livraria*", "duolingo", "rocketseat"}},
	{CatAvulsos, []string{"mercado livre", "mercadolivre", "shopee", "amazon", "magalu", "magazine luiza", "americanas", "aliexpress", "shein", "renner", "riachuelo", "c&a", "zara", "kabum", "pichau"}},
}

// SugerirCategoria devolve a categoria provável para uma saída.
func SugerirCategoria(d Descricao, bruta string) (string, string) {
	switch d.Natureza {
	case "fatura":
		return CatFatura, "pagamento de fatura de cartão"
	case "tarifa":
		return CatTarifas, "tarifa bancária"
	}

	texto := normalizar(d.Contraparte + " " + bruta)
	tokens := strings.FieldsFunc(texto, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '&')
	})
	juntado := " " + strings.Join(tokens, " ") + " "
	// "Netflix.Com" também precisa casar com "netflix".
	juntado += strings.ReplaceAll(juntado, ".", " ") + " "

	// "Mercado Pago" é intermediador de pagamento, não mercado.
	juntado = strings.ReplaceAll(juntado, " mercado pago ", " ")

	for _, r := range regrasCategoria {
		for _, termo := range r.termos {
			if strings.HasSuffix(termo, "*") {
				pref := strings.TrimSuffix(termo, "*")
				if strings.Contains(juntado, " "+pref) {
					return r.categoria, "contém \"" + pref + "\""
				}
			} else if strings.Contains(juntado, " "+termo+" ") {
				return r.categoria, "contém \"" + termo + "\""
			}
		}
	}

	if d.Pessoa && (d.Natureza == "pix_enviado" || d.Natureza == "transf_enviada") {
		return CatTransferenc, "transferência para pessoa física"
	}
	if d.Natureza == "boleto" || d.Natureza == "debito_conta" {
		return CatContas, "boleto ou débito automático"
	}
	return CatAvulsos, ""
}

// ChaveRegra é a forma normalizada da contraparte usada nas regras aprendidas.
func ChaveRegra(d Descricao) string {
	c := normalizar(d.Contraparte)
	if c == "" {
		return ""
	}
	return d.Natureza + ":" + c
}

// tituloLegivel transforma "UBER DO BRASIL TECNOLOGIA LTDA." em "Uber do Brasil Tecnologia Ltda."
func tituloLegivel(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if s != strings.ToUpper(s) {
		return s
	}
	minusculas := map[string]bool{"de": true, "da": true, "do": true, "das": true, "dos": true, "e": true}
	palavras := strings.Fields(strings.ToLower(s))
	for i, p := range palavras {
		if i > 0 && minusculas[p] {
			continue
		}
		r := []rune(p)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		palavras[i] = string(r)
	}
	return strings.Join(palavras, " ")
}
