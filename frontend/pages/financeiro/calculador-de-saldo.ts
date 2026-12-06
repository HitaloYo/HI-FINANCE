
interface Movimentacao {
  valor: number;
  tipo: "receita" | "despesa";
}

interface ResumoFinanceiro {
  totalReceitas: number;
  totalDespesas: number;
  saldo: number;
  percentualComprometido: number;
  quantidadeMovimentacoes: number;
  mediaDespesas: number;
  situacao: string;
}

export function calcularResumo(
  movimentacoes: Movimentacao[]
): ResumoFinanceiro {

  // Separa as receitas e soma seus valores
  const receitas = movimentacoes
    .filter(item => item.tipo === "receita")
    .reduce((total, item) => total + item.valor, 0);

  // Separa as despesas e soma seus valores
  const despesas = movimentacoes
    .filter(item => item.tipo === "despesa")
    .reduce((total, item) => total + item.valor, 0);

  // Calcula o saldo
  const saldo = receitas - despesas;

  // Calcula quanto da renda foi comprometida
  const percentual = receitas > 0
    ? (despesas / receitas) * 100
    : 0;

  // Calcula a quantidade de movimentações
  const quantidade = movimentacoes.length;

  // Calcula a média das despesas
  const quantidadeDespesas = movimentacoes
    .filter(item => item.tipo === "despesa").length;

  const media = quantidadeDespesas > 0
    ? despesas / quantidadeDespesas
    : 0;

  // Identifica a situação financeira
  let situacao = "Sem receitas";

  if (receitas > 0) {
    situacao = saldo >= 0
      ? "Saldo positivo"
      : "Saldo negativo";
  }

  // Devolve todos os resultados
  return {
    totalReceitas: Number(receitas.toFixed(2)),
    totalDespesas: Number(despesas.toFixed(2)),
    saldo: Number(saldo.toFixed(2)),
    percentualComprometido: Number(percentual.toFixed(2)),
    quantidadeMovimentacoes: quantidade,
    mediaDespesas: Number(media.toFixed(2)),
    situacao
  };
}
