import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'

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
    <section className="w-full max-w-3xl space-y-6">
      <form onSubmit={handleSubmit} className="space-y-3 rounded border border-slate-200 bg-white p-4">
        <h2 className="text-lg font-semibold">Register client</h2>
        <div className="grid grid-cols-2 gap-3">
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
        <button
          type="submit"
          disabled={isSubmitting}
          className="rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700 disabled:opacity-50"
        >
          Register
        </button>
        {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      </form>

      {createdClient && (
        <div className="rounded border border-amber-300 bg-amber-50 p-4 text-sm">
          <p>
            Client <strong>{createdClient.client.name}</strong> registered (merchant ID:{' '}
            <span className="font-mono">{createdClient.client.merchantId}</span>).
          </p>
          <p className="mt-2">Temporary password:</p>
          <p className="mb-2 font-mono text-base">{createdClient.temporaryPassword}</p>
          <p>API key:</p>
          <p className="mb-2 break-all font-mono text-base">{createdClient.apiKey}</p>
          <p>Callback secret:</p>
          <p className="mb-2 break-all font-mono text-base">{createdClient.callbackSecret}</p>
          <p>
            Give all three to the client securely. They are shown only once. On first login the client must change the
            password and set up an authenticator app.
          </p>
        </div>
      )}

      <table className="w-full rounded border border-slate-200 bg-white text-left text-sm">
        <thead className="bg-slate-100">
          <tr>
            <th className="p-2">Name</th>
            <th className="p-2">Merchant ID</th>
            <th className="p-2">Email</th>
            <th className="p-2">Methods</th>
            <th className="p-2">Status</th>
            <th className="p-2"></th>
          </tr>
        </thead>
        <tbody>
          {clients.map((client) => (
            <tr key={client.id} className="border-t border-slate-200">
              <td className="p-2">{client.name}</td>
              <td className="p-2 font-mono">{client.merchantId}</td>
              <td className="p-2">{client.email}</td>
              <td className="p-2">{client.activeMethodCount}</td>
              <td className="p-2">{client.active ? 'Active' : 'Inactive'}</td>
              <td className="p-2">
                <button
                  onClick={() => handleToggleActive(client)}
                  className="rounded border border-slate-300 px-3 py-1 text-xs hover:bg-slate-100"
                >
                  {client.active ? 'Deactivate' : 'Activate'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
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
    <label className="flex flex-col gap-1 text-sm">
      {label}
      <input
        required
        type={type}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        className="rounded border border-slate-300 px-2 py-1"
      />
    </label>
  )
}