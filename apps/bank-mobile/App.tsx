import { StatusBar } from 'expo-status-bar';
import { Alert, Pressable, StyleSheet, Text, View } from 'react-native';

export default function App() {
  function handleNewPayment() {
    Alert.alert('New payment', 'The payment form is not available yet.');
  }

  function handleIpsPayment() {
    Alert.alert('IPS scan and pay', 'The QR code scanner is not available yet.');
  }

  return (
    <View style={styles.container}>
      <View style={styles.header}>
        <Text style={styles.title}>Bank</Text>
        <Text style={styles.subtitle}>Mobile banking</Text>
      </View>

      <View style={styles.actions}>
        <Pressable style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]} onPress={handleNewPayment}>
          <Text style={styles.buttonTitle}>New payment</Text>
          <Text style={styles.buttonDescription}>Enter the payment details yourself</Text>
        </Pressable>

        <Pressable style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]} onPress={handleIpsPayment}>
          <Text style={styles.buttonTitle}>IPS scan and pay</Text>
          <Text style={styles.buttonDescription}>Scan a QR code to fill the payment</Text>
        </Pressable>
      </View>

      <StatusBar style="auto" />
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
