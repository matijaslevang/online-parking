import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'
import { SecretNotice, SecretValue } from '../components/SecretNotice'
import { StatusBadge } from '../components/StatusBadge'

type Client = {
  id: number
  merchantId: string
  name: string
  email: string
  contactFirstName: string
  contactLastName: string
  active: boolean
  activeMethodCount: number
  createdAt: string
}

type CreateClientResponse = {
  client: Client
  temporaryPassword: string
  apiKey: string
  callbackSecret: string
}

const emptyForm = { name: '', email: '', contactFirstName: '', contactLastName: '' }

export function ClientsPage() {
  const [clients, setClients] = useState<Client[]>([])
  const [form, setForm] = useState(emptyForm)
  const [createdClient, setCreatedClient] = useState<CreateClientResponse | null>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)

  useEffect(() => {
    apiFetch<Client[]>('/clients')
      .then(setClients)
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setErrorMessage('')
    setCreatedClient(null)
    setIsSubmitting(true)

    try {
      const response = await apiFetch<CreateClientResponse>('/clients', { method: 'POST', body: form })
      setCreatedClient(response)
      setClients([response.client, ...clients])
      setForm(emptyForm)
    } catch (error) {
      setErrorMessage((error as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  async function handleToggleActive(client: Client) {
    setErrorMessage('')
    try {
      await apiFetch(`/clients/${client.id}/active`, { method: 'PATCH', body: { active: !client.active } })
      setClients(clients.map((item) => (item.id === client.id ? { ...item, active: !client.active } : item)))
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  return (
    <section className="space-y-6">
      <PageHeader title="Clients" description="Register merchants and manage their access to the payment service." />

      <form onSubmit={handleSubmit} className="card p-6">
        <h2 className="text-base font-semibold text-slate-900">Register client</h2>
        <p className="mt-1 text-sm text-slate-500">The client receives a temporary password and API credentials.</p>
        <div className="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2">
          <TextField label="Client name" value={form.name} onChange={(name) => setForm({ ...form, name })} />
          <TextField label="Email (login)" type="email" value={form.email} onChange={(email) => setForm({ ...form, email })} />
          <TextField
            label="Contact first name"
            value={form.contactFirstName}
            onChange={(contactFirstName) => setForm({ ...form, contactFirstName })}
          />
          <TextField
            label="Contact last name"
            value={form.contactLastName}
            onChange={(contactLastName) => setForm({ ...form, contactLastName })}
          />
        </div>
        <div className="mt-5 flex items-center gap-4">
          <button type="submit" disabled={isSubmitting} className="btn-primary">
            {isSubmitting ? 'Registering...' : 'Register client'}
          </button>
          {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
        </div>
      </form>

      {createdClient && (
        <SecretNotice title={`Client ${createdClient.client.name} registered (merchant ID: ${createdClient.client.merchantId})`}>
          <SecretValue label="Temporary password" value={createdClient.temporaryPassword} />
          <SecretValue label="API key" value={createdClient.apiKey} />
          <SecretValue label="Callback secret" value={createdClient.callbackSecret} />
          <p>
            Give all three to the client securely. They are shown only once. On first login the client must change the
            password and set up an authenticator app.
          </p>
        </SecretNotice>
      )}

      <div className="card overflow-hidden">
        <div className="border-b border-slate-200 px-6 py-4">
          <h2 className="text-base font-semibold text-slate-900">Registered clients</h2>
        </div>
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50">
            <tr>
              <th className="table-header">Name</th>
              <th className="table-header">Merchant ID</th>
              <th className="table-header">Email</th>
              <th className="table-header">Methods</th>
              <th className="table-header">Status</th>
              <th className="table-header"></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {clients.map((client) => (
              <tr key={client.id} className="hover:bg-slate-50">
                <td className="table-cell font-medium text-slate-900">{client.name}</td>
                <td className="table-cell font-mono text-xs">{client.merchantId}</td>
                <td className="table-cell">{client.email}</td>
                <td className="table-cell">{client.activeMethodCount}</td>
                <td className="table-cell">
                  <StatusBadge active={client.active} />
                </td>
                <td className="table-cell text-right">
                  <button onClick={() => handleToggleActive(client)} className="btn-secondary">
                    {client.active ? 'Deactivate' : 'Activate'}
                  </button>
                </td>
              </tr>
            ))}
            {clients.length === 0 && (
              <tr>
                <td colSpan={6} className="px-4 py-10 text-center text-slate-500">
                  No clients registered yet.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </section>
  )
}

type TextFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
  type?: string
}

function TextField({ label, value, onChange, type = 'text' }: TextFieldProps) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="field-label">{label}</span>
      <input required type={type} value={value} onChange={(event) => onChange(event.target.value)} className="input" />
    </label>
  )
}
