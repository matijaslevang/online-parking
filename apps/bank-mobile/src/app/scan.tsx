import Ionicons from '@expo/vector-icons/Ionicons';
import { BarcodeScanningResult, CameraView, useCameraPermissions } from 'expo-camera';
import { router } from 'expo-router';
import { useRef, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, StyleSheet, Text, View } from 'react-native';

import { SessionExpiredError, validateQRCode } from '../api/qr';
import { useAuth } from '../auth/AuthContext';
import { colors } from '../theme';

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
        <View style={styles.messageIcon}>
          <Ionicons name="camera-outline" size={36} color={colors.accent} />
        </View>
        <Text style={styles.messageTitle}>Camera access</Text>
        <Text style={styles.messageText}>The camera is needed to scan the IPS QR code.</Text>
        <Pressable
          style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
          onPress={requestPermission}
        >
          <Text style={styles.buttonText}>Allow camera</Text>
        </Pressable>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <CameraView
        style={StyleSheet.absoluteFill}
        facing="back"
        barcodeScannerSettings={{ barcodeTypes: ['qr'] }}
        onBarcodeScanned={handleScan}
      />
      <View style={styles.overlay}>
        <View style={styles.frame}>
          <View style={[styles.corner, styles.topLeft]} />
          <View style={[styles.corner, styles.topRight]} />
          <View style={[styles.corner, styles.bottomLeft]} />
          <View style={[styles.corner, styles.bottomRight]} />
        </View>
        <View style={styles.hint}>
          {checking ? (
            <ActivityIndicator color={colors.surface} />
          ) : (
            <Text style={styles.hintText}>Point the camera at the IPS QR code</Text>
          )}
        </View>
      </View>
    </View>
  );
}

const frameSize = 240;
const cornerSize = 36;
const cornerWidth = 4;

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#000',
  },
  overlay: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    gap: 32,
  },
  frame: {
    width: frameSize,
    height: frameSize,
  },
  corner: {
    position: 'absolute',
    width: cornerSize,
    height: cornerSize,
    borderColor: colors.accent,
  },
  topLeft: {
    top: 0,
    left: 0,
    borderTopWidth: cornerWidth,
    borderLeftWidth: cornerWidth,
    borderTopLeftRadius: 12,
  },
  topRight: {
    top: 0,
    right: 0,
    borderTopWidth: cornerWidth,
    borderRightWidth: cornerWidth,
    borderTopRightRadius: 12,
  },
  bottomLeft: {
    bottom: 0,
    left: 0,
    borderBottomWidth: cornerWidth,
    borderLeftWidth: cornerWidth,
    borderBottomLeftRadius: 12,
  },
  bottomRight: {
    bottom: 0,
    right: 0,
    borderBottomWidth: cornerWidth,
    borderRightWidth: cornerWidth,
    borderBottomRightRadius: 12,
  },
  hint: {
    minHeight: 44,
    justifyContent: 'center',
    backgroundColor: 'rgba(0, 0, 0, 0.6)',
    borderRadius: 22,
    paddingHorizontal: 20,
  },
  hintText: {
    color: colors.surface,
    fontWeight: '500',
  },
  message: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
    padding: 24,
    backgroundColor: colors.background,
  },
  messageIcon: {
    width: 72,
    height: 72,
    borderRadius: 36,
    backgroundColor: colors.accentLight,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 16,
  },
  messageTitle: {
    fontSize: 20,
    fontWeight: '700',
    color: colors.text,
  },
  messageText: {
    marginTop: 6,
    marginBottom: 24,
    color: colors.textMuted,
    textAlign: 'center',
  },
  button: {
    alignSelf: 'stretch',
    backgroundColor: colors.accent,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
  },
  buttonPressed: {
    backgroundColor: colors.accentPressed,
  },
  buttonText: {
    color: colors.surface,
    fontSize: 16,
    fontWeight: '600',
  },
});
