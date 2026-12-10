import { BarcodeScanningResult, CameraView, useCameraPermissions } from 'expo-camera';
import { router } from 'expo-router';
import { useRef, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, StyleSheet, Text, View } from 'react-native';

import { SessionExpiredError, validateQRCode } from '../api/qr';
import { useAuth } from '../auth/AuthContext';

export default function ScanScreen() {
  const { accessToken, logOut } = useAuth();
  const [permission, requestPermission] = useCameraPermissions();
  const [checking, setChecking] = useState(false);
  // The camera reports the same code many times per second, so only the first scan is handled.
  const scanHandled = useRef(false);

  async function handleScan(result: BarcodeScanningResult) {
    if (scanHandled.current || !accessToken) {
      return;
    }
    scanHandled.current = true;
    setChecking(true);

    try {
      const payment = await validateQRCode(result.data, accessToken);
      router.replace({
        pathname: '/payment',
        params: {
          qrCode: result.data,
          paymentId: payment.paymentId,
          recipientName: payment.recipientName,
          recipientAccount: payment.recipientAccount,
          amountRsd: payment.amountRsd,
          paymentCode: payment.paymentCode,
          purpose: payment.purpose,
          reference: payment.reference,
        },
      });
    } catch (error) {
      if (error instanceof SessionExpiredError) {
        Alert.alert('Logged out', error.message);
        logOut();
        return;
      }
      const message = error instanceof Error ? error.message : 'The QR code could not be checked.';
      Alert.alert('Invalid QR code', message, [
        {
          text: 'Scan again',
          onPress: () => {
            scanHandled.current = false;
          },
        },
      ]);
    } finally {
      setChecking(false);
    }
  }

  if (!permission) {
    return <View style={styles.message} />;
  }

  if (!permission.granted) {
    return (
      <View style={styles.message}>
        <Text style={styles.messageText}>The camera is needed to scan the IPS QR code.</Text>
        <Pressable style={styles.button} onPress={requestPermission}>
          <Text style={styles.buttonText}>Allow camera</Text>
        </Pressable>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <CameraView
        style={styles.camera}
        facing="back"
        barcodeScannerSettings={{ barcodeTypes: ['qr'] }}
        onBarcodeScanned={handleScan}
      />
      <View style={styles.footer}>
        {checking ? (
          <ActivityIndicator color="#fff" />
        ) : (
          <Text style={styles.footerText}>Point the camera at the IPS QR code</Text>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#000',
  },
  camera: {
    flex: 1,
  },
  footer: {
    padding: 24,
    alignItems: 'center',
  },
  footerText: {
    color: '#fff',
  },
  message: {
    flex: 1,
    justifyContent: 'center',
    padding: 24,
    gap: 16,
    backgroundColor: '#f8fafc',
  },
  messageText: {
    color: '#1e293b',
    textAlign: 'center',
  },
  button: {
    backgroundColor: '#1e293b',
    borderRadius: 8,
    padding: 16,
    alignItems: 'center',
  },
  buttonText: {
    color: '#fff',
    fontWeight: '600',
  },
});
