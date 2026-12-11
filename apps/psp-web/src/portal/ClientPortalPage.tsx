import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'
import { PageHeader } from '../components/PageHeader'
import { SecretNotice, SecretValue } from '../components/SecretNotice'
import { StatusBadge } from '../components/StatusBadge'

type ApiKey = {
  id: number
  keyPrefix: string
  status: string
  createdAt: string
  lastUsedAt: string | null
}

type Client = {
  merchantId: string
  name: string
  successUrl: string
  failedUrl: string
  errorUrl: string
  callbackUrl: string
  bankMerchantId: string
}

type Profile = {
  client: Client
  apiKeys: ApiKey[]
  callbackSecretSet: boolean
}

type RegenerateResponse = {
  apiKey: string
  key: ApiKey
}

type RegenerateSecretResponse = {
  callbackSecret: string
}

type Settings = {
  successUrl: string
  failedUrl: string
  errorUrl: string
  callbackUrl: string
  bankMerchantId: string
}

export function ClientPortalPage() {
  const [profile, setProfile] = useState<Profile | null>(null)
  const [settings, setSettings] = useState<Settings | null>(null)
  const [newApiKey, setNewApiKey] = useState('')
  const [newCallbackSecret, setNewCallbackSecret] = useState('')
  const [message, setMessage] = useState('')
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    apiFetch<Profile>('/my/profile')
      .then((loaded) => {
        setProfile(loaded)
        setSettings({
          successUrl: loaded.client.successUrl,
          failedUrl: loaded.client.failedUrl,
          errorUrl: loaded.client.errorUrl,
          callbackUrl: loaded.client.callbackUrl,
          bankMerchantId: loaded.client.bankMerchantId,
        })
      })
      .catch((error: Error) => setErrorMessage(error.message))
  }, [])

  async function handleSaveSettings(event: FormEvent) {
    event.preventDefault()
    setErrorMessage('')
    setMessage('')
    try {
      await apiFetch('/my/settings', { method: 'PUT', body: settings })
      setMessage('Settings saved.')
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  async function handleRegenerate() {
    if (!window.confirm('The current API key will stop working. Continue?')) {
      return
    }
    setErrorMessage('')
    setMessage('')
    try {
      const response = await apiFetch<RegenerateResponse>('/my/api-key', { method: 'POST' })
      setNewApiKey(response.apiKey)
      if (profile) {
        const revokedKeys = profile.apiKeys.map((key) => (key.status === 'ACTIVE' ? { ...key, status: 'REVOKED' } : key))
        setProfile({ ...profile, apiKeys: [response.key, ...revokedKeys] })
      }
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  async function handleGenerateCallbackSecret() {
    const warning = 'The current callback secret will stop working. Update it in your system right after this. Continue?'
    if (profile?.callbackSecretSet && !window.confirm(warning)) {
      return
    }
    setErrorMessage('')
    setMessage('')
    try {
      const response = await apiFetch<RegenerateSecretResponse>('/my/callback-secret', { method: 'POST' })
      setNewCallbackSecret(response.callbackSecret)
      if (profile) {
        setProfile({ ...profile, callbackSecretSet: true })
      }
    } catch (error) {
      setErrorMessage((error as Error).message)
    }
  }

  if (!profile || !settings) {
    return errorMessage ? <p className="text-sm text-red-600">{errorMessage}</p> : null
  }

  return (
    <section className="space-y-6">
      <PageHeader title="Integration" description="API credentials and redirect settings for connecting your system." />

      <div className="card flex items-center justify-between p-6">
        <div>
          <p className="text-sm text-slate-500">Client</p>
          <p className="text-lg font-semibold text-slate-900">{profile.client.name}</p>
        </div>
        <div className="text-right">
          <p className="text-sm text-slate-500">Merchant ID</p>
          <p className="font-mono text-sm font-medium text-slate-900">{profile.client.merchantId}</p>
        </div>
      </div>

      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      {message && (
        <p className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-2 text-sm text-emerald-700">{message}</p>
      )}

      <div className="card overflow-hidden">
        <div className="flex items-center justify-between border-b border-slate-200 px-6 py-4">
          <div>
            <h2 className="text-base font-semibold text-slate-900">API keys</h2>
            <p className="text-sm text-slate-500">Used by your backend to create payments.</p>
          </div>
          <button onClick={handleRegenerate} className="btn-primary">
            Regenerate key
          </button>
        </div>
        {newApiKey && (
          <div className="border-b border-slate-200 p-6">
            <SecretNotice title="New API key (shown only once)">
              <SecretValue label="API key" value={newApiKey} />
            </SecretNotice>
          </div>
        )}
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50">
            <tr>
              <th className="table-header">Key</th>
              <th className="table-header">Status</th>
              <th className="table-header">Created</th>
              <th className="table-header">Last used</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {profile.apiKeys.map((key) => (
              <tr key={key.id}>
                <td className="table-cell font-mono text-xs">{key.keyPrefix}_...</td>
                <td className="table-cell">
                  <StatusBadge active={key.status === 'ACTIVE'} activeText="Active" inactiveText="Revoked" />
                </td>
                <td className="table-cell">{new Date(key.createdAt).toLocaleString()}</td>
                <td className="table-cell">{key.lastUsedAt ? new Date(key.lastUsedAt).toLocaleString() : '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="card space-y-4 p-6">
        <div className="flex items-center justify-between gap-4">
          <div>
            <div className="flex items-center gap-3">
              <h2 className="text-base font-semibold text-slate-900">Callback secret</h2>
              <StatusBadge active={profile.callbackSecretSet} activeText="Set" inactiveText="Not set" />
            </div>
            <p className="mt-1 text-sm text-slate-500">Used to verify the signature of status callbacks.</p>
          </div>
          <button onClick={handleGenerateCallbackSecret} className="btn-primary">
            Generate secret
          </button>
        </div>
        {newCallbackSecret && (
          <SecretNotice title="New callback secret (shown only once, the previous one no longer works)">
            <SecretValue label="Callback secret" value={newCallbackSecret} />
          </SecretNotice>
        )}
      </div>

      <form onSubmit={handleSaveSettings} className="card p-6">
        <h2 className="text-base font-semibold text-slate-900">Settings</h2>
        <p className="mt-1 text-sm text-slate-500">Where customers are sent after paying and where status updates are posted.</p>
        <div className="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2">
          <UrlField label="Success URL" value={settings.successUrl} onChange={(successUrl) => setSettings({ ...settings, successUrl })} />
          <UrlField label="Failed URL" value={settings.failedUrl} onChange={(failedUrl) => setSettings({ ...settings, failedUrl })} />
          <UrlField label="Error URL" value={settings.errorUrl} onChange={(errorUrl) => setSettings({ ...settings, errorUrl })} />
          <UrlField label="Callback URL" value={settings.callbackUrl} onChange={(callbackUrl) => setSettings({ ...settings, callbackUrl })} />
          <label className="flex flex-col gap-1.5 sm:col-span-2">
            <span className="field-label">Bank merchant ID</span>
            <input
              type="text"
              value={settings.bankMerchantId}
              onChange={(event) => setSettings({ ...settings, bankMerchantId: event.target.value })}
              maxLength={50}
              className="input"
            />
            <span className="text-xs text-slate-500">Issued by the acquirer bank, needed for card and QR payments.</span>
          </label>
        </div>
        <button type="submit" className="btn-primary mt-5">
          Save settings
        </button>
      </form>
    </section>
  )
}

type UrlFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
}

function UrlField({ label, value, onChange }: UrlFieldProps) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="field-label">{label}</span>
      <input
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder="https://..."
        className="input"
      />
    </label>
  )
}
