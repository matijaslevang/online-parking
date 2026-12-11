import {
  exchangeCodeAsync,
  makeRedirectUri,
  Prompt,
  useAuthRequest,
  useAutoDiscovery,
} from 'expo-auth-session';
import * as WebBrowser from 'expo-web-browser';
import { createContext, ReactNode, useContext, useState } from 'react';

import { CurrentUser, fetchCurrentUser } from '../api/user';

WebBrowser.maybeCompleteAuthSession();

const issuerUrl = process.env.EXPO_PUBLIC_KEYCLOAK_ISSUER_URL ?? '';
const clientId = 'bank-mobile';

type AuthContextValue = {
  accessToken: string | null;
  user: CurrentUser | null;
  canLogIn: boolean;
  loginError: string | null;
  logIn: () => void;
  logOut: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

// Keycloak login with the authorization code flow and PKCE. The token is kept only in memory,
// so the customer logs in again after the app restarts.
export function AuthProvider({ children }: { children: ReactNode }) {
  const discovery = useAutoDiscovery(issuerUrl);
  const [request, , promptAsync] = useAuthRequest(
    {
      clientId,
      redirectUri: makeRedirectUri({ scheme: 'bankmobile' }),
      scopes: ['openid'],
      // A banking app asks for the password every time instead of reusing the browser's Keycloak session.
      prompt: Prompt.Login,
    },
    discovery,
  );
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [user, setUser] = useState<CurrentUser | null>(null);
  const [loginError, setLoginError] = useState<string | null>(null);

  async function logIn() {
    setLoginError(null);
    const result = await promptAsync();
    if (result.type === 'error') {
      setLoginError(result.error?.message ?? 'Login failed.');
      return;
    }
    if (result.type !== 'success' || !request?.codeVerifier || !discovery) {
      return;
    }

    let token: string;
    try {
      const tokens = await exchangeCodeAsync(
        {
          clientId,
          code: result.params.code,
          redirectUri: request.redirectUri,
          extraParams: { code_verifier: request.codeVerifier },
        },
        discovery,
      );
      token = tokens.accessToken;
    } catch {
      setLoginError('Login failed.');
      return;
    }

    // The profile is only shown in the UI, so the app stays usable when it cannot be loaded.
    try {
      setUser(await fetchCurrentUser(token));
    } catch {
      setUser(null);
    }
    setAccessToken(token);
  }

  function logOut() {
    setAccessToken(null);
    setUser(null);
  }

  const value = { accessToken, user, canLogIn: request !== null, loginError, logIn, logOut };
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error('useAuth must be used inside AuthProvider');
  }
  return value;
}
