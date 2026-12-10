import { useEffect, useState, type FormEvent } from 'react'
import { apiFetch } from '../api/apiFetch'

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
    <section className="w-full max-w-3xl space-y-6">
      <div className="rounded border border-slate-200 bg-white p-4 text-sm">
        <h2 className="mb-2 text-lg font-semibold">{profile.client.name}</h2>
        <p>
          Merchant ID: <span className="font-mono">{profile.client.merchantId}</span>
        </p>
      </div>

      {errorMessage && <p className="text-sm text-red-600">{errorMessage}</p>}
      {message && <p className="text-sm text-green-700">{message}</p>}

      <div className="space-y-3 rounded border border-slate-200 bg-white p-4">
        <div className="flex items-center justify-between">
          <h2 className="text-lg font-semibold">API keys</h2>
          <button
            onClick={handleRegenerate}
            className="rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700"
          >
            Regenerate
          </button>
        </div>
        {newApiKey && (
          <div className="rounded border border-amber-300 bg-amber-50 p-3 text-sm">
            <p>New API key (shown only once):</p>
            <p className="break-all font-mono text-base">{newApiKey}</p>
          </div>
        )}
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-100">
            <tr>
              <th className="p-2">Key</th>
              <th className="p-2">Status</th>
              <th className="p-2">Created</th>
              <th className="p-2">Last used</th>
            </tr>
          </thead>
          <tbody>
            {profile.apiKeys.map((key) => (
              <tr key={key.id} className="border-t border-slate-200">
                <td className="p-2 font-mono">{key.keyPrefix}_...</td>
                <td className="p-2">{key.status}</td>
                <td className="p-2">{new Date(key.createdAt).toLocaleString()}</td>
                <td className="p-2">{key.lastUsedAt ? new Date(key.lastUsedAt).toLocaleString() : '-'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="space-y-3 rounded border border-slate-200 bg-white p-4">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-lg font-semibold">Callback secret</h2>
            <p className="text-sm text-slate-500">
              Used to verify the signature of status callbacks. Status: {profile.callbackSecretSet ? 'set' : 'not set'}
            </p>
          </div>
          <button
            onClick={handleGenerateCallbackSecret}
            className="rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700"
          >
            Generate callback secret
          </button>
        </div>
        {newCallbackSecret && (
          <div className="rounded border border-amber-300 bg-amber-50 p-3 text-sm">
            <p>New callback secret (shown only once, the previous one no longer works):</p>
            <p className="break-all font-mono text-base">{newCallbackSecret}</p>
          </div>
        )}
      </div>

      <form onSubmit={handleSaveSettings} className="space-y-3 rounded border border-slate-200 bg-white p-4">
        <h2 className="text-lg font-semibold">Settings</h2>
        <UrlField label="Success URL" value={settings.successUrl} onChange={(successUrl) => setSettings({ ...settings, successUrl })} />
        <UrlField label="Failed URL" value={settings.failedUrl} onChange={(failedUrl) => setSettings({ ...settings, failedUrl })} />
        <UrlField label="Error URL" value={settings.errorUrl} onChange={(errorUrl) => setSettings({ ...settings, errorUrl })} />
        <UrlField label="Callback URL" value={settings.callbackUrl} onChange={(callbackUrl) => setSettings({ ...settings, callbackUrl })} />
        <label className="flex flex-col gap-1 text-sm">
          Bank merchant ID (from the acquirer bank, needed for card and QR payments)
          <input
            type="text"
            value={settings.bankMerchantId}
            onChange={(event) => setSettings({ ...settings, bankMerchantId: event.target.value })}
            maxLength={50}
            className="rounded border border-slate-300 px-2 py-1"
          />
        </label>
        <button type="submit" className="rounded bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700">
          Save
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
    <label className="flex flex-col gap-1 text-sm">
      {label}
      <input
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder="https://..."
        className="rounded border border-slate-300 px-2 py-1"
      />
    </label>
  )
}