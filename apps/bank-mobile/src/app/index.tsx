import { router } from 'expo-router';
import { Pressable, StyleSheet, Text, View } from 'react-native';

import { useAuth } from '../auth/AuthContext';

export default function HomeScreen() {
  const { accessToken, canLogIn, loginError, logIn, logOut } = useAuth();

  if (!accessToken) {
    return (
      <View style={styles.container}>
        <View style={styles.header}>
          <Text style={styles.title}>Bank</Text>
          <Text style={styles.subtitle}>Mobile banking</Text>
        </View>

        <Pressable
          style={({ pressed }) => [styles.button, pressed && styles.buttonPressed, !canLogIn && styles.buttonDisabled]}
          onPress={logIn}
          disabled={!canLogIn}
        >
          <Text style={styles.buttonTitle}>Log in</Text>
        </Pressable>
        {!canLogIn && <Text style={styles.subtitle}>Connecting to the bank...</Text>}
        {loginError && <Text style={styles.error}>{loginError}</Text>}
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <View style={styles.header}>
        <Text style={styles.title}>Bank</Text>
        <Text style={styles.subtitle}>Mobile banking</Text>
      </View>

      <View style={styles.actions}>
        <Pressable
          style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
          onPress={() => router.push('/payment')}
        >
          <Text style={styles.buttonTitle}>New payment</Text>
          <Text style={styles.buttonDescription}>Enter the payment details yourself</Text>
        </Pressable>

        <Pressable
          style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
          onPress={() => router.push('/scan')}
        >
          <Text style={styles.buttonTitle}>IPS scan and pay</Text>
          <Text style={styles.buttonDescription}>Scan a QR code to fill the payment</Text>
        </Pressable>
      </View>

      <Pressable style={styles.logOut} onPress={logOut}>
        <Text style={styles.logOutText}>Log out</Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f8fafc',
    paddingHorizontal: 24,
    paddingTop: 96,
  },
  header: {
    marginBottom: 40,
  },
  title: {
    fontSize: 32,
    fontWeight: '600',
    color: '#1e293b',
  },
  subtitle: {
    marginTop: 4,
    color: '#64748b',
  },
  actions: {
    gap: 16,
  },
  button: {
    backgroundColor: '#1e293b',
    borderRadius: 8,
    padding: 20,
  },
  buttonPressed: {
    backgroundColor: '#334155',
  },
  buttonDisabled: {
    backgroundColor: '#94a3b8',
  },
  error: {
    marginTop: 12,
    color: '#b91c1c',
  },
  logOut: {
    marginTop: 32,
    alignItems: 'center',
  },
  logOutText: {
    color: '#475569',
    fontWeight: '600',
  },
  buttonTitle: {
    color: '#fff',
    fontSize: 18,
    fontWeight: '600',
  },
  buttonDescription: {
    marginTop: 4,
    color: '#cbd5e1',
  },
});
