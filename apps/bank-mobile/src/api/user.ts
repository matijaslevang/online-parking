import { SessionExpiredError } from './qr';

const bankApiUrl = process.env.EXPO_PUBLIC_BANK_API_URL;

export type CurrentUser = {
  username: string;
  email: string;
  name: string;
};

export async function fetchCurrentUser(accessToken: string): Promise<CurrentUser> {
  if (!bankApiUrl) {
    throw new Error('EXPO_PUBLIC_BANK_API_URL is not set in apps/bank-mobile/.env.');
  }

  const response = await fetch(`${bankApiUrl}/me`, {
    headers: { Authorization: `Bearer ${accessToken}` },
  });

  if (response.status === 401) {
    throw new SessionExpiredError();
  }
  if (!response.ok) {
    throw new Error('The profile could not be loaded.');
  }
  return response.json();
}
