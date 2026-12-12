import { useEffect, useState } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'

type Transaction = {
  id: string
  merchantOrderId: string
  amount: string
  currency: string
  status: string
  createdAt: string
  updatedAt: string
}

type StatusChange = {
  oldStatus: string
  newStatus: string
  source: string
  changedAt: string
}

const statusColors: Record<string, string> = {
  CREATED: 'bg-slate-100 text-slate-600 ring-slate-200',
  PENDING: 'bg-amber-50 text-amber-700 ring-amber-200',
  SUCCESS: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
  FAILED: 'bg-red-50 text-red-700 ring-red-200',
  EXPIRED: 'bg-slate-100 text-slate-600 ring-slate-200',
  REFUND_PENDING: 'bg-amber-50 text-amber-700 ring-amber-200',
  REFUNDED: 'bg-indigo-50 text-indigo-700 ring-indigo-200',
}

export function TransactionsPage() {
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [histories, setHistories] = useState<Record<string, StatusChange[]>>({})
  const [openId, setOpenId] = useState<string | null>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  async function loadTransactions() {
    setErrorMessage('')
    setIsLoading(true)
    try {
      setTransactions(await apiFetch<Transaction[]>('/my/transactions'))
      setHistories({})
      setOpenId(null)
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsLoading(false)
    }
  }

  useEffect(() => {
    loadTransactions()
  }, [])

  async function handleToggleHistory(transactionId: string) {
    if (openId === transactionId) {
      setOpenId(null)
      return
    }
    setOpenId(transactionId)
    setErrorMessage('')

    try {
      const history = await apiFetch<StatusChange[]>(`/my/transactions/${transactionId}/history`)
      setHistories((current) => ({ ...current, [transactionId]: history }))
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  return (
    <section className="space-y-6">
      <PageHeader title="Transactions" description="Your 100 newest transactions and every status change of each one." />

      <div className="card overflow-x-auto">
        <div className="flex items-center justify-between border-b border-slate-200 px-6 py-4">
          <h2 className="text-base font-semibold text-slate-900">Transactions</h2>
          <div className="flex items-center gap-4">
            {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
            <button onClick={loadTransactions} disabled={isLoading} className="btn-secondary">
              {isLoading ? 'Loading...' : 'Refresh'}
            </button>
          </div>
        </div>
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50">
            <tr>
              <th className="table-header">Merchant order</th>
              <th className="table-header">Amount</th>
              <th className="table-header">Status</th>
              <th className="table-header">Created</th>
              <th className="table-header">Updated</th>
              <th className="table-header"></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {transactions.map((transaction) => (
              <TransactionRows
                key={transaction.id}
                transaction={transaction}
                history={openId === transaction.id ? histories[transaction.id] : undefined}
                isOpen={openId === transaction.id}
                onToggle={() => handleToggleHistory(transaction.id)}
              />
            ))}
            {transactions.length === 0 && (
              <tr>
                <td colSpan={6} className="px-4 py-10 text-center text-slate-500">
                  No transactions yet.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </section>
  )
}

type TransactionRowsProps = {
  transaction: Transaction
  history: StatusChange[] | undefined
  isOpen: boolean
  onToggle: () => void
}

function TransactionRows({ transaction, history, isOpen, onToggle }: TransactionRowsProps) {
  const colorClasses = statusColors[transaction.status] ?? statusColors.CREATED

  return (
    <>
      <tr className="hover:bg-slate-50">
        <td className="table-cell">
          <p className="font-medium text-slate-900">{transaction.merchantOrderId}</p>
          <p className="font-mono text-xs text-slate-500">{transaction.id}</p>
        </td>
        <td className="table-cell whitespace-nowrap">
          {transaction.amount} {transaction.currency}
        </td>
        <td className="table-cell">
          <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${colorClasses}`}>
            {transaction.status}
          </span>
        </td>
        <td className="table-cell whitespace-nowrap">{new Date(transaction.createdAt).toLocaleString()}</td>
        <td className="table-cell whitespace-nowrap">{new Date(transaction.updatedAt).toLocaleString()}</td>
        <td className="table-cell text-right">
          <button onClick={onToggle} className="btn-secondary">
            {isOpen ? 'Hide history' : 'History'}
          </button>
        </td>
      </tr>
      {isOpen && (
        <tr className="bg-slate-50">
          <td colSpan={6} className="px-6 py-4">
            {!history && <p className="text-sm text-slate-500">Loading...</p>}
            {history && history.length === 0 && <p className="text-sm text-slate-500">No status changes yet.</p>}
            {history && history.length > 0 && (
              <ul className="space-y-1 text-sm">
                {history.map((change, index) => (
                  <li key={index} className="flex flex-wrap gap-x-3">
                    <span className="text-slate-500">{new Date(change.changedAt).toLocaleString()}</span>
                    <span className="font-mono text-xs">
                      {change.oldStatus} → {change.newStatus}
                    </span>
                    <span className="text-xs text-slate-500">({change.source})</span>
                  </li>
                ))}
              </ul>
            )}
          </td>
        </tr>
      )}
    </>
  )
}