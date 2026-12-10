import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';

import { AuthProvider, useAuth } from '../auth/AuthContext';

export default function RootLayout() {
  return (
    <AuthProvider>
      <Screens />
      <StatusBar style="auto" />
    </AuthProvider>
  );
}

function Screens() {
  const { accessToken } = useAuth();

  return (
    <Stack>
      <Stack.Screen name="index" options={{ headerShown: false }} />
      <Stack.Protected guard={accessToken !== null}>
        <Stack.Screen name="payment" options={{ title: 'Payment' }} />
        <Stack.Screen name="scan" options={{ title: 'IPS scan and pay' }} />
      </Stack.Protected>
    </Stack>
  );
}
