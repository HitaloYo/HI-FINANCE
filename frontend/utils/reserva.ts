/** Identifica a meta especial de reserva de emergência pelo nome. */
export function ehReserva(nome: string): boolean {
  const n = nome.toLowerCase()
  return n.includes('reserva de emergência') || n.includes('reserva de emergencia') || n.includes('reserva emergencial')
}
