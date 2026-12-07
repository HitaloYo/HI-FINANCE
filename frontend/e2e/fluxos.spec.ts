import { expect, test } from '@playwright/test'

test.describe('Piramide de Testes - Fluxos E2E do Hi-Finance', () => {
  test('Caminho critico multi-paginas: redirecionamento, receita, despesa, quitacao e reflexo no saldo', async ({ page }) => {
    // 1. Acessa a raiz e valida o redirecionamento automatico para /financeiro
    await page.goto('/')
    await expect(page).toHaveURL(/\/financeiro\/?$/)
    await expect(page.getByRole('heading', { name: 'Resumo' })).toBeVisible()
    await expect(page.getByText('Saldo na conta')).toBeVisible()

    // 2. Cadastra uma receita ja recebida pelo menu superior
    await page.getByRole('button', { name: 'Adicionar' }).click()
    await page.getByRole('button', { name: /Receita Salário/ }).click()
    await page.locator('#r-desc').fill('Salario E2E')
    await page.locator('#r-valor').fill('5000,00')
    await page.getByLabel('Já recebi').check()
    await page.getByRole('button', { name: 'Salvar' }).click()

    await expect(page.getByText('Receita adicionada')).toBeVisible()
    await expect(page.getByText('Salario E2E')).toBeVisible()

    // 3. Cadastra uma despesa pendente no mesmo mes
    await page.getByRole('button', { name: 'Adicionar' }).click()
    await page.locator('header').getByRole('button', { name: /^Despesa/ }).click()
    await page.locator('#d-desc').fill('Conta de Luz E2E')
    await page.locator('#d-valor').fill('250,00')
    await page.getByRole('button', { name: 'Salvar' }).click()

    await expect(page.getByText('Despesa adicionada')).toBeVisible()
    await expect(page.getByText('Conta de Luz E2E')).toBeVisible()

    // 4. Navega para Lancamentos, filtra pela despesa criada e marca como paga
    await page.locator('aside').getByRole('link', { name: 'Lançamentos' }).click()
    await expect(page).toHaveURL(/\/financeiro\/lancamentos/)
    await page.getByRole('searchbox', { name: 'Buscar' }).fill('Conta de Luz E2E')

    const linhaDespesa = page.locator('tbody tr', { hasText: 'Conta de Luz E2E' })
    await expect(linhaDespesa).toBeVisible()
    await expect(linhaDespesa.getByText('a pagar')).toBeVisible()

    await linhaDespesa.getByRole('checkbox', { name: 'Paga' }).check()
    await expect(linhaDespesa.getByText('a pagar')).toBeHidden()

    // 5. Retorna ao Resumo e valida o saldo atualizado (5.000,00 - 250,00 = 4.750,00)
    await page.locator('aside').getByRole('link', { name: 'Resumo' }).click()
    await expect(page).toHaveURL(/\/financeiro\/?$/)
    const cardSaldo = page.locator('main div.bg-white', { hasText: 'Saldo na conta' }).first()
    await expect(cardSaldo.getByText(/4\.750,00/)).toBeVisible()
  })

  test('Fluxo de excecao na UI: rejeita despesa com valor invalido sem persistir registro', async ({ page }) => {
    await page.goto('/financeiro')
    await expect(page.getByText('Saldo na conta')).toBeVisible()

    // Abre modal de Nova despesa e tenta enviar com valor negativo (invalido <= 0)
    await page.getByRole('button', { name: 'Adicionar' }).click()
    await page.locator('header').getByRole('button', { name: /^Despesa/ }).click()
    await page.locator('#d-desc').fill('Despesa Invalida E2E')
    await page.locator('#d-valor').fill('-50,00')
    await page.getByRole('button', { name: 'Salvar' }).click()

    // Feedback de validacao deve aparecer e o modal deve continuar aberto
    await expect(page.getByText('Informe o valor.')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Nova despesa' })).toBeVisible()

    // Fecha o modal e garante na tela de Lancamentos que nada foi persistido
    await page.getByRole('button', { name: 'Cancelar' }).click()
    await expect(page.getByRole('heading', { name: 'Nova despesa' })).toBeHidden()

    await page.locator('aside').getByRole('link', { name: 'Lançamentos' }).click()
    await expect(page).toHaveURL(/\/financeiro\/lancamentos/)
    await page.getByRole('searchbox', { name: 'Buscar' }).fill('Despesa Invalida E2E')
    await expect(page.getByText('Nenhum lançamento encontrado')).toBeVisible()
  })

  test('Integracao entre modulos na interface: cadastrar cartao, lancar fatura e conferir em Contas a pagar', async ({ page }) => {
    await page.goto('/financeiro/cartoes')
    await expect(page.getByRole('heading', { name: 'Cartões' })).toBeVisible()

    // 1. Cadastra um novo cartao de credito
    await page.getByRole('button', { name: /Cartão|Cadastrar cartão/ }).first().click()
    await expect(page.getByRole('heading', { name: 'Novo cartão' })).toBeVisible()
    await page.locator('#k-nome').fill('Nubank E2E')
    await page.locator('#k-dig').fill('9876')
    await page.locator('#k-lim').fill('3000,00')
    await page.getByRole('button', { name: 'Salvar' }).click()

    await expect(page.getByText('Cartão salvo')).toBeVisible()
    const cardCartao = page.locator('article', { hasText: 'Nubank E2E' })
    await expect(cardCartao).toBeVisible()

    // 2. Lanca fatura sincronizada com contas a pagar
    await cardCartao.getByRole('button', { name: 'Lançar fatura' }).click()
    await page.locator('#f-valor').fill('420,50')
    await page.getByRole('button', { name: 'Salvar' }).click()

    await expect(page.getByText('Fatura salva')).toBeVisible()
    await expect(cardCartao.getByText(/420,50/)).toBeVisible()

    // 3. Navega para Contas a pagar e confirma a despesa gerada automaticamente pela fatura
    await page.locator('aside').getByRole('link', { name: 'Contas a pagar' }).click()
    await expect(page).toHaveURL(/\/financeiro\/contas/)
    const itemFatura = page.locator('main li', { hasText: /Fatura Nubank E2E/ })
    await expect(itemFatura).toBeVisible()
    await expect(itemFatura.getByText(/420,50/)).toBeVisible()
  })
})
