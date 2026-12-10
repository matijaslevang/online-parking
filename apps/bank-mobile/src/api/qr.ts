const bankApiUrl = process.env.EXPO_PUBLIC_BANK_API_URL;

export type ValidatedQRPayment = {
  paymentId: string;
  recipientName: string;
  recipientAccount: string;
  amountRsd: string;
  paymentCode: string;
  purpose: string;
  reference: string;
  expiresAt: string;
};

export type PaidQRPayment = {
  paymentId: string;
  amountRsd: string;
  globalTransactionId: string;
  paidAt: string;
};

export class SessionExpiredError extends Error {
  constructor() {
    super('Your session has expired. Log in again.');
  }
}

export function validateQRCode(qrCode: string, accessToken: string): Promise<ValidatedQRPayment> {
  return postQRCode('/qr/validate', qrCode, accessToken);
}

export function payQRCode(qrCode: string, accessToken: string): Promise<PaidQRPayment> {
  return postQRCode('/qr/pay', qrCode, accessToken);
}

async function postQRCode(path: string, qrCode: string, accessToken: string) {
  if (!bankApiUrl) {
    throw new Error('EXPO_PUBLIC_BANK_API_URL is not set in apps/bank-mobile/.env.');
  }

  const response = await fetch(`${bankApiUrl}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${accessToken}` },
    body: JSON.stringify({ qrCode }),
  });

  if (response.status === 401) {
    throw new SessionExpiredError();
  }

  const body = await response.json();
  if (!response.ok) {
    throw new Error(body.error ?? 'The bank could not process the request.');
  }
  return body;
}
